import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api, download, formatDate, KIND_LABEL, type Extra, type FileResult, type Kind } from '../api'
import { DropZone } from '../components/DropZone'
import { CakeSlice, Download, Pencil, Sparkles, Zap } from 'lucide-react'
import { PageTitle, Panel } from '../components/UI'
import { useToast } from '../components/Toast'

const EXTRAS: { value: Extra; label: string; hint: string }[] = [
  { value: 'primeiro_nome', label: 'Primeiro nome', hint: 'Alisson' },
  { value: 'nome_completo', label: 'Nome completo', hint: 'Alisson Gonçalves' },
  { value: 'anos_cliente', label: 'Anos de cliente', hint: '4' },
  { value: 'vazio', label: 'Deixar vazio', hint: '—' },
]

export default function ConvertPage() {
  const toast = useToast()
  const [files, setFiles] = useState<File[]>([])
  const [kind, setKind] = useState<Kind | null>(null)
  const [extra, setExtra] = useState<Extra>('primeiro_nome')
  const [date, setDate] = useState('')
  const [busy, setBusy] = useState(false)
  const [results, setResults] = useState<FileResult[] | null>(null)
  const [openSkipped, setOpenSkipped] = useState<number | null>(null)

  const ready = files.length > 0 && kind !== null

  const run = async () => {
    if (!ready) return
    setBusy(true)
    try {
      const { results } = await api.convert(files, kind, extra, date || undefined)
      setResults(results)
      const ok = results.filter((r) => r.conversion).length
      if (ok) toast(`${ok} arquivo${ok > 1 ? 's' : ''} gerado${ok > 1 ? 's' : ''} com sucesso`)
      if (ok < results.length) toast('Alguns arquivos não puderam ser convertidos', 'error')
      if (ok) setFiles([])
    } catch (e) {
      toast((e as Error).message, 'error')
    } finally {
      setBusy(false)
    }
  }

  const okIds = (results ?? []).flatMap((r) => (r.conversion ? [r.conversion.id] : []))

  return (
    <>
      <PageTitle title="Converter planilhas">
        Envie os relatórios do sistema, escolha o tipo de campanha e receba os arquivos prontos para o chatbot.
      </PageTitle>

      <div className="steps">
        <Panel step={1} title="Planilhas" subtitle="Relatório de aniversariantes ou de ativações (.xlsx ou .csv)">
          <DropZone files={files} onChange={setFiles} accept=".xlsx,.csv" hint=".xlsx ou .csv · vários de uma vez" />
        </Panel>

        <Panel step={2} title="Tipo de campanha" subtitle="Define o nome do arquivo gerado">
          <div className="kind-grid" role="radiogroup" aria-label="Tipo de campanha">
            {(['aniversario', 'ativacao'] as const).map((k) => (
              <button
                key={k}
                role="radio"
                aria-checked={kind === k}
                className={`kind-tile ${kind === k ? 'active' : ''}`}
                onClick={() => setKind(k)}
              >
                <span className="kt-icon">{k === 'aniversario' ? <CakeSlice size={22} /> : <Zap size={22} />}</span>
                <span className="kt-text"><span className="kt-label">{KIND_LABEL[k]}</span>
                <span className="kt-hint">{k === 'aniversario' ? 'Parabéns ao cliente pelo aniversário' : 'Aniversário de instalação do cliente'}</span></span>
                <span className="kt-radio" aria-hidden="true" />
              </button>
            ))}
          </div>

          <details className="advanced">
            <summary>Opções avançadas</summary>
            <div className="adv-grid">
              <label className="field">
                <span>{kind === 'aniversario' ? 'Coluna “Parâmetro 1” (nome no template)' : 'Coluna “Dados extras”'}</span>
                <select value={extra} onChange={(e) => setExtra(e.target.value as Extra)}>
                  {EXTRAS.map((x) => (
                    <option key={x.value} value={x.value}>{x.label} (ex.: {x.hint})</option>
                  ))}
                </select>
              </label>
              <label className="field">
                <span>Data da campanha</span>
                <input type="date" value={date} onChange={(e) => setDate(e.target.value)} />
                <small>Em branco: usa Dia/Mês da planilha</small>
              </label>
            </div>
          </details>
        </Panel>
      </div>

      <div className="cta-row">
        <button className="btn btn-primary btn-lg" disabled={!ready || busy} onClick={run}>
          {busy ? 'Convertendo…' : <><Sparkles size={18} /> Converter</>}
        </button>
        {!ready && <span className="cta-hint">{files.length === 0 ? 'Adicione pelo menos uma planilha' : 'Escolha Aniversário ou Ativação'}</span>}
      </div>

      {results && (
        <Panel
          title="Arquivos gerados"
          subtitle="Já salvos no histórico"
          actions={okIds.length > 1 && <button className="btn btn-outline" onClick={() => download(api.zipUrl(okIds))}><Download size={16} /> Baixar todos (.zip)</button>}
        >
          <div className="results">
            {results.map((r, i) => (
              <article key={i} className={`result ${r.error ? 'is-error' : ''}`}>
                {r.conversion ? (
                  <>
                    <div className="res-main">
                      <span className={`badge badge-${r.conversion.kind}`}>{KIND_LABEL[r.conversion.kind]}</span>
                      <h3 className="res-name">{r.conversion.file_name}</h3>
                      <p className="res-meta">
                        de <em>{r.source_name}</em> · campanha de {formatDate(r.conversion.reference_date)}
                      </p>
                    </div>
                    <div className="res-stats">
                      <div><strong>{r.conversion.row_count}</strong><span>contatos</span></div>
                      <div>
                        <button className="stat-btn" disabled={!r.conversion.skipped.length} onClick={() => setOpenSkipped(openSkipped === i ? null : i)}>
                          <strong>{r.conversion.skipped.length}</strong><span>ignorados</span>
                        </button>
                      </div>
                    </div>
                    <div className="res-actions">
                      <button className="btn btn-primary" onClick={() => download(api.downloadUrl(r.conversion!.id))}><Download size={16} /> Baixar</button>
                      <Link className="btn btn-outline" to={`/editor/${r.conversion.id}`}><Pencil size={15} /> Editar</Link>
                    </div>
                    {r.preview && r.preview.length > 0 && (
                      <table className="mini-table">
                        <thead><tr><th>Número de telefone</th><th>Dados extras</th>{r.conversion.kind === 'aniversario' && <th>Parâmetro 1</th>}</tr></thead>
                        <tbody>{r.preview.map((p, j) => <tr key={j}><td>{p.phone}</td><td>{p.extra}</td>{r.conversion!.kind === 'aniversario' && <td>{p.param}</td>}</tr>)}</tbody>
                      </table>
                    )}
                    {openSkipped === i && (
                      <ul className="skipped">
                        {r.conversion.skipped.map((s, j) => (
                          <li key={j}><span>linha {s.line}</span> <strong>{s.name || '—'}</strong> <em>{s.reason}</em></li>
                        ))}
                      </ul>
                    )}
                  </>
                ) : (
                  <div className="res-main">
                    <span className="badge badge-error">Erro</span>
                    <h3 className="res-name">{r.source_name}</h3>
                    <p className="res-meta">{r.error}</p>
                  </div>
                )}
              </article>
            ))}
          </div>
        </Panel>
      )}
    </>
  )
}
