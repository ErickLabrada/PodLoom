import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Permission, Role } from '../api/roles'
import { ApiError, type User } from '../api/users'
import UsersPage from './UsersPage'

const ALL = ['users:read', 'users:create', 'users:update', 'users:delete']

function person(id: string, username: string, names: string, lastNames: string, roles: string[] = []): User {
  return { id, username, email: `${username}@podloom.com`, names, lastNames, profilePictureUrl: '', roles, roleIds: roles.map((r) => `r-${r.toLowerCase()}`), grants: [], mustChangePassword: false, createdAt: '2026-12-18T00:00:00Z' }
}

const perm = (name: string): Permission => ({ id: `p-${name}`, name, description: '' })
const catalog = [perm('roles:read'), perm('users:read')]
const roleList: Role[] = ['Admin', 'Dev', 'Intern'].map((name) => ({ id: `r-${name.toLowerCase()}`, name, description: '', system: name === 'Admin', userCount: 1, permissions: [] }))

const admin = person('u-admin', 'admin', 'Admin', 'PodLoom', ['Admin'])
const alice = person('u-alice', 'alice', 'Alice', 'Liddell', ['Dev'])
const bob = person('u-bob', 'bob', 'Bob', 'Builder', ['Intern'])

function setup({ permissions = ALL, users = [admin, alice, bob] }: { permissions?: string[]; users?: User[] } = {}) {
  const api = {
    list: vi.fn().mockResolvedValue(users),
    create: vi.fn(),
    remove: vi.fn().mockResolvedValue(undefined),
    setRoles: vi.fn(async (id: string, roleIds: string[]) => {
      const u = users.find((x) => x.id === id)!
      return { ...u, roleIds, roles: roleList.filter((r) => roleIds.includes(r.id)).map((r) => r.name) }
    }),
    grant: vi.fn(async (_id: string, permissionId: string, expiresAt: Date) => [
      { permissionId, name: catalog.find((c) => c.id === permissionId)!.name, expiresAt: expiresAt.toISOString() },
    ]),
    revoke: vi.fn().mockResolvedValue([]),
  }
  const rolesApi = { list: vi.fn().mockResolvedValue(roleList), permissions: vi.fn().mockResolvedValue(catalog) }
  render(<UsersPage api={api} rolesApi={rolesApi} currentUserId="u-admin" permissions={permissions} />)
  return { api, rolesApi, user: userEvent.setup() }
}

async function rows() {
  const table = await screen.findByRole('table', { name: 'Users' })
  return within(table).getAllByRole('row').slice(1)
}

describe('UsersPage', () => {
  it('lists users in a table', async () => {
    setup()
    const body = await rows()

    expect(body).toHaveLength(3)
    expect(within(body[1]).getByText('Alice Liddell')).toBeInTheDocument()
    expect(within(body[1]).getByText('@alice')).toBeInTheDocument()
    expect(within(body[1]).getByText('alice@podloom.com')).toBeInTheDocument()
    expect(within(body[1]).getByText('Dev')).toBeInTheDocument()
    expect(screen.getByText('3 users')).toBeInTheDocument()
  })

  it('shows a loading state, then an error with retry', async () => {
    const api = { list: vi.fn().mockRejectedValueOnce(new ApiError(500, 'Something went wrong on our side. Try again in a moment.')).mockResolvedValue([alice]), create: vi.fn(), remove: vi.fn(), setRoles: vi.fn(), grant: vi.fn(), revoke: vi.fn() }
    render(<UsersPage api={api} rolesApi={{ list: vi.fn(), permissions: vi.fn() }} currentUserId="u-admin" permissions={ALL} />)
    const user = userEvent.setup()

    expect(screen.getByRole('status')).toHaveTextContent(/loading users/i)
    expect(await screen.findByRole('alert')).toHaveTextContent(/something went wrong/i)

    await user.click(screen.getByRole('button', { name: /try again/i }))
    expect(await rows()).toHaveLength(1)
  })

  it('filters by name, username, email or role as you type', async () => {
    const { user } = setup()
    await rows()

    await user.type(screen.getByRole('searchbox', { name: /search users/i }), 'lidd')
    expect(await rows()).toHaveLength(1)

    await user.clear(screen.getByRole('searchbox', { name: /search users/i }))
    await user.type(screen.getByRole('searchbox', { name: /search users/i }), 'intern')
    const [only] = await rows()
    expect(within(only).getByText('Bob Builder')).toBeInTheDocument()

    await user.type(screen.getByRole('searchbox', { name: /search users/i }), 'zzz')
    expect(screen.getByText(/no users match/i)).toBeInTheDocument()
  })

  it('hides actions the user is not allowed to take', async () => {
    setup({ permissions: ['users:read'] })
    await rows()

    expect(screen.queryByRole('button', { name: /new user/i })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /edit alice/i })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /delete alice/i })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /access for alice/i })).not.toBeInTheDocument()
  })

  it('does not let you delete yourself', async () => {
    setup()
    await rows()
    expect(screen.getByRole('button', { name: /delete admin/i })).toBeDisabled()
    expect(screen.getByRole('button', { name: /delete alice/i })).toBeEnabled()
  })
})

describe('creating a user', () => {
  async function openCreate() {
    const ctx = setup()
    await rows()
    await ctx.user.click(screen.getByRole('button', { name: /new user/i }))
    return { ...ctx, dialog: screen.getByRole('dialog', { name: 'New user' }) }
  }

  async function fill(user: ReturnType<typeof userEvent.setup>, dialog: HTMLElement) {
    await user.type(within(dialog).getByLabelText('Email'), 'carol@podloom.com')
    await user.type(within(dialog).getByLabelText('Username'), 'carol')
    await user.type(within(dialog).getByLabelText('First names'), 'Carol')
    await user.type(within(dialog).getByLabelText('Last names'), 'Danvers')
  }

  it('closes at once when nothing was typed', async () => {
    const { user, dialog } = await openCreate()
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('asks before throwing away what was typed', async () => {
    const { user, dialog } = await openCreate()
    await user.type(within(dialog).getByLabelText('Email'), 'carol@podloom.com')

    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }))
    expect(screen.getByRole('dialog', { name: 'Discard changes?' })).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Keep editing' }))
    expect(screen.queryByRole('dialog', { name: 'Discard changes?' })).not.toBeInTheDocument()
    expect(within(screen.getByRole('dialog', { name: 'New user' })).getByLabelText('Email')).toHaveValue('carol@podloom.com')

    await user.click(within(dialog).getByRole('button', { name: 'Close' }))
    await user.click(screen.getByRole('button', { name: 'Discard changes' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('checks the fields before sending', async () => {
    const { api, user, dialog } = await openCreate()

    await user.click(within(dialog).getByRole('button', { name: 'Create user' }))

    expect(api.create).not.toHaveBeenCalled()
    expect(within(dialog).getByLabelText('Email')).toHaveAttribute('aria-invalid', 'true')
    expect(within(dialog).getByLabelText('Email')).toHaveAccessibleDescription('Enter an email address.')
    expect(within(dialog).getByLabelText('Username')).toHaveAccessibleDescription(/3 to 32/)
    expect(within(dialog).getByLabelText('Email')).toHaveFocus()
  })

  it('shows the generated password once, with a copy button', async () => {
    const { api, user, dialog } = await openCreate()
    // userEvent.setup() installs its own clipboard, so spy on it afterwards.
    const writeText = vi.spyOn(navigator.clipboard, 'writeText')
    const carol = person('u-carol', 'carol', 'Carol', 'Danvers')
    api.create.mockResolvedValue({ user: { ...carol, mustChangePassword: true }, password: 'Gen3rated!pass12' })

    await fill(user, dialog)
    await user.click(within(dialog).getByRole('button', { name: 'Create user' }))

    expect(api.create).toHaveBeenCalledWith({ email: 'carol@podloom.com', username: 'carol', names: 'Carol', lastNames: 'Danvers' })
    const done = await screen.findByRole('dialog', { name: 'User created' })
    expect(within(done).getByLabelText('Temporary password')).toHaveValue('Gen3rated!pass12')
    expect(within(done).getByText(/won't be shown again/i)).toBeInTheDocument()

    await user.click(within(done).getByRole('button', { name: /copy password/i }))
    expect(writeText).toHaveBeenCalledWith('Gen3rated!pass12')
    expect(within(done).getByRole('status')).toHaveTextContent(/copied/i)

    await user.click(within(done).getByRole('button', { name: 'Done' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(screen.queryByDisplayValue('Gen3rated!pass12')).not.toBeInTheDocument()
    expect(await rows()).toHaveLength(4)
  })

  it('puts a taken email or username on its field', async () => {
    const { api, user, dialog } = await openCreate()
    api.create.mockRejectedValueOnce(new ApiError(409, 'Email already in use')).mockRejectedValueOnce(new ApiError(409, 'Username already taken'))

    await fill(user, dialog)
    await user.click(within(dialog).getByRole('button', { name: 'Create user' }))
    await waitFor(() => expect(within(dialog).getByLabelText('Email')).toHaveAccessibleDescription('This email is already in use.'))
    expect(within(dialog).getByLabelText('Email')).toHaveValue('carol@podloom.com')

    await user.click(within(dialog).getByRole('button', { name: 'Create user' }))
    await waitFor(() => expect(within(dialog).getByLabelText('Username')).toHaveAccessibleDescription('This username is taken.'))
  })

  it('shows other errors at the top of the form', async () => {
    const { api, user, dialog } = await openCreate()
    api.create.mockRejectedValue(new ApiError(500, 'Something went wrong on our side. Try again in a moment.'))

    await fill(user, dialog)
    await user.click(within(dialog).getByRole('button', { name: 'Create user' }))

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(/something went wrong/i)
  })
})

describe('editing a user', () => {
  it('is not offered: people edit their own profile', async () => {
    setup()
    await rows()
    expect(screen.queryByRole('button', { name: /edit/i })).not.toBeInTheDocument()
  })
})

describe('deleting a user', () => {
  it('asks first and keeps the user when cancelled', async () => {
    const { api, user } = setup()
    await rows()

    await user.click(screen.getByRole('button', { name: /delete alice/i }))
    const dialog = screen.getByRole('dialog', { name: 'Delete Alice Liddell?' })
    expect(within(dialog).getByText(/can't be undone/i)).toBeInTheDocument()

    await user.click(within(dialog).getByRole('button', { name: 'Keep user' }))
    expect(api.remove).not.toHaveBeenCalled()
    expect(await rows()).toHaveLength(3)
  })

  it('deletes after confirming', async () => {
    const { api, user } = setup()
    await rows()

    await user.click(screen.getByRole('button', { name: /delete alice/i }))
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete user' }))

    expect(api.remove).toHaveBeenCalledWith('u-alice')
    await waitFor(() => expect(screen.queryByText('Alice Liddell')).not.toBeInTheDocument())
    expect(screen.getByText(/user deleted/i)).toBeInTheDocument()
  })
})

describe('UsersPage: access', () => {
  async function openAccess(user: ReturnType<typeof userEvent.setup>, username: string) {
    await rows()
    await user.click(screen.getByRole('button', { name: `Access for ${username}` }))
    return screen.findByRole('dialog', { name: new RegExp(`access for .*${username}`, 'i') })
  }

  it('changes the roles of a user', async () => {
    const { api, user } = setup()
    const dialog = await openAccess(user, 'alice')

    const roles = within(dialog).getByRole('group', { name: 'Roles' })
    expect(await within(roles).findByRole('checkbox', { name: 'Dev' })).toBeChecked()
    expect(within(roles).getByRole('checkbox', { name: 'Admin' })).not.toBeChecked()

    await user.click(within(roles).getByRole('checkbox', { name: 'Intern' }))
    await user.click(within(dialog).getByRole('button', { name: 'Save roles' }))

    expect(api.setRoles).toHaveBeenCalledWith('u-alice', ['r-dev', 'r-intern'])
    const alicesRow = (await rows())[1]
    expect(within(alicesRow).getByText('Intern')).toBeInTheDocument()
  })

  it("won't let admins take the Admin role off themselves", async () => {
    const { user } = setup()
    const dialog = await openAccess(user, 'admin')

    const own = await within(dialog).findByRole('checkbox', { name: 'Admin' })
    expect(own).toBeChecked()
    expect(own).toBeDisabled()
    expect(within(dialog).getByText(/can't remove the admin role from your own account/i)).toBeInTheDocument()
  })

  it('grants a temporary permission with an expiry in the future', async () => {
    const { api, user } = setup()
    const dialog = await openAccess(user, 'alice')

    const expiry = within(dialog).getByLabelText('Expires')
    const defaultExpiry = new Date((expiry as HTMLInputElement).value)
    expect(defaultExpiry.getTime()).toBeGreaterThan(Date.now() + 6 * 24 * 3600 * 1000)

    await user.selectOptions(await within(dialog).findByLabelText('Permission'), 'p-roles:read')
    fireEvent.change(expiry, { target: { value: '2020-01-01T10:00' } })
    await user.click(within(dialog).getByRole('button', { name: 'Grant' }))
    expect(within(dialog).getByText('Choose a time in the future.')).toBeInTheDocument()
    expect(api.grant).not.toHaveBeenCalled()

    fireEvent.change(expiry, { target: { value: '2099-01-01T10:00' } })
    await user.click(within(dialog).getByRole('button', { name: 'Grant' }))
    expect(api.grant).toHaveBeenCalledWith('u-alice', 'p-roles:read', new Date('2099-01-01T10:00'))

    const list = within(dialog).getByRole('list', { name: 'Temporary permissions' })
    expect(await within(list).findByText('roles:read')).toBeInTheDocument()
  })

  it('says on the field what is missing from a temporary permission', async () => {
    const { user } = setup()
    const dialog = await openAccess(user, 'alice')
    const permission = await within(dialog).findByLabelText('Permission')
    const expiry = within(dialog).getByLabelText('Expires')

    await user.click(within(dialog).getByRole('button', { name: 'Grant' }))
    expect(permission).toHaveAccessibleDescription('Choose a permission.')
    expect(permission).toHaveFocus()
    expect(expiry).not.toHaveAccessibleDescription()

    await user.selectOptions(permission, 'p-roles:read')
    fireEvent.change(expiry, { target: { value: '2020-01-01T10:00' } })
    await user.click(within(dialog).getByRole('button', { name: 'Grant' }))
    expect(expiry).toHaveAccessibleDescription('Choose a time in the future.')
    expect(expiry).toHaveFocus()
    expect(permission).not.toHaveAccessibleDescription()
  })

  it('revokes a temporary permission', async () => {
    const grant = { permissionId: 'p-users:read', name: 'users:read', expiresAt: '2099-01-01T10:00:00Z' }
    const { api, user } = setup({ users: [admin, { ...alice, grants: [grant] }, bob] })
    const dialog = await openAccess(user, 'alice')

    await user.click(within(dialog).getByRole('button', { name: 'Revoke users:read' }))
    expect(api.revoke).toHaveBeenCalledWith('u-alice', 'p-users:read')
    expect(await within(dialog).findByText(/no temporary permissions/i)).toBeInTheDocument()
  })
})
