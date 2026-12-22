import type { Person, ProjectDocument } from './projects'
import { createRequester, type ApiClient } from './request'

export const COLUMNS = [
  { id: 'backlog', name: 'Backlog' },
  { id: 'in_process', name: 'In process' },
  { id: 'done', name: 'Done' },
  { id: 'qa', name: 'QA' },
  { id: 'approved', name: 'Approved' },
] as const
export const TYPES = { task: 'Task', feature: 'Feature', bug: 'Bug' } as const
export const PRIORITIES = { low: 'Low', medium: 'Medium', high: 'High', urgent: 'Urgent' } as const

export type ColumnId = (typeof COLUMNS)[number]['id']
export type CardType = keyof typeof TYPES
export type Priority = keyof typeof PRIORITIES
export type DocumentKind = 'architecture' | 'prototype'

export type CardPerson = Omit<Person, 'canManage'>
export type CardRef = { id: string; publicId: string; title: string; column: ColumnId }
export type Commit = { id: string; url: string; createdBy: CardPerson; createdAt: string }
export type Comment = { id: string; body: string; author: CardPerson; createdAt: string; canDelete: boolean }
export type Subtask = { id: string; title: string; done: boolean }
export type CardDocument = ProjectDocument & { kind: DocumentKind }
// How far the latest review of a card is; empty without one.
export type ReviewState = '' | 'pending' | 'in_progress' | 'passed' | 'failed'
export type CardReview = { id: string; state: ReviewState; reviewer: CardPerson; feedback: string; createdAt: string }
export type Activity = { actor: CardPerson; action: string; field: string; from: string; to: string; createdAt: string }

// What the board shows. dueDate is YYYY-MM-DD or empty; estimate is in hours,
// 0 when there is none.
export type CardSummary = {
  id: string
  publicId: string
  column: ColumnId
  title: string
  category: string
  type: CardType
  priority: Priority
  dueDate: string
  estimate: number
  labels: string[]
  assignees: CardPerson[]
  blockedBy: CardRef | null
  commitCount: number
  commentCount: number
  subtaskCount: number
  subtasksDone: number
  reviewState: ReviewState
}

// The can fields say what the signed-in user may do with it.
export type Card = CardSummary & {
  description: string
  createdBy: CardPerson
  createdAt: string
  commits: Commit[]
  comments: Comment[]
  subtasks: Subtask[]
  documents: CardDocument[]
  activity: Activity[]
  // Newest first.
  reviews: CardReview[]
  canEdit: boolean
  canMove: boolean
  canCommit: boolean
  canComment: boolean
  canRequestReview: boolean
}

export type BoardData = { cards: CardSummary[]; canEdit: boolean; canMove: boolean }

export type CardValues = {
  title: string
  description: string
  category: string
  type: CardType
  priority: Priority
  dueDate: string
  estimate: number
  labels: string[]
  assigneeIds: string[]
  blockedById: string
}

export type PersonData = { ID: string; Username: string; Names: string; LastNames: string; ProfilePictureUrl: string }
type SummaryData = {
  ID: string
  PublicID: string
  Column: ColumnId
  Title: string
  Category: string
  Type: CardType
  Priority: Priority
  DueDate: string
  Estimate: number
  Labels: string[] | null
  Assignees: PersonData[] | null
  BlockedBy: { ID: string; PublicID: string; Title: string; Column: ColumnId } | null
  CommitCount: number
  CommentCount: number
  SubtaskCount: number
  SubtasksDone: number
  ReviewState: ReviewState
}
type DetailData = SummaryData & {
  Description: string
  CreatedBy: PersonData
  CreatedAt: string
  Commits: { ID: string; Url: string; CreatedBy: PersonData; CreatedAt: string }[] | null
  Comments: { ID: string; Body: string; Author: PersonData; CreatedAt: string; CanDelete: boolean }[] | null
  Subtasks: { ID: string; Title: string; Done: boolean }[] | null
  Documents: { ID: string; Kind: DocumentKind; Title: string; Url: string; IsFile: boolean; Size: number }[] | null
  Activity: { Actor: PersonData; Action: string; Field: string; From: string; To: string; CreatedAt: string }[] | null
  Reviews: { ID: string; State: ReviewState; Reviewer: PersonData; Feedback: string; CreatedAt: string }[] | null
  CanEdit: boolean
  CanMove: boolean
  CanCommit: boolean
  CanComment: boolean
  CanRequestReview: boolean
}

export const toPerson = (p: PersonData): CardPerson => ({ id: p.ID, username: p.Username, names: p.Names, lastNames: p.LastNames, profilePictureUrl: p.ProfilePictureUrl ?? '' })

const toSummary = (c: SummaryData): CardSummary => ({
  id: c.ID,
  publicId: c.PublicID,
  column: c.Column,
  title: c.Title,
  category: c.Category,
  type: c.Type,
  priority: c.Priority,
  dueDate: c.DueDate ?? '',
  estimate: c.Estimate ?? 0,
  labels: c.Labels ?? [],
  assignees: (c.Assignees ?? []).map(toPerson),
  blockedBy: c.BlockedBy && { id: c.BlockedBy.ID, publicId: c.BlockedBy.PublicID, title: c.BlockedBy.Title, column: c.BlockedBy.Column },
  commitCount: c.CommitCount ?? 0,
  commentCount: c.CommentCount ?? 0,
  subtaskCount: c.SubtaskCount ?? 0,
  subtasksDone: c.SubtasksDone ?? 0,
  reviewState: c.ReviewState ?? '',
})

const toCard = (c: DetailData): Card => ({
  ...toSummary(c),
  description: c.Description ?? '',
  createdBy: toPerson(c.CreatedBy),
  createdAt: c.CreatedAt,
  commits: (c.Commits ?? []).map((x) => ({ id: x.ID, url: x.Url, createdBy: toPerson(x.CreatedBy), createdAt: x.CreatedAt })),
  comments: (c.Comments ?? []).map((x) => ({ id: x.ID, body: x.Body, author: toPerson(x.Author), createdAt: x.CreatedAt, canDelete: x.CanDelete })),
  subtasks: (c.Subtasks ?? []).map((x) => ({ id: x.ID, title: x.Title, done: x.Done })),
  documents: (c.Documents ?? []).map((x) => ({ id: x.ID, kind: x.Kind, title: x.Title, url: x.Url, isFile: x.IsFile, size: x.Size })),
  activity: (c.Activity ?? []).map((x) => ({ actor: toPerson(x.Actor), action: x.Action, field: x.Field, from: x.From, to: x.To, createdAt: x.CreatedAt })),
  reviews: (c.Reviews ?? []).map((x) => ({ id: x.ID, state: x.State, reviewer: toPerson(x.Reviewer), feedback: x.Feedback, createdAt: x.CreatedAt })),
  canEdit: c.CanEdit,
  canMove: c.CanMove,
  canCommit: c.CanCommit,
  canComment: c.CanComment,
  canRequestReview: c.CanRequestReview,
})

// Missing values are left out of the JSON, so they stay as they are.
const fromValues = (v: Partial<CardValues>) => ({
  Title: v.title,
  Description: v.description,
  Category: v.category,
  Type: v.type,
  Priority: v.priority,
  DueDate: v.dueDate,
  Estimate: v.estimate,
  Labels: v.labels,
  AssigneeIDs: v.assigneeIds,
  BlockedByID: v.blockedById,
})

export const columnName = (id: string) => COLUMNS.find((c) => c.id === id)?.name ?? id

// The board after moving a card to a place among the other cards of a column.
export function placeCard<T extends Pick<CardSummary, 'id' | 'column'>>(cards: T[], id: string, column: ColumnId, index: number): T[] {
  const card = cards.find((c) => c.id === id)
  if (!card) return cards
  const others = cards.filter((c) => c.id !== id)
  const next = others.filter((c) => c.column === column)[index]
  others.splice(next ? others.indexOf(next) : others.length, 0, { ...card, column })
  return others
}

// Due days are whole local days: a card is late once its day has passed.
export function isOverdue(card: Pick<CardSummary, 'dueDate' | 'column'>, now = new Date()): boolean {
  if (!card.dueDate || card.column === 'approved') return false
  const two = (n: number) => String(n).padStart(2, '0')
  return card.dueDate < `${now.getFullYear()}-${two(now.getMonth() + 1)}-${two(now.getDate())}`
}

// Reads after the person's name: "moved the card from Backlog to QA".
export function describeActivity({ action, field, from, to }: Activity): string {
  if (!field) {
    if (action === 'moved') return `moved the card from ${columnName(from)} to ${columnName(to)}`
    return `${action} the card`
  }
  if (field === 'review') return action === 'requested' ? `requested a review from ${to}` : action === 'passed' ? 'passed the review' : 'asked for changes in the review'
  if (action !== 'updated') return `${action} the ${field} ${to || from}`
  const name = field === 'blocked by' ? 'blocking card' : field
  if (from && to) return `changed the ${name} from ${from} to ${to}`
  if (to) return `set the ${name} to ${to}`
  if (from) return `cleared the ${name} (${from})`
  return `edited the ${name}`
}

export function createCardsApi(client: ApiClient) {
  const { send, data, json } = createRequester(client)
  const board = (projectId: string) => `/projects/${encodeURIComponent(projectId)}/cards`
  const path = (projectId: string, id: string, ...rest: string[]) => [board(projectId), ...[id, ...rest].map(encodeURIComponent)].join('/')
  const card = async (url: string, init?: RequestInit) => toCard(await data<DetailData>(url, init))
  const remove = { method: 'DELETE' }

  return {
    async list(projectId: string): Promise<BoardData> {
      const b = await data<{ Cards: SummaryData[] | null; CanEdit: boolean; CanMove: boolean }>(board(projectId))
      return { cards: (b.Cards ?? []).map(toSummary), canEdit: b.CanEdit, canMove: b.CanMove }
    },

    get: (projectId: string, id: string) => card(path(projectId, id)),

    create: (projectId: string, values: CardValues) => card(board(projectId), json('POST', fromValues(values))),

    update: (projectId: string, id: string, values: Partial<CardValues>) => card(path(projectId, id), json('PATCH', fromValues(values))),

    async remove(projectId: string, id: string): Promise<void> {
      await send(path(projectId, id), remove)
    },

    move: (projectId: string, id: string, column: ColumnId, index: number) => card(path(projectId, id, 'position'), json('PUT', { Column: column, Index: index })),

    addCommit: (projectId: string, id: string, url: string) => card(path(projectId, id, 'commits'), json('POST', { Url: url })),
    removeCommit: (projectId: string, id: string, commitId: string) => card(path(projectId, id, 'commits', commitId), remove),

    addComment: (projectId: string, id: string, body: string) => card(path(projectId, id, 'comments'), json('POST', { Body: body })),
    removeComment: (projectId: string, id: string, commentId: string) => card(path(projectId, id, 'comments', commentId), remove),

    addSubtask: (projectId: string, id: string, title: string) => card(path(projectId, id, 'subtasks'), json('POST', { Title: title })),
    updateSubtask: (projectId: string, id: string, subtaskId: string, values: { title?: string; done?: boolean }) =>
      card(path(projectId, id, 'subtasks', subtaskId), json('PATCH', { Title: values.title, Done: values.done })),
    removeSubtask: (projectId: string, id: string, subtaskId: string) => card(path(projectId, id, 'subtasks', subtaskId), remove),

    addLink: (projectId: string, id: string, kind: DocumentKind, link: { title: string; url: string }) =>
      card(path(projectId, id, 'documents'), json('POST', { Kind: kind, Title: link.title, Url: link.url })),
    uploadFile(projectId: string, id: string, kind: DocumentKind, file: File): Promise<Card> {
      const form = new FormData()
      form.append('kind', kind)
      form.append('file', file)
      return card(path(projectId, id, 'documents', 'file'), { method: 'POST', body: form })
    },
    removeDocument: (projectId: string, id: string, documentId: string) => card(path(projectId, id, 'documents', documentId), remove),
  }
}

export type CardsApi = ReturnType<typeof createCardsApi>
