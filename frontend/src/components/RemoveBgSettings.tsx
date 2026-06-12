import {Config} from '../App'

interface Props {
  config: Config
  onChange: (cfg: Config) => void
}

export default function RemoveBgSettings({config, onChange}: Props) {
  return (
    <div className="settings">
      <div className="field">
        <label>颜色容差: {config.tolerance}</label>
        <input type="range" min={1} max={100} value={config.tolerance}
          onChange={e => onChange({...config, tolerance: Number(e.target.value)})}
          className="slider" />
        <div className="slider-labels"><span>精确 (1)</span><span>激进 (100)</span></div>
      </div>
    </div>
  )
}
