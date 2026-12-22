import { useState } from 'react'
import { DEFAULT_AVATAR_URL } from '../constants'
import { useImage } from '../hooks/useFiles'

type Props = {
  name: string
  src?: string
  size?: number
  // Decorative avatars sit next to the name, so they get an empty alt.
  decorative?: boolean
}

// Tries the user's picture, then the shared default picture, then the
// initial, which also stands in while a private picture loads.
export default function Avatar({ name, src, size = 32, decorative = false }: Props) {
  const image = useImage(src)
  const loading = !image.url && !image.failed
  const sources = [image.url, DEFAULT_AVATAR_URL].filter((s, i, all): s is string => !!s && all.indexOf(s) === i)
  const key = image.url ?? ''
  const [broken, setBroken] = useState<{ for: string; count: number }>({ for: key, count: 0 })
  const count = broken.for === key ? broken.count : 0
  const current = loading ? undefined : sources[count]
  const style = { width: size, height: size, fontSize: Math.max(11, Math.round(size * 0.4)) }

  if (!current) {
    return (
      <span className="avatar" style={style} aria-hidden="true" title={name}>
        {name.slice(0, 1).toUpperCase()}
      </span>
    )
  }
  return (
    <img
      className="avatar"
      style={style}
      src={current}
      alt={decorative ? '' : name}
      title={decorative ? undefined : name}
      referrerPolicy="no-referrer"
      onError={() => setBroken({ for: key, count: count + 1 })}
    />
  )
}
