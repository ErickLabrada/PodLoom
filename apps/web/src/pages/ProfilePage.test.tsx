import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, MAX_AVATAR_BYTES, type User } from '../api/users'
import ProfilePage from './ProfilePage'

const me: User = {
  id: 'u-alice', username: 'alice', email: 'alice@podloom.com', names: 'Alice', lastNames: 'Liddell',
  profilePictureUrl: '', roles: ['Dev'], roleIds: ['r-dev'], grants: [], mustChangePassword: false, createdAt: '2026-12-18T00:00:00Z',
}

beforeEach(() => {
  URL.createObjectURL = vi.fn(() => 'blob:preview')
  URL.revokeObjectURL = vi.fn()
})

function setup(current: User = me) {
  const api = {
    me: vi.fn().mockResolvedValue(current),
    updateMe: vi.fn(),
    changePassword: vi.fn().mockResolvedValue(undefined),
    uploadAvatar: vi.fn(),
    removeAvatar: vi.fn(),
    generateApiKey: vi.fn(),
    deleteApiKey: vi.fn(),
  }
  const onUserChange = vi.fn()
  render(<ProfilePage api={api} onUserChange={onUserChange} />)
  return { api, onUserChange, user: userEvent.setup({ applyAccept: false }) }
}

const openEdit = async (user: ReturnType<typeof userEvent.setup>) => {
  await user.click(await screen.findByRole('button', { name: 'Edit profile' }))
  return within(screen.getByRole('dialog', { name: 'Edit profile' }))
}
const openPassword = async (user: ReturnType<typeof userEvent.setup>) => {
  await user.click(await screen.findByRole('button', { name: 'Change password' }))
  return within(screen.getByRole('dialog', { name: 'Change password' }))
}

const png = () => new File(['png-bytes'], 'me.png', { type: 'image/png' })

describe('ProfilePage', () => {
  it('leads with who you are, and keeps the forms out of sight', async () => {
    setup()
    expect(await screen.findByRole('heading', { level: 2, name: 'Alice Liddell' })).toBeInTheDocument()
    for (const text of ['@alice', 'alice@podloom.com', 'Dev']) expect(screen.getByText(text)).toBeInTheDocument()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    expect(screen.queryByLabelText('Current password')).not.toBeInTheDocument()
  })

  it('changes the username', async () => {
    const { api, onUserChange, user } = setup()
    api.updateMe.mockResolvedValue({ ...me, username: 'alice.l' })
    const field = (await openEdit(user)).getByLabelText('Username')
    expect(field).toHaveValue('alice')

    await user.clear(field)
    await user.type(field, 'alice.l')
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    expect(api.updateMe).toHaveBeenCalledWith({ username: 'alice.l' })
    expect(onUserChange).toHaveBeenCalledWith({ ...me, username: 'alice.l' })
    expect(await screen.findByText('Profile saved')).toBeInTheDocument()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('changes the names', async () => {
    const { api, user } = setup()
    api.updateMe.mockResolvedValue({ ...me, names: 'Alicia', lastNames: 'Pleasance' })
    const names = (await openEdit(user)).getByLabelText('First names')
    expect(names).toHaveValue('Alice')
    expect(screen.getByLabelText('Last names')).toHaveValue('Liddell')

    await user.clear(names)
    await user.type(names, 'Alicia')
    await user.clear(screen.getByLabelText('Last names'))
    await user.type(screen.getByLabelText('Last names'), 'Pleasance')
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    expect(api.updateMe).toHaveBeenCalledWith({ names: 'Alicia', lastNames: 'Pleasance' })
    expect(await screen.findByText('Alicia Pleasance')).toBeInTheDocument()
  })

  it('checks the fields before sending', async () => {
    const { api, user } = setup()
    const names = (await openEdit(user)).getByLabelText('First names')

    await user.clear(names)
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    expect(names).toHaveAccessibleDescription('Enter the first names.')
    expect(names).toHaveFocus()
    expect(api.updateMe).not.toHaveBeenCalled()
  })

  it('just closes when nothing changed', async () => {
    const { api, user } = setup()
    await openEdit(user)
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    expect(api.updateMe).not.toHaveBeenCalled()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('asks before closing with changes', async () => {
    const { user } = setup()
    const dialog = await openEdit(user)
    await user.type(dialog.getByLabelText('Username'), '2')
    await user.click(dialog.getByRole('button', { name: 'Cancel' }))
    await user.click(screen.getByRole('button', { name: 'Keep editing' }))
    expect(dialog.getByLabelText('Username')).toHaveValue('alice2')
    await user.click(dialog.getByRole('button', { name: 'Cancel' }))
    await user.click(screen.getByRole('button', { name: 'Discard changes' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(screen.getByText('@alice')).toBeInTheDocument()
  })

  it('shows a taken username on the field', async () => {
    const { api, user } = setup()
    api.updateMe.mockRejectedValue(new ApiError(409, 'Username already taken'))
    const field = (await openEdit(user)).getByLabelText('Username')

    await user.clear(field)
    await user.type(field, 'admin')
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    await waitFor(() => expect(field).toHaveAccessibleDescription('This username is taken.'))
  })
})

describe('unsaved changes', () => {
  const beforeUnloadBlocked = () => {
    const event = new Event('beforeunload', { cancelable: true })
    window.dispatchEvent(event)
    return event.defaultPrevented
  }

  it('warns before closing the tab while a form has unsaved changes', async () => {
    const { api, user } = setup()
    const names = (await openEdit(user)).getByLabelText('First names')
    expect(beforeUnloadBlocked()).toBe(false)

    await user.type(names, 'x')
    expect(beforeUnloadBlocked()).toBe(true)

    await user.clear(names)
    await user.type(names, 'Alice')
    expect(beforeUnloadBlocked()).toBe(false)

    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    await user.type((await openPassword(user)).getByLabelText('Current password'), 'secret')
    expect(beforeUnloadBlocked()).toBe(true)
    expect(api.updateMe).not.toHaveBeenCalled()
  })

  it('is clean again after saving', async () => {
    const { api, user } = setup()
    api.updateMe.mockResolvedValue({ ...me, names: 'Alicia' })
    const names = (await openEdit(user)).getByLabelText('First names')
    await user.clear(names)
    await user.type(names, 'Alicia')
    await user.click(screen.getByRole('button', { name: 'Save profile' }))

    await screen.findByText('Profile saved')
    expect(beforeUnloadBlocked()).toBe(false)
  })
})

describe('changing the password', () => {
  async function fill(user: ReturnType<typeof userEvent.setup>, current: string, next: string, confirm: string) {
    if (!screen.queryByRole('dialog')) await openPassword(user)
    if (current) await user.type(screen.getByLabelText('Current password'), current)
    if (next) await user.type(screen.getByLabelText('New password'), next)
    if (confirm) await user.type(screen.getByLabelText('Confirm new password'), confirm)
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Change password' }))
  }

  it('checks the new password before sending', async () => {
    const { api, user } = setup()
    await fill(user, 'old-password', 'short', 'short')
    expect(screen.getByLabelText('New password')).toHaveAccessibleDescription('Use at least 8 characters.')

    await user.clear(screen.getByLabelText('New password'))
    await user.clear(screen.getByLabelText('Confirm new password'))
    await fill(user, '', 'long-enough-1', 'long-enough-2')
    expect(screen.getByLabelText('Confirm new password')).toHaveAccessibleDescription("Passwords don't match.")
    expect(api.changePassword).not.toHaveBeenCalled()
  })

  it('shows a wrong current password on its field', async () => {
    const { api, user } = setup()
    api.changePassword.mockRejectedValue(new ApiError(400, 'Current password is incorrect'))

    await fill(user, 'wrong', 'new-password', 'new-password')

    await waitFor(() => expect(screen.getByLabelText('Current password')).toHaveAccessibleDescription('Current password is incorrect'))
  })

  it('changes it and closes the form', async () => {
    const { api, user } = setup()
    await fill(user, 'old-password', 'new-password', 'new-password')

    expect(api.changePassword).toHaveBeenCalledWith('old-password', 'new-password')
    expect(await screen.findByText(/password changed/i)).toBeInTheDocument()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('can show the password while typing', async () => {
    const { user } = setup()
    const field = (await openPassword(user)).getByLabelText('New password')
    expect(field).toHaveAttribute('type', 'password')

    await user.click(screen.getByRole('button', { name: 'Show new password' }))
    expect(field).toHaveAttribute('type', 'text')
  })
})

describe('profile picture', () => {
  it('rejects other file types before uploading', async () => {
    const { api, user } = setup()
    await user.upload(await screen.findByLabelText(/change picture/i), new File(['gif'], 'a.gif', { type: 'image/gif' }))

    expect(screen.getByRole('alert')).toHaveTextContent('Choose a PNG, JPEG or WebP image.')
    expect(api.uploadAvatar).not.toHaveBeenCalled()
  })

  it('rejects files over 2 MB', async () => {
    const { user } = setup()
    const big = new File([new Uint8Array(MAX_AVATAR_BYTES + 1)], 'big.png', { type: 'image/png' })
    await user.upload(await screen.findByLabelText(/change picture/i), big)

    expect(screen.getByRole('alert')).toHaveTextContent('Choose an image of 2 MB or less.')
  })

  it('previews the chosen file, then uploads it', async () => {
    const { api, onUserChange, user } = setup()
    const updated = { ...me, profilePictureUrl: 'http://localhost:8080/static/avatars/u/a.png' }
    api.uploadAvatar.mockResolvedValue(updated)
    const file = png()

    await user.upload(await screen.findByLabelText(/change picture/i), file)
    expect(screen.getByRole('img', { name: /preview/i })).toHaveAttribute('src', 'blob:preview')
    expect(api.uploadAvatar).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Save picture' }))

    expect(api.uploadAvatar).toHaveBeenCalledWith(file)
    expect(onUserChange).toHaveBeenCalledWith(updated)
    expect(await screen.findByText(/profile picture updated/i)).toBeInTheDocument()
  })

  it('can cancel the chosen file', async () => {
    const { api, user } = setup()
    await user.upload(await screen.findByLabelText(/change picture/i), png())
    await user.click(screen.getByRole('button', { name: 'Cancel' }))

    expect(screen.queryByRole('img', { name: /preview/i })).not.toBeInTheDocument()
    expect(api.uploadAvatar).not.toHaveBeenCalled()
  })

  it('accepts a dropped file', async () => {
    setup()
    const zone = await screen.findByTestId('avatar-drop')
    fireEvent.drop(zone, { dataTransfer: { files: [png()] } })

    expect(await screen.findByRole('img', { name: /preview/i })).toBeInTheDocument()
  })

  it('removes the current picture', async () => {
    const withPicture = { ...me, profilePictureUrl: 'http://localhost:8080/static/a.png' }
    const { api, onUserChange, user } = setup(withPicture)
    api.removeAvatar.mockResolvedValue(me)

    await user.click(await screen.findByRole('button', { name: 'Remove picture' }))

    expect(api.removeAvatar).toHaveBeenCalled()
    expect(onUserChange).toHaveBeenCalledWith(me)
  })

  it('has no remove button without a picture', async () => {
    setup()
    await screen.findByText('alice@podloom.com')
    expect(screen.queryByRole('button', { name: 'Remove picture' })).not.toBeInTheDocument()
  })
})

describe('api key', () => {
  const MASK = 'key-xxxxxxxxx'
  const NEW_KEY = 'key-AbC123'

  async function open(user: ReturnType<typeof userEvent.setup>, action: string, title: string) {
    await user.click(await screen.findByRole('button', { name: action }))
    return screen.getByRole('dialog', { name: title })
  }
  const openGenerate = (user: ReturnType<typeof userEvent.setup>) => open(user, 'Generate new key', 'Generate a new API key?')
  const openDelete = (user: ReturnType<typeof userEvent.setup>) => open(user, 'Delete key', 'Delete your API key?')

  it('shows a fixed mask without asking the server for a key', async () => {
    const { api } = setup()
    expect(await screen.findByText(MASK)).toBeInTheDocument()
    expect(api.generateApiKey).not.toHaveBeenCalled()
    expect(api.deleteApiKey).not.toHaveBeenCalled()
  })

  it('asks for the password before generating', async () => {
    const { api, user } = setup()
    const dialog = await openGenerate(user)
    const password = within(dialog).getByLabelText('Your password')
    expect(password).toHaveFocus()
    expect(password).toHaveAttribute('type', 'password')

    await user.click(within(dialog).getByRole('button', { name: 'Generate key' }))

    expect(password).toHaveAccessibleDescription('Enter your password.')
    expect(api.generateApiKey).not.toHaveBeenCalled()
  })

  it('shows the new key once, then only the mask', async () => {
    const { api, user } = setup()
    const writeText = vi.spyOn(navigator.clipboard, 'writeText')
    api.generateApiKey.mockResolvedValue(NEW_KEY)

    const dialog = await openGenerate(user)
    await user.type(within(dialog).getByLabelText('Your password'), 'secret{Enter}')

    expect(api.generateApiKey).toHaveBeenCalledWith('secret')
    const done = await screen.findByRole('dialog', { name: 'API key generated' })
    expect(within(done).getByLabelText('API key')).toHaveValue(NEW_KEY)
    expect(within(done).getByText(/won't be shown again/i)).toBeInTheDocument()

    await user.click(within(done).getByRole('button', { name: 'Copy API key' }))
    expect(writeText).toHaveBeenCalledWith(NEW_KEY)
    expect(within(done).getByRole('status')).toHaveTextContent(/copied/i)

    await user.click(within(done).getByRole('button', { name: 'Done' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(screen.queryByDisplayValue(NEW_KEY)).not.toBeInTheDocument()
    expect(screen.getByText(MASK)).toBeInTheDocument()
  })

  it('puts a wrong password on the field and clears it on typing', async () => {
    const { api, user } = setup()
    api.generateApiKey.mockRejectedValue(new ApiError(400, 'Password is incorrect'))
    const dialog = await openGenerate(user)
    const password = within(dialog).getByLabelText('Your password')

    await user.type(password, 'wrong{Enter}')
    await waitFor(() => expect(password).toHaveAccessibleDescription('Password is incorrect'))
    expect(password).toHaveFocus()

    await user.type(password, 'x')
    expect(password).not.toHaveAttribute('aria-invalid')
  })

  it('deletes the key after the password', async () => {
    const { api, user } = setup()
    api.deleteApiKey.mockResolvedValue(undefined)
    const dialog = await openDelete(user)

    await user.click(within(dialog).getByRole('button', { name: 'Delete key' }))
    expect(api.deleteApiKey).not.toHaveBeenCalled()

    await user.type(within(dialog).getByLabelText('Your password'), 'secret')
    await user.click(within(dialog).getByRole('button', { name: 'Delete key' }))

    expect(api.deleteApiKey).toHaveBeenCalledWith('secret')
    expect(await screen.findByText('API key deleted')).toBeInTheDocument()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(screen.queryByText(MASK)).not.toBeInTheDocument()
    expect(screen.getByText('No key')).toBeInTheDocument()
  })

  it('says so when there is no key to delete', async () => {
    const { api, user } = setup()
    api.deleteApiKey.mockRejectedValue(new ApiError(404, "You don't have an api key"))
    const dialog = await openDelete(user)
    await user.type(within(dialog).getByLabelText('Your password'), 'secret{Enter}')

    expect(await within(dialog).findByRole('alert')).toHaveTextContent("You don't have an api key")
  })

  it('forgets the password when cancelled', async () => {
    const { api, user } = setup()
    const dialog = await openGenerate(user)
    await user.type(within(dialog).getByLabelText('Your password'), 'secret')
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()

    expect(within(await openGenerate(user)).getByLabelText('Your password')).toHaveValue('')
    expect(api.generateApiKey).not.toHaveBeenCalled()
  })
})
