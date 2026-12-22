import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Permission, Role } from '../api/roles'
import { ApiError } from '../api/users'
import RolesPage from './RolesPage'

const ALL = ['roles:read', 'roles:create', 'roles:update', 'roles:delete', 'permissions:read']

const perm = (name: string): Permission => ({ id: `p-${name}`, name, description: `Can ${name}` })
const catalog = ['permissions:read', 'roles:read', 'roles:update', 'users:create', 'users:read'].map(perm)

const adminRole: Role = { id: 'r-admin', name: 'Admin', description: 'Full access', system: true, userCount: 1, permissions: catalog }
const devRole: Role = { id: 'r-dev', name: 'Dev', description: 'Developers', system: false, userCount: 2, permissions: [perm('users:read')] }
const internRole: Role = { id: 'r-intern', name: 'Intern', description: '', system: false, userCount: 0, permissions: [] }

function setup({ permissions = ALL, roles = [adminRole, devRole, internRole] }: { permissions?: string[]; roles?: Role[] } = {}) {
  const api = {
    list: vi.fn().mockResolvedValue(roles),
    permissions: vi.fn().mockResolvedValue(catalog),
    create: vi.fn(async (r: { name: string; description: string; permissionIds: string[] }) => ({
      id: 'r-new',
      name: r.name,
      description: r.description,
      system: false,
      userCount: 0,
      permissions: catalog.filter((p) => r.permissionIds.includes(p.id)),
    })),
    update: vi.fn(async (id: string, d: { name: string; description: string }) => ({ ...roles.find((r) => r.id === id)!, ...d })),
    setPermissions: vi.fn(async (id: string, ids: string[]) => ({ ...roles.find((r) => r.id === id)!, permissions: catalog.filter((p) => ids.includes(p.id)) })),
    remove: vi.fn().mockResolvedValue(2),
  }
  render(<RolesPage api={api} permissions={permissions} />)
  return { api, user: userEvent.setup() }
}

async function rows() {
  const table = await screen.findByRole('table', { name: 'Roles' })
  return within(table).getAllByRole('row').slice(1)
}

describe('RolesPage', () => {
  it('lists roles with their permission and user counts', async () => {
    setup()
    const [admin, dev] = await rows()

    expect(within(admin).getByText('Admin')).toBeInTheDocument()
    expect(within(admin).getByText('System')).toBeInTheDocument()
    expect(within(dev).getByText('Developers')).toBeInTheDocument()
    expect(within(dev).getByRole('cell', { name: '1 permission' })).toBeInTheDocument()
    expect(within(dev).getByRole('cell', { name: '2 users' })).toBeInTheDocument()
    expect(screen.getByText('3 roles')).toBeInTheDocument()
  })

  it('shows read-only views to people who can only read roles', async () => {
    const { user } = setup({ permissions: ['roles:read', 'permissions:read'] })
    await rows()

    expect(screen.queryByRole('button', { name: /new role/i })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /edit dev/i })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /delete dev/i })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'View Dev' }))
    const dialog = screen.getByRole('dialog', { name: 'Dev' })
    expect(within(dialog).getByRole('checkbox', { name: /users:read/ })).toBeChecked()
    expect(within(dialog).getByRole('checkbox', { name: /users:read/ })).toBeDisabled()
    expect(within(dialog).queryByRole('button', { name: /save/i })).not.toBeInTheDocument()
  })

  it('has a View button on every role, next to Edit and Delete', async () => {
    const { user } = setup()
    await rows()

    for (const name of ['Admin', 'Dev', 'Intern']) expect(screen.getByRole('button', { name: `View ${name}` })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Edit Dev' })).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'View Dev' }))
    const dialog = screen.getByRole('dialog', { name: 'Dev' })
    expect(within(dialog).getByLabelText('Name')).toHaveAttribute('readonly')
    expect(within(dialog).getByText('Assigned to 2 users')).toBeInTheDocument()
    expect(within(dialog).getByRole('checkbox', { name: /users:read/ })).toBeDisabled()
    expect(within(dialog).queryByRole('button', { name: /save/i })).not.toBeInTheDocument()
  })

  it('keeps the Admin role read-only', async () => {
    const { user } = setup()
    await rows()

    expect(screen.queryByRole('button', { name: 'Edit Admin' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Delete Admin' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'View Admin' }))
    const dialog = screen.getByRole('dialog', { name: 'Admin' })
    expect(within(dialog).getByText(/always has every permission/i)).toBeInTheDocument()
    expect(within(dialog).getByRole('heading', { name: 'Admin' })).toHaveFocus()
    expect(within(dialog).getByLabelText('Description')).toHaveValue('Full access')
    for (const box of within(dialog).getAllByRole('checkbox')) {
      expect(box).toBeChecked()
      expect(box).toBeDisabled()
    }
  })

  it('creates a role with permissions picked by group', async () => {
    const { api, user } = setup()
    await rows()

    await user.click(screen.getByRole('button', { name: /new role/i }))
    const dialog = screen.getByRole('dialog', { name: 'New role' })
    expect(within(dialog).getByLabelText('Name')).toHaveFocus()
    await user.type(within(dialog).getByLabelText('Name'), 'Reviewer')
    await user.type(within(dialog).getByLabelText(/description/i), 'Reviews code')

    const usersGroup = within(dialog).getByRole('checkbox', { name: 'All users permissions' })
    await user.click(within(dialog).getByRole('checkbox', { name: /users:read/ }))
    expect(usersGroup).toHaveProperty('indeterminate', true)
    await user.click(usersGroup)
    expect(within(dialog).getByRole('checkbox', { name: /users:create/ })).toBeChecked()
    expect(usersGroup).toBeChecked()
    expect(within(dialog).getByText('2 of 5 selected')).toBeInTheDocument()

    await user.click(within(dialog).getByRole('button', { name: 'Create role' }))

    expect(api.create).toHaveBeenCalledWith({ name: 'Reviewer', description: 'Reviews code', permissionIds: ['p-users:create', 'p-users:read'] })
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(await rows()).toHaveLength(4)
    expect(screen.getByText('Role created')).toBeInTheDocument()
  })

  it('asks for a name and shows a taken name on the field', async () => {
    const { api, user } = setup()
    await rows()
    await user.click(screen.getByRole('button', { name: /new role/i }))
    const dialog = screen.getByRole('dialog', { name: 'New role' })

    await user.click(within(dialog).getByRole('button', { name: 'Create role' }))
    expect(within(dialog).getByText('Enter a name.')).toBeInTheDocument()
    expect(api.create).not.toHaveBeenCalled()

    api.create.mockRejectedValueOnce(new ApiError(409, 'A role with this name already exists'))
    await user.type(within(dialog).getByLabelText('Name'), 'dev')
    await user.click(within(dialog).getByRole('button', { name: 'Create role' }))
    expect(await within(dialog).findByText('A role with this name already exists.')).toBeInTheDocument()
    expect(within(dialog).getByLabelText('Name')).toHaveFocus()
  })

  it('edits details and permissions, sending only what changed', async () => {
    const { api, user } = setup()
    await rows()

    await user.click(screen.getByRole('button', { name: 'Edit Dev' }))
    const dialog = screen.getByRole('dialog', { name: 'Edit Dev' })
    expect(within(dialog).getByLabelText('Name')).toHaveValue('Dev')
    expect(within(dialog).getByRole('checkbox', { name: /users:read/ })).toBeChecked()

    await user.click(within(dialog).getByRole('checkbox', { name: /roles:read/ }))
    await user.click(within(dialog).getByRole('button', { name: 'Save role' }))

    expect(api.update).not.toHaveBeenCalled()
    expect(api.setPermissions).toHaveBeenCalledWith('r-dev', ['p-roles:read', 'p-users:read'])
    const dev = (await rows())[1]
    expect(within(dev).getByRole('cell', { name: '2 permissions' })).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Edit Dev' }))
    const again = screen.getByRole('dialog', { name: 'Edit Dev' })
    await user.clear(within(again).getByLabelText(/description/i))
    await user.type(within(again).getByLabelText(/description/i), 'Engineers')
    await user.click(within(again).getByRole('button', { name: 'Save role' }))
    expect(api.update).toHaveBeenCalledWith('r-dev', { name: 'Dev', description: 'Engineers' })
    expect(api.setPermissions).toHaveBeenCalledTimes(1)
  })

  it('shows what was saved when only the permissions fail', async () => {
    const { api, user } = setup()
    await rows()
    api.setPermissions.mockRejectedValueOnce(new ApiError(400, 'Unknown permission'))
    await user.click(screen.getByRole('button', { name: 'Edit Dev' }))
    const dialog = screen.getByRole('dialog', { name: 'Edit Dev' })
    await user.type(within(dialog).getByLabelText('Name'), 'eloper')
    await user.click(within(dialog).getByRole('checkbox', { name: /roles:read/ }))
    await user.click(within(dialog).getByRole('button', { name: 'Save role' }))

    expect(await within(dialog).findByRole('alert')).toHaveTextContent('Unknown permission')
    expect(screen.getByRole('cell', { name: 'Developer', hidden: true })).toBeInTheDocument()
    expect(screen.getByRole('cell', { name: '2 users', hidden: true })).toBeInTheDocument()
  })

  it('asks before closing a dialog with unsaved changes', async () => {
    const { user } = setup()
    await rows()
    await user.click(screen.getByRole('button', { name: 'Edit Dev' }))
    await user.click(within(screen.getByRole('dialog', { name: 'Edit Dev' })).getByRole('checkbox', { name: /roles:read/ }))

    await user.click(within(screen.getByRole('dialog', { name: 'Edit Dev' })).getByRole('button', { name: 'Cancel' }))
    expect(screen.getByRole('dialog', { name: 'Discard changes?' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Discard changes' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('deletes a role after a confirmation that says who loses it', async () => {
    const { api, user } = setup()
    await rows()

    await user.click(screen.getByRole('button', { name: 'Delete Dev' }))
    const dialog = screen.getByRole('dialog', { name: 'Delete Dev?' })
    expect(within(dialog).getByText(/2 users have this role/i)).toBeInTheDocument()
    expect(within(dialog).getByRole('button', { name: 'Keep role' })).toHaveFocus()

    await user.click(within(dialog).getByRole('button', { name: 'Delete role' }))
    expect(api.remove).toHaveBeenCalledWith('r-dev')
    expect(await rows()).toHaveLength(2)
    expect(screen.getByText('Role deleted')).toBeInTheDocument()
  })

  it('says when nobody has the role being deleted', async () => {
    const { user } = setup()
    await rows()
    await user.click(screen.getByRole('button', { name: 'Delete Intern' }))
    expect(within(screen.getByRole('dialog', { name: 'Delete Intern?' })).getByText(/no users have this role/i)).toBeInTheDocument()
  })
})
