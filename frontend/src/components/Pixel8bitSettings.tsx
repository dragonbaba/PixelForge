import {Config} from '../App'

interface Props {
  config: Config
  onChange: (cfg: Config) => void
}

const colorPresets = [
  {v: 4,  label: '4色 (GB)'},
  {v: 8,  label: '8色 (FC)'},
  {v: 16, label: '16色 (SFC)'},
  {v: 32, label: '32色'},
  {v: 64, label: '64色'},
]

export default function Pixel8bitSettings({config, onChange}: Props) {
  return (
    <div className="settings">
      <div className="field">
        <label>调色板颜色数</label>
        <div className="preset-row">
          {colorPresets.map(p => (
            <button key={p.v} className={`preset-btn ${config.colorLevels === p.v ? 'active' : ''}`}
              onClick={() => onChange({...config, colorLevels: p.v})}>
              {p.label}
            </button>
          ))}
        </div>
      </div>

      <div className="field">
        <label>像素缩放倍数: {config.pixelScale}x</label>
        <input type="range" min={1} max={8} step={1} value={config.pixelScale}
          onChange={e => onChange({...config, pixelScale: Number(e.target.value)})}
          className="slider" />
        <div className="slider-labels"><span>1x (不缩)</span><span>8x</span></div>
      </div>

      <div className="field">
        <label className="checkbox-label">
          <input type="checkbox" checked={config.outline}
            onChange={e => onChange({...config, outline: e.target.checked})} />
          添加黑色描边
        </label>
      </div>
    </div>
  )
}
