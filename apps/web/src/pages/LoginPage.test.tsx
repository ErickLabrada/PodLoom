import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { AuthError, type Session } from '../api/auth'
import LoginPage from './LoginPage'

const session: Session = { accessToken: 'jwt', userId: 'user-1', username: 'dev', roles: ['Dev'], permissions: [], profilePictureUrl: '', mustChangePassword: false }

function setup(login = vi.fn().mockResolvedValue(session)) {
  const onLogin = vi.fn()
  render(<LoginPage login={login} onLogin={onLogin} />)
  return { login, onLogin, user: userEvent.setup() }
}

describe('LoginPage', () => {
  it('introduces PodLoom as an open-source project tool', () => {
    setup()

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(/PodLoom/i)
    expect(screen.getByText(/kanban/i)).toBeInTheDocument()
    expect(screen.getByText(/documentation/i)).toBeInTheDocument()
    expect(screen.getByText(/code review/i)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /github/i })).toHaveAttribute(
      'href',
      'https://github.com/ErickLabrada/PodLoom',
    )
  })

  it('has labelled email and password fields', () => {
    setup()

    expect(screen.getByLabelText(/email/i)).toHaveAttribute('type', 'email')
    expect(screen.getByLabelText(/password/i)).toHaveAttribute('type', 'password')
    expect(screen.getByRole('button', { name: /sign in/i })).toBeEnabled()
  })

  it('requires both fields before calling the API', async () => {
    const { login, user } = setup()

    await user.click(screen.getByRole('button', { name: /sign in/i }))

    expect(login).not.toHaveBeenCalled()
    expect(screen.getByRole('alert')).toHaveTextContent(/enter your email and password/i)
  })

  it('puts the cursor in the field to fill in or correct', async () => {
    const { user } = setup(vi.fn().mockRejectedValue(new AuthError('invalid-credentials')))

    await user.click(screen.getByRole('button', { name: /sign in/i }))
    expect(screen.getByLabelText(/email/i)).toHaveFocus()

    await user.type(screen.getByLabelText(/email/i), 'dev@podloom.com')
    await user.click(screen.getByRole('button', { name: /sign in/i }))
    expect(screen.getByLabelText(/password/i)).toHaveFocus()

    await user.keyboard('wrong{Enter}')
    expect(await screen.findByText(/invalid email or password/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/password/i)).toHaveFocus()
  })

  it('signs in with the entered credentials', async () => {
    const { login, onLogin, user } = setup()

    await user.type(screen.getByLabelText(/email/i), 'dev@podloom.com')
    await user.type(screen.getByLabelText(/password/i), 'secret')
    await user.click(screen.getByRole('button', { name: /sign in/i }))

    expect(login).toHaveBeenCalledWith('dev@podloom.com', 'secret')
    expect(onLogin).toHaveBeenCalledWith(session)
  })

  it('shows a loading state while signing in', async () => {
    let resolve: (s: Session) => void = () => {}
    const { user } = setup(vi.fn(() => new Promise<Session>((r) => (resolve = r))))

    await user.type(screen.getByLabelText(/email/i), 'dev@podloom.com')
    await user.type(screen.getByLabelText(/password/i), 'secret')
    await user.click(screen.getByRole('button', { name: /sign in/i }))

    expect(screen.getByRole('button', { name: /signing in/i })).toBeDisabled()
    resolve(session)
  })

  it('shows an error for invalid credentials and keeps the email', async () => {
    const { onLogin, user } = setup(vi.fn().mockRejectedValue(new AuthError('invalid-credentials')))

    await user.type(screen.getByLabelText(/email/i), 'dev@podloom.com')
    await user.type(screen.getByLabelText(/password/i), 'wrong')
    await user.click(screen.getByRole('button', { name: /sign in/i }))

    expect(await screen.findByRole('alert')).toHaveTextContent(/invalid email or password/i)
    expect(onLogin).not.toHaveBeenCalled()
    expect(screen.getByLabelText(/email/i)).toHaveValue('dev@podloom.com')
    expect(screen.getByLabelText(/password/i)).toHaveValue('')
    expect(screen.getByRole('button', { name: /sign in/i })).toBeEnabled()
  })

  it('explains when the server cannot be reached', async () => {
    const { user } = setup(vi.fn().mockRejectedValue(new AuthError('network')))

    await user.type(screen.getByLabelText(/email/i), 'dev@podloom.com')
    await user.type(screen.getByLabelText(/password/i), 'secret')
    await user.click(screen.getByRole('button', { name: /sign in/i }))

    expect(await screen.findByRole('alert')).toHaveTextContent(/can't reach the server/i)
  })
})
