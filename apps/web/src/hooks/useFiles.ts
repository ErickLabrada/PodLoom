import { createContext, useContext, useEffect, useState } from 'react'
import type { FilesApi } from '../api/files'

export const FilesContext = createContext<Pick<FilesApi, 'imageUrl'> | null>(null)

type Image = { url?: string; failed: boolean }

// Resolves an image source: API paths (/users/...) are loaded with the
// access token, anything else is used as is.
export function useImage(src = ''): Image {
  const files = useContext(FilesContext)
  const [loaded, setLoaded] = useState<Image & { src: string }>({ src: '', failed: false })
  const isPrivate = src.startsWith('/')

  useEffect(() => {
    if (!isPrivate || !files) return
    let cancelled = false
    files
      .imageUrl(src)
      .then((url) => !cancelled && setLoaded({ src, url, failed: false }))
      .catch(() => !cancelled && setLoaded({ src, failed: true }))
    return () => {
      cancelled = true
    }
  }, [files, src, isPrivate])

  if (!isPrivate) return { url: src || undefined, failed: !src }
  return loaded.src === src ? loaded : { failed: !files }
}
