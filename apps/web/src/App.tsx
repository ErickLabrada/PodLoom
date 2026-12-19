import { useEffect, useState } from 'react'
import { login, logout, refresh, type Session } from './api/auth'
import ThemeToggle from './components/ThemeToggle'
import LoginPage from './pages/LoginPage'
import WorkspacePage from './pages/WorkspacePage'
import { applyTheme, initialTheme, saveTheme, type Theme } from './theme'

type AuthState = { status: 'restoring' } | { status: 'guest' } | { status: 'signed-in'; session: Session }

export default function App() {
  const [theme, setTheme] = useState<Theme>(() => {
    const t = initialTheme()
    applyTheme(t)
    return t
  })
  const [auth, setAuth] = useState<AuthState>({ status: 'restoring' })

  useEffect(() => {
    let cancelled = false
    refresh().then((session) => {
      if (!cancelled) setAuth(session ? { status: 'signed-in', session } : { status: 'guest' })
    })
    return () => {
      cancelled = true
    }
  }, [])

  function toggleTheme() {
    const next = theme === 'dark' ? 'light' : 'dark'
    applyTheme(next)
    saveTheme(next)
    setTheme(next)
  }

  const toggle = <ThemeToggle theme={theme} onToggle={toggleTheme} />

  if (auth.status === 'restoring') {
    return (
      <div className="splash" role="status">
        <span className="spinner spinner-large" aria-hidden="true" />
        <span className="sr-only">Loading PodLoom…</span>
      </div>
    )
  }

  if (auth.status === 'guest') {
    return <LoginPage login={login} onLogin={(session) => setAuth({ status: 'signed-in', session })} actions={toggle} />
  }

  const { session } = auth
  return (
    <WorkspacePage
      session={session}
      actions={toggle}
      onLogout={async () => {
        await logout(session.accessToken)
        setAuth({ status: 'guest' })
      }}
    />
  )
}
