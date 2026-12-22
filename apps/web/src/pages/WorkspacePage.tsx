import { useEffect, useRef, useState, type ReactNode } from 'react'
import type { Session } from '../api/auth'
import Avatar from '../components/Avatar'
import { CloseIcon, FileTextIcon, FolderKanbanIcon, GitPullRequestIcon, HouseIcon, LayoutGridIcon, LogOutIcon, MenuIcon, ShieldIcon, UsersIcon } from '../components/icons'
import Logo from '../components/Logo'
import RouteLink from '../components/RouteLink'
import { useMediaQuery } from '../hooks/useMediaQuery'
import { usePageTitle } from '../hooks/usePageTitle'
import { pagePath, type Page } from '../hooks/useRoute'

export const SIDEBAR_STORAGE_KEY = 'podloom-sidebar'
const NARROW_QUERY = '(max-width: 767px)'

type Props = {
  session: Session
  onLogout: () => Promise<void> | void
  actions?: ReactNode
  page?: Page
  // What is open inside the page, such as a project.
  openId?: string
  onNavigate?: (page: Page) => void
  children?: ReactNode
}

const titles: Record<Page, string> = { home: 'Home', projects: 'Projects', reviews: 'Reviews', users: 'Users', roles: 'Roles', profile: 'Profile' }

const upcoming = [{ label: 'Docs', icon: <FileTextIcon size={16} /> }]

export default function WorkspacePage({ session, onLogout, actions, page = 'home', openId, onNavigate, children }: Props) {
  const narrow = useMediaQuery(NARROW_QUERY)
  const [collapsed, setCollapsed] = useState(() => localStorage.getItem(SIDEBAR_STORAGE_KEY) === 'collapsed')
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [leaving, setLeaving] = useState(false)
  const openButton = useRef<HTMLButtonElement>(null)
  const closeButton = useRef<HTMLButtonElement>(null)
  const wasOpen = useRef(false)
  const main = useRef<HTMLElement>(null)
  const title = useRef<HTMLHeadingElement>(null)
  const place = `${page}/${openId ?? ''}`
  const lastPlace = useRef(place)
  usePageTitle(titles[page])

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

  // Keyboard and screen reader users continue at the new page, not at the
  // link that opened it. After the drawer's effect, which focuses its button.
  useEffect(() => {
    if (lastPlace.current === place) return
    lastPlace.current = place
    title.current?.focus({ preventScroll: true })
  }, [place])

  function go(next: Page) {
    setDrawerOpen(false)
    onNavigate?.(next)
  }

  const nav: { page: Page; label: string; icon: ReactNode }[] = [{ page: 'home', label: 'Home', icon: <HouseIcon size={16} /> }]
  if (session.permissions.includes('projects:read')) nav.push({ page: 'projects', label: 'Projects', icon: <FolderKanbanIcon size={16} /> })
  if (['projects:read', 'reviews:perform'].every((p) => session.permissions.includes(p))) nav.push({ page: 'reviews', label: 'Reviews', icon: <GitPullRequestIcon size={16} /> })
  if (session.permissions.includes('users:read')) nav.push({ page: 'users', label: 'Users', icon: <UsersIcon size={16} /> })
  if (session.permissions.includes('roles:read')) nav.push({ page: 'roles', label: 'Roles', icon: <ShieldIcon size={16} /> })

  async function handleLogout() {
    setLeaving(true)
    try {
      await onLogout()
    } finally {
      // Still here when logging out was cancelled (unsaved changes kept).
      setLeaving(false)
    }
  }

  return (
    <div className={`app-layout${compact ? ' is-collapsed' : ''}${narrow ? ' is-narrow' : ''}`}>
      {!drawerOpen && (
        <a
          className="skip-link"
          href="#main"
          onClick={(e) => {
            e.preventDefault()
            main.current?.focus()
          }}
        >
          Skip to content
        </a>
      )}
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
              {nav.map((item) => (
                <li key={item.page}>
                  <RouteLink
                    href={pagePath(item.page)}
                    className={`nav-item${page === item.page ? ' is-active' : ''}`}
                    aria-current={page === item.page ? 'page' : undefined}
                    aria-label={compact ? item.label : undefined}
                    title={compact ? item.label : undefined}
                    onOpen={() => go(item.page)}
                  >
                    {item.icon}
                    {!compact && <span>{item.label}</span>}
                  </RouteLink>
                </li>
              ))}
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
            <RouteLink
              href={pagePath('profile')}
              className={`sidebar-user${page === 'profile' ? ' is-active' : ''}`}
              aria-label="Open your profile"
              title="Your profile"
              aria-current={page === 'profile' ? 'page' : undefined}
              onOpen={() => go('profile')}
            >
              <Avatar key={session.profilePictureUrl} name={session.username} src={session.profilePictureUrl} />
              {!compact && (
                <div className="sidebar-user-text">
                  <span className="sidebar-username">{session.username}</span>
                  <span className="sidebar-roles">{session.roles.length ? session.roles.join(', ') : 'No roles'}</span>
                </div>
              )}
            </RouteLink>
            <button type="button" className="icon-button icon-button-quiet" onClick={handleLogout} disabled={leaving} aria-label="Log out" title="Log out">
              <LogOutIcon size={16} />
            </button>
          </div>
        </aside>
      )}
      {narrow && drawerOpen && <div className="sidebar-backdrop" data-testid="sidebar-backdrop" aria-hidden="true" onClick={() => setDrawerOpen(false)} />}

      <main ref={main} id="main" tabIndex={-1} className="app-main" inert={narrow && drawerOpen}>
        <div className="app-topbar">
          {narrow && (
            <button ref={openButton} type="button" className="icon-button" aria-label="Open menu" aria-expanded={drawerOpen} aria-controls="app-sidebar" onClick={() => setDrawerOpen(true)}>
              <MenuIcon size={16} />
            </button>
          )}
          <h1 ref={title} tabIndex={-1} className="page-title">{titles[page]}</h1>
          <div className="app-corner">{actions}</div>
        </div>

        {children ?? (
        <section className="empty-state" aria-labelledby="empty-title">
          <span className="empty-icon" aria-hidden="true">
            <LayoutGridIcon size={20} />
          </span>
          {session.permissions.includes('projects:read') ? (
            <>
              <h2 id="empty-title">Start from a project</h2>
              <p>Each project has its board, its documents and its people.</p>
              <RouteLink className="button button-primary" href={pagePath('projects')} onOpen={() => go('projects')}>
                Open projects
              </RouteLink>
            </>
          ) : (
            <>
              <h2 id="empty-title">Nothing here yet</h2>
              <p>Ask an Admin to give you access to your team's projects.</p>
            </>
          )}
        </section>
        )}
      </main>
    </div>
  )
}
