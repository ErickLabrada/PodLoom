import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Card } from '../api/cards'
import type { Answer, Review } from '../api/reviews'
import { ApiError } from '../api/request'
import { makeCard, person } from '../test/cards'
import { makeReview } from '../test/reviews'
import ReviewPage from './ReviewPage'

const answered = (...answers: Answer[]) => {
  const review = makeReview({ status: 'in_progress', answeredCount: answers.filter(Boolean).length })
  let i = 0
  return { ...review, sections: review.sections.map((s) => ({ ...s, questions: s.questions.map((q) => ({ ...q, answer: answers[i++] ?? '' })) })) }
}

async function setup(review: Review = makeReview(), card: Partial<Card> | ApiError = {}) {
  const api = {
    get: vi.fn().mockResolvedValue(review),
    answer: vi.fn().mockResolvedValue(review),
    finish: vi.fn(async (_id: string, feedback: string): Promise<Review> => {
      const failed = review.sections.some((s) => s.questions.some((q) => q.answer === 'not_comply'))
      return { ...review, status: 'done', result: failed ? 'failed' : 'passed', feedback, canReview: false }
    }),
  }
  const getCard = vi.fn(async () => {
    if (card instanceof ApiError) throw card
    return makeCard('c1', 'Login', { description: 'Email and password', commits: [{ id: 'm1', url: 'https://x.test/1', createdBy: person('pm'), createdAt: '2026-12-21T10:00:00Z' }], ...card })
  })
  const onBack = vi.fn()
  const download = vi.fn().mockResolvedValue(undefined)
  render(<ReviewPage id="r1" api={api} getCard={getCard} download={download} onBack={onBack} />)
  await screen.findByRole('heading', { level: 2, name: /Login/ })
  return { api, getCard, download, onBack, user: userEvent.setup() }
}

const question = (name: RegExp) => within(screen.getByRole('group', { name }))
const finish = () => screen.getByRole('button', { name: 'Finish review' })

describe('ReviewPage', () => {
  it('shows what to review and the questions by section', async () => {
    const { getCard, onBack, user } = await setup()
    const card = screen.getByRole('region', { name: /WEB-1/ })
    const headings = screen.getAllByRole('heading', { level: 3 }).filter((h) => !card.contains(h))
    expect(headings.map((h) => h.textContent)).toEqual(['Requirements', 'Tests', 'Overall feedback'])
    expect(question(/does what the card asks/).getAllByRole('radio')).toHaveLength(3)
    expect(screen.getByText('0 of 3 answered')).toBeInTheDocument()
    expect(screen.getByRole('progressbar', { name: 'Answered' })).toHaveAttribute('value', '0')
    expect(getCard).toHaveBeenCalledWith('p1', 'c1')
    expect(await screen.findByRole('link', { name: /x\.test\/1/ })).toHaveAttribute('href', 'https://x.test/1')

    await user.click(screen.getByRole('button', { name: 'All reviews' }))
    expect(onBack).toHaveBeenCalled()
  })

  it('shows the card beside the review, with only what the review needs', async () => {
    const { getCard, download, user } = await setup(answered('comply'), {
      documents: [
        { id: 'd1', kind: 'architecture', title: 'Auth flow', url: 'https://docs.test/auth', isFile: false, size: 0 },
        { id: 'd2', kind: 'prototype', title: 'login.pdf', url: '/files/d2', isFile: true, size: 2048 },
      ],
    })
    const panel = within(screen.getByRole('region', { name: /WEB-1.*Login/ }))
    expect(await panel.findByText('Email and password')).toBeInTheDocument()
    expect(panel.getByRole('link', { name: /Auth flow/ })).toHaveAttribute('href', 'https://docs.test/auth')
    expect(within(panel.getByRole('list', { name: 'Commits' })).getByRole('link')).toHaveAttribute('href', 'https://x.test/1')
    await user.click(panel.getByRole('button', { name: 'login.pdf' }))
    expect(download).toHaveBeenCalledWith('/files/d2', 'login.pdf')
    // To read, even for people who can edit the card on the board.
    expect(panel.queryByRole('button', { name: /Remove|Add|Edit/ })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Hide card' }))
    expect(screen.queryByRole('region', { name: /WEB-1/ })).not.toBeInTheDocument()
    const open = screen.getByRole('button', { name: 'Open card' })
    expect(open).toHaveAttribute('aria-expanded', 'false')
    await user.click(open)
    expect(screen.getByRole('region', { name: /WEB-1.*Login/ })).toHaveTextContent('Email and password')
    expect(getCard).toHaveBeenCalledTimes(1)
  })

  it('says what the card is missing', async () => {
    await setup({ ...answered('comply', 'comply', 'comply'), status: 'done', result: 'passed', canReview: false }, { description: '', commits: [] })
    const panel = within(screen.getByRole('region', { name: /WEB-1/ }))
    expect(await panel.findByText('No description.')).toBeInTheDocument()
    expect(panel.getByText('No documents.')).toBeInTheDocument()
    expect(panel.getByText('No commits.')).toBeInTheDocument()
  })

  it('says why the card could not be shown', async () => {
    await setup(makeReview(), new ApiError(404, 'This card was deleted'))
    expect(await within(screen.getByRole('region', { name: /WEB-1/ })).findByRole('alert')).toHaveTextContent('This card was deleted')
    expect(screen.getByRole('button', { name: 'Finish review' })).toBeEnabled()
  })

  it('saves each answer as it is given', async () => {
    const { api, user } = await setup()
    await user.click(question(/does what/).getByRole('radio', { name: 'Complies' }))
    expect(api.answer).toHaveBeenLastCalledWith('r1', 'q1', 'comply', '')
    expect(screen.getByText('1 of 3 answered')).toBeInTheDocument()
    expect(screen.getByRole('progressbar', { name: 'Answered' })).toHaveAttribute('value', '1')
    expect(question(/does what/).queryByRole('textbox')).not.toBeInTheDocument()
    // Always there, so answering doesn't push the next question away.
    expect(screen.getAllByRole('button', { name: 'Add feedback' })).toHaveLength(3)

    // What doesn't comply asks for the reason.
    await user.click(question(/Edge cases/).getByRole('radio', { name: "Doesn't comply" }))
    expect(api.answer).toHaveBeenLastCalledWith('r1', 'q2', 'not_comply', '')
    await user.type(question(/Edge cases/).getByRole('textbox'), 'Empty email crashes')
    expect(api.answer).toHaveBeenCalledTimes(2)
    await user.tab()
    await waitFor(() => expect(api.answer).toHaveBeenLastCalledWith('r1', 'q2', 'not_comply', 'Empty email crashes'))
  })

  it('takes a note on any answer', async () => {
    const { api, user } = await setup(answered('comply'))
    await user.click(question(/does what/).getByRole('button', { name: 'Add feedback' }))
    expect(question(/does what/).getByRole('textbox')).toHaveFocus()
    await user.keyboard('Neat')
    await user.tab()
    await waitFor(() => expect(api.answer).toHaveBeenCalledWith('r1', 'q1', 'comply', 'Neat'))
  })

  it('takes back an answer that could not be saved', async () => {
    const { api, user } = await setup()
    api.answer.mockRejectedValueOnce(new ApiError(0, "Can't reach the server"))
    await user.click(question(/does what/).getByRole('radio', { name: 'Complies' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Can't reach the server")
    expect(question(/does what/).getByRole('radio', { name: 'Complies' })).not.toBeChecked()
  })

  it('points at the first question left when finishing too soon', async () => {
    const { api, user } = await setup(answered('comply'))
    await user.click(finish())
    expect(api.finish).not.toHaveBeenCalled()
    expect(screen.getByRole('alert')).toHaveTextContent('2 questions left')
    expect(question(/Edge cases/).getAllByRole('radio')[0]).toHaveFocus()
  })

  it('says what finishing does, and passes the card', async () => {
    const { api, user } = await setup(answered('comply', 'not_applicable', 'comply'))
    expect(screen.getByText('Everything complies. Finishing moves WEB-1 to Done.')).toBeInTheDocument()
    await user.type(screen.getByLabelText('Overall feedback'), 'Great work')
    await user.click(finish())
    expect(api.finish).toHaveBeenCalledWith('r1', 'Great work')
    expect(await screen.findByText('Passed')).toBeInTheDocument()
    expect(screen.getByText('Great work')).toBeInTheDocument()
    expect(screen.queryByRole('radio')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Finish review' })).not.toBeInTheDocument()
  })

  it('warns that the card needs another review', async () => {
    const { user } = await setup(answered('comply', 'not_comply', 'comply'))
    expect(screen.getByText("1 answer doesn't comply. WEB-1 stays in In process and needs a new review.")).toBeInTheDocument()
    await user.click(finish())
    expect(await screen.findByText('Changes needed')).toBeInTheDocument()
  })

  it('saves the feedback being typed before it finishes', async () => {
    const { api, user } = await setup(answered('comply', 'not_comply', 'comply'))
    const calls: string[] = []
    api.answer.mockImplementation(async () => {
      await new Promise((r) => setTimeout(r, 20))
      calls.push('answer')
      return makeReview()
    })
    api.finish.mockImplementation(async () => {
      calls.push('finish')
      return makeReview({ status: 'done', result: 'failed' })
    })
    await user.type(question(/Edge cases/).getByRole('textbox'), 'Crash')
    await user.click(finish())
    await waitFor(() => expect(calls).toEqual(['answer', 'finish']))
  })

  it('leads a finished review with what to change, the rest one click away', async () => {
    const review = answered('comply', 'not_comply', 'comply')
    review.sections[0].questions[1].feedback = 'Empty email crashes'
    await setup({ ...review, status: 'done', result: 'failed', feedback: 'Almost', canReview: false })
    expect(screen.queryByRole('radio')).not.toBeInTheDocument()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    expect(screen.getByText('Changes needed')).toBeInTheDocument()
    expect(screen.getByText('Almost')).toBeInTheDocument()
    const [first] = screen.getAllByRole('list', { name: 'Requirements' })
    const items = within(first).getAllByRole('listitem')
    expect(items).toHaveLength(1)
    expect(items[0]).toHaveTextContent(/Edge cases are handled\..*Doesn't comply.*Empty email crashes/)
    expect(first.closest('details')).toBeNull()
    const rest = screen.getByText('2 other answers').closest('details')!
    expect(rest).not.toHaveAttribute('open')
    expect(within(rest).getAllByRole('listitem').map((li) => li.textContent)).toEqual(['It does what the card asks.Complies', 'All tests pass.Complies'])
  })

  it('keeps the answers of a clean pass folded', async () => {
    await setup({ ...answered('comply', 'comply', 'comply'), status: 'done', result: 'passed', canReview: false })
    expect(screen.getByText('3 answers').closest('details')).not.toHaveAttribute('open')
  })

  it('shows the others how far an open review is', async () => {
    await setup({ ...answered('comply'), canReview: false })
    expect(screen.getByText('DEV Lee is reviewing this card. 1 of 3 answered.')).toBeInTheDocument()
    expect(screen.queryByRole('radio')).not.toBeInTheDocument()
    expect(screen.getByRole('list', { name: 'Tests' })).toHaveTextContent('Not answered yet')
  })

  it('explains a review that is gone', async () => {
    const api = { get: vi.fn().mockRejectedValue(new ApiError(404, 'Review not found')), answer: vi.fn(), finish: vi.fn() }
    const onBack = vi.fn()
    render(<ReviewPage id="x" api={api} getCard={vi.fn()} download={vi.fn()} onBack={onBack} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('Review not found')
    expect(screen.queryByRole('button', { name: 'Try again' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'All reviews' }))
    expect(onBack).toHaveBeenCalled()
  })

  it('can be tried again when loading failed', async () => {
    const api = { get: vi.fn().mockRejectedValue(new ApiError(500, 'Something went wrong')), answer: vi.fn(), finish: vi.fn() }
    render(<ReviewPage id="x" api={api} getCard={vi.fn()} download={vi.fn()} />)
    await userEvent.click(await screen.findByRole('button', { name: 'Try again' }))
    expect(api.get).toHaveBeenCalledTimes(2)
  })
})
