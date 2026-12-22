import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { login, logout, refresh, type Session } from './api/auth'
import { createCardsApi } from './api/cards'
import { createFilesApi } from './api/files'
import { createProjectsApi } from './api/projects'
import { createReviewsApi } from './api/reviews'
import { createRolesApi } from './api/roles'
import { createUsersApi, type User } from './api/users'
import Board from './components/Board'
import ThemeToggle from './components/ThemeToggle'
import { FilesContext } from './hooks/useFiles'
import { useRoute } from './hooks/useRoute'
import { UnsavedChangesContext, useLeaveGuard } from './hooks/useUnsavedChanges'
import ChangePasswordPage from './pages/ChangePasswordPage'
import LoginPage from './pages/LoginPage'
import ProfilePage from './pages/ProfilePage'
import ProjectPage from './pages/ProjectPage'
import ProjectsPage from './pages/ProjectsPage'
import ReviewPage from './pages/ReviewPage'
import ReviewsPage from './pages/ReviewsPage'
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
  const { page, id, view, cardId, navigate } = useRoute((proceed) => {
    if (!leave.hasUnsavedChanges()) return false
    void leave.guard(proceed)
    return true
  })

  // The users API reads the latest token through this ref, and renews it
  // with the refresh cookie when the access token has expired. Set in a layout
  // effect so it's there before the pages' own effects load anything.
  const token = useRef('')
  useLayoutEffect(() => {
    token.current = auth.status === 'signed-in' ? auth.session.accessToken : ''
  }, [auth])

  const { usersApi, rolesApi, projectsApi, cardsApi, reviewsApi, filesApi } = useMemo(() => {
    const client = {
      getToken: () => token.current,
      renew: async () => {
        const session = await refresh()
        setAuth(session ? { status: 'signed-in', session } : { status: 'guest' })
        token.current = session?.accessToken ?? ''
        return session?.accessToken ?? null
      },
    }
    return { usersApi: createUsersApi(client), rolesApi: createRolesApi(client), projectsApi: createProjectsApi(client), cardsApi: createCardsApi(client), reviewsApi: createReviewsApi(client), filesApi: createFilesApi(client) }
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
  // A review is for everyone in its project, also those who never review.
  const needs = page === 'home' || page === 'profile' ? '' : `${page === 'reviews' ? 'projects' : page}:read`
  const pageAllowed = !needs || !!session?.permissions.includes(needs)
  useLayoutEffect(() => {
    if (session && !pageAllowed) navigate('home', { replace: true })
  }, [session, pageAllowed, navigate])

  const updateSession = useCallback((change: Partial<Session>) => {
    setAuth((a) => (a.status === 'signed-in' ? { status: 'signed-in', session: { ...a.session, ...change } } : a))
  }, [])

  // Pictures loaded for one person are not kept for the next.
  const signedIn = !!session
  useEffect(() => {
    if (signedIn) return () => filesApi.clear()
  }, [signedIn, filesApi])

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
    <FilesContext.Provider value={filesApi}>
    <UnsavedChangesContext.Provider value={leave.registry}>
      <WorkspacePage
        session={session}
        page={current}
        openId={id}
        onNavigate={(next) => void leave.guard(() => navigate(next))}
        actions={toggle}
        onLogout={() => leave.guard(signOut)}
      >
        {current === 'projects' && id ? (
          <ProjectPage
            key={id}
            id={id}
            api={projectsApi}
            download={filesApi.download}
            onBack={() => void leave.guard(() => navigate('projects'))}
            onView={(next) => void leave.guard(() => navigate('projects', { id, view: next }))}
            board={
              view === 'board'
                ? (project) => (
                    <Board
                      project={project}
                      api={cardsApi}
                      currentUserId={session.userId}
                      cardId={cardId}
                      onOpenCard={(card) => void leave.guard(() => navigate('projects', { id, view: 'board', cardId: card ?? undefined }))}
                      download={filesApi.download}
                      requestReview={reviewsApi.request}
                      onOpenReview={(review) => void leave.guard(() => navigate('reviews', { id: review }))}
                    />
                  )
                : undefined
            }
          />
        ) : current === 'projects' ? (
          <ProjectsPage api={projectsApi} permissions={session.permissions} currentUserId={session.userId} onOpen={(next) => navigate('projects', { id: next, view: 'board' })} />
        ) : current === 'reviews' && id ? (
          <ReviewPage
            key={id}
            id={id}
            api={reviewsApi}
            getCard={cardsApi.get}
            download={filesApi.download}
            onBack={session.permissions.includes('reviews:perform') ? () => void leave.guard(() => navigate('reviews')) : undefined}
          />
        ) : current === 'reviews' ? (
          <ReviewsPage api={reviewsApi} onOpen={(next) => navigate('reviews', { id: next })} />
        ) : current === 'users' ? (
          <UsersPage api={usersApi} rolesApi={rolesApi} currentUserId={session.userId} permissions={session.permissions} />
        ) : current === 'roles' ? (
          <RolesPage api={rolesApi} permissions={session.permissions} />
        ) : current === 'profile' ? (
          <ProfilePage api={usersApi} onUserChange={onUserChange} />
        ) : undefined}
      </WorkspacePage>
      {leave.dialog}
    </UnsavedChangesContext.Provider>
    </FilesContext.Provider>
  )
}
