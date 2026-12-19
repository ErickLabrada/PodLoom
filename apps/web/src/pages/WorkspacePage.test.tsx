import { fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Session } from '../api/auth'
import { DEFAULT_AVATAR_URL } from '../constants'
import WorkspacePage from './WorkspacePage'

const session: Session = { accessToken: 'jwt', userId: 'user-1', username: 'dev', roles: ['Dev', 'Intern'], permissions: [], profilePictureUrl: '', mustChangePassword: false }

function setup(overrides: Partial<Session> = {}) {
  const onLogout = vi.fn().mockResolvedValue(undefined)
  render(<WorkspacePage session={{ ...session, ...overrides }} onLogout={onLogout} actions={<button type="button">Theme</button>} />)
  return { onLogout, user: userEvent.setup() }
}

describe('WorkspacePage', () => {
  it('has a sidebar with the profile picture, username and roles', () => {
    setup()
    const sidebar = screen.getByRole('complementary', { name: /sidebar/i })

    const avatar = within(sidebar).getByRole('img', { name: 'dev' })
    expect(avatar).toHaveAttribute('src', DEFAULT_AVATAR_URL)
    expect(within(sidebar).getByText('dev')).toBeInTheDocument()
    expect(within(sidebar).getByText('Dev, Intern')).toBeInTheDocument()
    expect(within(sidebar).getByRole('button', { name: /log out/i })).toBeInTheDocument()
  })

  it('has no top header', () => {
    setup()
    expect(screen.queryByRole('banner')).not.toBeInTheDocument()
  })

  it('shows the initial when the profile picture fails to load', () => {
    setup()
    fireEvent.error(screen.getByRole('img', { name: 'dev' }))

    expect(screen.queryByRole('img', { name: 'dev' })).not.toBeInTheDocument()
    expect(screen.getByText('D')).toBeInTheDocument()
  })

  it('says when the user has no roles', () => {
    setup({ roles: [] })
    expect(screen.getByText(/no roles/i)).toBeInTheDocument()
  })

  it('keeps the page actions (theme toggle) outside the sidebar', () => {
    setup()
    const sidebar = screen.getByRole('complementary', { name: /sidebar/i })
    expect(within(sidebar).queryByRole('button', { name: 'Theme' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Theme' })).toBeInTheDocument()
  })

  it('logs out from the sidebar', async () => {
    const { onLogout, user } = setup()
    await user.click(screen.getByRole('button', { name: /log out/i }))

    expect(onLogout).toHaveBeenCalledOnce()
  })
})

describe('WorkspacePage sidebar', () => {
  it('shows the user as a plain row, not a card', () => {
    setup()
    const sidebar = screen.getByRole('complementary', { name: /sidebar/i })
    expect(sidebar.querySelector('.card')).toBeNull()
  })

  it('collapses to a rail and remembers it', async () => {
    const { user } = setup()
    const toggle = screen.getByRole('button', { name: /collapse sidebar/i })
    expect(toggle).toHaveAttribute('aria-expanded', 'true')
    expect(toggle).toHaveAttribute('aria-controls', 'app-sidebar')

    await user.click(toggle)

    expect(screen.getByRole('button', { name: /expand sidebar/i })).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByText('Dev, Intern')).not.toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'dev' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /log out/i })).toBeInTheDocument()
    expect(localStorage.getItem('podloom-sidebar')).toBe('collapsed')

    await user.click(screen.getByRole('button', { name: /expand sidebar/i }))
    expect(screen.getByText('Dev, Intern')).toBeInTheDocument()
    expect(localStorage.getItem('podloom-sidebar')).toBe('expanded')
  })

  it('starts collapsed when that was the last choice', () => {
    localStorage.setItem('podloom-sidebar', 'collapsed')
    setup()
    expect(screen.getByRole('button', { name: /expand sidebar/i })).toBeInTheDocument()
    expect(screen.queryByText('Dev, Intern')).not.toBeInTheDocument()
  })
})

describe('WorkspacePage on narrow screens', () => {
  beforeEach(() => {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: true,
      media: query,
      addEventListener: () => {},
      removeEventListener: () => {},
    }))
  })

  it('hides the sidebar until the menu is opened', async () => {
    const { user } = setup()
    expect(screen.queryByRole('complementary', { name: /sidebar/i })).not.toBeInTheDocument()

    const open = screen.getByRole('button', { name: /open menu/i })
    expect(open).toHaveAttribute('aria-expanded', 'false')
    await user.click(open)

    expect(screen.getByRole('complementary', { name: /sidebar/i })).toBeInTheDocument()
    expect(screen.getByText('Dev, Intern')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /close menu/i })).toHaveFocus()
  })

  it('closes the drawer with Escape and returns focus to the menu button', async () => {
    const { user } = setup()
    await user.click(screen.getByRole('button', { name: /open menu/i }))

    await user.keyboard('{Escape}')

    expect(screen.queryByRole('complementary', { name: /sidebar/i })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: /open menu/i })).toHaveFocus()
  })

  it('keeps keyboard focus inside the open drawer', async () => {
    const { user } = setup()
    await user.click(screen.getByRole('button', { name: /open menu/i }))

    expect(screen.getByRole('main')).toHaveAttribute('inert')
    await user.keyboard('{Escape}')
    expect(screen.getByRole('main')).not.toHaveAttribute('inert')
  })

  it('closes the drawer when the backdrop is clicked', async () => {
    const { user } = setup()
    await user.click(screen.getByRole('button', { name: /open menu/i }))

    await user.click(screen.getByTestId('sidebar-backdrop'))

    expect(screen.queryByRole('complementary', { name: /sidebar/i })).not.toBeInTheDocument()
  })
})

describe('WorkspacePage navigation and content', () => {
  it('has primary navigation with the current page marked', () => {
    setup()
    const nav = screen.getByRole('navigation', { name: /primary/i })

    expect(within(nav).getByRole('button', { name: 'Home' })).toHaveAttribute('aria-current', 'page')
  })

  it('shows upcoming sections as unavailable and explains why', () => {
    setup()
    const nav = screen.getByRole('navigation', { name: /primary/i })

    for (const name of ['Board', 'Docs', 'Reviews']) {
      const item = within(nav).getByRole('button', { name: new RegExp(`^${name}.*coming soon`, 'i') })
      expect(item).toHaveAttribute('aria-disabled', 'true')
    }
  })

  it('keeps the navigation names when the sidebar is collapsed', async () => {
    const { user } = setup()
    await user.click(screen.getByRole('button', { name: /collapse sidebar/i }))
    const nav = screen.getByRole('navigation', { name: /primary/i })

    expect(within(nav).getByRole('button', { name: 'Home' })).toBeInTheDocument()
    expect(within(nav).getByRole('button', { name: /^board.*coming soon/i })).toBeInTheDocument()
  })

  it('titles the page and explains the empty workspace', () => {
    setup()

    expect(screen.getByRole('heading', { level: 1, name: 'Home' })).toBeVisible()
    expect(screen.getByRole('heading', { level: 2, name: /nothing here yet/i })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /follow progress on github/i })).toHaveAttribute(
      'href',
      'https://github.com/ErickLabrada/PodLoom',
    )
  })
})

describe('WorkspacePage navigation', () => {
  function renderPage(overrides: Partial<Session> = {}, page: 'home' | 'users' | 'profile' = 'home') {
    const onNavigate = vi.fn()
    render(
      <WorkspacePage session={{ ...session, ...overrides }} page={page} onNavigate={onNavigate} onLogout={vi.fn()}>
        <p>Page content</p>
      </WorkspacePage>,
    )
    return { onNavigate, user: userEvent.setup() }
  }

  it('shows Users only to people who can read users', () => {
    renderPage()
    expect(screen.queryByRole('button', { name: 'Users' })).not.toBeInTheDocument()
  })

  it('opens Users from the sidebar', async () => {
    const { onNavigate, user } = renderPage({ permissions: ['users:read'] })
    await user.click(screen.getByRole('button', { name: 'Users' }))
    expect(onNavigate).toHaveBeenCalledWith('users')
  })

  it('marks the current page and titles it', () => {
    renderPage({ permissions: ['users:read'] }, 'users')
    expect(screen.getByRole('button', { name: 'Users' })).toHaveAttribute('aria-current', 'page')
    expect(screen.getByRole('button', { name: 'Home' })).not.toHaveAttribute('aria-current')
    expect(screen.getByRole('heading', { level: 1, name: 'Users' })).toBeInTheDocument()
    expect(screen.getByText('Page content')).toBeInTheDocument()
  })

  it('opens the profile from the user row', async () => {
    const { onNavigate, user } = renderPage()
    await user.click(screen.getByRole('button', { name: /open your profile/i }))
    expect(onNavigate).toHaveBeenCalledWith('profile')
  })

  it('shows the uploaded profile picture, then the default one, then the initial', () => {
    renderPage({ profilePictureUrl: 'http://localhost:8080/static/avatars/u/a.png' })
    const avatar = screen.getByRole('img', { name: 'dev' })
    expect(avatar).toHaveAttribute('src', 'http://localhost:8080/static/avatars/u/a.png')

    fireEvent.error(avatar)
    expect(screen.getByRole('img', { name: 'dev' })).toHaveAttribute('src', DEFAULT_AVATAR_URL)

    fireEvent.error(screen.getByRole('img', { name: 'dev' }))
    expect(screen.queryByRole('img', { name: 'dev' })).not.toBeInTheDocument()
    expect(screen.getByText('D')).toBeInTheDocument()
  })
})
