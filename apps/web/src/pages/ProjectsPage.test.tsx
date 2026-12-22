import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { NewProject, Person, Project } from '../api/projects'
import { ApiError } from '../api/request'
import ProjectsPage from './ProjectsPage'

const person = (id: string, canManage = false): Person => ({ id, username: id, names: id.toUpperCase(), lastNames: 'Lee', profilePictureUrl: '', canManage })
const people = [person('admin', true), person('dev'), person('intern'), person('pm', true)]
const project = (id: string, title: string, extra: Partial<Project> = {}): Project => ({
  id,
  title,
  description: `${title} description`,
  manager: person('pm', true),
  members: [person('dev')],
  documents: [],
  canEdit: false,
  canAdmin: false,
  ...extra,
})

const PM = ['projects:read', 'projects:create', 'projects:manage']
const ADMIN = [...PM, 'projects:admin']

function setup({ permissions = PM, projects = [project('p1', 'Apollo'), project('p2', 'Gemini')], userId = 'pm' }: { permissions?: string[]; projects?: Project[]; userId?: string } = {}) {
  const api = {
    list: vi.fn().mockResolvedValue(projects),
    people: vi.fn().mockResolvedValue(people),
    create: vi.fn(async (p: NewProject) => project('p-new', p.title)),
  }
  const onOpen = vi.fn()
  render(<ProjectsPage api={api} permissions={permissions} currentUserId={userId} onOpen={onOpen} />)
  return { api, onOpen, user: userEvent.setup() }
}

async function openDialog(user: ReturnType<typeof userEvent.setup>) {
  await user.click(await screen.findByRole('button', { name: 'New project' }))
  const dialog = screen.getByRole('dialog', { name: 'New project' })
  await within(dialog).findByRole('checkbox', { name: /dev/i })
  return dialog
}

describe('ProjectsPage', () => {
  it('lists projects and opens one', async () => {
    const { onOpen, user } = setup()
    const table = await screen.findByRole('table', { name: 'Projects' })
    const [apollo] = within(table).getAllByRole('row').slice(1)
    expect(within(apollo).getByText('PM Lee')).toBeInTheDocument()
    expect(within(apollo).getByRole('cell', { name: '1 member' })).toBeInTheDocument()
    expect(screen.getByText('2 projects')).toBeInTheDocument()

    // Says what a click does; the link itself stretches over the row.
    expect(within(apollo).getByText('Open board')).toBeInTheDocument()
    expect(within(apollo).getAllByRole('link')).toHaveLength(1)
    const link = within(apollo).getByRole('link', { name: 'Apollo' })
    expect(link).toHaveAttribute('href', '/projects/p1/board')
    await user.click(link)
    expect(onOpen).toHaveBeenCalledWith('p1')
  })

  it('searches by title and manager', async () => {
    const { user } = setup()
    await user.type(await screen.findByLabelText('Search projects'), 'gem')
    expect(screen.queryByRole('link', { name: 'Apollo' })).not.toBeInTheDocument()
    expect(screen.getByText('1 of 2 projects')).toBeInTheDocument()
  })

  it('explains an empty list to people who only join projects', async () => {
    setup({ permissions: ['projects:read'], projects: [] })
    expect(await screen.findByRole('heading', { name: 'No projects yet' })).toBeInTheDocument()
    expect(screen.getByText(/when you're added to one/i)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'New project' })).not.toBeInTheDocument()
  })

  it('lets project managers create a project they manage', async () => {
    const { api, onOpen, user } = setup()
    const dialog = await openDialog(user)
    expect(within(dialog).queryByLabelText('Project manager')).not.toBeInTheDocument()
    expect(within(dialog).queryByRole('checkbox', { name: /@pm/ })).not.toBeInTheDocument()

    await user.type(within(dialog).getByLabelText('Title'), ' Mercury ')
    await user.type(within(dialog).getByLabelText(/description/i), 'One seat')
    await user.click(within(dialog).getByRole('checkbox', { name: /@dev/ }))
    await user.click(within(dialog).getByRole('button', { name: 'Create project' }))

    expect(api.create).toHaveBeenCalledWith({ title: 'Mercury', description: 'One seat', memberIds: ['dev'], managerId: undefined })
    expect(onOpen).toHaveBeenCalledWith('p-new')
  })

  it('lets admins choose among people who can manage', async () => {
    const { api, user } = setup({ permissions: ADMIN, userId: 'admin' })
    const dialog = await openDialog(user)
    const select = within(dialog).getByLabelText('Project manager')
    expect(select).toHaveValue('admin')
    expect(within(select).getAllByRole('option')).toHaveLength(2)

    await user.type(within(dialog).getByLabelText('Title'), 'Mercury')
    await user.click(within(dialog).getByRole('checkbox', { name: /@pm/ }))
    await user.selectOptions(select, 'pm')
    await user.click(within(dialog).getByRole('button', { name: 'Create project' }))
    expect(api.create).toHaveBeenCalledWith({ title: 'Mercury', description: '', memberIds: [], managerId: 'pm' })
  })

  it('needs a title and shows server errors', async () => {
    const { api, user } = setup()
    const dialog = await openDialog(user)
    await user.click(within(dialog).getByRole('button', { name: 'Create project' }))
    expect(within(dialog).getByText('Enter the title.')).toBeInTheDocument()
    expect(within(dialog).getByLabelText('Title')).toHaveFocus()

    api.create.mockRejectedValueOnce(new ApiError(400, 'Unknown user'))
    await user.type(within(dialog).getByLabelText('Title'), 'X')
    await user.click(within(dialog).getByRole('button', { name: 'Create project' }))
    expect(await within(dialog).findByRole('alert')).toHaveTextContent('Unknown user')
  })

  it('asks before throwing away a new project', async () => {
    const { user } = setup()
    const dialog = await openDialog(user)
    await user.type(within(dialog).getByLabelText('Title'), 'X')
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }))
    expect(screen.getByRole('dialog', { name: 'Discard changes?' })).toBeInTheDocument()
  })

  it('can retry when loading fails', async () => {
    const { api, user } = setup()
    await screen.findByRole('table')
    api.list.mockRejectedValueOnce(new ApiError(0, "Can't reach the server."))
    render(<ProjectsPage api={{ ...api }} permissions={PM} currentUserId="pm" onOpen={vi.fn()} />)
    expect(await screen.findByRole('alert')).toHaveTextContent("Can't reach the server.")
    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findAllByRole('table')).toHaveLength(2)
  })
})
