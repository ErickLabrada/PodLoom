import { useCallback, useEffect, useState } from 'react'

export type Page = 'home' | 'users' | 'profile'

const paths: Record<Page, string> = { home: '/', users: '/users', profile: '/profile' }

function pageFromPath(path: string): Page {
  const match = (Object.keys(paths) as Page[]).find((p) => paths[p] === path.replace(/\/+$/, '') || (p === 'home' && path === '/'))
  return match ?? 'home'
}

// A tiny history-based router: one page per path, back/forward supported.
export function useRoute() {
  const [page, setPage] = useState<Page>(() => pageFromPath(window.location.pathname))

  useEffect(() => {
    const onPop = () => setPage(pageFromPath(window.location.pathname))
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
