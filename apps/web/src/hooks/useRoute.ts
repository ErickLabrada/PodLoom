import { useCallback, useEffect, useRef, useState } from 'react'

export type Page = 'home' | 'users' | 'roles' | 'profile'

const paths: Record<Page, string> = { home: '/', users: '/users', roles: '/roles', profile: '/profile' }

function pageFromPath(path: string): Page {
  const match = (Object.keys(paths) as Page[]).find((p) => paths[p] === path.replace(/\/+$/, '') || (p === 'home' && path === '/'))
  return match ?? 'home'
}

// Called on back/forward. Return true to hold the move; call proceed() to
// complete it later (for example after asking about unsaved changes).
export type RouteBlocker = (proceed: () => void) => boolean

// A tiny history-based router: one page per path, back/forward supported.
export function useRoute(blocker?: RouteBlocker) {
  const [page, setPage] = useState<Page>(() => pageFromPath(window.location.pathname))
  const current = useRef(page)
  const block = useRef(blocker)
  useEffect(() => {
    current.current = page
    block.current = blocker
  })

  useEffect(() => {
    const onPop = () => {
      const target = window.location.pathname
      const proceed = () => {
        if (window.location.pathname !== target) window.history.pushState(null, '', target)
        setPage(pageFromPath(target))
      }
      if (block.current?.(proceed)) {
        // The browser already moved; put the address back while we ask.
        window.history.pushState(null, '', paths[current.current])
        return
      }
      setPage(pageFromPath(target))
    }
    window.addEventListener('popstate', onPop)
    return () => window.removeEventListener('popstate', onPop)
  }, [])

  const navigate = useCallback((next: Page, options: { replace?: boolean } = {}) => {
    if (window.location.pathname !== paths[next]) {
      if (options.replace) window.history.replaceState(null, '', paths[next])
      else window.history.pushState(null, '', paths[next])
    }
    setPage(next)
  }, [])

  return { page, navigate }
}
