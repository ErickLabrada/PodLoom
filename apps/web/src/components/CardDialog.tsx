import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent, type ReactNode } from 'react'
import { COLUMNS, columnName, describeActivity, isOverdue, PRIORITIES, TYPES, type Card, type CardDocument, type CardReview, type CardsApi, type CardSummary, type ColumnId, type Comment, type DocumentKind } from '../api/cards'
import { personName, type Project } from '../api/projects'
import { errorMessage, isLink, LINK_ERROR } from '../api/request'
import { formatDay, formatTime } from '../dates'
import { usePageTitle } from '../hooks/usePageTitle'
import { reviewPath } from '../hooks/useRoute'
import { useUnsavedChanges } from '../hooks/useUnsavedChanges'
import Avatar from './Avatar'
import CardFormDialog from './CardFormDialog'
import CommitList from './CommitList'
import ConfirmDialog from './ConfirmDialog'
import Dialog from './Dialog'
import Documents from './Documents'
import Field from './Field'
import { PencilIcon, PlusIcon, TrashIcon } from './icons'
import PersonRow from './PersonRow'
import RouteLink from './RouteLink'

type Props = {
  id: string
  project: Project
  cards: CardSummary[]
  api: CardsApi
  download: (path: string, name: string) => Promise<void>
  requestReview: (projectId: string, cardId: string) => Promise<unknown>
  onOpenReview: (id: string) => void
  // Resolves to what went wrong, if anything.
  onMove: (column: ColumnId) => Promise<string | void> | void
  // The card changed, so the board has to be read again.
  onChange: () => void
  onDeleted: () => void
  onClose: () => void
}

type TabId = 'overview' | 'files' | 'history'
type Tab = { id: TabId; name: string; count?: number }

type Asking = { kind: 'edit' } | { kind: 'delete' } | { kind: 'comment'; comment: Comment } | { kind: 'document'; document: CardDocument } | null

export default function CardDialog({ id, project, cards, api, download, requestReview, onOpenReview, onMove, onChange, onDeleted, onClose }: Props) {
  const [card, setCard] = useState<Card | null>(null)
  const [error, setError] = useState('')
  const [asking, setAsking] = useState<Asking>(null)
  const [requesting, setRequesting] = useState(false)
  const [tab, setTab] = useState<TabId>('overview')
  const onBoard = cards.find((c) => c.id === id)

  useEffect(() => {
    let cancelled = false
    api
      .get(project.id, id)
      .then((c) => !cancelled && setCard(c))
      .catch((e: unknown) => !cancelled && setError(errorMessage(e)))
    return () => {
      cancelled = true
    }
  }, [api, project.id, id])

  async function save(action: () => Promise<Card>) {
    setCard(await action())
    onChange()
  }

  // Resolves to whether it worked, so a form knows when to clear.
  async function run(action: () => Promise<Card>) {
    setError('')
    try {
      await save(action)
      return true
    } catch (e) {
      setError(errorMessage(e))
      return false
    }
  }

  async function move(column: ColumnId) {
    setError('')
    const problem = await onMove(column)
    if (problem) setError(problem)
    else setCard(await api.get(project.id, id).catch(() => card))
  }

  async function askReview() {
    setRequesting(true)
    await run(async () => {
      await requestReview(project.id, id)
      return api.get(project.id, id)
    })
    setRequesting(false)
  }

  const reviewLink = (r: CardReview) => (
    <RouteLink className={`text-link${r.state === 'failed' ? ' review-failed' : ''}`} href={reviewPath(r.id)} onOpen={() => onOpenReview(r.id)}>
      {describeReview(r)}
    </RouteLink>
  )

  const shown = card ?? onBoard
  const column = onBoard?.column ?? card?.column ?? 'backlog'

  const overdue = !!card && isOverdue({ dueDate: card.dueDate, column })

  const tabs: Tab[] = [
    { id: 'overview', name: 'Overview' },
    { id: 'files', name: 'Files and commits', count: card ? card.commits.length + card.documents.length : 0 },
    { id: 'history', name: 'History' },
  ]
  usePageTitle(shown && `${shown.publicId} ${shown.title}`)

  const panel = (name: TabId) => ({ id: `card-panel-${name}`, role: 'tabpanel', 'aria-labelledby': `card-tab-${name}`, hidden: tab !== name })

  const documents = (kind: DocumentKind, title: string) => {
    const label = `${title} documents`
    return (
      <Section title={title}>
        <Documents
          id={`card-${kind}`}
          label={label}
          documents={card!.documents.filter((d) => d.kind === kind)}
          canEdit={card!.canEdit}
          addLabel={`Add ${kind}`}
          addLink={(link) => save(() => api.addLink(project.id, id, kind, link))}
          uploadFile={(file) => save(() => api.uploadFile(project.id, id, kind, file))}
          download={download}
          onRemove={(document) => setAsking({ kind: 'document', document })}
        />
      </Section>
    )
  }

  return (
    <Dialog title={
        shown ? (
          <>
            <span className="card-id">{shown.publicId}</span> {shown.title}
          </>
        ) : (
          'Card'
        )
      } onClose={onClose} className="dialog-card">
      <div className="card-detail">
        {error && (
          <p className="form-alert card-alert" role="alert">
            {error}
          </p>
        )}
        {!card && !error && (
          <p className="page-message" role="status">
            <span className="spinner" aria-hidden="true" />
            Loading card…
          </p>
        )}
        {card && (
          <>
            <div className="card-bar">
              <Tabs tabs={tabs} current={tab} onSelect={setTab} />
              {card.canEdit && (
                <div className="card-actions">
                  <button type="button" className="icon-button icon-button-quiet" aria-label="Edit card" title="Edit card" onClick={() => setAsking({ kind: 'edit' })}>
                    <PencilIcon size={14} />
                  </button>
                  <button type="button" className="icon-button icon-button-quiet icon-button-danger" aria-label="Delete card" title="Delete card" onClick={() => setAsking({ kind: 'delete' })}>
                    <TrashIcon size={14} />
                  </button>
                </div>
              )}
            </div>

            {/* Hidden panels stay mounted, so nothing typed in them is lost. */}
            <div {...panel('overview')} className="card-panel card-overview">
              <div className="card-main">
                {card.description ? <p className="project-description">{card.description}</p> : <p className="muted-small document-empty">No description.</p>}
                <Subtasks
                  card={card}
                  add={(title) => run(() => api.addSubtask(project.id, id, title))}
                  toggle={(subtaskId, done) => run(() => api.updateSubtask(project.id, id, subtaskId, { done }))}
                  remove={(subtaskId) => run(() => api.removeSubtask(project.id, id, subtaskId))}
                />
                <Comments card={card} add={(body) => run(() => api.addComment(project.id, id, body))} onRemove={(comment) => setAsking({ kind: 'comment', comment })} />
              </div>
              <div className="card-side">
                <dl className="details card-facts">
                  <dt>{card.canMove ? <label htmlFor="card-column">Column</label> : 'Column'}</dt>
                  <dd>
                    {card.canMove ? (
                      <select id="card-column" className="input" value={column} onChange={(e) => void move(e.target.value as ColumnId)}>
                        {COLUMNS.map((c) => (
                          <option key={c.id} value={c.id}>
                            {c.name}
                          </option>
                        ))}
                      </select>
                    ) : (
                      columnName(column)
                    )}
                  </dd>
                  {card.reviews.length > 0 && (
                    <>
                      <dt>Review</dt>
                      <dd>{reviewLink(card.reviews[0])}</dd>
                    </>
                  )}
                  <dt>Assigned to</dt>
                  <dd>
                    {card.assignees.length === 0 ? (
                      <span className="muted-small">Nobody</span>
                    ) : (
                      <ul className="people-list">
                        {card.assignees.map((p) => (
                          <li key={p.id}>
                            <PersonRow person={p} />
                          </li>
                        ))}
                      </ul>
                    )}
                  </dd>
                  <dt>Priority</dt>
                  <dd className={`priority-${card.priority}`}>{PRIORITIES[card.priority]}</dd>
                  {card.dueDate && (
                    <>
                      <dt>Due</dt>
                      <dd className={overdue ? 'is-overdue' : undefined}>
                        {formatDay(card.dueDate)}
                        {overdue && ' (overdue)'}
                      </dd>
                    </>
                  )}
                  {card.blockedBy && (
                    <>
                      <dt>Blocked by</dt>
                      <dd>{`${card.blockedBy.publicId} ${card.blockedBy.title} (${columnName(card.blockedBy.column)})`}</dd>
                    </>
                  )}
                </dl>
                {card.canRequestReview && (
                  <button type="button" className="button button-primary" disabled={requesting} onClick={() => void askReview()}>
                    {requesting ? 'Requesting…' : 'Request review'}
                  </button>
                )}
                {card.canCommit && column === 'in_process' && card.commits.length === 0 && (
                  <button
                    type="button"
                    className="link-button review-hint"
                    onClick={() => {
                      setTab('files')
                      document.getElementById('card-tab-files')?.focus()
                    }}
                  >
                    Add a commit to request a review
                  </button>
                )}
                <details className="more-facts">
                  <summary>More details</summary>
                  <dl className="details card-facts">
                    <dt>Type</dt>
                    <dd>{TYPES[card.type]}</dd>
                    <dt>Category</dt>
                    <dd>{card.category}</dd>
                    {card.estimate > 0 && (
                      <>
                        <dt>Estimate</dt>
                        <dd>{`${card.estimate} h`}</dd>
                      </>
                    )}
                    {card.labels.length > 0 && (
                      <>
                        <dt>Labels</dt>
                        <dd className="chips">
                          {card.labels.map((l) => (
                            <span key={l} className="chip">
                              {l}
                            </span>
                          ))}
                        </dd>
                      </>
                    )}
                    <dt>Created</dt>
                    <dd>{`${personName(card.createdBy)}, ${formatTime(card.createdAt)}`}</dd>
                  </dl>
                </details>
              </div>
            </div>

            <div {...panel('files')} className="card-panel">
              <Commits card={card} add={(url) => run(() => api.addCommit(project.id, id, url))} remove={(commitId) => run(() => api.removeCommit(project.id, id, commitId))} />
              {documents('architecture', 'Architecture')}
              {documents('prototype', 'Prototype')}
            </div>

            <div {...panel('history')} className="card-panel">
              {card.reviews.length > 1 && (
                <Section title="Earlier reviews">
                  <ul className="history" aria-label="Earlier reviews">
                    {card.reviews.slice(1).map((r) => (
                      <li key={r.id}>
                        <span>
                          {reviewLink(r)} by {personName(r.reviewer)}
                        </span>
                        <time dateTime={r.createdAt}>{formatTime(r.createdAt)}</time>
                      </li>
                    ))}
                  </ul>
                </Section>
              )}
              <ul className="history" aria-label="History">
                {card.activity.map((a, i) => (
                  <li key={card.activity.length - i}>
                    <span>
                      <strong>{personName(a.actor)}</strong> {describeActivity(a)}
                    </span>
                    <time dateTime={a.createdAt}>{formatTime(a.createdAt)}</time>
                  </li>
                ))}
              </ul>
            </div>
          </>
        )}
      </div>

      {card && asking?.kind === 'edit' && (
        <CardFormDialog
          card={card}
          project={project}
          cards={cards}
          onClose={() => setAsking(null)}
          onSubmit={async (_, changes) => {
            await save(() => api.update(project.id, id, changes))
            setAsking(null)
          }}
        />
      )}
      {card && asking?.kind === 'delete' && (
        <ConfirmDialog
          title={`Delete ${card.publicId}?`}
          keepLabel="Keep card"
          confirmLabel="Delete card"
          busyLabel="Deleting…"
          onClose={() => setAsking(null)}
          onConfirm={async () => {
            await api.remove(project.id, id)
            onDeleted()
          }}
        >
          It will disappear from the board, with its comments and documents. Its ID is never used again.
        </ConfirmDialog>
      )}
      {asking?.kind === 'comment' && (
        <ConfirmDialog
          title="Delete this comment?"
          keepLabel="Keep comment"
          confirmLabel="Delete comment"
          busyLabel="Deleting…"
          onClose={() => setAsking(null)}
          onConfirm={async () => {
            await save(() => api.removeComment(project.id, id, asking.comment.id))
            setAsking(null)
          }}
        >
          Nobody will see it on this card any more.
        </ConfirmDialog>
      )}
      {asking?.kind === 'document' && (
        <ConfirmDialog
          title={`Remove ${asking.document.title}?`}
          keepLabel="Keep document"
          confirmLabel="Remove document"
          busyLabel="Removing…"
          onClose={() => setAsking(null)}
          onConfirm={async () => {
            await save(() => api.removeDocument(project.id, id, asking.document.id))
            setAsking(null)
          }}
        >
          It will no longer be listed on this card.
        </ConfirmDialog>
      )}
    </Dialog>
  )
}

function describeReview({ state, reviewer }: CardReview) {
  if (state === 'passed') return 'Passed'
  if (state === 'failed') return 'Changes needed'
  return state === 'pending' ? `Waiting for ${personName(reviewer)}` : `In review by ${personName(reviewer)}`
}

function Tabs({ tabs, current, onSelect }: { tabs: Tab[]; current: TabId; onSelect: (id: TabId) => void }) {
  function onKeyDown(e: KeyboardEvent<HTMLElement>) {
    const step = { ArrowRight: 1, ArrowLeft: -1 }[e.key]
    if (!step) return
    e.preventDefault()
    const next = tabs[(tabs.findIndex((t) => t.id === current) + step + tabs.length) % tabs.length]
    onSelect(next.id)
    document.getElementById(`card-tab-${next.id}`)?.focus()
  }

  return (
    <div className="tabs" role="tablist" aria-label="Card" onKeyDown={onKeyDown}>
      {tabs.map((t) => (
        <button key={t.id} id={`card-tab-${t.id}`} type="button" role="tab" className="tab" aria-selected={t.id === current} aria-controls={`card-panel-${t.id}`} tabIndex={t.id === current ? 0 : -1} onClick={() => onSelect(t.id)}>
          {t.name}
          {!!t.count && <span className="toolbar-count"> {t.count}</span>}
        </button>
      ))}
    </div>
  )
}

function AddButton({ children, onClick }: { children: ReactNode; onClick: () => void }) {
  return (
    <button type="button" className="link-button add-button" onClick={onClick}>
      <PlusIcon size={14} />
      {children}
    </button>
  )
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="card-section">
      <h3>{title}</h3>
      {children}
    </section>
  )
}

// A draft that is sent once at a time and cleared when it was saved.
function useDraft(send: (text: string) => Promise<boolean>) {
  const [text, setText] = useState('')
  const sending = useRef(false)
  useUnsavedChanges(text.trim() !== '')

  async function submit() {
    if (!text.trim() || sending.current) return
    sending.current = true
    if (await send(text.trim())) setText('')
    sending.current = false
  }
  return { text, setText, submit }
}

function Subtasks({
  card,
  add,
  toggle,
  remove,
}: {
  card: Card
  add: (title: string) => Promise<boolean>
  toggle: (id: string, done: boolean) => Promise<boolean>
  remove: (id: string) => Promise<boolean>
}) {
  const draft = useDraft(add)
  const [adding, setAdding] = useState(false)
  if (!card.canEdit && card.subtasks.length === 0) return null
  return (
    <Section title="Subtasks">
      {card.subtasks.length > 0 && (
        <ul className="document-list" aria-label="Subtasks">
          {card.subtasks.map((s) => (
            <li key={s.id}>
              <label className="check">
                <input type="checkbox" checked={s.done} disabled={!card.canEdit} onChange={(e) => void toggle(s.id, e.target.checked)} />
                <span className={s.done ? 'is-done' : undefined}>{s.title}</span>
              </label>
              {card.canEdit && (
                <button type="button" className="icon-button icon-button-quiet icon-button-danger" aria-label={`Remove ${s.title}`} title="Remove" onClick={() => void remove(s.id)}>
                  <TrashIcon size={14} />
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
      {card.canEdit && !adding && <AddButton onClick={() => setAdding(true)}>Add subtask</AddButton>}
      {card.canEdit && adding && (
        <form
          className="inline-form"
          onSubmit={(e) => {
            e.preventDefault()
            void draft.submit()
          }}
        >
          <Field id="card-subtask" label="New subtask" hideLabel placeholder="New subtask" autoFocus autoComplete="off" maxLength={200} value={draft.text} onChange={draft.setText} />
          <button type="submit" className="button">
            Add
          </button>
        </form>
      )}
    </Section>
  )
}

function Commits({ card, add, remove }: { card: Card; add: (url: string) => Promise<boolean>; remove: (id: string) => Promise<boolean> }) {
  const draft = useDraft(add)
  const [linkError, setLinkError] = useState('')
  const [adding, setAdding] = useState(false)

  function submit(e: FormEvent) {
    e.preventDefault()
    const ok = isLink(draft.text)
    setLinkError(ok ? '' : LINK_ERROR)
    if (ok) void draft.submit()
  }

  return (
    <Section title="Commits">
      {card.commits.length === 0 ? (
        <p className="muted-small document-empty">None yet. The card needs one before its review.</p>
      ) : (
        <CommitList commits={card.commits} onRemove={card.canCommit ? (x) => void remove(x) : undefined} />
      )}
      {card.canCommit && !adding && <AddButton onClick={() => setAdding(true)}>Add commit</AddButton>}
      {card.canCommit && adding && (
        <form className="inline-form" onSubmit={submit} noValidate>
          <Field id="card-commit" label="Commit link" hideLabel type="url" placeholder="https:// link to the commit" autoFocus autoComplete="off" maxLength={2000} value={draft.text} onChange={draft.setText} error={linkError} />
          <button type="submit" className="button">
            Add
          </button>
        </form>
      )}
    </Section>
  )
}

function Comments({ card, add, onRemove }: { card: Card; add: (body: string) => Promise<boolean>; onRemove: (comment: Comment) => void }) {
  const draft = useDraft(add)
  return (
    <Section title="Comments">
      {card.comments.length === 0 ? (
        !card.canComment && <p className="muted-small document-empty">No comments yet.</p>
      ) : (
        <ul className="comments" aria-label="Comments">
          {card.comments.map((c) => (
            <li key={c.id}>
              <Avatar name={c.author.username} src={c.author.profilePictureUrl} size={24} decorative />
              <div>
                <div className="comment-head">
                  <strong>{personName(c.author)}</strong>
                  <time className="muted-small" dateTime={c.createdAt}>
                    {formatTime(c.createdAt)}
                  </time>
                </div>
                <p className="project-description">{c.body}</p>
              </div>
              {c.canDelete && (
                <button type="button" className="icon-button icon-button-quiet icon-button-danger" aria-label="Delete comment" title="Delete comment" onClick={() => onRemove(c)}>
                  <TrashIcon size={14} />
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
      {card.canComment && (
        <form
          className="section-form comment-form"
          onSubmit={(e) => {
            e.preventDefault()
            void draft.submit()
          }}
        >
          <label htmlFor="card-comment" className="sr-only">
            Add a comment
          </label>
          <textarea id="card-comment" className="input input-area" rows={2} placeholder="Add a comment" maxLength={5000} value={draft.text} onChange={(e) => draft.setText(e.target.value)} />
          {draft.text.trim() && (
            <div>
              <button type="submit" className="button">
                Comment
              </button>
            </div>
          )}
        </form>
      )}
    </Section>
  )
}
