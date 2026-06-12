interface Props {
  active: string
  onChange: (mode: string) => void
}

const tabs = [
  {key: 'remove_bg',   label: '去背景'},
  {key: 'resize',      label: '缩小'},
  {key: 'pixel_8bit',  label: '8Bit风格化'},
]

export default function ModeTabs({active, onChange}: Props) {
  return (
    <div className="tabs">
      {tabs.map(t => (
        <button
          key={t.key}
          className={`tab ${active === t.key ? 'active' : ''}`}
          onClick={() => onChange(t.key)}
        >
          {t.label}
        </button>
      ))}
    </div>
  )
}
