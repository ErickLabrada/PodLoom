import { describe, expect, it, vi } from 'vitest'
import { API_URL, AuthError, login, logout, refresh } from './auth'

function jsonResponse(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const okBody = {
  Success: true,
  Msg: 'Access Granted',
  Data: { AccessToken: 'jwt', UserID: 'user-1', Username: 'dev', Roles: ['Dev'] },
}

describe('login', () => {
  it('posts the credentials as JSON and keeps the refresh cookie', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(200, okBody))
    vi.stubGlobal('fetch', fetchMock)

    const session = await login('dev@podloom.com', 'secret')

    expect(session).toEqual({ accessToken: 'jwt', userId: 'user-1', username: 'dev', roles: ['Dev'], permissions: [], profilePictureUrl: '', mustChangePassword: false })
    expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/auth/login`, {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ Email: 'dev@podloom.com', Password: 'secret' }),
    })
  })

  it('reports invalid credentials on 401', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('unauthorized', { status: 401 })))

    const error = await login('dev@podloom.com', 'wrong').catch((e: unknown) => e)

    expect(error).toBeInstanceOf(AuthError)
    expect((error as AuthError).kind).toBe('invalid-credentials')
  })

  it('reports a network error when the API is unreachable', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))

    const error = await login('dev@podloom.com', 'secret').catch((e: unknown) => e)

    expect((error as AuthError).kind).toBe('network')
  })

  it('reports a server error on 5xx', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('boom', { status: 500 })))

    const error = await login('dev@podloom.com', 'secret').catch((e: unknown) => e)

    expect((error as AuthError).kind).toBe('server')
  })
})

describe('session roles', () => {
  it('defaults to no roles when the API sends none', async () => {
    const body = { ...okBody, Data: { AccessToken: 'jwt', UserID: 'user-1', Username: 'dev', Roles: null } }
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, body)))

    expect((await login('dev@podloom.com', 'secret')).roles).toEqual([])
  })
})

describe('refresh', () => {
  it('restores the session from the refresh cookie', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse(200, { ...okBody, Msg: 'Token Refreshed' }),
    )
    vi.stubGlobal('fetch', fetchMock)

    expect(await refresh()).toEqual({ accessToken: 'jwt', userId: 'user-1', username: 'dev', roles: ['Dev'], permissions: [], profilePictureUrl: '', mustChangePassword: false })
    expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/auth/refresh`, {
      method: 'POST',
      credentials: 'include',
    })
  })

  it('returns null when there is no valid session', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('unauthorized', { status: 401 })))

    expect(await refresh()).toBeNull()
  })

  it('returns null when the API is unreachable', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))

    expect(await refresh()).toBeNull()
  })
})

describe('logout', () => {
  it('sends the access token and the refresh cookie', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(200, { Success: true, Msg: 'Logged Out' }))
    vi.stubGlobal('fetch', fetchMock)

    await logout('jwt')

    expect(fetchMock).toHaveBeenCalledWith(`${API_URL}/auth/logout`, {
      method: 'POST',
      credentials: 'include',
      headers: { Authorization: 'Bearer jwt' },
    })
  })

  it('does not throw when the API is unreachable', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))

    await expect(logout('jwt')).resolves.toBeUndefined()
  })
})

describe('session access details', () => {
  it('carries permissions, the profile picture and the must-change flag', async () => {
    const body = {
      ...okBody,
      Data: { ...okBody.Data, Permissions: ['users:read'], ProfilePictureUrl: 'http://localhost:8080/static/a.png', MustChangePassword: true },
    }
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, body)))

    const session = await login('dev@podloom.com', 'secret')

    expect(session.permissions).toEqual(['users:read'])
    expect(session.profilePictureUrl).toBe('http://localhost:8080/static/a.png')
    expect(session.mustChangePassword).toBe(true)
  })

  it('defaults to no permissions when the API sends null', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, { ...okBody, Data: { ...okBody.Data, Permissions: null } })))

    expect((await login('dev@podloom.com', 'secret')).permissions).toEqual([])
  })
})
