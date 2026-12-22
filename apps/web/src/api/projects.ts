import { createRequester, type ApiClient } from './request'

export const MAX_DOCUMENT_BYTES = 20 * 1024 * 1024
export const DOCUMENT_EXTENSIONS = ['.pdf', '.png', '.jpg', '.jpeg', '.webp', '.docx', '.md', '.markdown']

// canManage: may be chosen as a project manager.
export type Person = { id: string; username: string; names: string; lastNames: string; profilePictureUrl: string; canManage: boolean }

// A link opens url; a file is downloaded from url through the API.
export type ProjectDocument = { id: string; title: string; url: string; isFile: boolean; size: number }

// canEdit and canAdmin say what the signed-in user may do with it.
export type Project = {
  id: string
  title: string
  description: string
  manager: Person
  members: Person[]
  documents: ProjectDocument[]
  canEdit: boolean
  canAdmin: boolean
}

export type ProjectDetails = { title: string; description: string }
// Without a managerId, whoever creates the project manages it.
export type NewProject = ProjectDetails & { memberIds: string[]; managerId?: string }

type PersonData = { ID: string; Username: string; Names: string; LastNames: string; ProfilePictureUrl: string; CanManage: boolean }
type DocumentData = { ID: string; Title: string; Url: string; IsFile: boolean; Size: number }
type ProjectData = {
  ID: string
  Title: string
  Description: string
  Manager: PersonData
  Members: PersonData[] | null
  Documents: DocumentData[] | null
  CanEdit: boolean
  CanAdmin: boolean
}

const toPerson = (p: PersonData): Person => ({
  id: p.ID,
  username: p.Username,
  names: p.Names,
  lastNames: p.LastNames,
  profilePictureUrl: p.ProfilePictureUrl ?? '',
  canManage: p.CanManage,
})

const toProject = (p: ProjectData): Project => ({
  id: p.ID,
  title: p.Title,
  description: p.Description ?? '',
  manager: toPerson(p.Manager),
  members: (p.Members ?? []).map(toPerson),
  documents: (p.Documents ?? []).map((d) => ({ id: d.ID, title: d.Title, url: d.Url, isFile: d.IsFile, size: d.Size })),
  canEdit: p.CanEdit,
  canAdmin: p.CanAdmin,
})

export const personName = (p: Pick<Person, 'names' | 'lastNames' | 'username'>) => `${p.names} ${p.lastNames}`.trim() || p.username

export function validateDocument(file: File): string | null {
  const name = file.name.toLowerCase()
  if (!DOCUMENT_EXTENSIONS.some((ext) => name.endsWith(ext))) return 'Choose a PDF, PNG, JPEG, WebP, DOCX or Markdown file.'
  if (file.size === 0) return 'This file is empty.'
  if (file.size > MAX_DOCUMENT_BYTES) return 'Choose a file of 20 MB or less.'
  return null
}

export function createProjectsApi(client: ApiClient) {
  const { send, data, json } = createRequester(client)
  const path = (id: string) => `/projects/${encodeURIComponent(id)}`
  const project = async (url: string, init?: RequestInit) => toProject(await data<ProjectData>(url, init))

  return {
    async list(): Promise<Project[]> {
      return ((await data<ProjectData[] | null>('/projects')) ?? []).map(toProject)
    },

    // Everyone who can be chosen as a manager or member.
    async people(): Promise<Person[]> {
      return ((await data<PersonData[] | null>('/projects/people')) ?? []).map(toPerson)
    },

    get: (id: string) => project(path(id)),

    create: (p: NewProject) => project('/projects', json('POST', { Title: p.title, Description: p.description, MemberIDs: p.memberIds, ManagerID: p.managerId })),

    update: (id: string, d: ProjectDetails) => project(path(id), json('PATCH', { Title: d.title, Description: d.description })),

    setMembers: (id: string, memberIds: string[]) => project(`${path(id)}/members`, json('PUT', { MemberIDs: memberIds })),

    setManager: (id: string, managerId: string) => project(`${path(id)}/manager`, json('PUT', { ManagerID: managerId })),

    async remove(id: string): Promise<void> {
      await send(path(id), { method: 'DELETE' })
    },

    addLink: (id: string, link: { title: string; url: string }) => project(`${path(id)}/documents`, json('POST', { Title: link.title, Url: link.url })),

    uploadFile(id: string, file: File): Promise<Project> {
      const form = new FormData()
      form.append('file', file)
      return project(`${path(id)}/documents/file`, { method: 'POST', body: form })
    },

    removeDocument: (id: string, documentId: string) => project(`${path(id)}/documents/${encodeURIComponent(documentId)}`, { method: 'DELETE' }),
  }
}

export type ProjectsApi = ReturnType<typeof createProjectsApi>
