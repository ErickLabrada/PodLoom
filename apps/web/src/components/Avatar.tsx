import { useState } from 'react'
import { DEFAULT_AVATAR_URL } from '../constants'

type Props = {
  name: string
  src?: string
  size?: number
  // Decorative avatars sit next to the name, so they get an empty alt.
  decorative?: boolean
}

// Tries the user's picture, then the shared default picture, then the initial.
export default function Avatar({ name, src, size = 32, decorative = false }: Props) {
  const sources = [src, DEFAULT_AVATAR_URL].filter((s, i, all): s is string => !!s && all.indexOf(s) === i)
  const [failed, setFailed] = useState<{ for: string; count: number }>({ for: src ?? '', count: 0 })
  const count = failed.for === (src ?? '') ? failed.count : 0
  const current = sources[count]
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
      onError={() => setFailed({ for: src ?? '', count: count + 1 })}
    />
  )
}
