import { describe, expect, it, vi } from 'vitest'
import { API_URL } from './auth'
import { ApiError, createUsersApi, MAX_AVATAR_BYTES, validateAvatar } from './users'

function jsonResponse(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

const userData = {
  ID: 'u-1',
  Username: 'alice',
  Email: 'alice@podloom.com',
  Names: 'Alice',
  LastNames: 'Liddell',
  ProfilePictureUrl: '',
  Roles: [{ ID: 'r-dev', Name: 'Dev' }],
  Permissions: [{ PermissionID: 'p-1', Name: 'roles:read', ExpiresAt: '2027-01-01T00:00:00Z' }],
  MustChangePassword: false,
  CreatedAt: '2026-12-18T00:00:00Z',
}

const alice = {
  id: 'u-1',
  username: 'alice',
  email: 'alice@podloom.com',
  names: 'Alice',
  lastNames: 'Liddell',
  profilePictureUrl: '',
  roles: ['Dev'],
  roleIds: ['r-dev'],
  grants: [{ permissionId: 'p-1', name: 'roles:read', expiresAt: '2027-01-01T00:00:00Z' }],
  mustChangePassword: false,
  createdAt: '2026-12-18T00:00:00Z',
}

function setup(responses: Response[]) {
  const fetchMock = vi.fn()
  for (const r of responses) fetchMock.mockResolvedValueOnce(r)
  vi.stubGlobal('fetch', fetchMock)
  const renew = vi.fn().mockResolvedValue('fresh-token')
  const api = createUsersApi({ getToken: () => 'token', renew })
  return { api, fetchMock, renew }
}

function lastCall(fetchMock: ReturnType<typeof vi.fn>) {
  const [url, init] = fetchMock.mock.calls.at(-1) as [string, RequestInit]
  return { url, init, headers: new Headers(init.headers) }
}

describe('users api', () => {
  it('lists every page of users with the bearer token', async () => {
    const page = (users: unknown[], offset: number) =>
      jsonResponse(200, { Success: true, Msg: 'ok', Data: { Users: users, Total: 101, Limit: 100, Offset: offset } })
    const { api, fetchMock } = setup([page(Array(100).fill(userData), 0), page([userData], 100)])

    const users = await api.list()

    expect(users).toHaveLength(101)
    expect(users[0]).toEqual(alice)
    expect(fetchMock.mock.calls[0][0]).toBe(`${API_URL}/users?limit=100&offset=0`)
    expect(fetchMock.mock.calls[1][0]).toBe(`${API_URL}/users?limit=100&offset=100`)
    expect(new Headers((fetchMock.mock.calls[0][1] as RequestInit).headers).get('Authorization')).toBe('Bearer token')
  })

  it('creates a user and returns the one-time password', async () => {
    const { api, fetchMock } = setup([jsonResponse(200, { Success: true, Msg: 'ok', Data: { User: userData, Password: 'Gen3rated!pass12' } })])

    const created = await api.create({ email: 'alice@podloom.com', username: 'alice', names: 'Alice', lastNames: 'Liddell' })

    expect(created).toEqual({ user: alice, password: 'Gen3rated!pass12' })
    const { url, init, headers } = lastCall(fetchMock)
    expect(url).toBe(`${API_URL}/users`)
    expect(init.method).toBe('POST')
    expect(headers.get('Content-Type')).toBe('application/json')
    expect(JSON.parse(init.body as string)).toEqual({ Email: 'alice@podloom.com', Username: 'alice', Names: 'Alice', LastNames: 'Liddell' })
  })

  it('deletes a user', async () => {
    const { api, fetchMock } = setup([jsonResponse(200, { Success: true, Msg: 'ok' })])

    await api.remove('u-1')

    expect(lastCall(fetchMock).url).toBe(`${API_URL}/users/u-1`)
    expect(lastCall(fetchMock).init.method).toBe('DELETE')
  })

  it('reads and edits the signed-in user', async () => {
    const ok = () => jsonResponse(200, { Success: true, Msg: 'ok', Data: userData })
    const { api, fetchMock } = setup([ok(), ok(), ok(), jsonResponse(200, { Success: true, Msg: 'ok' })])

    expect(await api.me()).toEqual(alice)
    expect(lastCall(fetchMock).url).toBe(`${API_URL}/users/me`)

    await api.updateMe({ username: 'alice.l' })
    expect(lastCall(fetchMock).init.method).toBe('PATCH')
    expect(JSON.parse(lastCall(fetchMock).init.body as string)).toEqual({ Username: 'alice.l' })

    await api.updateMe({ names: 'Alicia', lastNames: 'Pleasance' })
    expect(JSON.parse(lastCall(fetchMock).init.body as string)).toEqual({ Names: 'Alicia', LastNames: 'Pleasance' })

    await api.changePassword('old-password', 'new-password')
    expect(lastCall(fetchMock).url).toBe(`${API_URL}/users/me/password`)
    expect(lastCall(fetchMock).init.method).toBe('PUT')
    expect(JSON.parse(lastCall(fetchMock).init.body as string)).toEqual({ CurrentPassword: 'old-password', NewPassword: 'new-password' })
  })

  it('uploads the profile picture as multipart field "file"', async () => {
    const { api, fetchMock } = setup([jsonResponse(200, { Success: true, Msg: 'ok', Data: { ...userData, ProfilePictureUrl: 'http://x/a.png' } })])
    const file = new File(['png'], 'me.png', { type: 'image/png' })

    const user = await api.uploadAvatar(file)

    expect(user.profilePictureUrl).toBe('http://x/a.png')
    const { url, init, headers } = lastCall(fetchMock)
    expect(url).toBe(`${API_URL}/users/me/avatar`)
    expect(init.method).toBe('PUT')
    expect(headers.get('Content-Type')).toBeNull()
    expect((init.body as FormData).get('file')).toBe(file)
  })

  it('removes the profile picture', async () => {
    const { api, fetchMock } = setup([jsonResponse(200, { Success: true, Msg: 'ok', Data: userData })])
    await api.removeAvatar()
    expect(lastCall(fetchMock).url).toBe(`${API_URL}/users/me/avatar`)
    expect(lastCall(fetchMock).init.method).toBe('DELETE')
  })

  it('renews the token once after a 401 and retries', async () => {
    const { api, fetchMock, renew } = setup([new Response('unauthorized', { status: 401 }), jsonResponse(200, { Success: true, Msg: 'ok', Data: userData })])

    expect(await api.me()).toEqual(alice)
    expect(renew).toHaveBeenCalledTimes(1)
    expect(new Headers((fetchMock.mock.calls[1][1] as RequestInit).headers).get('Authorization')).toBe('Bearer fresh-token')
  })

  it('gives up when the token cannot be renewed', async () => {
    const { api, renew } = setup([new Response('unauthorized', { status: 401 })])
    renew.mockResolvedValue(null)

    const error = await api.me().catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).status).toBe(401)
  })

  it('turns server messages into readable errors', async () => {
    const { api } = setup([
      new Response('invalid input: enter a valid email address\n', { status: 400 }),
      new Response('email already in use\n', { status: 409 }),
      new Response('internal server error\n', { status: 500 }),
    ])
    const input = { email: 'x', username: 'xyz', names: 'X', lastNames: 'Y' }

    const bad = (await api.create(input).catch((e: unknown) => e)) as ApiError
    expect(bad.status).toBe(400)
    expect(bad.message).toBe('Enter a valid email address')

    const conflict = (await api.create(input).catch((e: unknown) => e)) as ApiError
    expect(conflict.status).toBe(409)
    expect(conflict.message).toBe('Email already in use')

    const server = (await api.create(input).catch((e: unknown) => e)) as ApiError
    expect(server.message).toBe('Something went wrong on our side. Try again in a moment.')
  })

  it('reports an unreachable server', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    const api = createUsersApi({ getToken: () => 'token', renew: vi.fn() })

    const error = (await api.me().catch((e: unknown) => e)) as ApiError

    expect(error.status).toBe(0)
    expect(error.message).toMatch(/can't reach the server/i)
  })
})

describe('validateAvatar', () => {
  it('accepts PNG, JPEG and WebP up to 2 MB', () => {
    for (const type of ['image/png', 'image/jpeg', 'image/webp']) {
      expect(validateAvatar(new File(['x'], 'a', { type }))).toBeNull()
    }
  })

  it('rejects other types and larger files', () => {
    expect(validateAvatar(new File(['x'], 'a.gif', { type: 'image/gif' }))).toBe('Choose a PNG, JPEG or WebP image.')
    const big = new File([new Uint8Array(MAX_AVATAR_BYTES + 1)], 'a.png', { type: 'image/png' })
    expect(validateAvatar(big)).toBe('Choose an image of 2 MB or less.')
  })
})

describe('users api: access', () => {
  it('replaces the roles of a user', async () => {
    const { api, fetchMock } = setup([jsonResponse(200, { Success: true, Msg: 'ok', Data: userData })])
    expect(await api.setRoles('u-1', ['r-dev'])).toEqual(alice)
    const { url, init } = lastCall(fetchMock)
    expect(url).toBe(`${API_URL}/users/u-1/roles`)
    expect(init.method).toBe('PUT')
    expect(JSON.parse(init.body as string)).toEqual({ RoleIDs: ['r-dev'] })
  })

  it('grants a personal permission until a date, and revokes it', async () => {
    const grants = [{ PermissionID: 'p-1', Name: 'roles:read', ExpiresAt: '2027-01-01T00:00:00Z' }]
    const { api, fetchMock } = setup([
      jsonResponse(200, { Success: true, Msg: 'ok', Data: grants }),
      jsonResponse(200, { Success: true, Msg: 'ok', Data: [] }),
    ])

    expect(await api.grant('u-1', 'p-1', new Date('2027-01-01T00:00:00Z'))).toEqual(alice.grants)
    let call = lastCall(fetchMock)
    expect(call.url).toBe(`${API_URL}/users/u-1/permissions`)
    expect(call.init.method).toBe('POST')
    expect(JSON.parse(call.init.body as string)).toEqual({ PermissionID: 'p-1', ExpiresAt: '2027-01-01T00:00:00.000Z' })

    expect(await api.revoke('u-1', 'p-1')).toEqual([])
    call = lastCall(fetchMock)
    expect(call.url).toBe(`${API_URL}/users/u-1/permissions/p-1`)
    expect(call.init.method).toBe('DELETE')
  })
})

describe('api key', () => {
  it('sends the password to generate a key and returns it', async () => {
    const { api, fetchMock } = setup([jsonResponse(200, { Success: true, Msg: 'ok', Data: { ApiKey: 'key-abc' } })])
    expect(await api.generateApiKey('secret')).toBe('key-abc')
    const { url, init, headers } = lastCall(fetchMock)
    expect(url).toBe(`${API_URL}/auth/api-key`)
    expect(init.method).toBe('POST')
    expect(init.body).toBe(JSON.stringify({ Password: 'secret' }))
    expect(headers.get('Authorization')).toBe('Bearer token')
  })

  it('sends the password to delete the key', async () => {
    const { api, fetchMock } = setup([jsonResponse(200, { Success: true, Msg: 'ok' })])
    await api.deleteApiKey('secret')
    const { url, init } = lastCall(fetchMock)
    expect(url).toBe(`${API_URL}/auth/api-key`)
    expect(init.method).toBe('DELETE')
    expect(init.body).toBe(JSON.stringify({ Password: 'secret' }))
  })
})
