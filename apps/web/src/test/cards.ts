import { vi } from 'vitest'
import { placeCard, type Card, type CardPerson, type CardsApi, type CardSummary, type ColumnId } from '../api/cards'
import type { Project } from '../api/projects'

// Sample cards and an in-memory cards API for component tests.
export const person = (id: string): CardPerson => ({ id, username: id, names: id.toUpperCase(), lastNames: 'Lee', profilePictureUrl: '' })

export const project: Project = {
  id: 'p1',
  title: 'Apollo',
  description: '',
  manager: { ...person('pm'), canManage: true },
  members: [{ ...person('dev'), canManage: false }],
  documents: [],
  canEdit: true,
  canAdmin: false,
}

export function makeCard(id: string, title: string, over: Partial<Card> = {}): Card {
  return {
    id,
    publicId: `WEB-${id.slice(1)}`,
    column: 'backlog',
    title,
    category: 'Web',
    type: 'task',
    priority: 'medium',
    dueDate: '',
    estimate: 0,
    labels: [],
    assignees: [],
    blockedBy: null,
    commitCount: 0,
    commentCount: 0,
    subtaskCount: 0,
    subtasksDone: 0,
    reviewState: '',
    description: '',
    createdBy: person('pm'),
    createdAt: '2026-12-21T10:00:00Z',
    commits: [],
    comments: [],
    subtasks: [],
    documents: [],
    activity: [],
    reviews: [],
    canEdit: true,
    canMove: true,
    canCommit: true,
    canComment: true,
    canRequestReview: false,
    ...over,
  }
}

export function fakeCardsApi(cards: Card[], can: { canEdit?: boolean; canMove?: boolean } = {}) {
  let all = cards
  const get = (id: string) => all.find((c) => c.id === id)!
  const change = (id: string, over: Partial<Card>) => {
    all = all.map((c) => (c.id === id ? { ...c, ...over } : c))
    return get(id)
  }
  const at = '2026-12-21T10:00:00Z'
  const api = {
    list: vi.fn(async () => ({ cards: all as CardSummary[], canEdit: true, canMove: true, ...can })),
    get: vi.fn(async (_p: string, id: string) => get(id)),
    create: vi.fn(async (_p: string, v: { title: string }) => {
      const card = makeCard(`c${all.length + 1}`, v.title)
      all = [...all, card]
      return card
    }),
    update: vi.fn(async (_p: string, id: string, v: object) => change(id, v)),
    remove: vi.fn(async (_p: string, id: string) => {
      all = all.filter((c) => c.id !== id)
    }),
    move: vi.fn(async (_p: string, id: string, column: ColumnId, index: number) => {
      all = placeCard(all, id, column, index)
      return get(id)
    }),
    addCommit: vi.fn(async (_p: string, id: string, url: string) => change(id, { commits: [...get(id).commits, { id: 'new', url, createdBy: person('dev'), createdAt: at }] })),
    removeCommit: vi.fn(async (_p: string, id: string, x: string) => change(id, { commits: get(id).commits.filter((c) => c.id !== x) })),
    addComment: vi.fn(async (_p: string, id: string, body: string) => change(id, { comments: [...get(id).comments, { id: 'new', body, author: person('dev'), createdAt: at, canDelete: true }] })),
    removeComment: vi.fn(async (_p: string, id: string, x: string) => change(id, { comments: get(id).comments.filter((c) => c.id !== x) })),
    addSubtask: vi.fn(async (_p: string, id: string, title: string) => change(id, { subtasks: [...get(id).subtasks, { id: 'new', title, done: false }] })),
    updateSubtask: vi.fn(async (_p: string, id: string, x: string, v: { done?: boolean }) => change(id, { subtasks: get(id).subtasks.map((s) => (s.id === x ? { ...s, ...v } : s)) })),
    removeSubtask: vi.fn(async (_p: string, id: string, x: string) => change(id, { subtasks: get(id).subtasks.filter((s) => s.id !== x) })),
    addLink: vi.fn(async (_p: string, id: string, kind: 'architecture' | 'prototype', l: { title: string; url: string }) => change(id, { documents: [...get(id).documents, { id: 'new', kind, ...l, isFile: false, size: 0 }] })),
    uploadFile: vi.fn(async (_p: string, id: string) => get(id)),
    removeDocument: vi.fn(async (_p: string, id: string, x: string) => change(id, { documents: get(id).documents.filter((d) => d.id !== x) })),
  }
  return api satisfies CardsApi
}
