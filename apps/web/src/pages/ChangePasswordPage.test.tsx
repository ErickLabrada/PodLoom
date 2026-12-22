import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../api/users'
import ChangePasswordPage from './ChangePasswordPage'

function setup() {
  const changePassword = vi.fn().mockResolvedValue(undefined)
  const onDone = vi.fn()
  const onLogout = vi.fn()
  render(<ChangePasswordPage username="carol" changePassword={changePassword} onDone={onDone} onLogout={onLogout} />)
  return { changePassword, onDone, onLogout, user: userEvent.setup() }
}

async function fill(user: ReturnType<typeof userEvent.setup>, current: string, next: string, confirm: string) {
  await user.type(screen.getByLabelText('Temporary password'), current)
  await user.type(screen.getByLabelText('New password'), next)
  await user.type(screen.getByLabelText('Confirm new password'), confirm)
  await user.click(screen.getByRole('button', { name: 'Save and continue' }))
}

describe('ChangePasswordPage', () => {
  it('explains why the user is here', () => {
    setup()
    expect(screen.getByRole('heading', { name: 'Set a new password' })).toBeInTheDocument()
    expect(screen.getByText(/temporary password/i, { selector: 'p' })).toBeInTheDocument()
    expect(document.title).toBe('Set a new password · PodLoom')
  })

  it('changes the password and continues', async () => {
    const { changePassword, onDone, user } = setup()
    await fill(user, 'Gen3rated!pass12', 'my-new-password', 'my-new-password')

    expect(changePassword).toHaveBeenCalledWith('Gen3rated!pass12', 'my-new-password')
    expect(onDone).toHaveBeenCalled()
  })

  it('checks the new password first', async () => {
    const { changePassword, user } = setup()
    await fill(user, 'Gen3rated!pass12', 'my-new-password', 'something-else')

    expect(screen.getByLabelText('Confirm new password')).toHaveAccessibleDescription("Passwords don't match.")
    expect(changePassword).not.toHaveBeenCalled()
  })

  it('shows a wrong temporary password on its field', async () => {
    const { changePassword, onDone, user } = setup()
    changePassword.mockRejectedValue(new ApiError(400, 'Current password is incorrect'))

    await fill(user, 'wrong', 'my-new-password', 'my-new-password')

    expect(await screen.findByText('Current password is incorrect')).toBeInTheDocument()
    expect(screen.getByLabelText('Temporary password')).toHaveAttribute('aria-invalid', 'true')
    expect(onDone).not.toHaveBeenCalled()
  })

  it('can sign out instead', async () => {
    const { onLogout, user } = setup()
    await user.click(screen.getByRole('button', { name: /sign out/i }))
    expect(onLogout).toHaveBeenCalled()
  })
})
