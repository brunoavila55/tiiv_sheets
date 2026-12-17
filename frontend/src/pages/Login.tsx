import { useState, type FormEvent } from 'react'
import { ArrowRight, Lock } from 'lucide-react'
import { api } from '../api'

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
    <div className="login">
      <div className="login-hero">
        <img src="/logo-newlife.webp" alt="New Life" className="login-logo" />
        <div className="login-copy">
          <h1>Listas de campanha em segundos.</h1>
          <p>Transforme os relatórios de aniversários e ativações no arquivo do chatbot do WhatsApp, pronto para enviar.</p>
        </div>
        <div className="login-orb a" />
        <div className="login-orb b" />
      </div>
      <div className="login-side">
        <form className="login-form" onSubmit={submit}>
          <span className="login-icon"><Lock size={20} /></span>
          <h2>Entrar</h2>
          <p className="muted">Use a senha de acesso da equipe.</p>
          <label className="field">
            <span>Senha</span>
            <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoFocus autoComplete="current-password" required placeholder="••••••••" />
          </label>
          {error && <p className="form-error">{error}</p>}
          <button className="btn btn-primary btn-block btn-lg" disabled={busy}>
            {busy ? 'Entrando…' : <>Entrar <ArrowRight size={18} /></>}
          </button>
        </form>
      </div>
    </div>
  )
}
