import { describe, expect, it, vi } from 'vitest'
import { API_URL } from './auth'
import { createRolesApi, groupPermissions } from './roles'
import { ApiError } from './users'

function jsonResponse(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

const roleData = {
  ID: 'r-dev',
  Name: 'Dev',
  Description: 'Developers',
  System: false,
  UserCount: 2,
  Permissions: [{ ID: 'p-1', Name: 'users:read', Description: 'List and view users' }],
}

const dev = {
  id: 'r-dev',
  name: 'Dev',
  description: 'Developers',
  system: false,
  userCount: 2,
  permissions: [{ id: 'p-1', name: 'users:read', description: 'List and view users' }],
}

function setup(responses: Response[]) {
  const fetchMock = vi.fn()
  for (const r of responses) fetchMock.mockResolvedValueOnce(r)
  vi.stubGlobal('fetch', fetchMock)
  const api = createRolesApi({ getToken: () => 'token', renew: vi.fn().mockResolvedValue('fresh') })
  return { api, fetchMock }
}

function call(fetchMock: ReturnType<typeof vi.fn>, i = -1) {
  const [url, init] = fetchMock.mock.calls.at(i) as [string, RequestInit]
  return { url, method: init.method ?? 'GET', body: init.body ? JSON.parse(init.body as string) : undefined, auth: new Headers(init.headers).get('Authorization') }
}

const ok = (Data: unknown) => jsonResponse(200, { Success: true, Msg: 'ok', Data })

describe('roles api', () => {
  it('lists roles', async () => {
    const { api, fetchMock } = setup([ok([roleData])])
    expect(await api.list()).toEqual([dev])
    expect(call(fetchMock)).toMatchObject({ url: `${API_URL}/roles`, method: 'GET', auth: 'Bearer token' })
  })

  it('lists the permissions that can be assigned', async () => {
    const { api, fetchMock } = setup([ok([{ ID: 'p-1', Name: 'users:read', Description: 'List and view users' }])])
    expect(await api.permissions()).toEqual([{ id: 'p-1', name: 'users:read', description: 'List and view users' }])
    expect(call(fetchMock).url).toBe(`${API_URL}/permissions`)
  })

  it('creates a role with its permissions', async () => {
    const { api, fetchMock } = setup([ok(roleData)])
    expect(await api.create({ name: 'Dev', description: 'Developers', permissionIds: ['p-1'] })).toEqual(dev)
    expect(call(fetchMock)).toMatchObject({ url: `${API_URL}/roles`, method: 'POST', body: { Name: 'Dev', Description: 'Developers', PermissionIDs: ['p-1'] } })
  })

  it('updates the details and the permissions separately', async () => {
    const { api, fetchMock } = setup([ok(roleData), ok(roleData)])
    await api.update('r-dev', { name: 'Dev', description: 'Developers' })
    expect(call(fetchMock, 0)).toMatchObject({ url: `${API_URL}/roles/r-dev`, method: 'PATCH', body: { Name: 'Dev', Description: 'Developers' } })
    await api.setPermissions('r-dev', ['p-1', 'p-2'])
    expect(call(fetchMock, 1)).toMatchObject({ url: `${API_URL}/roles/r-dev/permissions`, method: 'PUT', body: { PermissionIDs: ['p-1', 'p-2'] } })
  })

  it('deletes a role and reports how many users had it', async () => {
    const { api, fetchMock } = setup([ok({ AffectedUsers: 3 })])
    expect(await api.remove('r-dev')).toBe(3)
    expect(call(fetchMock)).toMatchObject({ url: `${API_URL}/roles/r-dev`, method: 'DELETE' })
  })

  it('turns API errors into readable messages', async () => {
    const { api } = setup([new Response('a role with this name already exists\n', { status: 409 })])
    await expect(api.create({ name: 'dev', description: '', permissionIds: [] })).rejects.toEqual(new ApiError(409, 'A role with this name already exists'))
  })
})

describe('groupPermissions', () => {
  it('groups by the prefix before the colon, in name order', () => {
    const p = (name: string) => ({ id: name, name, description: '' })
    expect(groupPermissions([p('users:read'), p('roles:read'), p('users:create'), p('permissions:read')])).toEqual([
      { group: 'permissions', permissions: [p('permissions:read')] },
      { group: 'roles', permissions: [p('roles:read')] },
      { group: 'users', permissions: [p('users:create'), p('users:read')] },
    ])
  })
})
