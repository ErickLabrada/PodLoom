import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { login, logout, refresh, type Session } from './api/auth'
import { createRolesApi } from './api/roles'
import { createUsersApi, type User } from './api/users'
import ThemeToggle from './components/ThemeToggle'
import { useRoute } from './hooks/useRoute'
import { UnsavedChangesContext, useLeaveGuard } from './hooks/useUnsavedChanges'
import ChangePasswordPage from './pages/ChangePasswordPage'
import LoginPage from './pages/LoginPage'
import ProfilePage from './pages/ProfilePage'
import RolesPage from './pages/RolesPage'
import UsersPage from './pages/UsersPage'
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
  const leave = useLeaveGuard()
  const { page, navigate } = useRoute((proceed) => {
    if (!leave.hasUnsavedChanges()) return false
    void leave.guard(proceed)
    return true
  })

  // The users API reads the latest token through this ref, and renews it
  // with the refresh cookie when the access token has expired.
  const token = useRef('')
  useEffect(() => {
    token.current = auth.status === 'signed-in' ? auth.session.accessToken : ''
  }, [auth])

  const { usersApi, rolesApi } = useMemo(() => {
    const client = {
      getToken: () => token.current,
      renew: async () => {
        const session = await refresh()
        setAuth(session ? { status: 'signed-in', session } : { status: 'guest' })
        token.current = session?.accessToken ?? ''
        return session?.accessToken ?? null
      },
    }
    return { usersApi: createUsersApi(client), rolesApi: createRolesApi(client) }
  }, [])

  useEffect(() => {
    let cancelled = false
    refresh().then((session) => {
      if (!cancelled) setAuth(session ? { status: 'signed-in', session } : { status: 'guest' })
    })
    return () => {
      cancelled = true
    }
  }, [])

  const session = auth.status === 'signed-in' ? auth.session : null
  // Pages that need a permission; without it the address goes back home.
  const allowed = (p: typeof page) =>
    p === 'users' ? !!session?.permissions.includes('users:read') : p === 'roles' ? !!session?.permissions.includes('roles:read') : true

  const pageAllowed = allowed(page)
  useEffect(() => {
    if (session && !pageAllowed) navigate('home', { replace: true })
  }, [session, pageAllowed, navigate])

  const updateSession = useCallback((change: Partial<Session>) => {
    setAuth((a) => (a.status === 'signed-in' ? { status: 'signed-in', session: { ...a.session, ...change } } : a))
  }, [])

  const onUserChange = useCallback((user: User) => updateSession({ username: user.username, profilePictureUrl: user.profilePictureUrl }), [updateSession])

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

  if (!session) {
    return <LoginPage login={login} onLogin={(s) => setAuth({ status: 'signed-in', session: s })} actions={toggle} />
  }

  async function signOut() {
    await logout(token.current)
    setAuth({ status: 'guest' })
    navigate('home', { replace: true })
  }

  if (session.mustChangePassword) {
    return (
      <ChangePasswordPage
        username={session.username}
        changePassword={usersApi.changePassword}
        onDone={() => updateSession({ mustChangePassword: false })}
        onLogout={signOut}
        actions={toggle}
      />
    )
  }

  const current = pageAllowed ? page : 'home'

  return (
    <UnsavedChangesContext.Provider value={leave.registry}>
      <WorkspacePage
        session={session}
        page={current}
        onNavigate={(next) => void leave.guard(() => navigate(next))}
        actions={toggle}
        onLogout={() => leave.guard(signOut)}
      >
        {current === 'users' ? (
          <UsersPage api={usersApi} rolesApi={rolesApi} currentUserId={session.userId} permissions={session.permissions} />
        ) : current === 'roles' ? (
          <RolesPage api={rolesApi} permissions={session.permissions} />
        ) : current === 'profile' ? (
          <ProfilePage api={usersApi} onUserChange={onUserChange} />
        ) : undefined}
      </WorkspacePage>
      {leave.dialog}
    </UnsavedChangesContext.Provider>
  )
}
