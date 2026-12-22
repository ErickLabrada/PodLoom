import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ReviewSummary } from '../api/reviews'
import { ApiError } from '../api/request'
import { makeReview } from '../test/reviews'
import ReviewsPage from './ReviewsPage'

const card = (title: string) => ({ id: title, publicId: 'WEB-1', title, column: 'in_process' as const })

function setup(reviews: ReviewSummary[]) {
  const list = vi.fn().mockResolvedValue(reviews)
  const onOpen = vi.fn()
  render(<ReviewsPage api={{ list }} onOpen={onOpen} />)
  return { list, onOpen, user: userEvent.setup() }
}

describe('ReviewsPage', () => {
  it('lists what is left to review, and keeps the finished ones one click away', async () => {
    const { onOpen, user } = setup([
      makeReview({ card: card('Login') }),
      makeReview({ id: 'r2', card: card('Tokens'), status: 'in_progress', answeredCount: 2 }),
      makeReview({ id: 'r3', card: card('Landing'), status: 'done', result: 'passed' }),
      makeReview({ id: 'r4', card: card('Footer'), status: 'done', result: 'failed' }),
    ])
    const [first, second, ...rest] = within(await screen.findByRole('table', { name: 'Reviews to do' }))
      .getAllByRole('row')
      .slice(1)
    expect(rest).toEqual([])
    expect(within(first).getByText('Not started')).toBeInTheDocument()
    expect(within(first).getByText('WEB-1 in Apollo')).toBeInTheDocument()
    expect(within(second).getByText('2 of 3 answered')).toBeInTheDocument()

    const link = within(first).getByRole('link', { name: 'Login' })
    expect(link).toHaveAttribute('href', '/reviews/r1')
    await user.click(link)
    expect(onOpen).toHaveBeenCalledWith('r1')

    const finished = screen.getByText('Finished').closest('details')!
    expect(finished).not.toHaveAttribute('open')
    await user.click(screen.getByText('Finished'))
    const done = within(within(finished).getByRole('table', { name: 'Finished reviews' }))
    expect(done.getByText('Passed')).toBeInTheDocument()
    expect(done.getByText('Changes needed')).toBeInTheDocument()
  })

  it('explains an empty list', async () => {
    setup([])
    expect(await screen.findByRole('heading', { name: 'Nothing to review' })).toBeInTheDocument()
    expect(screen.queryByText('Finished')).not.toBeInTheDocument()
  })

  it('can try again after an error', async () => {
    const list = vi.fn().mockRejectedValueOnce(new ApiError(500, 'Down')).mockResolvedValue([makeReview()])
    render(<ReviewsPage api={{ list }} onOpen={vi.fn()} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('Down')
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('link', { name: 'Login' })).toBeInTheDocument()
  })
})
