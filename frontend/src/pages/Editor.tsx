import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api, download, formatDate, formatDateTime, KIND_LABEL, normalizePhone, PHONE_RE, type Conversion } from '../api'
import { ArrowLeft, FilePlus2, CopyMinus, Download, Plus, Save, Search, Trash2, Wand2 } from 'lucide-react'
import { DropZone } from '../components/DropZone'
import { PageTitle, Panel } from '../components/UI'
import { useToast } from '../components/Toast'

const PAGE = 100

interface Row { key: number; cells: string[] }
let seq = 0
const mk = (cells: string[]): Row => ({ key: ++seq, cells })

function isPhoneHeader(h: string) {
  return /telefone|celular|phone|whats/i.test(h)
}

export default function EditorPage() {
  const { id } = useParams()
  return id ? <EditorGrid key={id} id={Number(id)} /> : <EditorHome />
}

function EditorHome() {
  const toast = useToast()
  const navigate = useNavigate()
  const [files, setFiles] = useState<File[]>([])
  const [recent, setRecent] = useState<Conversion[]>([])
  const [busy, setBusy] = useState(false)
  const [newName, setNewName] = useState('')

  const create = async () => {
    setBusy(true)
    try {
      const { conversion } = await api.createCSV(newName)
      navigate(`/editor/${conversion.id}`)
    } catch (e) {
      toast((e as Error).message, 'error')
    } finally {
      setBusy(false)
    }
  }

  useEffect(() => {
    api.list().then((r) => setRecent(r.items.slice(0, 8))).catch(() => {})
  }, [])

  const open = async () => {
    if (!files[0]) return
    setBusy(true)
    try {
      const { conversion } = await api.importCSV(files[0])
      navigate(`/editor/${conversion.id}`)
    } catch (e) {
      toast((e as Error).message, 'error')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <PageTitle title="Editor de CSV">
        Ajuste contatos antes de enviar: corrija telefones, remova linhas, troque nomes.
      </PageTitle>
      <Panel title="Criar um CSV novo" subtitle="Começa vazio, já no formato do chatbot: Número de telefone; Dados extras; Parâmetro 1">
        <div className="create-row">
          <div className="suffix-input">
            <input placeholder="Nome do arquivo (opcional)" value={newName} onChange={(e) => setNewName(e.target.value)} onKeyDown={(e) => e.key === 'Enter' && void create()} />
            <span>.csv</span>
          </div>
          <button className="btn btn-primary" disabled={busy} onClick={() => void create()}><FilePlus2 size={16} /> Criar CSV</button>
        </div>
      </Panel>
      <div className="steps">
        <Panel title="Abrir um CSV do computador" subtitle="Qualquer CSV separado por ; ou ,">
          <DropZone files={files} onChange={setFiles} accept=".csv,.txt" multiple={false} hint="um arquivo .csv" />
          <div className="cta-row left">
            <button className="btn btn-primary" disabled={!files.length || busy} onClick={open}>{busy ? 'Abrindo…' : 'Abrir no editor'}</button>
          </div>
        </Panel>
        <Panel title="Ou edite um arquivo recente" subtitle={<Link to="/historico">Ver histórico completo</Link>}>
          {recent.length === 0 ? (
            <p className="empty">Nenhum arquivo gerado ainda.</p>
          ) : (
            <ul className="recent">
              {recent.map((c) => (
                <li key={c.id}>
                  <Link to={`/editor/${c.id}`}>
                    <span className={`badge badge-${c.kind}`}>{KIND_LABEL[c.kind]}</span>
                    <span className="rc-name">{c.file_name}</span>
                    <span className="rc-meta">{c.row_count} contatos · {formatDateTime(c.created_at)}</span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </Panel>
      </div>
    </>
  )
}

function EditorGrid({ id }: { id: number }) {
  const toast = useToast()
  const [conv, setConv] = useState<Conversion | null>(null)
  const [header, setHeader] = useState<string[]>([])
  const [rows, setRows] = useState<Row[]>([])
  const [name, setName] = useState('')
  const [dirty, setDirty] = useState(false)
  const [error, setError] = useState('')
  const [search, setSearch] = useState('')
  const [onlyInvalid, setOnlyInvalid] = useState(false)
  const [page, setPage] = useState(0)
  const [checked, setChecked] = useState<Set<number>>(new Set())
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    api.get(id).then((r) => {
      setConv(r.conversion)
      setHeader(r.header)
      setRows(r.rows.length ? r.rows.map((c) => mk(c)) : [mk(r.header.map(() => ''))])
      setName(r.conversion.file_name.replace(/\.csv$/, ''))
    }).catch((e) => setError(e.message))
  }, [id])

  useEffect(() => {
    if (!dirty) return
    const h = (e: BeforeUnloadEvent) => { e.preventDefault() }
    window.addEventListener('beforeunload', h)
    return () => window.removeEventListener('beforeunload', h)
  }, [dirty])

  const phoneCol = header.findIndex(isPhoneHeader)

  const dupKeys = useMemo(() => {
    if (phoneCol < 0) return new Set<string>()
    const seen = new Map<string, number>()
    rows.forEach((r) => {
      const p = r.cells[phoneCol] ?? ''
      if (p) seen.set(p, (seen.get(p) ?? 0) + 1)
    })
    return new Set([...seen].filter(([, n]) => n > 1).map(([p]) => p))
  }, [rows, phoneCol])

  const invalid = (r: Row) => phoneCol >= 0 && !PHONE_RE.test(r.cells[phoneCol] ?? '')
  const invalidCount = rows.filter(invalid).length

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase()
    return rows.filter((r) =>
      (!q || r.cells.some((c) => c.toLowerCase().includes(q))) &&
      (!onlyInvalid || invalid(r) || dupKeys.has(r.cells[phoneCol] ?? '')))
  }, [rows, search, onlyInvalid, dupKeys, phoneCol])

  const pages = Math.max(1, Math.ceil(filtered.length / PAGE))
  const cur = Math.min(page, pages - 1)
  const visible = filtered.slice(cur * PAGE, cur * PAGE + PAGE)

  const change = (fn: (rs: Row[]) => Row[]) => { setRows(fn); setDirty(true) }
  const setCell = (key: number, col: number, v: string) =>
    change((rs) => rs.map((r) => (r.key === key ? { ...r, cells: r.cells.map((c, i) => (i === col ? v : c)) } : r)))

  const addRow = () => {
    change((rs) => [mk(header.map(() => '')), ...rs])
    setSearch('')
    setOnlyInvalid(false)
    setPage(0)
  }
  const removeChecked = () => {
    const n = checked.size
    change((rs) => rs.filter((r) => !checked.has(r.key)))
    setChecked(new Set())
    toast(`${n} linha${n > 1 ? 's' : ''} removida${n > 1 ? 's' : ''}`, 'info')
  }
  const fixPhones = () => {
    if (phoneCol < 0) return
    let n = 0
    change((rs) => rs.map((r) => {
      const v = normalizePhone(r.cells[phoneCol] ?? '')
      if (v === r.cells[phoneCol]) return r
      n++
      return { ...r, cells: r.cells.map((c, i) => (i === phoneCol ? v : c)) }
    }))
    setTimeout(() => toast(n ? `${n} telefone${n > 1 ? 's' : ''} corrigido${n > 1 ? 's' : ''}` : 'Nenhum telefone para corrigir', 'info'))
  }
  const dedupe = () => {
    if (phoneCol < 0) return
    const seen = new Set<string>()
    const before = rows.length
    const next = rows.filter((r) => {
      const p = r.cells[phoneCol] ?? ''
      if (!p) return true
      if (seen.has(p)) return false
      seen.add(p)
      return true
    })
    change(() => next)
    toast(`${before - next.length} duplicado${before - next.length === 1 ? '' : 's'} removido${before - next.length === 1 ? '' : 's'}`, 'info')
  }

  const save = useCallback(async () => {
    if (!conv) return null
    setSaving(true)
    try {
      const { conversion } = await api.update(conv.id, {
        file_name: name,
        header,
        rows: rows.map((r) => r.cells),
      })
      setConv(conversion)
      setName(conversion.file_name.replace(/\.csv$/, ''))
      setDirty(false)
      toast('Alterações salvas')
      return conversion
    } catch (e) {
      toast((e as Error).message, 'error')
      return null
    } finally {
      setSaving(false)
    }
  }, [conv, name, header, rows, toast])

  useEffect(() => {
    const h = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
        e.preventDefault()
        void save()
      }
    }
    window.addEventListener('keydown', h)
    return () => window.removeEventListener('keydown', h)
  }, [save])

  const saveAndDownload = async () => {
    const c = dirty ? await save() : conv
    if (c) download(api.downloadUrl(c.id))
  }

  if (error) return <Panel title="Não foi possível abrir"><p className="empty">{error} · <Link to="/editor">voltar</Link></p></Panel>
  if (!conv) return <p className="empty light">Carregando…</p>

  const allVisibleChecked = visible.length > 0 && visible.every((r) => checked.has(r.key))

  return (
    <>
      <div className="editor-head">
        <Link to="/editor" className="back" aria-label="Voltar"><ArrowLeft size={18} /></Link>
        <div className="name-edit">
          <input value={name} onChange={(e) => { setName(e.target.value); setDirty(true) }} aria-label="Nome do arquivo" />
          <span>.csv</span>
        </div>
        <div className="eh-meta">
          <span className={`badge badge-${conv.kind}`}>{KIND_LABEL[conv.kind]}</span>
          <span>campanha {formatDate(conv.reference_date)}</span>
          {dirty ? <span className="unsaved">● alterações não salvas</span> : <span className="saved">salvo {formatDateTime(conv.updated_at)}</span>}
        </div>
        <div className="eh-actions">
          <button className="btn btn-primary btn-sm" disabled={saving} onClick={() => void save()}><Save size={15} /> {saving ? 'Salvando…' : 'Salvar'}</button>
          <button className="btn btn-dark btn-sm" onClick={() => void saveAndDownload()}><Download size={15} /> Baixar CSV</button>
        </div>
      </div>

      <Panel className="editor-panel">
        <div className="toolbar">
          <div className="search-box sm"><Search size={16} /><input className="search" placeholder="Buscar…" value={search} onChange={(e) => { setSearch(e.target.value); setPage(0) }} /></div>
          <label className="check-label"><input type="checkbox" checked={onlyInvalid} onChange={(e) => { setOnlyInvalid(e.target.checked); setPage(0) }} /> Só problemas</label>
          <span className="tb-sep" />
          <button className="btn btn-ghost btn-sm" onClick={addRow}><Plus size={15} /> Linha</button>
          <button className="btn btn-ghost btn-sm" disabled={!checked.size} onClick={removeChecked}><Trash2 size={15} /> Remover ({checked.size})</button>
          {phoneCol >= 0 && <button className="btn btn-ghost btn-sm" onClick={fixPhones}><Wand2 size={15} /> Corrigir telefones</button>}
          {phoneCol >= 0 && <button className="btn btn-ghost btn-sm" disabled={!dupKeys.size} onClick={dedupe}><CopyMinus size={15} /> Remover duplicados</button>}
        </div>

        <div className="stats-bar">
          <span><strong>{rows.length}</strong> linhas</span>
          {phoneCol >= 0 && <span className={invalidCount ? 'warn' : 'good'}><strong>{invalidCount}</strong> telefone{invalidCount === 1 ? '' : 's'} inválido{invalidCount === 1 ? '' : 's'}</span>}
          {phoneCol >= 0 && <span className={dupKeys.size ? 'warn' : 'good'}><strong>{dupKeys.size}</strong> duplicado{dupKeys.size === 1 ? '' : 's'}</span>}
          <span className="hint">Ctrl+S salva</span>
        </div>

        <div className="table-wrap grid-wrap">
          <table className="deco-table grid">
            <thead>
              <tr>
                <th className="col-check"><input type="checkbox" aria-label="Selecionar página" checked={allVisibleChecked} onChange={() => {
                  const s = new Set(checked)
                  visible.forEach((r) => (allVisibleChecked ? s.delete(r.key) : s.add(r.key)))
                  setChecked(s)
                }} /></th>
                <th className="col-n">#</th>
                {header.map((h, i) => (
                  <th key={i}><input className="head-input" value={h} onChange={(e) => { const v = e.target.value; setHeader((hs) => hs.map((x, j) => (j === i ? v : x))); setDirty(true) }} aria-label={`Coluna ${i + 1}`} /></th>
                ))}
              </tr>
            </thead>
            <tbody>
              {visible.map((r) => {
                const idx = rows.indexOf(r)
                const bad = invalid(r)
                const dup = phoneCol >= 0 && dupKeys.has(r.cells[phoneCol] ?? '')
                return (
                  <tr key={r.key} className={checked.has(r.key) ? 'sel' : ''}>
                    <td className="col-check"><input type="checkbox" checked={checked.has(r.key)} onChange={() => {
                      const s = new Set(checked)
                      if (s.has(r.key)) s.delete(r.key)
                      else s.add(r.key)
                      setChecked(s)
                    }} aria-label={`Selecionar linha ${idx + 1}`} /></td>
                    <td className="col-n">{idx + 1}</td>
                    {header.map((_, ci) => (
                      <td key={ci} className={ci === phoneCol && (bad || dup) ? (bad ? 'cell-bad' : 'cell-dup') : ''}>
                        <input className="cell-input" value={r.cells[ci] ?? ''} onChange={(e) => setCell(r.key, ci, e.target.value)}
                          title={ci === phoneCol ? (bad ? 'Formato esperado: 55 + DDD + 9 + 8 dígitos' : dup ? 'Telefone repetido' : '') : ''} />
                      </td>
                    ))}
                  </tr>
                )
              })}
              {visible.length === 0 && <tr><td colSpan={header.length + 2} className="empty">Nada encontrado.</td></tr>}
            </tbody>
          </table>
        </div>

        {pages > 1 && (
          <div className="pager">
            <button className="btn btn-ghost btn-sm" disabled={cur === 0} onClick={() => setPage(cur - 1)}>‹ Anterior</button>
            <span>Página {cur + 1} de {pages}</span>
            <button className="btn btn-ghost btn-sm" disabled={cur >= pages - 1} onClick={() => setPage(cur + 1)}>Próxima ›</button>
          </div>
        )}
      </Panel>
    </>
  )
}
