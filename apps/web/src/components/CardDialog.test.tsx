import { fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Card } from '../api/cards'
import { ApiError } from '../api/request'
import { fakeCardsApi, makeCard, person, project } from '../test/cards'
import CardDialog from './CardDialog'

const at = '2026-12-21T10:00:00Z'
const full = (over: Partial<Card> = {}) =>
  makeCard('c1', 'Login', {
    description: 'Email and password',
    column: 'in_process',
    priority: 'high',
    estimate: 2.5,
    labels: ['ui'],
    assignees: [person('dev')],
    commits: [{ id: 'm1', url: 'https://x.test/1', createdBy: person('dev'), createdAt: at }],
    comments: [
      { id: 'n1', body: 'Looks good', author: person('pm'), createdAt: at, canDelete: false },
      { id: 'n2', body: 'Thanks', author: person('dev'), createdAt: at, canDelete: true },
    ],
    subtasks: [{ id: 's1', title: 'Form', done: false }],
    documents: [
      { id: 'd1', kind: 'architecture', title: 'Plan.pdf', url: '/projects/p1/cards/c1/documents/d1/file', isFile: true, size: 2048 },
      { id: 'd2', kind: 'prototype', title: 'Figma', url: 'https://figma.com/x', isFile: false, size: 0 },
    ],
    activity: [{ actor: person('pm'), action: 'moved', field: '', from: 'backlog', to: 'in_process', createdAt: at }],
    ...over,
  })
const readOnly = { canEdit: false, canMove: false, canCommit: false, canComment: false }

async function setup(card = full()) {
  const other = makeCard('c2', 'Tokens')
  const api = fakeCardsApi([card, other])
  const props = { onMove: vi.fn(), onChange: vi.fn(), onDeleted: vi.fn(), onClose: vi.fn(), download: vi.fn().mockResolvedValue(undefined), requestReview: vi.fn().mockResolvedValue(undefined), onOpenReview: vi.fn() }
  render(<CardDialog id="c1" project={project} cards={[card, other]} api={api} {...props} />)
  await screen.findByRole('dialog', { name: 'WEB-1 Login' })
  return { api, ...props, user: userEvent.setup() }
}

const tab = (name: RegExp) => screen.getByRole('tab', { name })
const list = (name: string) => within(screen.getByRole('list', { name }))

describe('CardDialog', () => {
  it('starts with the overview and keeps the rest one click away', async () => {
    const { download, user } = await setup(full(readOnly))
    for (const text of ['Email and password', 'In process', 'High', '2.5 h', 'ui', 'DEV Lee']) expect(screen.getAllByText(text)[0]).toBeInTheDocument()
    const headings = () => screen.getAllByRole('heading', { level: 3 }).map((h) => h.textContent)
    expect(screen.getAllByRole('tab').map((t) => t.textContent)).toEqual(['Overview', 'Files and commits 3', 'History'])
    expect(tab(/Overview/)).toHaveAttribute('aria-selected', 'true')
    expect(headings()).toEqual(['Subtasks', 'Comments'])
    expect(list('Comments').getByText('Looks good')).toBeInTheDocument()
    expect(screen.getByText('More details').closest('details')).not.toHaveAttribute('open')

    await user.click(tab(/Files and commits/))
    expect(headings()).toEqual(['Commits', 'Architecture', 'Prototype'])
    expect(list('Commits').getByRole('link', { name: /x\.test\/1/ })).toHaveAttribute('href', 'https://x.test/1')
    expect(list('Prototype documents').getByRole('link', { name: /Figma/ })).toHaveAttribute('rel', 'noreferrer')
    await user.click(list('Architecture documents').getByRole('button', { name: 'Plan.pdf' }))
    expect(download).toHaveBeenCalledWith('/projects/p1/cards/c1/documents/d1/file', 'Plan.pdf')
    tab(/Files and commits/).focus()
    await user.keyboard('{ArrowRight}')
    expect(tab(/History/)).toHaveFocus()
    expect(list('History').getByText(/moved the card from Backlog to In process/)).toBeInTheDocument()
  })

  it('offers nothing to change without permission', async () => {
    const { user } = await setup(full({ ...readOnly, comments: [] }))
    const buttons = () => screen.getAllByRole('button').map((b) => b.getAttribute('aria-label') ?? b.textContent)
    expect(buttons()).toEqual(['Close'])
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Form' })).toBeDisabled()
    await user.click(tab(/Files and commits/))
    expect(buttons()).toEqual(['Close', 'Plan.pdf'])
  })

  it('lets an assigned dev add and remove commits', async () => {
    const { api, onChange, user } = await setup(full({ ...readOnly, canCommit: true }))
    await user.click(tab(/Files and commits/))
    expect(screen.queryByLabelText('Commit link')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Add commit' }))
    await user.type(screen.getByLabelText('Commit link'), 'nope{Enter}')
    expect(screen.getByText('Enter a full link starting with http:// or https://.')).toBeInTheDocument()
    expect(api.addCommit).not.toHaveBeenCalled()
    await user.clear(screen.getByLabelText('Commit link'))
    await user.type(screen.getByLabelText('Commit link'), 'https://x.test/2{Enter}')
    expect(api.addCommit).toHaveBeenCalledWith('p1', 'c1', 'https://x.test/2')
    expect(await list('Commits').findByRole('link', { name: /x\.test\/2/ })).toBeInTheDocument()
    expect(screen.getByLabelText('Commit link')).toHaveValue('')
    expect(onChange).toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Remove https://x.test/1' }))
    expect(api.removeCommit).toHaveBeenCalledWith('p1', 'c1', 'm1')
  })

  it('requests a review, and then says who does it', async () => {
    const { api, onChange, requestReview, user } = await setup(full({ ...readOnly, canRequestReview: true }))
    const review = { id: 'r1', state: 'pending' as const, reviewer: person('ana'), feedback: '', createdAt: at }
    api.get.mockResolvedValue(full({ ...readOnly, reviewState: 'pending', reviews: [review] }))
    await user.click(screen.getByRole('button', { name: 'Request review' }))
    expect(requestReview).toHaveBeenCalledWith('p1', 'c1')
    expect(await screen.findByRole('link', { name: 'Waiting for ANA Lee' })).toHaveAttribute('href', '/reviews/r1')
    expect(screen.queryByRole('button', { name: 'Request review' })).not.toBeInTheDocument()
    expect(onChange).toHaveBeenCalled()
  })

  it('says why a review cannot be requested', async () => {
    const { requestReview, user } = await setup(full({ canRequestReview: true }))
    requestReview.mockRejectedValueOnce(new ApiError(409, 'Nobody in this project can review cards'))
    await user.click(screen.getByRole('button', { name: 'Request review' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Nobody in this project')
  })

  it('leads to the commits when a review needs one', async () => {
    const { user } = await setup(full({ ...readOnly, canCommit: true, commits: [], commitCount: 0 }))
    await user.click(screen.getByRole('button', { name: 'Add a commit to request a review' }))
    expect(tab(/Files and commits/)).toHaveAttribute('aria-selected', 'true')
    expect(tab(/Files and commits/)).toHaveFocus()
  })

  it('links the latest review, and keeps the earlier ones in the history', async () => {
    const review = (id: string, state: 'passed' | 'failed') => ({ id, state, reviewer: person('ana'), feedback: '', createdAt: at })
    const { onOpenReview, user } = await setup(full({ ...readOnly, reviewState: 'failed', reviews: [review('r2', 'failed'), review('r1', 'failed')] }))
    await user.click(screen.getByRole('link', { name: 'Changes needed' }))
    expect(onOpenReview).toHaveBeenCalledWith('r2')
    await user.click(tab(/History/))
    expect(list('Earlier reviews').getAllByRole('link').map((l) => l.getAttribute('href'))).toEqual(['/reviews/r1'])
  })

  it('comments, and deletes only what may be deleted', async () => {
    const { api, user } = await setup(full({ ...readOnly, canComment: true }))
    expect(screen.queryByRole('button', { name: 'Comment' })).not.toBeInTheDocument()
    await user.type(screen.getByLabelText('Add a comment'), 'On it')
    await user.click(screen.getByRole('button', { name: 'Comment' }))
    expect(api.addComment).toHaveBeenCalledWith('p1', 'c1', 'On it')
    expect(await list('Comments').findByText('On it')).toBeInTheDocument()

    const [first, second] = list('Comments').getAllByRole('listitem')
    expect(within(first).queryByRole('button')).not.toBeInTheDocument()
    await user.click(within(second).getByRole('button', { name: 'Delete comment' }))
    await user.click(within(screen.getByRole('dialog', { name: 'Delete this comment?' })).getByRole('button', { name: 'Delete comment' }))
    expect(api.removeComment).toHaveBeenCalledWith('p1', 'c1', 'n2')
    expect(screen.queryByText('Thanks')).not.toBeInTheDocument()
  })

  it('manages subtasks', async () => {
    const { api, user } = await setup()
    await user.click(screen.getByRole('checkbox', { name: 'Form' }))
    expect(api.updateSubtask).toHaveBeenCalledWith('p1', 'c1', 's1', { done: true })
    expect(await screen.findByRole('checkbox', { name: 'Form' })).toBeChecked()
    expect(screen.queryByLabelText('New subtask')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Add subtask' }))
    expect(screen.getByLabelText('New subtask')).toHaveFocus()
    await user.keyboard('Tests{Enter}')
    expect(api.addSubtask).toHaveBeenCalledWith('p1', 'c1', 'Tests')
    // Stays open, so several can be typed in a row.
    expect(await screen.findByLabelText('New subtask')).toHaveValue('')
    // A draft survives a look at another tab.
    await user.keyboard('Docs')
    await user.click(tab(/History/))
    await user.click(tab(/Overview/))
    expect(screen.getByLabelText('New subtask')).toHaveValue('Docs')
    await user.click(await screen.findByRole('button', { name: 'Remove Form' }))
    expect(api.removeSubtask).toHaveBeenCalledWith('p1', 'c1', 's1')
  })

  it('adds a link to the prototype', async () => {
    const { api, user } = await setup()
    await user.click(tab(/Files and commits/))
    await user.click(screen.getByRole('button', { name: 'Add prototype' }))
    await user.type(screen.getByLabelText('Link'), 'https://miro.com/b')
    await user.click(screen.getByRole('button', { name: 'Add link' }))
    expect(api.addLink).toHaveBeenCalledWith('p1', 'c1', 'prototype', { title: '', url: 'https://miro.com/b' })
  })

  it('stays open when choosing a file is cancelled', async () => {
    const { onClose, user } = await setup()
    await user.click(tab(/Files and commits/))
    await user.click(screen.getByRole('button', { name: 'Add prototype' }))
    // Browsers send a bubbling cancel event from the file input.
    fireEvent(screen.getByLabelText('Upload file'), new Event('cancel', { bubbles: true }))
    expect(onClose).not.toHaveBeenCalled()
  })

  it('edits only what changed', async () => {
    const { api, user } = await setup()
    await user.click(screen.getByRole('button', { name: 'Edit card' }))
    const form = within(screen.getByRole('dialog', { name: 'Edit WEB-1' }))
    expect(form.getByLabelText('Estimate in hours (optional)')).toHaveValue(2.5)
    expect(within(form.getByLabelText('Blocked by (optional)')).queryByRole('option', { name: /Login/ })).not.toBeInTheDocument()
    await user.selectOptions(form.getByLabelText('Blocked by (optional)'), 'c2')
    await user.selectOptions(form.getByLabelText('Priority'), 'low')
    await user.clear(form.getByLabelText('Labels (optional)'))
    await user.type(form.getByLabelText('Labels (optional)'), 'ui, auth')
    await user.click(form.getByRole('checkbox', { name: /PM Lee/ }))
    await user.click(form.getByRole('button', { name: 'Save card' }))
    expect(api.update).toHaveBeenCalledWith('p1', 'c1', { priority: 'low', labels: ['ui', 'auth'], assigneeIds: ['dev', 'pm'], blockedById: 'c2' })
    expect(screen.queryByRole('dialog', { name: 'Edit WEB-1' })).not.toBeInTheDocument()
  })

  it('checks the required fields', async () => {
    const { api, user } = await setup()
    await user.click(screen.getByRole('button', { name: 'Edit card' }))
    const form = within(screen.getByRole('dialog', { name: 'Edit WEB-1' }))
    await user.clear(form.getByLabelText('Title'))
    await user.clear(form.getByLabelText('Category'))
    await user.click(form.getByRole('button', { name: 'Save card' }))
    expect(form.getByText('Enter the title.')).toBeInTheDocument()
    expect(form.getByText('Enter the category.')).toBeInTheDocument()
    expect(form.getByLabelText('Title')).toHaveFocus()
    expect(api.update).not.toHaveBeenCalled()
  })

  it('shows what went wrong and keeps the text', async () => {
    const { api, user } = await setup()
    api.addComment.mockRejectedValueOnce(new ApiError(403, "You don't have permission to do this with this card"))
    await user.type(screen.getByLabelText('Add a comment'), 'Hello')
    await user.click(screen.getByRole('button', { name: 'Comment' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('permission')
    expect(screen.getByLabelText('Add a comment')).toHaveValue('Hello')
  })

  it('explains a card that is gone', async () => {
    const api = fakeCardsApi([])
    api.get.mockRejectedValue(new ApiError(404, 'Card not found'))
    render(<CardDialog id="x" project={project} cards={[]} api={api} onMove={vi.fn()} onChange={vi.fn()} onDeleted={vi.fn()} onClose={vi.fn()} download={vi.fn()} requestReview={vi.fn()} onOpenReview={vi.fn()} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('Card not found')
  })
})
