import { useCallback, useEffect, useRef, useState } from 'react'

export type Page = 'home' | 'projects' | 'reviews' | 'users' | 'roles' | 'profile'
// id: the project open at /projects/<id>, with its board at /projects/<id>/board
// and a card open over the board at /projects/<id>/cards/<cardId>; or the
// review open at /reviews/<id>.
export type Route = { page: Page; id?: string; view?: 'board'; cardId?: string }

const paths: Record<Page, string> = { home: '/', projects: '/projects', reviews: '/reviews', users: '/users', roles: '/roles', profile: '/profile' }

function toPath({ page, id, view, cardId }: Route) {
  if (!id) return paths[page]
  const base = `${paths[page]}/${encodeURIComponent(id)}`
  if (cardId) return `${base}/cards/${encodeURIComponent(cardId)}`
  return view === 'board' ? `${base}/board` : base
}

export const pagePath = (page: Page) => paths[page]
export const boardPath = (id: string) => toPath({ page: 'projects', id, view: 'board' })
export const cardPath = (id: string, cardId: string) => toPath({ page: 'projects', id, cardId })

export const reviewPath = (id: string) => toPath({ page: 'reviews', id })

function fromPath(path: string): Route {
  const clean = path.replace(/\/+$/, '') || '/'
  const project = /^\/projects\/([\w-]+)(\/board|\/cards\/([\w-]+))?$/.exec(clean)
  if (project) return { page: 'projects', id: project[1], view: project[2] ? 'board' : undefined, cardId: project[3] }
  const review = /^\/reviews\/([\w-]+)$/.exec(clean)
  if (review) return { page: 'reviews', id: review[1] }
  return { page: (Object.keys(paths) as Page[]).find((p) => paths[p] === clean) ?? 'home' }
}

// Called on back/forward. Return true to hold the move; call proceed() to
// complete it later (for example after asking about unsaved changes).
export type RouteBlocker = (proceed: () => void) => boolean

// A tiny history-based router, back/forward supported.
export function useRoute(blocker?: RouteBlocker) {
  const [route, setRoute] = useState<Route>(() => fromPath(window.location.pathname))
  const current = useRef(route)
  const block = useRef(blocker)
  useEffect(() => {
    current.current = route
    block.current = blocker
  })

  useEffect(() => {
    const onPop = () => {
      const target = window.location.pathname
      const proceed = () => {
        if (window.location.pathname !== target) window.history.pushState(null, '', target)
        setRoute(fromPath(target))
      }
      if (block.current?.(proceed)) {
        // The browser already moved; put the address back while we ask.
        window.history.pushState(null, '', toPath(current.current))
        return
      }
      setRoute(fromPath(target))
    }
    window.addEventListener('popstate', onPop)
    return () => window.removeEventListener('popstate', onPop)
  }, [])

  const navigate = useCallback((page: Page, { replace, ...rest }: Omit<Route, 'page'> & { replace?: boolean } = {}) => {
    const next: Route = { page, ...rest, view: rest.cardId ? 'board' : rest.view }
    if (window.location.pathname !== toPath(next)) {
      if (replace) window.history.replaceState(null, '', toPath(next))
      else window.history.pushState(null, '', toPath(next))
    }
    // Another page starts at its top; a card over its board doesn't move it.
    if (next.page !== current.current.page || next.id !== current.current.id) document.documentElement.scrollTop = 0
    setRoute(next)
  }, [])

  return { ...route, navigate }
}
