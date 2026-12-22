import { act, render, screen, waitFor, within } from '@testing-library/react'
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
  const fetchMock = vi.fn((url: string, init?: RequestInit) => {
    const path = new URL(url).pathname
    const handler = handlers[`${init?.method ?? 'GET'} ${path}`] ?? handlers[path]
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

const userData = (id: string, username: string, extra: Record<string, unknown> = {}) => ({
  ID: id, Username: username, Email: username + '@podloom.com', Names: username, LastNames: 'PodLoom',
  ProfilePictureUrl: '', Roles: [{ ID: 'r-admin', Name: 'Admin' }], MustChangePassword: false, CreatedAt: '2026-12-18T00:00:00Z', ...extra,
})

const adminSession = {
  ...sessionBody,
  Data: { ...sessionBody.Data, UserID: 'u-admin', Username: 'admin', Roles: ['Admin'], Permissions: ['users:create', 'users:delete', 'users:read', 'users:update'] },
}

describe('App: must change password', () => {
  it('asks for a new password before showing the workspace', async () => {
    mockApi({
      '/auth/refresh': () => jsonResponse(200, { ...sessionBody, Data: { ...sessionBody.Data, MustChangePassword: true } }),
      'PUT /users/me/password': () => jsonResponse(200, { Success: true, Msg: 'Password Changed' }),
    })
    render(<App />)
    const user = userEvent.setup()

    expect(await screen.findByRole('heading', { name: 'Set a new password' })).toBeInTheDocument()
    expect(screen.queryByRole('complementary', { name: /sidebar/i })).not.toBeInTheDocument()

    await user.type(screen.getByLabelText('Temporary password'), 'Gen3rated!pass12')
    await user.type(screen.getByLabelText('New password'), 'my-new-password')
    await user.type(screen.getByLabelText('Confirm new password'), 'my-new-password')
    await user.click(screen.getByRole('button', { name: 'Save and continue' }))

    expect(await screen.findByRole('complementary', { name: /sidebar/i })).toBeInTheDocument()
  })
})

describe('App: users page', () => {
  it('opens Users from the sidebar and updates the address', async () => {
    mockApi({
      '/auth/refresh': () => jsonResponse(200, adminSession),
      'GET /users': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: { Users: [userData('u-admin', 'admin'), userData('u-dev', 'dev')], Total: 2, Limit: 100, Offset: 0 } }),
    })
    render(<App />)
    const user = userEvent.setup()

    await user.click(await screen.findByRole('link', { name: 'Users' }))

    const table = await screen.findByRole('table', { name: 'Users' })
    expect(within(table).getAllByRole('row')).toHaveLength(3)
    expect(window.location.pathname).toBe('/users')
  })

  it('opens a direct link to /users', async () => {
    window.history.replaceState(null, '', '/users')
    mockApi({
      '/auth/refresh': () => jsonResponse(200, adminSession),
      'GET /users': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: { Users: [], Total: 0, Limit: 100, Offset: 0 } }),
    })
    render(<App />)

    expect(await screen.findByRole('heading', { level: 1, name: 'Users' })).toBeInTheDocument()
  })

  it('shows Roles only to people who can read roles, and opens it', async () => {
    mockApi({
      '/auth/refresh': () => jsonResponse(200, { ...adminSession, Data: { ...adminSession.Data, Permissions: [...adminSession.Data.Permissions, 'roles:read', 'permissions:read'] } }),
      'GET /roles': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: [{ ID: 'r-admin', Name: 'Admin', Description: '', System: true, UserCount: 1, Permissions: [] }] }),
      'GET /permissions': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: [] }),
    })
    render(<App />)
    const user = userEvent.setup()

    await user.click(await screen.findByRole('link', { name: 'Roles' }))
    expect(await screen.findByRole('table', { name: 'Roles' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Roles' })).toBeInTheDocument()
    expect(window.location.pathname).toBe('/roles')
  })

  it('hides Roles without roles:read and sends a direct link home', async () => {
    window.history.replaceState(null, '', '/roles')
    mockApi({ '/auth/refresh': () => jsonResponse(200, adminSession) })
    render(<App />)

    expect(await screen.findByRole('heading', { level: 1, name: 'Home' })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Roles' })).not.toBeInTheDocument()
    expect(window.location.pathname).toBe('/')
  })

  it('sends people without access back home', async () => {
    window.history.replaceState(null, '', '/users')
    mockApi({ '/auth/refresh': () => jsonResponse(200, sessionBody) })
    render(<App />)

    expect(await screen.findByRole('heading', { level: 1, name: 'Home' })).toBeInTheDocument()
    expect(window.location.pathname).toBe('/')
  })
})

describe('App: profile', () => {
  it('shows profile changes in the sidebar', async () => {
    mockApi({
      '/auth/refresh': () => jsonResponse(200, sessionBody),
      'GET /users/me': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: userData('user-1', 'dev') }),
      'PATCH /users/me': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: userData('user-1', 'developer') }),
    })
    render(<App />)
    const user = userEvent.setup()

    await user.click(await screen.findByRole('link', { name: /open your profile/i }))
    await user.click(await screen.findByRole('button', { name: 'Edit profile' }))
    const field = await screen.findByLabelText('Username')
    await user.clear(field)
    await user.type(field, 'developer')
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    const sidebar = screen.getByRole('complementary', { name: /sidebar/i })
    await waitFor(() => expect(within(sidebar).getByText('developer')).toBeInTheDocument())
    expect(window.location.pathname).toBe('/profile')
  })
})

describe('App: unsaved changes', () => {
  function signedInOnProfile() {
    window.history.replaceState(null, '', '/profile')
    const fetchMock = mockApi({
      '/auth/refresh': () => jsonResponse(200, sessionBody),
      '/auth/logout': () => jsonResponse(200, { Success: true, Msg: 'Logged Out' }),
      'GET /users/me': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: userData('user-1', 'dev') }),
    })
    render(<App />)
    return { fetchMock, user: userEvent.setup() }
  }

  async function makeChanges(user: ReturnType<typeof userEvent.setup>) {
    await user.click(await screen.findByRole('button', { name: 'Edit profile' }))
    const field = await screen.findByLabelText('Username')
    await user.type(field, '2')
    return field
  }

  it('asks before leaving a page with unsaved changes, and can keep editing', async () => {
    const { user } = signedInOnProfile()
    const field = await makeChanges(user)

    await user.click(screen.getByRole('link', { name: 'Home' }))
    expect(screen.getByRole('dialog', { name: 'Discard changes?' })).toBeInTheDocument()
    expect(window.location.pathname).toBe('/profile')

    await user.click(screen.getByRole('button', { name: 'Keep editing' }))
    expect(screen.queryByRole('dialog', { name: 'Discard changes?' })).not.toBeInTheDocument()
    expect(field).toHaveValue('dev2')
    expect(window.location.pathname).toBe('/profile')
  })

  it('leaves after Discard changes', async () => {
    const { user } = signedInOnProfile()
    await makeChanges(user)

    await user.click(screen.getByRole('link', { name: 'Home' }))
    await user.click(screen.getByRole('button', { name: 'Discard changes' }))

    expect(await screen.findByRole('heading', { level: 1, name: 'Home' })).toBeInTheDocument()
    expect(window.location.pathname).toBe('/')
  })

  it('does not ask when nothing changed', async () => {
    const { user } = signedInOnProfile()
    await screen.findByRole('button', { name: 'Edit profile' })

    await user.click(screen.getByRole('link', { name: 'Home' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(window.location.pathname).toBe('/')
  })

  it('asks before logging out', async () => {
    const { fetchMock, user } = signedInOnProfile()
    await makeChanges(user)

    await user.click(screen.getByRole('button', { name: /log out/i }))
    expect(screen.getByRole('dialog', { name: 'Discard changes?' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Keep editing' }))
    expect(fetchMock.mock.calls.some(([url]) => String(url).endsWith('/auth/logout'))).toBe(false)
    expect(screen.getByRole('button', { name: /log out/i })).toBeEnabled()

    await user.click(screen.getByRole('button', { name: /log out/i }))
    await user.click(screen.getByRole('button', { name: 'Discard changes' }))
    expect(await screen.findByRole('button', { name: /sign in/i })).toBeInTheDocument()
  })

  it('asks when the browser goes back', async () => {
    const { user } = signedInOnProfile()
    await makeChanges(user)

    act(() => {
      window.history.pushState(null, '', '/')
      window.dispatchEvent(new PopStateEvent('popstate'))
    })
    expect(screen.getByRole('dialog', { name: 'Discard changes?' })).toBeInTheDocument()
    expect(window.location.pathname).toBe('/profile')

    await user.click(screen.getByRole('button', { name: 'Discard changes' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Home' })).toBeInTheDocument()
    expect(window.location.pathname).toBe('/')
  })
})

describe('App: projects', () => {
  const pm = { ID: 'user-1', Username: 'dev', Names: 'Dev', LastNames: 'Lee', ProfilePictureUrl: '', CanManage: true }
  const apollo = { ID: 'p1', Title: 'Apollo', Description: '', Manager: pm, Members: [], Documents: [], CanEdit: false, CanAdmin: false }
  const card = { ID: 'c1', PublicID: 'WEB-1', Column: 'backlog', Title: 'Login', Category: 'Web', Type: 'task', Priority: 'medium', Labels: [], Assignees: [], BlockedBy: null }
  const session = { ...sessionBody, Data: { ...sessionBody.Data, Permissions: ['projects:read'] } }
  const api = () =>
    mockApi({
      '/auth/refresh': () => jsonResponse(200, session),
      'GET /projects': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: [apollo] }),
      'GET /projects/p1': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: apollo }),
      'GET /projects/p1/cards': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: { Cards: [card], CanEdit: false, CanMove: true } }),
      'GET /projects/p1/cards/c1': () => jsonResponse(200, { Success: true, Msg: 'ok', Data: { ...card, CreatedBy: pm, CreatedAt: '2026-12-21T10:00:00Z', CanComment: true } }),
    })

  it('opens a project from the list, and back returns to it', async () => {
    api()
    render(<App />)
    const user = userEvent.setup()
    await user.click(await screen.findByRole('link', { name: 'Projects' }))
    await user.click(await screen.findByRole('link', { name: 'Apollo' }))

    expect(await screen.findByRole('heading', { level: 2, name: 'Apollo' })).toBeInTheDocument()
    expect(window.location.pathname).toBe('/projects/p1/board')
    expect(await screen.findByRole('region', { name: 'Backlog, 1 card' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Projects' })).toHaveAttribute('aria-current', 'page')

    act(() => {
      window.history.replaceState(null, '', '/projects')
      window.dispatchEvent(new PopStateEvent('popstate'))
    })
    expect(await screen.findByRole('table', { name: 'Projects' })).toBeInTheDocument()
  })

  it('opens a direct link to a project', async () => {
    window.history.replaceState(null, '', '/projects/p1')
    api()
    render(<App />)
    expect(await screen.findByRole('heading', { level: 2, name: 'Apollo' })).toBeInTheDocument()
  })

  it('switches between the board and the details', async () => {
    window.history.replaceState(null, '', '/projects/p1/board')
    api()
    render(<App />)
    const user = userEvent.setup()
    await user.click(await screen.findByRole('button', { name: 'Details' }))
    expect(window.location.pathname).toBe('/projects/p1')
    expect(screen.getByRole('heading', { name: 'People' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Board' }))
    expect(window.location.pathname).toBe('/projects/p1/board')
    expect(await screen.findByRole('link', { name: 'Login' })).toBeInTheDocument()
  })

  it('gives each card its own address, and asks before losing a comment', async () => {
    window.history.replaceState(null, '', '/projects/p1/board')
    api()
    render(<App />)
    const user = userEvent.setup()
    await user.click(await screen.findByRole('link', { name: 'Login' }))
    expect(window.location.pathname).toBe('/projects/p1/cards/c1')
    await user.type(await screen.findByLabelText('Add a comment'), 'Draft')
    await user.click(screen.getByRole('button', { name: 'Close' }))
    expect(window.location.pathname).toBe('/projects/p1/cards/c1')
    await user.click(screen.getByRole('button', { name: 'Discard changes' }))
    expect(window.location.pathname).toBe('/projects/p1/board')
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('opens a review from its list and by its address', async () => {
    window.history.replaceState(null, '', '/reviews')
    const review = { ID: 'r1', ProjectID: 'p1', ProjectTitle: 'Apollo', Card: { ID: 'c1', PublicID: 'WEB-1', Title: 'Login', Column: 'in_process' }, Reviewer: pm, RequestedBy: pm, Status: 'pending', Result: '', QuestionCount: 0, AnsweredCount: 0, CreatedAt: '', CompletedAt: null }
    mockApi({
      '/auth/refresh': () => jsonResponse(200, session),
      'GET /reviews': () => jsonResponse(200, { Data: [review] }),
      'GET /reviews/r1': () => jsonResponse(200, { Data: { ...review, Feedback: '', Sections: [], CanReview: false } }),
      'GET /projects/p1/cards/c1': () => jsonResponse(404, {}),
    })
    render(<App />)
    await userEvent.click(await screen.findByRole('link', { name: 'Login' }))
    expect(window.location.pathname).toBe('/reviews/r1')
    expect(await screen.findByRole('heading', { level: 2, name: 'Login' })).toBeInTheDocument()
    // Without reviews of their own, there is no list to go back to.
    expect(screen.queryByRole('button', { name: 'All reviews' })).not.toBeInTheDocument()
  })

  it('opens a direct link to a card', async () => {
    window.history.replaceState(null, '', '/projects/p1/cards/c1')
    api()
    render(<App />)
    expect(await screen.findByRole('dialog', { name: 'WEB-1 Login' })).toBeInTheDocument()
  })

  it('loads the profile picture with the access token', async () => {
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL: () => 'blob:me', revokeObjectURL: () => {} }))
    const fetchMock = mockApi({
      '/auth/refresh': () => jsonResponse(200, { ...session, Data: { ...session.Data, ProfilePictureUrl: '/users/user-1/avatar?v=a' } }),
      'GET /users/user-1/avatar': () => new Response('png'),
    })
    render(<App />)
    await waitFor(() => expect(screen.getByRole('img', { name: 'dev' })).toHaveAttribute('src', 'blob:me'))
    const call = fetchMock.mock.calls.find(([url]) => url.includes('/avatar'))!
    expect(new Headers(call[1]?.headers).get('Authorization')).toBe('Bearer jwt')
  })

  it('names the page in the tab and starts a new page at its title', async () => {
    window.history.replaceState(null, '', '/')
    mockApi({
      '/auth/refresh': () => jsonResponse(200, { ...sessionBody, Data: { ...sessionBody.Data, Permissions: ['projects:read'] } }),
      'GET /projects': () => jsonResponse(200, { Success: true, Data: [] }),
    })
    const user = userEvent.setup()
    render(<App />)
    const link = await screen.findByRole('link', { name: 'Projects' })
    expect(document.title).toBe('Home · PodLoom')

    document.documentElement.scrollTop = 300
    await user.click(link)

    expect(document.title).toBe('Projects · PodLoom')
    expect(screen.getByRole('heading', { level: 1, name: 'Projects' })).toHaveFocus()
    expect(document.documentElement.scrollTop).toBe(0)
  })
})
