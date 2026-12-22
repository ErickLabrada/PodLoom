import { afterEach, describe, expect, it, vi } from 'vitest'
import { createReviewsApi } from './reviews'

const person = { ID: 'dev', Username: 'dev', Names: 'Dev', LastNames: 'Lee', ProfilePictureUrl: '' }
const summary = {
  ID: 'r1',
  ProjectID: 'p1',
  ProjectTitle: 'Apollo',
  Card: { ID: 'c1', PublicID: 'WEB-1', Title: 'Login', Column: 'in_process' },
  Reviewer: person,
  RequestedBy: { ...person, ID: 'pm' },
  Status: 'in_progress',
  Result: '',
  QuestionCount: 2,
  AnsweredCount: 1,
  CreatedAt: '2026-12-21T10:00:00Z',
  CompletedAt: null,
}
const detail = {
  ...summary,
  Feedback: 'Nice',
  Sections: [{ Title: 'Tests', Questions: [{ ID: 'q1', Text: 'Covered?', Answer: 'comply', Feedback: '' }] }],
  CanReview: true,
}

function setup(data: unknown = detail) {
  const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) => new Response(JSON.stringify({ Success: true, Msg: 'ok', Data: data })))
  vi.stubGlobal('fetch', fetchMock)
  const api = createReviewsApi({ getToken: () => 't', renew: async () => null })
  const last = () => {
    const [url, init] = fetchMock.mock.lastCall!
    return { path: new URL(url).pathname, method: init?.method ?? 'GET', body: init?.body && JSON.parse(init.body as string) }
  }
  return { api, last }
}

afterEach(() => vi.unstubAllGlobals())

describe('reviews api', () => {
  it('lists the reviews assigned to you', async () => {
    const { api, last } = setup([summary])
    const [review] = await api.list()
    expect(last()).toMatchObject({ path: '/reviews', method: 'GET' })
    expect(review).toMatchObject({ id: 'r1', projectTitle: 'Apollo', card: { id: 'c1', publicId: 'WEB-1', column: 'in_process' }, reviewer: { id: 'dev' }, requestedBy: { id: 'pm' }, status: 'in_progress', result: '', questionCount: 2, answeredCount: 1, completedAt: '' })
    expect(await setup(null).api.list()).toEqual([])
  })

  it('requests, reads, answers and finishes a review', async () => {
    const { api, last } = setup()
    await api.request('p1', 'c1')
    expect(last()).toEqual({ path: '/reviews', method: 'POST', body: { ProjectID: 'p1', CardID: 'c1' } })
    expect(await api.get('r1')).toMatchObject({ feedback: 'Nice', canReview: true, sections: [{ title: 'Tests', questions: [{ id: 'q1', text: 'Covered?', answer: 'comply', feedback: '' }] }] })
    expect(last().path).toBe('/reviews/r1')
    await api.answer('r1', 'q1', 'not_comply', 'No tests')
    expect(last()).toEqual({ path: '/reviews/r1/questions/q1', method: 'PUT', body: { Answer: 'not_comply', Feedback: 'No tests' } })
    await api.finish('r1', 'Done')
    expect(last()).toEqual({ path: '/reviews/r1/finish', method: 'POST', body: { Feedback: 'Done' } })
  })
})
