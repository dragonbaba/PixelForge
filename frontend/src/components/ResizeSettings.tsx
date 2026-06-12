import {Config} from '../App'

interface Props {
  config: Config
  onChange: (cfg: Config) => void
}

const presets = [32, 48, 64, 96, 128, 144, 192, 256]

export default function ResizeSettings({config, onChange}: Props) {
  return (
    <div className="settings">
      <div className="field">
        <label>目标尺寸</label>
        <div className="size-row">
          <label>宽</label>
          <input type="number" min={1} max={4096} value={config.targetWidth}
            onChange={e => onChange({...config, targetWidth: Number(e.target.value)})} />
          <label>高</label>
          <input type="number" min={1} max={4096} value={config.targetHeight}
            onChange={e => onChange({...config, targetHeight: Number(e.target.value)})} />
          <label className="checkbox-label small">
            <input type="checkbox" checked={config.keepAspect}
              onChange={e => onChange({...config, keepAspect: e.target.checked})} />
            保持比例
          </label>
        </div>
        <div className="preset-row">
          {presets.map(s => (
            <button key={s} className="preset-btn"
              onClick={() => onChange({...config, targetWidth: s, targetHeight: s})}>
              {s}
            </button>
          ))}
        </div>
      </div>
    </div>
  )
}
