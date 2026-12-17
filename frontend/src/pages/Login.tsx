import { useState, type FormEvent } from 'react'
import { api } from '../api'
import { Divider, Fan } from '../components/Deco'

export default function LoginPage({ onLogin }: { onLogin: () => void }) {
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      await api.login(password)
      onLogin()
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="login-wrap">
      <Fan className="login-fan" />
      <form className="login-card" onSubmit={submit}>
        <img src="/logo-newlife.webp" alt="New Life" className="login-logo" />
        <Divider light />
        <h1>Planilhas de Campanha</h1>
        <p className="login-sub">Aniversários e ativações prontos para o WhatsApp</p>
        <label className="field">
          <span>Senha de acesso</span>
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoFocus autoComplete="current-password" required />
        </label>
        {error && <p className="form-error">{error}</p>}
        <button className="btn btn-gold" disabled={busy}>{busy ? 'Entrando…' : 'Entrar'}</button>
      </form>
    </div>
  )
}
