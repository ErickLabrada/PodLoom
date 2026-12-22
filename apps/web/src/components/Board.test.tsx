import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../api/request'
import { fakeCardsApi, makeCard, person, project } from '../test/cards'
import Board from './Board'

const cards = () => [
  makeCard('c1', 'Login', { type: 'bug', priority: 'urgent', assignees: [person('dev')], subtaskCount: 3, subtasksDone: 1, commentCount: 2, labels: ['ui'], blockedBy: { id: 'c2', publicId: 'WEB-2', title: 'Tokens', column: 'backlog' } }),
  makeCard('c2', 'Tokens'),
  makeCard('c3', 'Landing', { column: 'in_process', priority: 'low' }),
]

function setup(can = {}, list = cards()) {
  const api = fakeCardsApi(list, can)
  const onOpenCard = vi.fn()
  function Host() {
    const [cardId, setCardId] = useState<string>()
    return (
      <Board
        project={{ ...project, canEdit: (can as { canEdit?: boolean }).canEdit ?? true }}
        api={api}
        currentUserId="dev"
        cardId={cardId}
        onOpenCard={(id) => {
          onOpenCard(id)
          setCardId(id ?? undefined)
        }}
        download={vi.fn()}
        requestReview={vi.fn()}
        onOpenReview={vi.fn()}
      />
    )
  }
  render(<Host />)
  return { api, onOpenCard, user: userEvent.setup() }
}

const column = (name: string) => within(screen.getByRole('region', { name: new RegExp(`^${name}`) }))
const titles = (name: string) => column(name).queryAllByRole('link').map((l) => l.textContent)
const ready = () => screen.findByRole('link', { name: 'Login' })

describe('Board', () => {
  it('shows the five columns, and on a card only what needs attention', async () => {
    setup()
    await ready()
    expect(screen.getAllByRole('region').map((r) => r.getAttribute('aria-label'))).toEqual(['Backlog, 2 cards', 'In process, 1 card', 'Done, 0 cards', 'QA, 0 cards', 'Approved, 0 cards'])
    expect(titles('Backlog')).toEqual(['Login', 'Tokens'])
    const card = within(column('Backlog').getAllByRole('listitem')[0])
    for (const text of ['WEB-1', 'Urgent', 'Blocked']) expect(card.getByText(text)).toBeInTheDocument()
    expect(card.getByTitle('Blocked by WEB-2 Tokens')).toHaveTextContent('Blocked by WEB-2')
    // The rest waits in the card's details.
    for (const text of ['Bug', '1/3', 'ui']) expect(card.queryByText(text)).not.toBeInTheDocument()
    expect(card.getByText('Login')).toHaveAttribute('href', '/projects/p1/cards/c1')
    expect(screen.queryByText('Low')).not.toBeInTheDocument()
    // The title is what people look for, so it comes before the ID.
    expect(card.getByText('Login').compareDocumentPosition(card.getByText('WEB-1'))).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
  })

  it('says when a card in process is in review or needs changes', async () => {
    setup({}, [
      makeCard('c1', 'Login', { column: 'in_process', reviewState: 'pending' }),
      makeCard('c2', 'Tokens', { column: 'in_process', reviewState: 'failed' }),
      makeCard('c3', 'Landing', { column: 'done', reviewState: 'passed' }),
      makeCard('c4', 'Footer', { column: 'in_process', reviewState: 'passed' }),
    ])
    await ready()
    const facts = column('In process').getAllByRole('listitem').map((li) => li.textContent)
    expect(facts[0]).toContain('In review')
    expect(facts[1]).toContain('Changes needed')
    expect(facts[2]).not.toMatch(/review|needed|passed/i)
    expect(column('Done').getByRole('listitem')).not.toHaveTextContent(/review|passed/i)
  })

  it('moves a card dropped on another column', async () => {
    const { api } = setup()
    const card = (await ready()).closest('li')!
    const dataTransfer = { setData: vi.fn(), getData: () => 'c1', effectAllowed: '', dropEffect: '' }
    fireEvent.dragStart(card, { dataTransfer })
    const target = screen.getByRole('region', { name: /^In process/ })
    fireEvent.dragOver(target, { dataTransfer, clientY: 10 })
    fireEvent.drop(target, { dataTransfer, clientY: 10 })

    expect(titles('In process')).toEqual(['Landing', 'Login'])
    expect(api.move).toHaveBeenCalledWith('p1', 'c1', 'in_process', 1)
    expect(await screen.findByText('WEB-1 moved to In process')).toBeInTheDocument()
  })

  it('moves the focused card with the keyboard and keeps the focus on it', async () => {
    const { api, user } = setup()
    ;(await ready()).focus()
    await user.keyboard('{Shift>}{ArrowDown}{/Shift}')
    expect(api.move).toHaveBeenLastCalledWith('p1', 'c1', 'backlog', 1)
    await waitFor(() => expect(titles('Backlog')).toEqual(['Tokens', 'Login']))
    expect(await screen.findByText('WEB-1 is now 2 of 2 in Backlog')).toBeInTheDocument()

    await user.keyboard('{Shift>}{ArrowRight}{/Shift}')
    expect(api.move).toHaveBeenLastCalledWith('p1', 'c1', 'in_process', 0)
    await waitFor(() => expect(titles('In process')).toEqual(['Login', 'Landing']))
    expect(screen.getByRole('link', { name: 'Login' })).toHaveFocus()

    api.move.mockClear()
    await user.keyboard('{Shift>}{ArrowUp}{/Shift}{ArrowRight}')
    expect(api.move).not.toHaveBeenCalled()
  })

  it('says when there are no cards yet', async () => {
    setup({}, [])
    expect(await screen.findByText('No cards yet.')).toBeInTheDocument()
  })

  it('takes the last confirmation away when the next move is refused', async () => {
    const { api, user } = setup()
    ;(await ready()).focus()
    await user.keyboard('{Shift>}{ArrowRight}{/Shift}')
    expect(await screen.findByText('WEB-1 moved to In process')).toBeInTheDocument()
    api.move.mockRejectedValueOnce(new ApiError(409, 'Not yet'))
    await user.keyboard('{Shift>}{ArrowRight}{/Shift}')
    expect(await screen.findByText('Not yet')).toBeInTheDocument()
    expect(screen.queryByText('WEB-1 moved to In process')).not.toBeInTheDocument()
  })

  it('puts a card back when the move is refused, and offers to open it', async () => {
    const { api, onOpenCard, user } = setup()
    api.move.mockRejectedValueOnce(new ApiError(409, 'A card needs at least one commit link to go past In process'))
    screen.queryAllByRole('alert').forEach((a) => expect(a).toBeEmptyDOMElement())
    await ready()
    screen.getByRole('link', { name: 'Landing' }).focus()
    await user.keyboard('{Shift>}{ArrowRight}{/Shift}')
    expect(await screen.findByRole('alert')).toHaveTextContent('at least one commit')
    await waitFor(() => expect(titles('In process')).toEqual(['Landing']))
    await user.click(screen.getByRole('button', { name: 'Open card' }))
    expect(onOpenCard).toHaveBeenCalledWith('c3')
    expect(screen.queryByRole('button', { name: 'Open card' })).not.toBeInTheDocument()
  })

  it('leaves cards in place for someone who cannot move them', async () => {
    const { api, user } = setup({ canEdit: false, canMove: false })
    const link = await ready()
    expect(link.closest('li')).not.toHaveAttribute('draggable', 'true')
    link.focus()
    await user.keyboard('{Shift>}{ArrowRight}{/Shift}')
    expect(api.move).not.toHaveBeenCalled()
    expect(screen.queryByRole('button', { name: 'New card' })).not.toBeInTheDocument()
  })

  it('filters by text and by the cards assigned to me', async () => {
    const { user } = setup()
    await ready()
    await user.type(screen.getByRole('searchbox', { name: 'Search cards' }), 'web-2')
    expect(titles('Backlog')).toEqual(['Tokens'])
    await user.clear(screen.getByRole('searchbox', { name: 'Search cards' }))
    await user.click(screen.getByRole('checkbox', { name: 'Only mine' }))
    expect(titles('Backlog')).toEqual(['Login'])
    expect(titles('In process')).toEqual([])
  })

  it('creates a card', async () => {
    const { api, user } = setup()
    await ready()
    await user.click(screen.getByRole('button', { name: 'New card' }))
    const dialog = within(screen.getByRole('dialog', { name: 'New card' }))
    await user.type(dialog.getByLabelText('Title'), 'Sign up')
    await user.type(dialog.getByLabelText('Category'), 'Web')
    await user.click(dialog.getByRole('button', { name: 'Create card' }))
    expect(api.create).toHaveBeenCalledWith('p1', expect.objectContaining({ title: 'Sign up', category: 'Web' }))
    expect(await screen.findByRole('link', { name: 'Sign up' })).toBeInTheDocument()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('opens a card, moves it from there and closes it', async () => {
    const { api, onOpenCard, user } = setup()
    await user.click(await ready())
    expect(onOpenCard).toHaveBeenLastCalledWith('c1')
    const dialog = within(await screen.findByRole('dialog', { name: 'WEB-1 Login' }))
    await user.selectOptions(await dialog.findByLabelText('Column'), 'in_process')
    expect(api.move).toHaveBeenCalledWith('p1', 'c1', 'in_process', 1)
    await waitFor(() => expect(titles('In process')).toEqual(['Landing', 'Login']))
    await user.click(dialog.getByRole('button', { name: 'Close' }))
    expect(onOpenCard).toHaveBeenLastCalledWith(null)
  })

  it('deletes a card after confirming', async () => {
    const { api, user } = setup()
    await user.click(await ready())
    await user.click(await screen.findByRole('button', { name: 'Delete card' }))
    await user.click(within(screen.getByRole('dialog', { name: 'Delete WEB-1?' })).getByRole('button', { name: 'Delete card' }))
    expect(api.remove).toHaveBeenCalledWith('p1', 'c1')
    await waitFor(() => expect(titles('Backlog')).toEqual(['Tokens']))
  })

  it('says when the board cannot load', async () => {
    const api = fakeCardsApi([])
    api.list.mockRejectedValue(new ApiError(0, "Can't reach the server."))
    render(<Board project={project} api={api} currentUserId="dev" onOpenCard={vi.fn()} download={vi.fn()} requestReview={vi.fn()} onOpenReview={vi.fn()} />)
    expect(await screen.findByRole('alert')).toHaveTextContent("Can't reach the server.")
  })
})
