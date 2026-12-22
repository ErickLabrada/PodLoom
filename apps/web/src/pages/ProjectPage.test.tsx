import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Person, Project } from '../api/projects'
import { ApiError } from '../api/request'
import ProjectPage from './ProjectPage'

const person = (id: string, canManage = false): Person => ({ id, username: id, names: id.toUpperCase(), lastNames: 'Lee', profilePictureUrl: '', canManage })
const people = [person('admin', true), person('dev'), person('intern'), person('pm', true)]
const link = { id: 'd1', title: 'C4 model', url: 'https://figma.com/x', isFile: false, size: 0 }
const file = { id: 'd2', title: 'Plan.pdf', url: '/projects/p1/documents/d2/file', isFile: true, size: 2 * 1024 * 1024 }

const viewer: Project = {
  id: 'p1',
  title: 'Apollo',
  description: 'Moon',
  manager: person('pm', true),
  members: [person('dev')],
  documents: [link, file],
  canEdit: false,
  canAdmin: false,
}
const editor = { ...viewer, canEdit: true }
const admin = { ...editor, canAdmin: true }

function setup(project: Project = editor) {
  const api = {
    get: vi.fn().mockResolvedValue(project),
    people: vi.fn().mockResolvedValue(people),
    update: vi.fn(async (_id: string, d: { title: string; description: string }) => ({ ...project, ...d })),
    setMembers: vi.fn(async (_id: string, ids: string[]) => ({ ...project, members: people.filter((p) => ids.includes(p.id)) })),
    setManager: vi.fn(async (_id: string, id: string) => ({ ...project, manager: people.find((p) => p.id === id)! })),
    remove: vi.fn().mockResolvedValue(undefined),
    addLink: vi.fn(async (_id: string, l: { title: string; url: string }) => ({ ...project, documents: [...project.documents, { ...link, ...l, id: 'd3' }] })),
    uploadFile: vi.fn(async (_id: string, f: File) => ({ ...project, documents: [...project.documents, { ...file, id: 'd4', title: f.name }] })),
    removeDocument: vi.fn(async (_id: string, docId: string) => ({ ...project, documents: project.documents.filter((d) => d.id !== docId) })),
  }
  const download = vi.fn().mockResolvedValue(undefined)
  const onBack = vi.fn()
  render(<ProjectPage id="p1" api={api} download={download} onBack={onBack} />)
  return { api, download, onBack, user: userEvent.setup() }
}

const heading = () => screen.findByRole('heading', { level: 2, name: 'Apollo' })
const documents = () => within(screen.getByRole('list', { name: 'Architecture documents' }))

describe('ProjectPage', () => {
  it('shows the project, its people and its documents', async () => {
    const { download, onBack, user } = setup(viewer)
    await heading()
    expect(screen.getByText('Moon')).toBeInTheDocument()
    // One list of people, the manager first.
    const [manager, member] = within(screen.getByRole('list', { name: 'People' })).getAllByRole('listitem')
    expect(manager).toHaveTextContent(/PM Lee.*Manager/)
    expect(member).toHaveTextContent('DEV Lee')
    expect(screen.getAllByRole('heading', { level: 3 }).map((h) => h.textContent)).toEqual(['Architecture', 'People'])

    const external = documents().getByRole('link', { name: /C4 model/ })
    expect(external).toHaveAttribute('href', 'https://figma.com/x')
    expect(external).toHaveAttribute('rel', 'noreferrer')
    await user.click(documents().getByRole('button', { name: 'Plan.pdf' }))
    expect(download).toHaveBeenCalledWith(file.url, 'Plan.pdf')
    expect(documents().getByText('2 MB')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'All projects' }))
    expect(onBack).toHaveBeenCalled()
  })

  it('shows the first people of a big team, and the rest on request', async () => {
    const { user } = setup({ ...viewer, members: Array.from({ length: 9 }, (_, i) => person(`m${i}`)) })
    await heading()
    const people = within(screen.getByRole('list', { name: 'People' }))
    expect(people.getAllByRole('listitem')).toHaveLength(6)
    await user.click(screen.getByRole('button', { name: 'Show all 10' }))
    expect(people.getAllByRole('listitem')).toHaveLength(10)
  })

  it('gives members nothing to change', async () => {
    setup(viewer)
    await heading()
    for (const name of [/edit/i, /delete/i, /remove/i, /add link/i]) expect(screen.queryByRole('button', { name })).not.toBeInTheDocument()
    expect(screen.queryByLabelText(/upload/i)).not.toBeInTheDocument()
  })

  it('saves only what changed', async () => {
    const { api, user } = setup()
    await heading()
    expect(screen.queryByRole('button', { name: 'Delete project' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Edit project' }))
    const dialog = screen.getByRole('dialog', { name: 'Edit Apollo' })
    expect(within(dialog).queryByLabelText('Project manager')).not.toBeInTheDocument()
    await user.click(await within(dialog).findByRole('checkbox', { name: /@intern/ }))
    await user.click(within(dialog).getByRole('button', { name: 'Save project' }))

    expect(api.setMembers).toHaveBeenCalledWith('p1', ['dev', 'intern'])
    expect(api.update).not.toHaveBeenCalled()
    expect(api.setManager).not.toHaveBeenCalled()
    expect(await screen.findByText('Project saved')).toBeInTheDocument()
    expect(within(screen.getByRole('list', { name: 'People' })).getByText('INTERN Lee')).toBeInTheDocument()
  })

  it('lets admins change the manager', async () => {
    const { api, user } = setup(admin)
    await heading()
    await user.click(screen.getByRole('button', { name: 'Edit project' }))
    const dialog = screen.getByRole('dialog', { name: 'Edit Apollo' })
    await within(dialog).findByRole('checkbox', { name: /@dev/ })
    await user.selectOptions(within(dialog).getByLabelText('Project manager'), 'admin')
    await user.click(within(dialog).getByRole('button', { name: 'Save project' }))
    expect(api.setManager).toHaveBeenCalledWith('p1', 'admin')
    expect(api.setMembers).not.toHaveBeenCalled()
  })

  it('lets admins delete the project after confirming', async () => {
    const { api, onBack, user } = setup(admin)
    await heading()
    await user.click(screen.getByRole('button', { name: 'Delete project' }))
    const dialog = screen.getByRole('dialog', { name: 'Delete Apollo?' })
    expect(within(dialog).getByRole('button', { name: 'Keep project' })).toHaveFocus()
    await user.click(within(dialog).getByRole('button', { name: 'Delete project' }))
    expect(api.remove).toHaveBeenCalledWith('p1')
    expect(onBack).toHaveBeenCalled()
  })

  it('leaves the project actions out of the board', async () => {
    render(<ProjectPage id="p1" api={{ get: vi.fn().mockResolvedValue(admin) } as never} download={vi.fn()} onBack={vi.fn()} onView={vi.fn()} board={() => <p>The board</p>} />)
    expect(await screen.findByText('The board')).toBeInTheDocument()
    for (const name of ['Edit project', 'Delete project']) expect(screen.queryByRole('button', { name })).not.toBeInTheDocument()
  })

  it('adds a link', async () => {
    const { api, user } = setup()
    await heading()
    expect(screen.queryByLabelText('Link')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Add document' }))
    await user.click(screen.getByRole('button', { name: 'Add link' }))
    expect(screen.getByText('Enter a full link starting with http:// or https://.')).toBeInTheDocument()

    await user.type(screen.getByLabelText('Link'), 'https://miro.com/b')
    await user.type(screen.getByLabelText('Name (optional)'), 'Flow')
    await user.click(screen.getByRole('button', { name: 'Add link' }))
    expect(api.addLink).toHaveBeenCalledWith('p1', { title: 'Flow', url: 'https://miro.com/b' })
    expect(await documents().findByRole('link', { name: /Flow/ })).toBeInTheDocument()
    expect(screen.getByLabelText('Link')).toHaveValue('')
  })

  it('uploads a file and rejects other types', async () => {
    const { api } = setup()
    const user = userEvent.setup({ applyAccept: false })
    await heading()
    await user.click(screen.getByRole('button', { name: 'Add document' }))
    await user.upload(screen.getByLabelText('Upload file'), new File(['x'], 'run.exe'))
    expect(await screen.findByRole('alert')).toHaveTextContent(/PDF/)
    expect(api.uploadFile).not.toHaveBeenCalled()

    const md = new File(['# hi'], 'notes.md')
    await user.upload(screen.getByLabelText('Upload file'), md)
    expect(api.uploadFile).toHaveBeenCalledWith('p1', md)
    expect(await documents().findByRole('button', { name: 'notes.md' })).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('removes a document after confirming', async () => {
    const { api, user } = setup()
    await heading()
    await user.click(screen.getByRole('button', { name: 'Remove Plan.pdf' }))
    await user.click(within(screen.getByRole('dialog', { name: 'Remove Plan.pdf?' })).getByRole('button', { name: 'Remove document' }))
    expect(api.removeDocument).toHaveBeenCalledWith('p1', 'd2')
    expect(documents().queryByRole('button', { name: 'Plan.pdf' })).not.toBeInTheDocument()
  })

  it('says when a download fails', async () => {
    const { download, user } = setup(viewer)
    await heading()
    download.mockRejectedValueOnce(new ApiError(404, 'Document not found'))
    await user.click(screen.getByRole('button', { name: 'Plan.pdf' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Document not found')
  })

  it('explains a project that is gone or not theirs', async () => {
    const api = { get: vi.fn().mockRejectedValue(new ApiError(404, 'Project not found')) }
    render(<ProjectPage id="nope" api={api as never} download={vi.fn()} onBack={vi.fn()} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('Project not found')
    expect(screen.getByRole('button', { name: 'All projects' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Try again' })).not.toBeInTheDocument()
  })

  it('can be tried again when loading failed', async () => {
    const api = { get: vi.fn().mockRejectedValue(new ApiError(500, 'Something went wrong')) }
    render(<ProjectPage id="p1" api={api as never} download={vi.fn()} onBack={vi.fn()} />)
    await userEvent.click(await screen.findByRole('button', { name: 'Try again' }))
    expect(api.get).toHaveBeenCalledTimes(2)
  })
})
