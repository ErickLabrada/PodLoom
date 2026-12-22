import { describe, expect, it, vi } from 'vitest'
import { API_URL } from './auth'
import { createProjectsApi, MAX_DOCUMENT_BYTES, validateDocument } from './projects'

const personData = { ID: 'u-pm', Username: 'pm', Names: 'Pat', LastNames: 'Moss', ProfilePictureUrl: '/users/u-pm/avatar?v=a', CanManage: true }
const projectData = {
  ID: 'p1',
  Title: 'Apollo',
  Description: 'Moon',
  Manager: personData,
  Members: null,
  Documents: [{ ID: 'd1', Title: 'Plan.pdf', Url: '/projects/p1/documents/d1/file', IsFile: true, Size: 2048, CreatedAt: '2026-12-21T00:00:00Z' }],
  CanEdit: true,
  CanAdmin: false,
  CreatedAt: '2026-12-21T00:00:00Z',
}
const pm = { id: 'u-pm', username: 'pm', names: 'Pat', lastNames: 'Moss', profilePictureUrl: '/users/u-pm/avatar?v=a', canManage: true }
const apollo = {
  id: 'p1',
  title: 'Apollo',
  description: 'Moon',
  manager: pm,
  members: [],
  documents: [{ id: 'd1', title: 'Plan.pdf', url: '/projects/p1/documents/d1/file', isFile: true, size: 2048 }],
  canEdit: true,
  canAdmin: false,
}

function setup(data: unknown) {
  const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) => new Response(JSON.stringify({ Success: true, Msg: 'ok', Data: data }), { status: 200 }))
  vi.stubGlobal('fetch', fetchMock)
  const api = createProjectsApi({ getToken: () => 'token', renew: async () => null })
  const request = () => {
    const [url, init] = fetchMock.mock.calls.at(-1)!
    return { path: url.replace(API_URL, ''), method: init?.method ?? 'GET', body: typeof init?.body === 'string' ? JSON.parse(init.body) : init?.body }
  }
  return { api, request }
}

describe('projects api', () => {
  it('reads projects and people', async () => {
    let t = setup([projectData])
    expect(await t.api.list()).toEqual([apollo])
    expect(t.request()).toMatchObject({ path: '/projects', method: 'GET' })

    t = setup(projectData)
    expect(await t.api.get('p1')).toEqual(apollo)
    expect(t.request().path).toBe('/projects/p1')

    t = setup([personData])
    expect(await t.api.people()).toEqual([pm])
    expect(t.request().path).toBe('/projects/people')
  })

  it('sends each change to its own endpoint', async () => {
    const { api, request } = setup(projectData)

    expect(await api.create({ title: 'Apollo', description: 'Moon', memberIds: ['u1'] })).toEqual(apollo)
    expect(request()).toEqual({ path: '/projects', method: 'POST', body: { Title: 'Apollo', Description: 'Moon', MemberIDs: ['u1'] } })
    await api.create({ title: 'Apollo', description: '', memberIds: [], managerId: 'u-pm' })
    expect(request().body).toMatchObject({ ManagerID: 'u-pm' })

    await api.update('p1', { title: 'A', description: 'B' })
    expect(request()).toEqual({ path: '/projects/p1', method: 'PATCH', body: { Title: 'A', Description: 'B' } })
    await api.setMembers('p1', ['u1'])
    expect(request()).toEqual({ path: '/projects/p1/members', method: 'PUT', body: { MemberIDs: ['u1'] } })
    await api.setManager('p1', 'u2')
    expect(request()).toEqual({ path: '/projects/p1/manager', method: 'PUT', body: { ManagerID: 'u2' } })
    await api.addLink('p1', { title: 'T', url: 'https://x.test' })
    expect(request()).toEqual({ path: '/projects/p1/documents', method: 'POST', body: { Title: 'T', Url: 'https://x.test' } })
    await api.removeDocument('p1', 'd1')
    expect(request()).toMatchObject({ path: '/projects/p1/documents/d1', method: 'DELETE' })
    await api.remove('p1')
    expect(request()).toMatchObject({ path: '/projects/p1', method: 'DELETE' })
  })

  it('uploads a file as a form', async () => {
    const { api, request } = setup(projectData)
    const file = new File(['# hi'], 'a.md')
    await api.uploadFile('p1', file)

    expect(request()).toMatchObject({ path: '/projects/p1/documents/file', method: 'POST' })
    expect((request().body as FormData).get('file')).toBeInstanceOf(File)
  })
})

describe('validateDocument', () => {
  it('accepts the allowed types by extension', () => {
    for (const name of ['a.pdf', 'a.PNG', 'a.jpg', 'a.jpeg', 'a.webp', 'a.docx', 'a.md']) expect(validateDocument(new File(['x'], name))).toBeNull()
  })

  it('rejects other types, empty files and big files', () => {
    expect(validateDocument(new File(['x'], 'a.exe'))).toMatch(/PDF/)
    expect(validateDocument(new File([], 'a.pdf'))).toMatch(/empty/)
    const big = new File(['x'], 'a.pdf')
    Object.defineProperty(big, 'size', { value: MAX_DOCUMENT_BYTES + 1 })
    expect(validateDocument(big)).toMatch(/20 MB/)
  })
})
