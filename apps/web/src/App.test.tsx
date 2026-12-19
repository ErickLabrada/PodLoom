import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import App from './App'

function jsonResponse(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const sessionBody = {
  Success: true,
  Msg: 'Access Granted',
  Data: { AccessToken: 'jwt', UserID: 'user-1', Username: 'dev', Roles: ['Dev', 'Intern'] },
}

// Routes fetch calls by path; each handler returns a Response.
function mockApi(handlers: Record<string, () => Response | Promise<Response>>) {
  const fetchMock = vi.fn((url: string) => {
    const path = new URL(url).pathname
    const handler = handlers[path]
    if (!handler) throw new Error(`unexpected request to ${path}`)
    return Promise.resolve(handler())
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

const unauthorized = () => new Response('unauthorized', { status: 401 })

describe('App', () => {
  it('shows the login page when there is no session to restore', async () => {
    mockApi({ '/auth/refresh': unauthorized })
    render(<App />)

    expect(await screen.findByRole('button', { name: /sign in/i })).toBeInTheDocument()
  })

  it('restores the session on load', async () => {
    mockApi({ '/auth/refresh': () => jsonResponse(200, sessionBody) })
    render(<App />)

    expect(await screen.findByText('dev')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /log out/i })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /sign in/i })).not.toBeInTheDocument()
  })

  it('logs in and shows the workspace', async () => {
    const fetchMock = mockApi({
      '/auth/refresh': unauthorized,
      '/auth/login': () => jsonResponse(200, sessionBody),
    })
    const user = userEvent.setup()
    render(<App />)

    await user.type(await screen.findByLabelText(/email/i), 'dev@podloom.com')
    await user.type(screen.getByLabelText(/password/i), 'secret')
    await user.click(screen.getByRole('button', { name: /sign in/i }))

    expect(await screen.findByRole('button', { name: /log out/i })).toBeInTheDocument()
    expect(screen.getByText('dev')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith(
      expect.stringMatching(/\/auth\/login$/),
      expect.objectContaining({ credentials: 'include' }),
    )
  })

  it('logs out and returns to the login page', async () => {
    const fetchMock = mockApi({
      '/auth/refresh': () => jsonResponse(200, sessionBody),
      '/auth/logout': () => jsonResponse(200, { Success: true, Msg: 'Logged Out' }),
    })
    const user = userEvent.setup()
    render(<App />)

    await user.click(await screen.findByRole('button', { name: /log out/i }))

    expect(await screen.findByRole('button', { name: /sign in/i })).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith(
      expect.stringMatching(/\/auth\/logout$/),
      expect.objectContaining({ headers: { Authorization: 'Bearer jwt' } }),
    )
  })

  it('keeps the access token out of storage', async () => {
    mockApi({ '/auth/refresh': () => jsonResponse(200, sessionBody) })
    render(<App />)
    await screen.findByText('dev')

    expect(JSON.stringify({ ...localStorage })).not.toContain('jwt')
    expect(JSON.stringify({ ...sessionStorage })).not.toContain('jwt')
  })

  it('starts in dark mode and the toggle switches and remembers the theme', async () => {
    mockApi({ '/auth/refresh': unauthorized })
    const user = userEvent.setup()
    render(<App />)

    expect(document.documentElement.dataset.theme).toBe('dark')
    await user.click(await screen.findByRole('button', { name: /switch to light mode/i }))

    expect(document.documentElement.dataset.theme).toBe('light')
    expect(localStorage.getItem('podloom-theme')).toBe('light')
    expect(screen.getByRole('button', { name: /switch to dark mode/i })).toBeInTheDocument()
  })
})
