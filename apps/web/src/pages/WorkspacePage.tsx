import { useEffect, useRef, useState, type ReactNode } from 'react'
import type { Session } from '../api/auth'
import { CloseIcon, FileTextIcon, GitPullRequestIcon, HouseIcon, LayoutGridIcon, LogOutIcon, MenuIcon } from '../components/icons'
import Logo from '../components/Logo'
import { DEFAULT_AVATAR_URL, REPO_URL } from '../constants'
import { useMediaQuery } from '../hooks/useMediaQuery'

export const SIDEBAR_STORAGE_KEY = 'podloom-sidebar'
const NARROW_QUERY = '(max-width: 767px)'

type Props = {
  session: Session
  onLogout: () => Promise<void>
  actions?: ReactNode
}

const upcoming = [
  { label: 'Board', icon: <LayoutGridIcon size={16} /> },
  { label: 'Docs', icon: <FileTextIcon size={16} /> },
  { label: 'Reviews', icon: <GitPullRequestIcon size={16} /> },
]

function Avatar({ username }: { username: string }) {
  const [failed, setFailed] = useState(false)
  if (failed) {
    return (
      <span className="avatar" aria-hidden="true" title={username}>
        {username.slice(0, 1).toUpperCase()}
      </span>
    )
  }
  return (
    <img className="avatar" src={DEFAULT_AVATAR_URL} alt={username} title={username} onError={() => setFailed(true)} referrerPolicy="no-referrer" />
  )
}

export default function WorkspacePage({ session, onLogout, actions }: Props) {
  const narrow = useMediaQuery(NARROW_QUERY)
  const [collapsed, setCollapsed] = useState(() => localStorage.getItem(SIDEBAR_STORAGE_KEY) === 'collapsed')
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [leaving, setLeaving] = useState(false)
  const openButton = useRef<HTMLButtonElement>(null)
  const closeButton = useRef<HTMLButtonElement>(null)
  const wasOpen = useRef(false)

  const showSidebar = !narrow || drawerOpen
  const compact = !narrow && collapsed

  function toggleCollapsed() {
    const next = !collapsed
    localStorage.setItem(SIDEBAR_STORAGE_KEY, next ? 'collapsed' : 'expanded')
    setCollapsed(next)
  }

  useEffect(() => {
    if (!narrow) setDrawerOpen(false)
  }, [narrow])

  useEffect(() => {
    if (!drawerOpen) {
      if (wasOpen.current) openButton.current?.focus()
      wasOpen.current = false
      return
    }
    wasOpen.current = true
    closeButton.current?.focus()
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setDrawerOpen(false)
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [drawerOpen])

  async function handleLogout() {
    setLeaving(true)
    await onLogout()
  }

  return (
    <div className={`app-layout${compact ? ' is-collapsed' : ''}${narrow ? ' is-narrow' : ''}`}>
      {showSidebar && (
        <aside id="app-sidebar" className={`sidebar${narrow ? ' sidebar-drawer' : ''}`} aria-label="Sidebar">
          <div className="sidebar-head">
            {narrow ? (
              <button ref={closeButton} type="button" className="icon-button" aria-label="Close menu" aria-expanded="true" aria-controls="app-sidebar" onClick={() => setDrawerOpen(false)}>
                <CloseIcon size={16} />
              </button>
            ) : (
              <button
                type="button"
                className="icon-button"
                aria-label={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                title={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
                aria-expanded={!collapsed}
                aria-controls="app-sidebar"
                onClick={toggleCollapsed}
              >
                <MenuIcon size={16} />
              </button>
            )}
            {!compact && (
              <span className="brand brand-small">
                <Logo size={20} />
                <span>PodLoom</span>
              </span>
            )}
          </div>

          <nav className="sidebar-nav" aria-label="Primary">
            <ul>
              <li>
                <button type="button" className="nav-item is-active" aria-current="page" aria-label={compact ? 'Home' : undefined} title={compact ? 'Home' : undefined}>
                  <HouseIcon size={16} />
                  {!compact && <span>Home</span>}
                </button>
              </li>
              {upcoming.map((item) => (
                <li key={item.label}>
                  <button
                    type="button"
                    className="nav-item"
                    aria-disabled="true"
                    aria-label={`${item.label}, coming soon`}
                    title={`${item.label}: coming soon`}
                  >
                    {item.icon}
                    {!compact && (
                      <>
                        <span>{item.label}</span>
                        <span className="nav-badge" aria-hidden="true">
                          Soon
                        </span>
                      </>
                    )}
                  </button>
                </li>
              ))}
            </ul>
          </nav>

          <div className="sidebar-spacer" />

          <div className="sidebar-footer">
            <div className="sidebar-user">
              <Avatar username={session.username} />
              {!compact && (
                <div className="sidebar-user-text">
                  <span className="sidebar-username">{session.username}</span>
                  <span className="sidebar-roles">{session.roles.length ? session.roles.join(', ') : 'No roles'}</span>
                </div>
              )}
            </div>
            <button type="button" className="icon-button icon-button-quiet" onClick={handleLogout} disabled={leaving} aria-label="Log out" title="Log out">
              <LogOutIcon size={16} />
            </button>
          </div>
        </aside>
      )}
      {narrow && drawerOpen && <div className="sidebar-backdrop" data-testid="sidebar-backdrop" aria-hidden="true" onClick={() => setDrawerOpen(false)} />}

      <main className="app-main" inert={narrow && drawerOpen}>
        <div className="app-topbar">
          {narrow && (
            <button ref={openButton} type="button" className="icon-button" aria-label="Open menu" aria-expanded={drawerOpen} aria-controls="app-sidebar" onClick={() => setDrawerOpen(true)}>
              <MenuIcon size={16} />
            </button>
          )}
          <h1 className="page-title">Home</h1>
          <div className="app-corner">{actions}</div>
        </div>

        <section className="empty-state" aria-labelledby="empty-title">
          <span className="empty-icon" aria-hidden="true">
            <LayoutGridIcon size={20} />
          </span>
          <h2 id="empty-title">Nothing here yet</h2>
          <p>Boards, docs and code reviews will show up here as they ship.</p>
          <a className="text-link" href={REPO_URL} target="_blank" rel="noreferrer">
            Follow progress on GitHub
          </a>
        </section>
      </main>
    </div>
  )
}
