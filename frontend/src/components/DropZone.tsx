import { useRef, useState } from 'react'
import { FileText, UploadCloud, X } from 'lucide-react'

export function DropZone({ files, onChange, accept, multiple = true, hint }: {
  files: File[]
  onChange: (files: File[]) => void
  accept: string
  multiple?: boolean
  hint: string
}) {
  const input = useRef<HTMLInputElement>(null)
  const [over, setOver] = useState(false)
  const exts = accept.split(',').map((s) => s.trim().toLowerCase())

  const add = (list: FileList | null) => {
    if (!list) return
    const picked = Array.from(list).filter((f) => exts.some((e) => f.name.toLowerCase().endsWith(e)))
    if (!multiple) return onChange(picked.slice(0, 1))
    const names = new Set(files.map((f) => f.name + f.size))
    onChange([...files, ...picked.filter((f) => !names.has(f.name + f.size))])
  }

  return (
    <div>
      <div
        className={`dropzone ${over ? 'over' : ''}`}
        role="button"
        tabIndex={0}
        onClick={() => input.current?.click()}
        onKeyDown={(e) => (e.key === 'Enter' || e.key === ' ') && input.current?.click()}
        onDragOver={(e) => { e.preventDefault(); setOver(true) }}
        onDragLeave={() => setOver(false)}
        onDrop={(e) => { e.preventDefault(); setOver(false); add(e.dataTransfer.files) }}
      >
        <div className="dz-icon"><UploadCloud size={26} /></div>
        <p className="dz-title"><strong>Clique para enviar</strong> ou arraste {multiple ? 'as planilhas' : 'o arquivo'}</p>
        <p className="dz-hint">{hint}</p>
        <input
          ref={input}
          type="file"
          hidden
          accept={accept}
          multiple={multiple}
          onChange={(e) => { add(e.target.files); e.target.value = '' }}
        />
      </div>
      {files.length > 0 && (
        <ul className="file-list">
          {files.map((f, i) => (
            <li key={f.name + i}>
              <span className="fl-icon"><FileText size={18} /></span>
              <span className="fl-name">{f.name}</span>
              <span className="fl-size">{(f.size / 1024).toFixed(0)} KB</span>
              <button className="link-btn" onClick={() => onChange(files.filter((_, j) => j !== i))} aria-label={`Remover ${f.name}`}><X size={16} /></button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
