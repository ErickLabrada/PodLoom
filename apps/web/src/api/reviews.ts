import { toPerson, type CardPerson, type CardRef, type ColumnId, type PersonData } from './cards'
import { createRequester, type ApiClient } from './request'

export const ANSWERS = { comply: 'Complies', not_comply: "Doesn't comply", not_applicable: "Doesn't apply" } as const

// Empty until the question is answered.
export type Answer = keyof typeof ANSWERS | ''
export type Question = { id: string; text: string; answer: Answer; feedback: string }

// result is empty until the review is done.
export type ReviewSummary = {
  id: string
  projectId: string
  projectTitle: string
  card: CardRef
  reviewer: CardPerson
  requestedBy: CardPerson
  status: 'pending' | 'in_progress' | 'done'
  result: '' | 'passed' | 'failed'
  questionCount: number
  answeredCount: number
  createdAt: string
  completedAt: string
}

export type Review = ReviewSummary & {
  feedback: string
  sections: { title: string; questions: Question[] }[]
  canReview: boolean
}

type SummaryData = {
  ID: string
  ProjectID: string
  ProjectTitle: string
  Card: { ID: string; PublicID: string; Title: string; Column: ColumnId }
  Reviewer: PersonData
  RequestedBy: PersonData
  Status: ReviewSummary['status']
  Result: ReviewSummary['result']
  QuestionCount: number
  AnsweredCount: number
  CreatedAt: string
  CompletedAt: string | null
}
type DetailData = SummaryData & {
  Feedback: string
  Sections: { Title: string; Questions: { ID: string; Text: string; Answer: Answer; Feedback: string }[] }[] | null
  CanReview: boolean
}

const toSummary = (r: SummaryData): ReviewSummary => ({
  id: r.ID,
  projectId: r.ProjectID,
  projectTitle: r.ProjectTitle,
  card: { id: r.Card.ID, publicId: r.Card.PublicID, title: r.Card.Title, column: r.Card.Column },
  reviewer: toPerson(r.Reviewer),
  requestedBy: toPerson(r.RequestedBy),
  status: r.Status,
  result: r.Result,
  questionCount: r.QuestionCount,
  answeredCount: r.AnsweredCount,
  createdAt: r.CreatedAt,
  completedAt: r.CompletedAt ?? '',
})

const toReview = (r: DetailData): Review => ({
  ...toSummary(r),
  feedback: r.Feedback,
  sections: (r.Sections ?? []).map((s) => ({ title: s.Title, questions: s.Questions.map((q) => ({ id: q.ID, text: q.Text, answer: q.Answer, feedback: q.Feedback })) })),
  canReview: r.CanReview,
})

export function createReviewsApi(client: ApiClient) {
  const { data, json } = createRequester(client)
  const path = (id: string, ...rest: string[]) => ['/reviews', ...[id, ...rest].map(encodeURIComponent)].join('/')
  const review = async (url: string, init?: RequestInit) => toReview(await data<DetailData>(url, init))

  return {
    // The ones assigned to you: open first, then finished.
    list: async () => ((await data<SummaryData[] | null>('/reviews')) ?? []).map(toSummary),
    get: (id: string) => review(path(id)),
    request: (projectId: string, cardId: string) => review('/reviews', json('POST', { ProjectID: projectId, CardID: cardId })),
    answer: (id: string, questionId: string, answer: Answer, feedback: string) => review(path(id, 'questions', questionId), json('PUT', { Answer: answer, Feedback: feedback })),
    // Passing moves the card to Done.
    finish: (id: string, feedback: string) => review(path(id, 'finish'), json('POST', { Feedback: feedback })),
  }
}

export type ReviewsApi = ReturnType<typeof createReviewsApi>
