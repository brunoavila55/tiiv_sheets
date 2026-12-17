import { useEffect, useState } from 'react'
import { NavLink, Navigate, Route, Routes, useNavigate } from 'react-router-dom'
import { api, setUnauthorizedHandler } from './api'
import { Fan } from './components/Deco'
import { ToastProvider } from './components/Toast'
import ConvertPage from './pages/Convert'
import HistoryPage from './pages/History'
import EditorPage from './pages/Editor'
import LoginPage from './pages/Login'

export default function App() {
  const [authed, setAuthed] = useState<boolean | null>(null)
  const navigate = useNavigate()

  useEffect(() => {
    setUnauthorizedHandler(() => setAuthed(false))
    api.me().then(() => setAuthed(true)).catch(() => setAuthed(false))
  }, [])

  if (authed === null) return <div className="boot"><Fan className="spin-fan" /></div>
  if (!authed) return <ToastProvider><LoginPage onLogin={() => setAuthed(true)} /></ToastProvider>

  const logout = async () => {
    await api.logout().catch(() => {})
    setAuthed(false)
    navigate('/')
  }

  return (
    <ToastProvider>
      <div className="shell">
        <header className="topbar">
          <div className="sunburst" aria-hidden="true" />
          <div className="topbar-inner">
            <NavLink to="/" className="brand" aria-label="Início">
              <img src="/logo-newlife.webp" alt="New Life" />
              <span className="brand-sep" aria-hidden="true" />
              <span className="brand-text">Planilhas<br />de Campanha</span>
            </NavLink>
            <nav className="nav">
              <NavLink to="/" end>Converter</NavLink>
              <NavLink to="/historico">Histórico</NavLink>
              <NavLink to="/editor">Editor CSV</NavLink>
              <button className="nav-exit" onClick={logout}>Sair</button>
            </nav>
          </div>
          <div className="topbar-rule" aria-hidden="true" />
        </header>
        <main className="content">
          <Routes>
            <Route path="/" element={<ConvertPage />} />
            <Route path="/historico" element={<HistoryPage />} />
            <Route path="/editor" element={<EditorPage />} />
            <Route path="/editor/:id" element={<EditorPage />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </main>
        <footer className="footer">
          <span>New Life · a sua nova internet</span>
          <span className="dot">◆</span>
          <span>Listas para templates de marketing do WhatsApp</span>
        </footer>
      </div>
    </ToastProvider>
  )
}
