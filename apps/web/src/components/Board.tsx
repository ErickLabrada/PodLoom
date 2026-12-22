import { useCallback, useEffect, useLayoutEffect, useRef, useState, type DragEvent, type KeyboardEvent, type MouseEvent } from 'react'
import { COLUMNS, columnName, isOverdue, placeCard, PRIORITIES, type BoardData, type CardsApi, type CardSummary, type ColumnId } from '../api/cards'
import { personName, type Project } from '../api/projects'
import { errorMessage } from '../api/request'
import { formatDay } from '../dates'
import { useNotice } from '../hooks/useNotice'
import { cardPath } from '../hooks/useRoute'
import Avatar from './Avatar'
import CardDialog from './CardDialog'
import CardFormDialog from './CardFormDialog'
import { BanIcon, CalendarIcon, GitPullRequestIcon, PlusIcon, SearchIcon } from './icons'

type Props = {
  project: Project
  api: CardsApi
  currentUserId: string
  // The card open over the board; null closes it.
  cardId?: string
  onOpenCard: (id: string | null) => void
  download: (path: string, name: string) => Promise<void>
  requestReview: (projectId: string, cardId: string) => Promise<unknown>
  onOpenReview: (id: string) => void
}

// Where a dragged card would land: before another card, or last.
type Spot = { column: ColumnId; before?: string }

const count = (n: number) => `${n} ${n === 1 ? 'card' : 'cards'}`

export default function Board({ project, api, currentUserId, cardId, onOpenCard, download, requestReview, onOpenReview }: Props) {
  const [board, setBoard] = useState<BoardData | null>(null)
  const [loadError, setLoadError] = useState('')
  // A move that was refused, and its card.
  const [refused, setRefused] = useState({ message: '', id: '' })
  const [notice, setNotice] = useNotice()
  const [query, setQuery] = useState('')
  const [onlyMine, setOnlyMine] = useState(false)
  const [creating, setCreating] = useState(false)
  const [dragging, setDragging] = useState<string | null>(null)
  const [spot, setSpot] = useState<Spot | null>(null)
  const latest = useRef<CardSummary[]>([])
  // Moves are sent one after another, in the order they were made.
  const moves = useRef<Promise<unknown> | null>(null)
  const reads = useRef(0)
  const focusId = useRef('')
  const container = useRef<HTMLDivElement>(null)

  const showCards = useCallback((cards: CardSummary[]) => {
    latest.current = cards
    setBoard((b) => b && { ...b, cards })
  }, [])

  const load = useCallback(async () => {
    const read = ++reads.current
    try {
      const next = await api.list(project.id)
      // An older answer must not undo a newer one, nor a move being saved.
      if (read !== reads.current || moves.current) return
      latest.current = next.cards
      setBoard(next)
      setLoadError('')
    } catch (e) {
      if (read === reads.current) setLoadError(errorMessage(e))
    }
  }, [api, project.id])

  useEffect(() => {
    void load()
    return () => {
      reads.current++
    }
  }, [load])

  // A card that changes column is a new element: give it its focus back.
  useLayoutEffect(() => {
    if (!focusId.current) return
    container.current?.querySelector<HTMLElement>(`[data-card="${focusId.current}"]`)?.focus()
    focusId.current = ''
  }, [board])

  // Shows the move at once and saves it. Resolves to what went wrong, if anything.
  async function move(id: string, column: ColumnId, index: number): Promise<string> {
    const card = latest.current.find((c) => c.id === id)
    if (!card) return ''
    setRefused({ message: '', id: '' })
    setNotice('')
    showCards(placeCard(latest.current, id, column, index))
    const send = () => api.move(project.id, id, column, index)
    const saving: Promise<unknown> = moves.current ? moves.current.then(send, send) : send()
    moves.current = saving
    let problem = ''
    try {
      await saving
      const cards = latest.current.filter((c) => c.column === column)
      setNotice(column === card.column ? `${card.publicId} is now ${cards.findIndex((c) => c.id === id) + 1} of ${cards.length} in ${columnName(column)}` : `${card.publicId} moved to ${columnName(column)}`)
    } catch (e) {
      problem = errorMessage(e)
    }
    if (moves.current === saving) {
      moves.current = null
      if (problem && document.activeElement?.getAttribute('data-card') === id) focusId.current = id
      await load()
    }
    return problem
  }

  const moveHere = async (id: string, column: ColumnId, index: number) => setRefused({ message: await move(id, column, index), id })

  if (!board) {
    return loadError ? (
      <div className="page-message" role="alert">
        <p>{loadError}</p>
        <button
          type="button"
          className="button"
          onClick={() => {
            setLoadError('')
            void load()
          }}
        >
          Try again
        </button>
      </div>
    ) : (
      <p className="page-message" role="status">
        <span className="spinner" aria-hidden="true" />
        Loading board…
      </p>
    )
  }

  const q = query.trim().toLowerCase()
  const matches = (c: CardSummary) =>
    (!onlyMine || c.assignees.some((p) => p.id === currentUserId)) &&
    [c.publicId, c.title, c.category, ...c.labels, ...c.assignees.map((p) => `${personName(p)} @${p.username}`)].join('\n').toLowerCase().includes(q)
  const shown = board.cards.filter(matches)

  // The place among all the cards of a column, also those a filter hides.
  const others = (column: ColumnId, id: string) => board.cards.filter((c) => c.column === column && c.id !== id)

  function onKeyDown(e: KeyboardEvent, card: CardSummary) {
    if (!e.shiftKey || !e.key.startsWith('Arrow') || !board!.canMove) return
    e.preventDefault()
    let column = card.column
    let index = 0
    if (e.key === 'ArrowUp' || e.key === 'ArrowDown') {
      const down = e.key === 'ArrowDown'
      const visible = shown.filter((c) => c.column === column)
      const neighbour = visible[visible.indexOf(card) + (down ? 1 : -1)]
      if (!neighbour) return
      index = others(column, card.id).indexOf(neighbour) + (down ? 1 : 0)
    } else {
      const next = COLUMNS[COLUMNS.findIndex((c) => c.id === column) + (e.key === 'ArrowRight' ? 1 : -1)]
      if (!next) return
      column = next.id
    }
    focusId.current = card.id
    void moveHere(card.id, column, index)
  }

  function spotAt(e: DragEvent, column: ColumnId): Spot {
    const items = [...e.currentTarget.querySelectorAll<HTMLElement>('li[data-id]')].filter((el) => el.dataset.id !== dragging)
    const next = items.find((el) => {
      const box = el.getBoundingClientRect()
      return e.clientY < box.top + box.height / 2
    })
    return { column, before: next?.dataset.id }
  }

  function onDragOver(e: DragEvent, column: ColumnId) {
    if (!dragging) return
    e.preventDefault()
    e.dataTransfer.dropEffect = 'move'
    const next = spotAt(e, column)
    if (next.column !== spot?.column || next.before !== spot.before) setSpot(next)
  }

  function onDrop(e: DragEvent, column: ColumnId) {
    if (!dragging) return
    e.preventDefault()
    const { before } = spotAt(e, column)
    const rest = others(column, dragging)
    const lastShown = rest.findLastIndex(matches)
    const index = before ? rest.findIndex((c) => c.id === before) : lastShown < 0 ? rest.length : lastShown + 1
    const from = board!.cards.filter((c) => c.column === column).findIndex((c) => c.id === dragging)
    if (from !== index) void moveHere(dragging, column, index)
    endDrag()
  }

  function endDrag() {
    setDragging(null)
    setSpot(null)
  }

  return (
    <>
      <div className="toolbar">
        <div className="search">
          <SearchIcon size={14} />
          <label htmlFor="card-search" className="sr-only">
            Search cards
          </label>
          <input id="card-search" type="search" className="input" placeholder="Search cards" autoComplete="off" value={query} onChange={(e) => setQuery(e.target.value)} />
        </div>
        <label className="check">
          <input type="checkbox" checked={onlyMine} onChange={(e) => setOnlyMine(e.target.checked)} />
          <span>Only mine</span>
        </label>
        <p className="notice" aria-live="polite">
          {notice || (board.cards.length === 0 ? 'No cards yet.' : shown.length === 0 ? 'No cards match.' : '')}
        </p>
        {/* Shown while a card has the keyboard focus; always read out. */}
        {board.canMove && (
          <p id="board-hint" className="field-hint board-hint">
            Shift + arrow keys move the card
          </p>
        )}
        {board.canEdit && (
          <button type="button" className="button button-primary" onClick={() => setCreating(true)}>
            <PlusIcon size={14} />
            New card
          </button>
        )}
      </div>
      {(refused.message || loadError) && (
        <div className="form-alert board-alert" role="alert">
          {refused.message || loadError}
          {refused.message && (
            <button
              type="button"
              className="link-button"
              onClick={() => {
                onOpenCard(refused.id)
                setRefused({ message: '', id: '' })
              }}
            >
              Open card
            </button>
          )}
        </div>
      )}

      <div className="board" ref={container}>
        {COLUMNS.map((column) => {
          const cards = shown.filter((c) => c.column === column.id)
          const target = spot?.column === column.id
          return (
            <section
              key={column.id}
              className={`board-column${target ? ' is-target' : ''}`}
              aria-label={`${column.name}, ${count(cards.length)}`}
              onDragOver={(e) => onDragOver(e, column.id)}
              onDragLeave={(e) => !e.currentTarget.contains(e.relatedTarget as Node | null) && setSpot(null)}
              onDrop={(e) => onDrop(e, column.id)}
            >
              <h3>
                {column.name}
                <span className="toolbar-count">{cards.length}</span>
              </h3>
              <ul className={target && !spot.before ? 'drop-last' : undefined}>
                {cards.map((card) => (
                  <CardItem
                    key={card.id}
                    card={card}
                    href={cardPath(project.id, card.id)}
                    canMove={board.canMove}
                    className={`${dragging === card.id ? ' is-dragging' : ''}${target && spot.before === card.id ? ' drop-before' : ''}`}
                    onOpen={() => onOpenCard(card.id)}
                    onKeyDown={(e) => onKeyDown(e, card)}
                    onDragStart={(e) => {
                      e.dataTransfer.effectAllowed = 'move'
                      e.dataTransfer.setData('text/plain', card.publicId)
                      setDragging(card.id)
                    }}
                    onDragEnd={endDrag}
                  />
                ))}
              </ul>
            </section>
          )
        })}
      </div>

      {creating && (
        <CardFormDialog
          project={project}
          cards={board.cards}
          onClose={() => setCreating(false)}
          onSubmit={async (values) => {
            const card = await api.create(project.id, values)
            setCreating(false)
            setNotice(`${card.publicId} created`)
            await load()
          }}
        />
      )}
      {cardId && (
        <CardDialog
          key={cardId}
          id={cardId}
          project={project}
          cards={board.cards}
          api={api}
          download={download}
          requestReview={requestReview}
          onOpenReview={onOpenReview}
          onMove={(column) => move(cardId, column, others(column, cardId).length)}
          onChange={() => void load()}
          onDeleted={() => {
            onOpenCard(null)
            setNotice('Card deleted')
            void load()
          }}
          onClose={() => onOpenCard(null)}
        />
      )}
    </>
  )
}

function CardItem({
  card,
  href,
  canMove,
  className,
  onOpen,
  onKeyDown,
  onDragStart,
  onDragEnd,
}: {
  card: CardSummary
  href: string
  canMove: boolean
  className: string
  onOpen: () => void
  onKeyDown: (e: KeyboardEvent) => void
  onDragStart: (e: DragEvent) => void
  onDragEnd: () => void
}) {
  const overdue = isOverdue(card)
  const pressing = card.priority === 'high' || card.priority === 'urgent'
  const review = card.column !== 'in_process' ? '' : card.reviewState === 'failed' ? 'Changes needed' : card.reviewState === 'pending' || card.reviewState === 'in_progress' ? 'In review' : ''
  const blocker = card.blockedBy?.column === 'approved' ? null : card.blockedBy

  function open(e: MouseEvent) {
    // Leave "open in a new tab" to the browser.
    if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return
    e.preventDefault()
    onOpen()
  }

  return (
    <li className={`board-card${className}`} data-id={card.id} draggable={canMove} onDragStart={onDragStart} onDragEnd={onDragEnd}>
      <a className="board-card-title" href={href} draggable={false} data-card={card.id} aria-describedby={canMove ? 'board-hint' : undefined} onClick={open} onKeyDown={onKeyDown}>
        {card.title}
      </a>
      {/* Only what may need action; the card's details have the rest. */}
      {(pressing || blocker || review) && (
        <div className="board-card-row">
          {pressing && <span className={`priority priority-${card.priority}`}>{PRIORITIES[card.priority]}</span>}
          {review && (
            <span className={`board-card-fact${card.reviewState === 'failed' ? ' review-failed' : ''}`}>
              <GitPullRequestIcon size={12} />
              <span>{review}</span>
            </span>
          )}
          {blocker && (
            <span className="board-card-fact" title={`Blocked by ${blocker.publicId} ${blocker.title}`}>
              <BanIcon size={12} />
              <span>Blocked</span>
              <span className="sr-only">{` by ${blocker.publicId}`}</span>
            </span>
          )}
        </div>
      )}
      <div className="board-card-row board-card-foot">
        <span className="board-card-id">{card.publicId}</span>
        {card.dueDate && (
          <span className={`board-card-fact${overdue ? ' is-overdue' : ''}`} title={overdue ? 'Overdue' : 'Due date'}>
            <CalendarIcon size={12} />
            <span className="sr-only">{overdue ? 'Overdue since' : 'Due'}</span>
            <span>{formatDay(card.dueDate)}</span>
          </span>
        )}
        {card.assignees.length > 0 && (
          <span className="board-card-people" title={card.assignees.map(personName).join(', ')}>
            <span className="sr-only">{`Assigned to ${card.assignees.map(personName).join(', ')}`}</span>
            {card.assignees.slice(0, 3).map((p) => (
              <Avatar key={p.id} name={p.username} src={p.profilePictureUrl} size={20} decorative />
            ))}
            {card.assignees.length > 3 && <span aria-hidden="true">+{card.assignees.length - 3}</span>}
          </span>
        )}
      </div>
    </li>
  )
}
