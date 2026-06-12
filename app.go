package main

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type Config struct {
	InputDir     string `json:"inputDir"`
	OutputDir    string `json:"outputDir"`
	Mode         string `json:"mode"`
	Tolerance    int    `json:"tolerance"`
	TargetWidth  int    `json:"targetWidth"`
	TargetHeight int    `json:"targetHeight"`
	KeepAspect   bool   `json:"keepAspect"`
	ColorLevels  int    `json:"colorLevels"`
	PixelScale   int    `json:"pixelScale"`
	Outline      bool   `json:"outline"`
}

type ProcessResult struct {
	FileName   string `json:"fileName"`
	Success    bool   `json:"success"`
	Error      string `json:"error,omitempty"`
	OutputPath string `json:"outputPath,omitempty"`
}

type App struct {
	ctx        context.Context
	config     Config
	configPath string
}

func NewApp() *App {
	return &App{
		config: Config{
			Mode:         "remove_bg",
			Tolerance:    25,
			TargetWidth:  144,
			TargetHeight: 144,
			KeepAspect:   true,
			ColorLevels:  16,
			PixelScale:   4,
		},
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.configPath = a.resolveConfigPath()
	a.loadConfig()
}

func (a *App) resolveConfigPath() string {
	dir := ""
	var err error
	if runtime.GOOS == "windows" {
		dir = os.Getenv("APPDATA")
	}
	if dir == "" {
		dir, err = os.UserConfigDir()
		if err != nil {
			dir, _ = os.Getwd()
		}
	}
	cfgDir := filepath.Join(dir, "bg-remover")
	os.MkdirAll(cfgDir, 0755)
	return filepath.Join(cfgDir, "config.json")
}

func (a *App) loadConfig() {
	data, err := os.ReadFile(a.configPath)
	if err != nil {
		return
	}
	json.Unmarshal(data, &a.config)
}

func (a *App) saveConfig() error {
	data, err := json.MarshalIndent(a.config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.configPath, data, 0644)
}

func (a *App) GetConfig() Config {
	return a.config
}

func (a *App) SaveConfig(config Config) error {
	a.config = config
	return a.saveConfig()
}

func (a *App) SelectDirectory(title string) string {
	dir, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: title,
	})
	if err != nil {
		return ""
	}
	return dir
}

func (a *App) ListImages(dir string) []string {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var images []string
	extMap := map[string]bool{
		".png": true, ".jpg": true, ".jpeg": true,
		".bmp": true, ".webp": true, ".gif": true,
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if extMap[ext] {
			images = append(images, e.Name())
		}
	}
	return images
}

func (a *App) ProcessImages(inputDir string, outputDir string) []ProcessResult {
	if inputDir == "" || outputDir == "" {
		return []ProcessResult{{Success: false, Error: "输入或输出目录为空"}}
	}
	os.MkdirAll(outputDir, 0755)

	images := a.ListImages(inputDir)
	if len(images) == 0 {
		return []ProcessResult{{Success: false, Error: "未找到图片文件"}}
	}

	results := make([]ProcessResult, len(images))
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i, name := range images {
		wg.Add(1)
		go func(idx int, fileName string) {
			defer wg.Done()
			inputPath := filepath.Join(inputDir, fileName)
			outName := strings.TrimSuffix(fileName, filepath.Ext(fileName)) + ".png"
			outputPath := filepath.Join(outputDir, outName)

			var err error
			switch a.config.Mode {
			case "remove_bg":
				err = a.processRemoveBg(inputPath, outputPath)
			case "resize":
				err = a.processResize(inputPath, outputPath)
			case "pixel_8bit":
				err = a.processPixel8bit(inputPath, outputPath)
			default:
				err = fmt.Errorf("未知模式: %s", a.config.Mode)
			}

			res := ProcessResult{FileName: fileName, OutputPath: outputPath}
			if err != nil {
				res.Error = err.Error()
			} else {
				res.Success = true
			}
			mu.Lock()
			results[idx] = res
			mu.Unlock()
		}(i, name)
	}
	wg.Wait()
	return results
}

func (a *App) processRemoveBg(inputPath, outputPath string) error {
	img, err := loadImage(inputPath)
	if err != nil {
		return err
	}
	result := floodFillTransparent(img, a.config.Tolerance)
	return savePNG(outputPath, result)
}

func (a *App) processResize(inputPath, outputPath string) error {
	img, err := loadRGBA(inputPath)
	if err != nil {
		return err
	}
	result := nearestNeighborResize(img, a.config.TargetWidth, a.config.TargetHeight, a.config.KeepAspect)
	return savePNG(outputPath, result)
}

func (a *App) processPixel8bit(inputPath, outputPath string) error {
	img, err := loadRGBA(inputPath)
	if err != nil {
		return err
	}

	if a.config.ColorLevels >= 2 {
		img = quantizePalette(img, a.config.ColorLevels)
	}

	if a.config.PixelScale > 1 {
		w := img.Bounds().Dx() / a.config.PixelScale
		h := img.Bounds().Dy() / a.config.PixelScale
		if w < 1 {
			w = 1
		}
		if h < 1 {
			h = 1
		}
		img = nearestNeighborResize(img, w, h, false)
	}

	if a.config.Outline {
		img = addOutline(img)
	}

	return savePNG(outputPath, img)
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("解码图片失败: %w", err)
	}
	return img, nil
}

func loadRGBA(path string) (*image.RGBA, error) {
	img, err := loadImage(path)
	if err != nil {
		return nil, err
	}
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba, nil
	}
	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}
	return rgba, nil
}

func savePNG(path string, img image.Image) error {
	out, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer out.Close()
	return png.Encode(out, img)
}

// ─── Flood-fill 去背景 ───

func detectBgColor(img image.Image) color.RGBA {
	bounds := img.Bounds()
	type q struct{ r, g, b uint8 }
	counts := make(map[q]int)

	for x := bounds.Min.X; x < bounds.Max.X; x += 4 {
		for _, y := range []int{bounds.Min.Y, bounds.Max.Y - 1} {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()
			counts[q{uint8(r >> 11), uint8(g >> 11), uint8(b >> 11)}]++
		}
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y += 4 {
		for _, x := range []int{bounds.Min.X, bounds.Max.X - 1} {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()
			counts[q{uint8(r >> 11), uint8(g >> 11), uint8(b >> 11)}]++
		}
	}

	var best q
	var bestCount int
	for k, v := range counts {
		if v > bestCount {
			best = k
			bestCount = v
		}
	}
	return color.RGBA{best.r << 3, best.g << 3, best.b << 3, 255}
}

func floodFillTransparent(img image.Image, tolerance int) *image.RGBA {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	rgba := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}

	bg := detectBgColor(img)
	tolSq := tolerance * tolerance

	visited := make([]bool, w*h)
	queue := make([][2]int, 0, w*h/4)

	for x := 0; x < w; x++ {
		queue = append(queue, [2]int{x, 0})
		queue = append(queue, [2]int{x, h - 1})
	}
	for y := 1; y < h-1; y++ {
		queue = append(queue, [2]int{0, y})
		queue = append(queue, [2]int{w - 1, y})
	}

	for len(queue) > 0 {
		pix := queue[0]
		queue = queue[1:]
		x, y := pix[0], pix[1]
		idx := y*w + x

		if x < 0 || x >= w || y < 0 || y >= h || visited[idx] {
			continue
		}

		c := rgba.RGBAAt(x+bounds.Min.X, y+bounds.Min.Y)
		if c.A == 0 {
			visited[idx] = true
			continue
		}

		dr := int(c.R) - int(bg.R)
		dg := int(c.G) - int(bg.G)
		db := int(c.B) - int(bg.B)
		if dr*dr+dg*dg+db*db > tolSq {
			continue
		}

		visited[idx] = true
		rgba.SetRGBA(x+bounds.Min.X, y+bounds.Min.Y, color.RGBA{})

		queue = append(queue, [2]int{x + 1, y})
		queue = append(queue, [2]int{x - 1, y})
		queue = append(queue, [2]int{x, y + 1})
		queue = append(queue, [2]int{x, y - 1})
	}

	return rgba
}

// ─── 最近邻缩放 ───

func nearestNeighborResize(img *image.RGBA, targetW, targetH int, keepAspect bool) *image.RGBA {
	srcW := img.Bounds().Dx()
	srcH := img.Bounds().Dy()

	if keepAspect {
		scaleX := float64(targetW) / float64(srcW)
		scaleY := float64(targetH) / float64(srcH)
		scale := math.Min(scaleX, scaleY)
		targetW = int(math.Round(float64(srcW) * scale))
		targetH = int(math.Round(float64(srcH) * scale))
		if targetW < 1 {
			targetW = 1
		}
		if targetH < 1 {
			targetH = 1
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	ratioX := float64(srcW) / float64(targetW)
	ratioY := float64(srcH) / float64(targetH)

	for y := 0; y < targetH; y++ {
		srcY := int(float64(y) * ratioY)
		if srcY >= srcH {
			srcY = srcH - 1
		}
		for x := 0; x < targetW; x++ {
			srcX := int(float64(x) * ratioX)
			if srcX >= srcW {
				srcX = srcW - 1
			}
			dst.SetRGBA(x, y, img.RGBAAt(srcX+img.Bounds().Min.X, srcY+img.Bounds().Min.Y))
		}
	}
	return dst
}

// ─── Median Cut 调色板量化 ───

type rgb struct{ R, G, B uint8 }

type bucket struct {
	colors []rgb
}

func (b *bucket) colorRange() (rRange, gRange, bRange int) {
	if len(b.colors) == 0 {
		return
	}
	rMin, rMax := b.colors[0].R, b.colors[0].R
	gMin, gMax := b.colors[0].G, b.colors[0].G
	bMin, bMax := b.colors[0].B, b.colors[0].B
	for _, c := range b.colors {
		if c.R < rMin {
			rMin = c.R
		}
		if c.R > rMax {
			rMax = c.R
		}
		if c.G < gMin {
			gMin = c.G
		}
		if c.G > gMax {
			gMax = c.G
		}
		if c.B < bMin {
			bMin = c.B
		}
		if c.B > bMax {
			bMax = c.B
		}
	}
	return int(rMax) - int(rMin), int(gMax) - int(gMin), int(bMax) - int(bMin)
}

func (b *bucket) average() rgb {
	if len(b.colors) == 0 {
		return rgb{}
	}
	var rSum, gSum, bSum int
	for _, c := range b.colors {
		rSum += int(c.R)
		gSum += int(c.G)
		bSum += int(c.B)
	}
	n := len(b.colors)
	return rgb{R: uint8(rSum / n), G: uint8(gSum / n), B: uint8(bSum / n)}
}

func medianCut(pixels []rgb, n int) []bucket {
	if n <= 1 || len(pixels) <= 1 {
		return []bucket{{colors: pixels}}
	}

	buckets := []bucket{{colors: pixels}}

	for len(buckets) < n {
		maxRange := -1
		maxIdx := 0
		for i := range buckets {
			if len(buckets[i].colors) < 2 {
				continue
			}
			r, g, b := buckets[i].colorRange()
			max := r
			if g > max {
				max = g
			}
			if b > max {
				max = b
			}
			if max > maxRange {
				maxRange = max
				maxIdx = i
			}
		}

		if maxRange <= 0 {
			break
		}

		bkt := buckets[maxIdx]
		r, g, b := bkt.colorRange()

		switch {
		case r >= g && r >= b:
			sort.Slice(bkt.colors, func(i, j int) bool { return bkt.colors[i].R < bkt.colors[j].R })
		case g >= r && g >= b:
			sort.Slice(bkt.colors, func(i, j int) bool { return bkt.colors[i].G < bkt.colors[j].G })
		default:
			sort.Slice(bkt.colors, func(i, j int) bool { return bkt.colors[i].B < bkt.colors[j].B })
		}

		mid := len(bkt.colors) / 2
		buckets[maxIdx] = bucket{colors: bkt.colors[:mid]}
		buckets = append(buckets, bucket{colors: bkt.colors[mid:]})
	}

	return buckets
}

func buildPalette(pixels []rgb, nColors int) []rgb {
	if len(pixels) == 0 {
		return nil
	}
	if nColors > len(pixels) {
		nColors = len(pixels)
	}
	buckets := medianCut(pixels, nColors)
	palette := make([]rgb, len(buckets))
	for i, bkt := range buckets {
		palette[i] = bkt.average()
	}
	return palette
}

func findNearest(c rgb, palette []rgb) rgb {
	best := palette[0]
	bestDist := math.MaxInt32
	for _, p := range palette {
		dr := int(c.R) - int(p.R)
		dg := int(c.G) - int(p.G)
		db := int(c.B) - int(p.B)
		dist := dr*dr + dg*dg + db*db
		if dist < bestDist {
			bestDist = dist
			best = p
		}
	}
	return best
}

func quantizePalette(img *image.RGBA, nColors int) *image.RGBA {
	bounds := img.Bounds()
	dst := image.NewRGBA(bounds)

	var pixels []rgb
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.A > 128 {
				pixels = append(pixels, rgb{c.R, c.G, c.B})
			}
		}
	}

	palette := buildPalette(pixels, nColors)
	if len(palette) == 0 {
		return img
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			if c.A < 128 {
				dst.SetRGBA(x, y, c)
				continue
			}
			nearest := findNearest(rgb{c.R, c.G, c.B}, palette)
			dst.SetRGBA(x, y, color.RGBA{nearest.R, nearest.G, nearest.B, c.A})
		}
	}
	return dst
}

// ─── 描边 ───
// 膨胀→腐蚀→填洞→黑色遮罩叠加，与 add_enemy_outlines.py 相同算法

const (
	dilateKernel = 5  // 膨胀核大小，连接间隙
	erodeKernel  = 3  // 腐蚀核大小，回缩
)

// maxFilter 膨胀：取核范围内最大 alpha
func maxFilter(alpha []uint8, w, h, kernel int) []uint8 {
	radius := kernel / 2
	result := make([]uint8, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var maxVal uint8
			for dy := -radius; dy <= radius; dy++ {
				for dx := -radius; dx <= radius; dx++ {
					nx, ny := x+dx, y+dy
					if nx >= 0 && nx < w && ny >= 0 && ny < h {
						v := alpha[ny*w+nx]
						if v > maxVal {
							maxVal = v
						}
					}
				}
			}
			result[y*w+x] = maxVal
		}
	}
	return result
}

// minFilter 腐蚀：取核范围内最小 alpha
func minFilter(alpha []uint8, w, h, kernel int) []uint8 {
	radius := kernel / 2
	result := make([]uint8, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			minVal := uint8(255)
			for dy := -radius; dy <= radius; dy++ {
				for dx := -radius; dx <= radius; dx++ {
					nx, ny := x+dx, y+dy
					if nx >= 0 && nx < w && ny >= 0 && ny < h {
						v := alpha[ny*w+nx]
						if v < minVal {
							minVal = v
						}
					}
				}
			}
			result[y*w+x] = minVal
		}
	}
	return result
}

// floodFillMask 加 padding 后从 (0,0) 泛洪，标记背景为 128
// 与 Python 版一致：先扩展画布确保 (0,0) 一定是背景
func floodFillMask(mask []uint8, w, h int) []uint8 {
	// 加 1px padding
	pw, ph := w+2, h+2
	padded := make([]uint8, pw*ph)
	for y := 0; y < h; y++ {
		copy(padded[(y+1)*pw+1:], mask[y*w:(y+1)*w])
	}
	// 二值化
	for i := range padded {
		if padded[i] > 10 {
			padded[i] = 255
		} else {
			padded[i] = 0
		}
	}
	// 从 (0,0) 泛洪，(0,0) 一定是 0（padding 区域）
	queue := [][2]int{{0, 0}}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		x, y := p[0], p[1]
		if x < 0 || x >= pw || y < 0 || y >= ph {
			continue
		}
		idx := y*pw + x
		if padded[idx] == 128 || padded[idx] > 10 {
			continue
		}
		padded[idx] = 128
		queue = append(queue, [2]int{x + 1, y})
		queue = append(queue, [2]int{x - 1, y})
		queue = append(queue, [2]int{x, y + 1})
		queue = append(queue, [2]int{x, y - 1})
	}
	// 读回：128=背景→0，其余→255
	result := make([]uint8, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			val := padded[(y+1)*pw+(x+1)]
			if val == 128 {
				result[y*w+x] = 0
			} else {
				result[y*w+x] = 255
			}
		}
	}
	return result
}

// addOutline 重建轮廓并叠加黑色遮罩
func addOutline(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	// 1. 提取 alpha 通道
	alpha := make([]uint8, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			alpha[y*w+x] = img.RGBAAt(x+bounds.Min.X, y+bounds.Min.Y).A
		}
	}

	// 2. 重膨胀：连接分散部位
	dilated := maxFilter(alpha, w, h, dilateKernel)

	// 3. 腐蚀：回缩，但比膨胀少，保留厚实轮廓
	eroded := minFilter(dilated, w, h, erodeKernel)

	// 4. 填洞：加 padding + 二值化 + 泛洪，返回最终遮罩
	finalMask := floodFillMask(eroded, w, h)

	// 7. 创建黑色遮罩层
	blackBody := image.NewRGBA(bounds)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			blackBody.SetRGBA(x+bounds.Min.X, y+bounds.Min.Y, color.RGBA{
				R: 0, G: 0, B: 0, A: finalMask[idx],
			})
		}
	}

	// 8. 叠加：黑色在下，原图在上
	result := image.NewRGBA(bounds)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ix, iy := x+bounds.Min.X, y+bounds.Min.Y
			bg := blackBody.RGBAAt(ix, iy)
			fg := img.RGBAAt(ix, iy)

			// Alpha composite: result = fg + bg*(1-fg.a)
			fgA := float64(fg.A) / 255.0
			bgA := float64(bg.A) / 255.0
			outA := fgA + bgA*(1-fgA)

			if outA == 0 {
				continue
			}

			outR := (float64(fg.R)*fgA + float64(bg.R)*bgA*(1-fgA)) / outA
			outG := (float64(fg.G)*fgA + float64(bg.G)*bgA*(1-fgA)) / outA
			outB := (float64(fg.B)*fgA + float64(bg.B)*bgA*(1-fgA)) / outA

			result.SetRGBA(ix, iy, color.RGBA{
				R: uint8(outR + 0.5),
				G: uint8(outG + 0.5),
				B: uint8(outB + 0.5),
				A: uint8(outA*255 + 0.5),
			})
		}
	}

	return result
}
