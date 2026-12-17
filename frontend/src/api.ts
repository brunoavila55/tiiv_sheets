export type Kind = 'aniversario' | 'ativacao' | 'avulso'
export type Extra = 'primeiro_nome' | 'nome_completo' | 'anos_cliente' | 'vazio'

export interface Skipped {
  line: number
  name: string
  reason: string
}

export interface Conversion {
  id: number
  kind: Kind
  file_name: string
  source_name: string
  reference_date: string
  extra_field: string
  row_count: number
  skipped: Skipped[]
  created_at: string
  updated_at: string
}

export interface FileResult {
  source_name: string
  error?: string
  conversion?: Conversion
  preview?: { phone: string; extra: string; param?: string }[]
}

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

let onUnauthorized: () => void = () => {}
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, { credentials: 'same-origin', ...init })
  let data: unknown = null
  try {
    data = await res.json()
  } catch {
    /* resposta sem JSON */
  }
  if (!res.ok) {
    if (res.status === 401 && !url.endsWith('/login') && !url.endsWith('/me')) onUnauthorized()
    const msg = (data as { error?: string } | null)?.error ?? `Erro ${res.status}`
    throw new ApiError(res.status, msg)
  }
  return data as T
}

const json = (method: string, body: unknown): RequestInit => ({
  method,
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
})

export const api = {
  me: () => request<{ ok: boolean }>('/api/me'),
  login: (password: string) => request<{ ok: boolean }>('/api/login', json('POST', { password })),
  logout: () => request<{ ok: boolean }>('/api/logout', { method: 'POST' }),

  convert: (files: File[], kind: Kind, extra: Extra, date?: string) => {
    const fd = new FormData()
    files.forEach((f) => fd.append('files', f))
    fd.append('kind', kind)
    fd.append('extra', extra)
    if (date) fd.append('date', date)
    return request<{ results: FileResult[] }>('/api/convert', { method: 'POST', body: fd })
  },

  list: (q = '', kind = '') =>
    request<{ items: Conversion[] }>(`/api/conversions?${new URLSearchParams({ q, kind })}`),

  get: (id: number) =>
    request<{ conversion: Conversion; header: string[]; rows: string[][] }>(`/api/conversions/${id}`),

  update: (id: number, body: { file_name?: string; header?: string[]; rows?: string[][] }) =>
    request<{ conversion: Conversion }>(`/api/conversions/${id}`, json('PUT', body)),

  remove: (id: number) => request<{ ok: boolean }>(`/api/conversions/${id}`, { method: 'DELETE' }),

  importCSV: (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return request<{ conversion: Conversion }>('/api/conversions/import', { method: 'POST', body: fd })
  },

  createCSV: (name: string) =>
    request<{ conversion: Conversion }>('/api/conversions/new', json('POST', { name })),

  downloadUrl: (id: number) => `/api/conversions/${id}/download`,
  zipUrl: (ids: number[]) => `/api/conversions/zip?ids=${ids.join(',')}`,
}

export const KIND_LABEL: Record<Kind, string> = {
  aniversario: 'Aniversário',
  ativacao: 'Ativação',
  avulso: 'Avulso',
}

export const EXTRA_LABEL: Record<string, string> = {
  primeiro_nome: 'Primeiro nome',
  nome_completo: 'Nome completo',
  anos_cliente: 'Anos de cliente',
  vazio: 'Vazio',
  '-': '—',
}

export function formatDate(iso: string) {
  const [y, m, d] = iso.slice(0, 10).split('-')
  return `${d}/${m}/${y}`
}

export function formatDateTime(iso: string) {
  return new Date(iso).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
}

export function download(url: string) {
  const a = document.createElement('a')
  a.href = url
  a.rel = 'noopener'
  document.body.appendChild(a)
  a.click()
  a.remove()
}

export const PHONE_RE = /^55\d{2}9\d{8}$/

export function normalizePhone(raw: string): string {
  let d = raw.replace(/\D/g, '').replace(/^0+/, '')
  if ((d.length === 12 || d.length === 13) && d.startsWith('55')) d = d.slice(2)
  if (d.length === 10 && Number(d[2]) >= 6) d = d.slice(0, 2) + '9' + d.slice(2)
  if (d.length === 11 && d[2] === '9') return '55' + d
  return raw.trim()
}
