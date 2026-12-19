import { API_URL } from './auth'

export const MAX_AVATAR_BYTES = 2 * 1024 * 1024
export const AVATAR_TYPES = ['image/png', 'image/jpeg', 'image/webp']
const PAGE_SIZE = 100

export type User = {
  id: string
  username: string
  email: string
  names: string
  lastNames: string
  profilePictureUrl: string
  roles: string[]
  mustChangePassword: boolean
  createdAt: string
}

export type NewUser = Pick<User, 'email' | 'username' | 'names' | 'lastNames'>
// What people can change about themselves; omitted fields stay as they are.
export type ProfileChanges = Partial<Pick<User, 'username' | 'names' | 'lastNames'>>
export type CreatedUser = { user: User; password: string }

// getToken returns the current access token; renew refreshes the session
// and returns the new token, or null when the user has to sign in again.
export type ApiClient = {
  getToken: () => string
  renew: () => Promise<string | null>
}

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

type UserData = {
  ID: string
  Username: string
  Email: string
  Names: string
  LastNames: string
  ProfilePictureUrl: string
  Roles: string[] | null
  MustChangePassword: boolean
  CreatedAt: string
}

function toUser(d: UserData): User {
  return {
    id: d.ID,
    username: d.Username,
    email: d.Email,
    names: d.Names,
    lastNames: d.LastNames,
    profilePictureUrl: d.ProfilePictureUrl ?? '',
    roles: d.Roles ?? [],
    mustChangePassword: d.MustChangePassword,
    createdAt: d.CreatedAt,
  }
}

// The API answers errors with a short plain-text message.
async function toError(res: Response): Promise<ApiError> {
  if (res.status >= 500) return new ApiError(res.status, 'Something went wrong on our side. Try again in a moment.')
  const text = (await res.text()).trim().replace(/^invalid input:\s*/i, '')
  const message = text ? text.charAt(0).toUpperCase() + text.slice(1) : 'The request failed.'
  return new ApiError(res.status, message)
}

export function validateAvatar(file: File): string | null {
  if (!AVATAR_TYPES.includes(file.type)) return 'Choose a PNG, JPEG or WebP image.'
  if (file.size > MAX_AVATAR_BYTES) return 'Choose an image of 2 MB or less.'
  return null
}

export function createUsersApi(client: ApiClient) {
  async function send(path: string, init: RequestInit, token = client.getToken(), retried = false): Promise<Response> {
    const headers = new Headers(init.headers)
    headers.set('Authorization', `Bearer ${token}`)
    let res: Response
    try {
      res = await fetch(`${API_URL}${path}`, { ...init, headers })
    } catch {
      throw new ApiError(0, "Can't reach the server. Check your connection and try again.")
    }
    if (res.status === 401 && !retried) {
      const fresh = await client.renew()
      if (fresh) return send(path, init, fresh, true)
    }
    if (!res.ok) throw await toError(res)
    return res
  }

  async function data<T>(path: string, init: RequestInit = {}): Promise<T> {
    const res = await send(path, init)
    return ((await res.json()) as { Data: T }).Data
  }

  const json = (method: string, body: unknown): RequestInit => ({
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })

  return {
    async list(): Promise<User[]> {
      const users: User[] = []
      for (let offset = 0; ; offset += PAGE_SIZE) {
        const page = await data<{ Users: UserData[] | null; Total: number }>(`/users?limit=${PAGE_SIZE}&offset=${offset}`)
        users.push(...(page.Users ?? []).map(toUser))
        if (users.length >= page.Total || !page.Users?.length) return users
      }
    },

    async create(user: NewUser): Promise<CreatedUser> {
      const d = await data<{ User: UserData; Password: string }>(
        '/users',
        json('POST', { Email: user.email, Username: user.username, Names: user.names, LastNames: user.lastNames }),
      )
      return { user: toUser(d.User), password: d.Password }
    },

    async remove(id: string): Promise<void> {
      await send(`/users/${encodeURIComponent(id)}`, { method: 'DELETE' })
    },

    async me(): Promise<User> {
      return toUser(await data<UserData>('/users/me'))
    },

    async updateMe(changes: ProfileChanges): Promise<User> {
      const body: Record<string, string> = {}
      if (changes.username !== undefined) body.Username = changes.username
      if (changes.names !== undefined) body.Names = changes.names
      if (changes.lastNames !== undefined) body.LastNames = changes.lastNames
      return toUser(await data<UserData>('/users/me', json('PATCH', body)))
    },

    async changePassword(currentPassword: string, newPassword: string): Promise<void> {
      await send('/users/me/password', json('PUT', { CurrentPassword: currentPassword, NewPassword: newPassword }))
    },

    async uploadAvatar(file: File): Promise<User> {
      const form = new FormData()
      form.append('file', file)
      return toUser(await data<UserData>('/users/me/avatar', { method: 'PUT', body: form }))
    },

    async removeAvatar(): Promise<User> {
      return toUser(await data<UserData>('/users/me/avatar', { method: 'DELETE' }))
    },
  }
}

export type UsersApi = ReturnType<typeof createUsersApi>
