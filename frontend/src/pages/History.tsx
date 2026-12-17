import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, download, EXTRA_LABEL, formatDate, formatDateTime, KIND_LABEL, type Conversion } from '../api'
import { Download, Pencil, Search, TextCursorInput, Trash2 } from 'lucide-react'
import { Modal } from '../components/Modal'
import { PageTitle, Panel } from '../components/UI'
import { useToast } from '../components/Toast'

export default function HistoryPage() {
  const toast = useToast()
  const [items, setItems] = useState<Conversion[] | null>(null)
  const [q, setQ] = useState('')
  const [kind, setKind] = useState('')
  const [selected, setSelected] = useState<Set<number>>(new Set())
  const [renaming, setRenaming] = useState<Conversion | null>(null)
  const [newName, setNewName] = useState('')
  const [deleting, setDeleting] = useState<Conversion | null>(null)

  const load = useCallback(() => {
    api.list(q, kind).then((r) => setItems(r.items)).catch((e) => toast(e.message, 'error'))
  }, [q, kind, toast])

  useEffect(() => {
    const t = setTimeout(load, 250)
    return () => clearTimeout(t)
  }, [load])

  const toggle = (id: number) => {
    const s = new Set(selected)
    if (s.has(id)) s.delete(id)
    else s.add(id)
    setSelected(s)
  }

  const doRename = async () => {
    if (!renaming) return
    try {
      await api.update(renaming.id, { file_name: newName })
      toast('Arquivo renomeado')
      setRenaming(null)
      load()
    } catch (e) {
      toast((e as Error).message, 'error')
    }
  }

  const doDelete = async () => {
    if (!deleting) return
    try {
      await api.remove(deleting.id)
      toast('Arquivo excluído')
      setDeleting(null)
      selected.delete(deleting.id)
      load()
    } catch (e) {
      toast((e as Error).message, 'error')
    }
  }

  const all = items ?? []
  const allChecked = all.length > 0 && all.every((c) => selected.has(c.id))

  return (
    <>
      <PageTitle title="Histórico">
        Todas as listas geradas, com nomes padronizados por tipo e data da campanha.
      </PageTitle>
      <Panel
        actions={selected.size > 0 && (
          <button className="btn btn-primary" onClick={() => download(api.zipUrl([...selected]))}>
            Baixar {selected.size} selecionado{selected.size > 1 ? 's' : ''} (.zip)
          </button>
        )}
        title={
          <div className="filters">
            <div className="search-box"><Search size={17} /><input className="search" placeholder="Buscar por nome do arquivo ou planilha…" value={q} onChange={(e) => setQ(e.target.value)} /></div>
            <div className="seg" role="group" aria-label="Filtrar por tipo">
              {[['', 'Todos'], ['aniversario', 'Aniversário'], ['ativacao', 'Ativação'], ['avulso', 'Avulso']].map(([v, l]) => (
                <button key={v} className={kind === v ? 'on' : ''} onClick={() => setKind(v)}>{l}</button>
              ))}
            </div>
          </div>
        }
      >
        {items === null ? (
          <p className="empty">Carregando…</p>
        ) : all.length === 0 ? (
          <p className="empty">Nenhum arquivo ainda. <Link to="/">Converter a primeira planilha</Link></p>
        ) : (
          <div className="table-wrap">
            <table className="deco-table">
              <thead>
                <tr>
                  <th className="col-check">
                    <input type="checkbox" aria-label="Selecionar todos" checked={allChecked}
                      onChange={() => setSelected(allChecked ? new Set() : new Set(all.map((c) => c.id)))} />
                  </th>
                  <th>Arquivo</th>
                  <th>Tipo</th>
                  <th>Campanha</th>
                  <th className="num">Contatos</th>
                  <th>Dados extras</th>
                  <th>Gerado em</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {all.map((c) => (
                  <tr key={c.id} className={selected.has(c.id) ? 'sel' : ''}>
                    <td className="col-check"><input type="checkbox" checked={selected.has(c.id)} onChange={() => toggle(c.id)} aria-label={`Selecionar ${c.file_name}`} /></td>
                    <td>
                      <div className="cell-file">{c.file_name}</div>
                      <div className="cell-src">{c.source_name}</div>
                    </td>
                    <td><span className={`badge badge-${c.kind}`}>{KIND_LABEL[c.kind]}</span></td>
                    <td className="nowrap">{formatDate(c.reference_date)}</td>
                    <td className="num">{c.row_count}</td>
                    <td>{EXTRA_LABEL[c.extra_field] ?? c.extra_field}</td>
                    <td className="nowrap">{formatDateTime(c.created_at)}</td>
                    <td className="row-actions">
                      <button className="icon-btn" title="Baixar" aria-label="Baixar" onClick={() => download(api.downloadUrl(c.id))}><Download size={17} /></button>
                      <Link className="icon-btn" title="Editar" aria-label="Editar" to={`/editor/${c.id}`}><Pencil size={17} /></Link>
                      <button className="icon-btn" title="Renomear" aria-label="Renomear" onClick={() => { setRenaming(c); setNewName(c.file_name.replace(/\.csv$/, '')) }}><TextCursorInput size={17} /></button>
                      <button className="icon-btn danger" title="Excluir" aria-label="Excluir" onClick={() => setDeleting(c)}><Trash2 size={17} /></button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>

      <Modal open={!!renaming} title="Renomear arquivo" onClose={() => setRenaming(null)}
        footer={<><button className="btn btn-outline" onClick={() => setRenaming(null)}>Cancelar</button><button className="btn btn-primary" onClick={doRename}>Salvar</button></>}>
        <label className="field">
          <span>Novo nome</span>
          <div className="suffix-input"><input value={newName} onChange={(e) => setNewName(e.target.value)} onKeyDown={(e) => e.key === 'Enter' && doRename()} /><span>.csv</span></div>
          <small>Acentos e espaços são trocados automaticamente para manter o arquivo compatível.</small>
        </label>
      </Modal>

      <Modal open={!!deleting} title="Excluir arquivo?" onClose={() => setDeleting(null)}
        footer={<><button className="btn btn-outline" onClick={() => setDeleting(null)}>Cancelar</button><button className="btn btn-danger" onClick={doDelete}>Excluir</button></>}>
        <p><strong>{deleting?.file_name}</strong> será removido do histórico. Essa ação não pode ser desfeita.</p>
      </Modal>
    </>
  )
}
