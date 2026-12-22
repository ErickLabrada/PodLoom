import { afterEach, describe, expect, it, vi } from 'vitest'
import { createCardsApi, describeActivity, isOverdue, placeCard, type Activity, type CardSummary } from './cards'

const person = { ID: 'dev', Username: 'dev', Names: 'Dev', LastNames: 'Lee', ProfilePictureUrl: '/users/dev/avatar?v=1' }
const summary = {
  ID: 'c1',
  PublicID: 'WEB-1',
  Column: 'in_process',
  Title: 'Login',
  Category: 'Web',
  Type: 'bug',
  Priority: 'high',
  DueDate: '2027-01-31',
  Estimate: 2.5,
  Labels: ['ui'],
  Assignees: [person],
  BlockedBy: { ID: 'c2', PublicID: 'API-1', Title: 'Tokens', Column: 'backlog' },
  CommitCount: 1,
  CommentCount: 2,
  SubtaskCount: 3,
  SubtasksDone: 1,
  ReviewState: 'failed',
}
const detail = {
  ...summary,
  Description: 'Form',
  CreatedBy: person,
  CreatedAt: '2026-12-21T10:00:00Z',
  Commits: [{ ID: 'm1', Url: 'https://x.test/1', CreatedBy: person, CreatedAt: '2026-12-21T10:00:00Z' }],
  Comments: [{ ID: 'n1', Body: 'Hi', Author: person, CreatedAt: '2026-12-21T10:00:00Z', CanDelete: true }],
  Subtasks: [{ ID: 's1', Title: 'Form', Done: true }],
  Documents: [{ ID: 'd1', Kind: 'prototype', Title: 'Figma', Url: 'https://figma.com', IsFile: false, Size: 0 }],
  Activity: [{ Actor: person, Action: 'moved', Field: '', From: 'backlog', To: 'in_process', CreatedAt: '2026-12-21T10:00:00Z' }],
  Reviews: [{ ID: 'r1', State: 'failed', Reviewer: person, Feedback: 'Almost', CreatedAt: '2026-12-21T10:00:00Z' }],
  CanRequestReview: true,
  CanEdit: false,
  CanMove: true,
  CanCommit: true,
  CanComment: true,
}

function setup(data: unknown = detail) {
  const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) => new Response(JSON.stringify({ Success: true, Msg: 'ok', Data: data })))
  vi.stubGlobal('fetch', fetchMock)
  const api = createCardsApi({ getToken: () => 't', renew: async () => null })
  const last = () => {
    const [url, init] = fetchMock.mock.lastCall!
    return { path: new URL(url).pathname, method: init?.method ?? 'GET', body: typeof init?.body === 'string' ? JSON.parse(init.body) : init?.body }
  }
  return { api, last }
}

afterEach(() => vi.unstubAllGlobals())

describe('cards api', () => {
  it('reads the board', async () => {
    const { api, last } = setup({ Cards: [summary], CanEdit: true, CanMove: true })
    const board = await api.list('p1')
    expect(last()).toMatchObject({ path: '/projects/p1/cards', method: 'GET' })
    expect(board).toMatchObject({ canEdit: true, canMove: true })
    expect(board.cards[0]).toMatchObject({ id: 'c1', publicId: 'WEB-1', column: 'in_process', dueDate: '2027-01-31', labels: ['ui'], assignees: [{ username: 'dev' }], blockedBy: { publicId: 'API-1' }, subtasksDone: 1, reviewState: 'failed' })
  })

  it('reads a card', async () => {
    const { api, last } = setup()
    const card = await api.get('p1', 'c1')
    expect(last().path).toBe('/projects/p1/cards/c1')
    expect(card).toMatchObject({
      description: 'Form',
      commits: [{ id: 'm1', url: 'https://x.test/1' }],
      comments: [{ body: 'Hi', canDelete: true }],
      subtasks: [{ title: 'Form', done: true }],
      documents: [{ kind: 'prototype', isFile: false }],
      activity: [{ action: 'moved', to: 'in_process' }],
      canCommit: true,
      reviews: [{ id: 'r1', state: 'failed', reviewer: { username: 'dev' }, feedback: 'Almost' }],
      canRequestReview: true,
    })
  })

  it('sends every change to its own endpoint', async () => {
    const { api, last } = setup()
    const values = { title: 'x', description: '', category: 'Web', type: 'task' as const, priority: 'low' as const, dueDate: '', estimate: 0, labels: ['a'], assigneeIds: ['dev'], blockedById: '' }
    await api.create('p1', values)
    expect(last()).toEqual({ path: '/projects/p1/cards', method: 'POST', body: { Title: 'x', Description: '', Category: 'Web', Type: 'task', Priority: 'low', DueDate: '', Estimate: 0, Labels: ['a'], AssigneeIDs: ['dev'], BlockedByID: '' } })
    await api.update('p1', 'c1', { dueDate: '' })
    expect(last()).toEqual({ path: '/projects/p1/cards/c1', method: 'PATCH', body: { DueDate: '' } })
    await api.move('p1', 'c1', 'qa', 2)
    expect(last()).toEqual({ path: '/projects/p1/cards/c1/position', method: 'PUT', body: { Column: 'qa', Index: 2 } })
    await api.remove('p1', 'c1')
    expect(last()).toMatchObject({ path: '/projects/p1/cards/c1', method: 'DELETE' })
    await api.addCommit('p1', 'c1', 'https://x.test')
    expect(last()).toEqual({ path: '/projects/p1/cards/c1/commits', method: 'POST', body: { Url: 'https://x.test' } })
    await api.removeCommit('p1', 'c1', 'm1')
    expect(last()).toMatchObject({ path: '/projects/p1/cards/c1/commits/m1', method: 'DELETE' })
    await api.addComment('p1', 'c1', 'Hi')
    expect(last()).toEqual({ path: '/projects/p1/cards/c1/comments', method: 'POST', body: { Body: 'Hi' } })
    await api.removeComment('p1', 'c1', 'n1')
    expect(last()).toMatchObject({ path: '/projects/p1/cards/c1/comments/n1', method: 'DELETE' })
    await api.addSubtask('p1', 'c1', 'Form')
    expect(last()).toEqual({ path: '/projects/p1/cards/c1/subtasks', method: 'POST', body: { Title: 'Form' } })
    await api.updateSubtask('p1', 'c1', 's1', { done: true })
    expect(last()).toEqual({ path: '/projects/p1/cards/c1/subtasks/s1', method: 'PATCH', body: { Done: true } })
    await api.removeSubtask('p1', 'c1', 's1')
    expect(last()).toMatchObject({ path: '/projects/p1/cards/c1/subtasks/s1', method: 'DELETE' })
    await api.addLink('p1', 'c1', 'prototype', { title: 'Figma', url: 'https://figma.com' })
    expect(last()).toEqual({ path: '/projects/p1/cards/c1/documents', method: 'POST', body: { Kind: 'prototype', Title: 'Figma', Url: 'https://figma.com' } })
    await api.uploadFile('p1', 'c1', 'architecture', new File(['x'], 'a.md'))
    expect(last()).toMatchObject({ path: '/projects/p1/cards/c1/documents/file', method: 'POST' })
    expect([...(last().body as FormData).keys()]).toEqual(['kind', 'file'])
    await api.removeDocument('p1', 'c1', 'd1')
    expect(last()).toMatchObject({ path: '/projects/p1/cards/c1/documents/d1', method: 'DELETE' })
  })
})

describe('placeCard', () => {
  const cards = [
    { id: 'a', column: 'backlog' },
    { id: 'b', column: 'backlog' },
    { id: 'c', column: 'qa' },
    { id: 'd', column: 'backlog' },
  ] as CardSummary[]
  const order = (list: CardSummary[]) => list.map((c) => `${c.id}:${c.column}`).join(' ')

  it('moves a card inside and across columns', () => {
    expect(order(placeCard(cards, 'd', 'backlog', 0))).toBe('d:backlog a:backlog b:backlog c:qa')
    expect(order(placeCard(cards, 'a', 'backlog', 1))).toBe('b:backlog c:qa a:backlog d:backlog')
    expect(order(placeCard(cards, 'a', 'qa', 9))).toBe('b:backlog c:qa d:backlog a:qa')
    expect(order(placeCard(cards, 'a', 'qa', 0))).toBe('b:backlog a:qa c:qa d:backlog')
  })
})

describe('describeActivity', () => {
  const say = (a: Partial<Activity>) => describeActivity({ action: 'updated', field: '', from: '', to: '', ...a } as Activity)

  it('reads as a sentence after a name', () => {
    expect(say({ action: 'created' })).toBe('created the card')
    expect(say({ action: 'moved', from: 'in_process', to: 'qa' })).toBe('moved the card from In process to QA')
    expect(say({ field: 'description' })).toBe('edited the description')
    expect(say({ field: 'priority', from: 'low', to: 'high' })).toBe('changed the priority from low to high')
    expect(say({ field: 'labels', to: 'ui' })).toBe('set the labels to ui')
    expect(say({ field: 'assignees', from: 'dev' })).toBe('cleared the assignees (dev)')
    expect(say({ action: 'added', field: 'commit', to: 'https://x.test' })).toBe('added the commit https://x.test')
    expect(say({ action: 'removed', field: 'prototype', from: 'Figma' })).toBe('removed the prototype Figma')
    expect(say({ action: 'requested', field: 'review', to: 'dev' })).toBe('requested a review from dev')
    expect(say({ action: 'passed', field: 'review' })).toBe('passed the review')
    expect(say({ action: 'failed', field: 'review' })).toBe('asked for changes in the review')
    expect(say({ action: 'completed', field: 'subtask', to: 'Form' })).toBe('completed the subtask Form')
  })
})

it('knows which cards are overdue', () => {
  const now = new Date(2027, 0, 31, 23)
  expect(isOverdue({ dueDate: '2027-01-31', column: 'backlog' }, now)).toBe(false)
  expect(isOverdue({ dueDate: '2027-01-30', column: 'qa' }, now)).toBe(true)
  expect(isOverdue({ dueDate: '2027-01-30', column: 'approved' }, now)).toBe(false)
  expect(isOverdue({ dueDate: '', column: 'backlog' }, now)).toBe(false)
})
