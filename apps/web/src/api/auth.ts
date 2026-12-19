export const API_URL = (import.meta.env.VITE_API_URL ?? 'http://localhost:8080').replace(/\/+$/, '')

export type Session = {
  accessToken: string
  userId: string
  username: string
  roles: string[]
  permissions: string[]
  profilePictureUrl: string
  mustChangePassword: boolean
}

export type AuthErrorKind = 'invalid-credentials' | 'network' | 'server'

export class AuthError extends Error {
  readonly kind: AuthErrorKind

  constructor(kind: AuthErrorKind) {
    super(kind)
    this.name = 'AuthError'
    this.kind = kind
  }
}

type SessionResponse = {
  Success: boolean
  Msg: string
  Data: {
    AccessToken: string
    UserID: string
    Username: string
    Roles?: string[] | null
    Permissions?: string[] | null
    ProfilePictureUrl?: string
    MustChangePassword?: boolean
  }
}

async function send(path: string, init: RequestInit): Promise<Response> {
  try {
    return await fetch(`${API_URL}${path}`, { method: 'POST', credentials: 'include', ...init })
  } catch {
    throw new AuthError('network')
  }
}

async function toSession(res: Response): Promise<Session> {
  if (res.status === 401) throw new AuthError('invalid-credentials')
  if (!res.ok) throw new AuthError('server')
  const body = (await res.json()) as SessionResponse
  return {
    accessToken: body.Data.AccessToken,
    userId: body.Data.UserID,
    username: body.Data.Username,
    roles: body.Data.Roles ?? [],
    permissions: body.Data.Permissions ?? [],
    profilePictureUrl: body.Data.ProfilePictureUrl ?? '',
    mustChangePassword: body.Data.MustChangePassword ?? false,
  }
}

export async function login(email: string, password: string): Promise<Session> {
  const res = await send('/auth/login', {
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ Email: email, Password: password }),
  })
  return toSession(res)
}

// Refresh tokens rotate on use, so concurrent callers (e.g. React StrictMode
// running effects twice) must share one request instead of racing.
let pendingRefresh: Promise<Session | null> | null = null

export function refresh(): Promise<Session | null> {
  pendingRefresh ??= send('/auth/refresh', {})
    .then(toSession)
    .catch(() => null)
    .finally(() => {
      pendingRefresh = null
    })
  return pendingRefresh
}

export async function logout(accessToken: string): Promise<void> {
  await send('/auth/logout', { headers: { Authorization: `Bearer ${accessToken}` } }).catch(() => {})
}
