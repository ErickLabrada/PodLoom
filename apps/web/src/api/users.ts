import { ApiError, createRequester, type ApiClient } from './request'

export { ApiError, type ApiClient }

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
  // Role names, in the same order as roleIds.
  roles: string[]
  roleIds: string[]
  // Permissions granted to the user directly, each until its expiry.
  grants: Grant[]
  mustChangePassword: boolean
  createdAt: string
}

export type Grant = { permissionId: string; name: string; expiresAt: string }

export type NewUser = Pick<User, 'email' | 'username' | 'names' | 'lastNames'>
// What people can change about themselves; omitted fields stay as they are.
export type ProfileChanges = Partial<Pick<User, 'username' | 'names' | 'lastNames'>>
export type CreatedUser = { user: User; password: string }

type GrantData = { PermissionID: string; Name: string; ExpiresAt: string }

const toGrants = (list: GrantData[] | null | undefined): Grant[] =>
  (list ?? []).map((g) => ({ permissionId: g.PermissionID, name: g.Name, expiresAt: g.ExpiresAt }))

type UserData = {
  ID: string
  Username: string
  Email: string
  Names: string
  LastNames: string
  ProfilePictureUrl: string
  Roles: { ID: string; Name: string }[] | null
  Permissions?: GrantData[] | null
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
    roles: (d.Roles ?? []).map((r) => r.Name),
    roleIds: (d.Roles ?? []).map((r) => r.ID),
    grants: toGrants(d.Permissions),
    mustChangePassword: d.MustChangePassword,
    createdAt: d.CreatedAt,
  }
}

export function validateAvatar(file: File): string | null {
  if (!AVATAR_TYPES.includes(file.type)) return 'Choose a PNG, JPEG or WebP image.'
  if (file.size > MAX_AVATAR_BYTES) return 'Choose an image of 2 MB or less.'
  return null
}

export function createUsersApi(client: ApiClient) {
  const { send, data, json } = createRequester(client)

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

    // The key is only ever returned here; the server keeps just a hash.
    async generateApiKey(password: string): Promise<string> {
      return (await data<{ ApiKey: string }>('/auth/api-key', json('POST', { Password: password }))).ApiKey
    },

    async deleteApiKey(password: string): Promise<void> {
      await send('/auth/api-key', json('DELETE', { Password: password }))
    },

    async uploadAvatar(file: File): Promise<User> {
      const form = new FormData()
      form.append('file', file)
      return toUser(await data<UserData>('/users/me/avatar', { method: 'PUT', body: form }))
    },

    async removeAvatar(): Promise<User> {
      return toUser(await data<UserData>('/users/me/avatar', { method: 'DELETE' }))
    },

    async setRoles(id: string, roleIds: string[]): Promise<User> {
      return toUser(await data<UserData>(`/users/${encodeURIComponent(id)}/roles`, json('PUT', { RoleIDs: roleIds })))
    },

    async grant(id: string, permissionId: string, expiresAt: Date): Promise<Grant[]> {
      return toGrants(
        await data<GrantData[]>(`/users/${encodeURIComponent(id)}/permissions`, json('POST', { PermissionID: permissionId, ExpiresAt: expiresAt.toISOString() })),
      )
    },

    async revoke(id: string, permissionId: string): Promise<Grant[]> {
      return toGrants(await data<GrantData[]>(`/users/${encodeURIComponent(id)}/permissions/${encodeURIComponent(permissionId)}`, { method: 'DELETE' }))
    },
  }
}

export type UsersApi = ReturnType<typeof createUsersApi>
