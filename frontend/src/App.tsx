import {useState, useEffect} from 'react'
import {GetConfig, SaveConfig, SelectDirectory, ListImages, ProcessImages} from '../wailsjs/go/main/App'
import ModeTabs from './components/ModeTabs'
import RemoveBgSettings from './components/RemoveBgSettings'
import ResizeSettings from './components/ResizeSettings'
import Pixel8bitSettings from './components/Pixel8bitSettings'

export interface Config {
  inputDir: string
  outputDir: string
  mode: string
  tolerance: number
  targetWidth: number
  targetHeight: number
  keepAspect: boolean
  colorLevels: number
  pixelScale: number
  outline: boolean
}

interface ProcessResult {
  fileName: string
  success: boolean
  error?: string
  outputPath?: string
}

const defaultConfig: Config = {
  inputDir: '', outputDir: '', mode: 'remove_bg',
  tolerance: 25, targetWidth: 144, targetHeight: 144, keepAspect: true,
  colorLevels: 16, pixelScale: 4, outline: false,
}

function App() {
  const [config, setConfig] = useState<Config>(defaultConfig)
  const [images, setImages] = useState<string[]>([])
  const [results, setResults] = useState<ProcessResult[]>([])
  const [processing, setProcessing] = useState(false)

  useEffect(() => {
    GetConfig().then((c: Config | null) => {
      if (c) setConfig(prev => ({...prev, ...c}))
    })
  }, [])

  useEffect(() => {
    if (config.inputDir) {
      ListImages(config.inputDir).then((imgs: string[]) => setImages(imgs || []))
    } else {
      setImages([])
    }
  }, [config.inputDir])

  const saveCfg = async (cfg: Config) => {
    setConfig(cfg)
    await SaveConfig(cfg)
  }

  const browseInput = async () => {
    const dir = await SelectDirectory('选择输入目录')
    if (dir) await saveCfg({...config, inputDir: dir})
  }

  const browseOutput = async () => {
    const dir = await SelectDirectory('选择输出目录')
    if (dir) await saveCfg({...config, outputDir: dir})
  }

  const handleProcess = async () => {
    if (!config.inputDir || !config.outputDir) return
    setProcessing(true)
    setResults([])
    try {
      const res = await ProcessImages(config.inputDir, config.outputDir)
      setResults(res || [])
    } catch (e) {
      setResults([{fileName: '', success: false, error: String(e), outputPath: ''}])
    } finally {
      setProcessing(false)
    }
  }

  const successCount = results.filter(r => r.success).length
  const failCount = results.filter(r => !r.success).length

  const modeName: Record<string, string> = {
    remove_bg: '去背景',
    resize: '缩小',
    pixel_8bit: '8Bit风格化',
  }

  return (
    <div className="app">
      <h1 className="title">PIXEL FORGE</h1>

      <ModeTabs
        active={config.mode}
        onChange={m => saveCfg({...config, mode: m})}
      />

      <div className="card">
        <div className="field">
          <label>输入目录</label>
          <div className="path-row">
            <input type="text" value={config.inputDir} readOnly placeholder="点击浏览..." onClick={browseInput} />
            <button onClick={browseInput}>浏览</button>
          </div>
        </div>
        <div className="field">
          <label>输出目录</label>
          <div className="path-row">
            <input type="text" value={config.outputDir} readOnly placeholder="点击浏览..." onClick={browseOutput} />
            <button onClick={browseOutput}>浏览</button>
          </div>
        </div>
      </div>

      <div className="card">
        {config.mode === 'remove_bg' && (
          <RemoveBgSettings config={config} onChange={saveCfg} />
        )}
        {config.mode === 'resize' && (
          <ResizeSettings config={config} onChange={saveCfg} />
        )}
        {config.mode === 'pixel_8bit' && (
          <Pixel8bitSettings config={config} onChange={saveCfg} />
        )}

        <button className="process-btn" onClick={handleProcess}
          disabled={processing || !config.inputDir || !config.outputDir}>
          {processing ? '处理中...' : `${modeName[config.mode]} (${images.length} 张)`}
        </button>
      </div>

      {images.length > 0 && (
        <div className="card">
          <h3>待处理图片 ({images.length})</h3>
          <div className="image-list">
            {images.map(img => <div key={img} className="image-item">{img}</div>)}
          </div>
        </div>
      )}

      {results.length > 0 && (
        <div className="card">
          <h3>
            处理结果
            <span className="success"> {successCount} 成功</span>
            {failCount > 0 && <span className="fail"> {failCount} 失败</span>}
          </h3>
          <div className="results-list">
            {results.map((r, i) => (
              <div key={i} className={`result-item ${r.success ? 'ok' : 'err'}`}>
                <span className="result-icon">{r.success ? 'OK' : 'X'}</span>
                <span className="result-name">{r.fileName}</span>
                {r.error && <span className="result-error">{r.error}</span>}
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}

export default App
