import { useEffect } from 'react'

// Names the browser tab after what is open; nothing changes while name is
// empty, and the title from before comes back when it closes.
export function usePageTitle(name?: string) {
  useEffect(() => {
    if (!name) return
    const before = document.title
    document.title = `${name} · PodLoom`
    return () => {
      document.title = before
    }
  }, [name])
}
