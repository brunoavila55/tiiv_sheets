import { useEffect, useState } from 'react'
import { NavLink, Navigate, Route, Routes, useNavigate } from 'react-router-dom'
import { FileSpreadsheet, History, LogOut, Menu, Table2, X } from 'lucide-react'
import { api, setUnauthorizedHandler } from './api'
import { ToastProvider } from './components/Toast'
import ConvertPage from './pages/Convert'
import HistoryPage from './pages/History'
import EditorPage from './pages/Editor'
import LoginPage from './pages/Login'

const NAV = [
  { to: '/', label: 'Converter', icon: FileSpreadsheet, end: true },
  { to: '/historico', label: 'Histórico', icon: History, end: false },
  { to: '/editor', label: 'Editor CSV', icon: Table2, end: false },
]

export default function App() {
  const [authed, setAuthed] = useState<boolean | null>(null)
  const [menu, setMenu] = useState(false)
  const navigate = useNavigate()

  useEffect(() => {
    setUnauthorizedHandler(() => setAuthed(false))
    api.me().then(() => setAuthed(true)).catch(() => setAuthed(false))
  }, [])

  if (authed === null) return <div className="boot"><span className="spinner" /></div>
  if (!authed) return <ToastProvider><LoginPage onLogin={() => setAuthed(true)} /></ToastProvider>

  const logout = async () => {
    await api.logout().catch(() => {})
    setAuthed(false)
    navigate('/')
  }

  return (
    <ToastProvider>
      <div className="layout">
        <aside className={`sidebar ${menu ? 'open' : ''}`}>
          <div className="sidebar-top">
            <NavLink to="/" className="brand" onClick={() => setMenu(false)}>
              <img src="/logo-newlife.webp" alt="New Life" />
            </NavLink>
            <button className="menu-btn" onClick={() => setMenu(!menu)} aria-label="Menu">
              {menu ? <X size={22} /> : <Menu size={22} />}
            </button>
          </div>
          <p className="sidebar-label">Campanhas WhatsApp</p>
          <nav className="side-nav">
            {NAV.map(({ to, label, icon: I, end }) => (
              <NavLink key={to} to={to} end={end} onClick={() => setMenu(false)}>
                <I size={18} strokeWidth={2} />
                <span>{label}</span>
              </NavLink>
            ))}
          </nav>
          <button className="side-logout" onClick={logout}>
            <LogOut size={18} /> <span>Sair</span>
          </button>
        </aside>
        <main className="main">
          <div className="main-inner">
            <Routes>
              <Route path="/" element={<ConvertPage />} />
              <Route path="/historico" element={<HistoryPage />} />
              <Route path="/editor" element={<EditorPage />} />
              <Route path="/editor/:id" element={<EditorPage />} />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          </div>
        </main>
      </div>
    </ToastProvider>
  )
}
