import { createRequester, type ApiClient } from './request'

export type Permission = { id: string; name: string; description: string }

// system marks the Admin role: it always has every permission and can't be
// renamed or deleted.
export type Role = {
  id: string
  name: string
  description: string
  system: boolean
  userCount: number
  permissions: Permission[]
}

export type RoleDetails = { name: string; description: string }
export type NewRole = RoleDetails & { permissionIds: string[] }

type PermissionData = { ID: string; Name: string; Description: string }
type RoleData = { ID: string; Name: string; Description: string; System: boolean; UserCount: number; Permissions: PermissionData[] | null }

const toPermission = (p: PermissionData): Permission => ({ id: p.ID, name: p.Name, description: p.Description ?? '' })

const toRole = (r: RoleData): Role => ({
  id: r.ID,
  name: r.Name,
  description: r.Description ?? '',
  system: r.System,
  userCount: r.UserCount,
  permissions: (r.Permissions ?? []).map(toPermission),
})

// Permissions are named "<area>:<action>"; group them by area for checklists.
export function groupPermissions(permissions: Permission[]): { group: string; permissions: Permission[] }[] {
  const groups = new Map<string, Permission[]>()
  for (const p of [...permissions].sort((a, b) => a.name.localeCompare(b.name))) {
    const group = p.name.includes(':') ? p.name.slice(0, p.name.indexOf(':')) : 'other'
    groups.set(group, [...(groups.get(group) ?? []), p])
  }
  return [...groups].sort(([a], [b]) => a.localeCompare(b)).map(([group, list]) => ({ group, permissions: list }))
}

export function createRolesApi(client: ApiClient) {
  const { send, data, json } = createRequester(client)
  const path = (id: string) => `/roles/${encodeURIComponent(id)}`

  return {
    async list(): Promise<Role[]> {
      return ((await data<RoleData[] | null>('/roles')) ?? []).map(toRole)
    },

    // Read only: permissions come from the database seed.
    async permissions(): Promise<Permission[]> {
      return ((await data<PermissionData[] | null>('/permissions')) ?? []).map(toPermission)
    },

    async create(role: NewRole): Promise<Role> {
      return toRole(await data<RoleData>('/roles', json('POST', { Name: role.name, Description: role.description, PermissionIDs: role.permissionIds })))
    },

    async update(id: string, details: RoleDetails): Promise<Role> {
      return toRole(await data<RoleData>(path(id), json('PATCH', { Name: details.name, Description: details.description })))
    },

    async setPermissions(id: string, permissionIds: string[]): Promise<Role> {
      return toRole(await data<RoleData>(`${path(id)}/permissions`, json('PUT', { PermissionIDs: permissionIds })))
    },

    // Resolves to how many users had the role.
    async remove(id: string): Promise<number> {
      const res = await send(path(id), { method: 'DELETE' })
      return ((await res.json()) as { Data: { AffectedUsers: number } }).Data.AffectedUsers
    },
  }
}

export type RolesApi = ReturnType<typeof createRolesApi>
