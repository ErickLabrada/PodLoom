import { useEffect, useRef, useState, type FormEvent } from 'react'
import { PRIORITIES, TYPES, type Card, type CardSummary, type CardType, type CardValues, type Priority } from '../api/cards'
import { personName, type Project } from '../api/projects'
import { errorMessage } from '../api/request'
import { useUnsavedChanges } from '../hooks/useUnsavedChanges'
import Dialog from './Dialog'
import DiscardChangesDialog from './DiscardChangesDialog'
import Field from './Field'

type Props = {
  // Missing for a new card.
  card?: Card
  project: Project
  // The board's cards: categories to suggest and cards that can block this one.
  cards: CardSummary[]
  onClose: () => void
  onSubmit: (values: CardValues, changes: Partial<CardValues>) => Promise<void>
}

const parseLabels = (text: string) => text.split(',').map((l) => l.trim()).filter(Boolean)

const same = (a: unknown, b: unknown) => (Array.isArray(a) && Array.isArray(b) ? a.length === b.length && a.every((x) => b.includes(x)) : a === b)

export default function CardFormDialog({ card, project, cards, onClose, onSubmit }: Props) {
  const [initial] = useState<CardValues>(() => ({
    title: card?.title ?? '',
    description: card?.description ?? '',
    category: card?.category ?? '',
    type: card?.type ?? 'task',
    priority: card?.priority ?? 'medium',
    dueDate: card?.dueDate ?? '',
    estimate: card?.estimate ?? 0,
    labels: card?.labels ?? [],
    assigneeIds: card?.assignees.map((p) => p.id) ?? [],
    blockedById: card?.blockedBy?.id ?? '',
  }))
  const [values, setValues] = useState(initial)
  const [estimate, setEstimate] = useState(initial.estimate ? String(initial.estimate) : '')
  const [labels, setLabels] = useState(initial.labels.join(', '))
  const [errors, setErrors] = useState<{ title?: string; category?: string; estimate?: string }>({})
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const [confirmingClose, setConfirmingClose] = useState(false)
  const titleRef = useRef<HTMLInputElement>(null)
  const categoryRef = useRef<HTMLInputElement>(null)
  const estimateRef = useRef<HTMLInputElement>(null)

  useEffect(() => titleRef.current?.focus(), [])

  const set = <K extends keyof CardValues>(key: K, value: CardValues[K]) => setValues((v) => ({ ...v, [key]: value }))

  const next: CardValues = {
    ...values,
    title: values.title.trim(),
    category: values.category.trim(),
    description: values.description.trim(),
    estimate: Number(estimate || 0),
    labels: parseLabels(labels),
  }
  const changes = Object.fromEntries(Object.entries(next).filter(([key, value]) => !same(value, initial[key as keyof CardValues]))) as Partial<CardValues>
  const dirty = Object.keys(changes).length > 0
  useUnsavedChanges(dirty)
  const requestClose = () => (dirty ? setConfirmingClose(true) : onClose())

  const categories = [...new Set(cards.map((c) => c.category))].sort((a, b) => a.localeCompare(b))
  const blockers = cards.filter((c) => c.id !== card?.id)
  const people = [project.manager, ...project.members]

  async function submit(e: FormEvent) {
    e.preventDefault()
    setFormError('')
    const problems = {
      title: next.title ? undefined : 'Enter the title.',
      category: next.category ? undefined : 'Enter the category.',
      estimate: estimateRef.current?.validity.badInput || !(next.estimate >= 0 && next.estimate <= 10000) ? 'Enter a number of hours up to 10,000.' : undefined,
    }
    setErrors(problems)
    const first = problems.title ? titleRef : problems.category ? categoryRef : problems.estimate ? estimateRef : null
    if (first) return first.current?.focus()
    if (card && !dirty) return onClose()

    setBusy(true)
    try {
      await onSubmit(next, changes)
    } catch (err) {
      setBusy(false)
      setFormError(errorMessage(err))
    }
  }

  return (
    <Dialog title={card ? `Edit ${card.publicId}` : 'New card'} onClose={requestClose} busy={busy} wide>
      <form className="dialog-form" onSubmit={submit} noValidate>
        {formError && (
          <p className="form-alert" role="alert">
            {formError}
          </p>
        )}
        <Field id="card-title" label="Title" autoComplete="off" maxLength={200} value={values.title} onChange={(v) => set('title', v)} error={errors.title} ref={titleRef} />
        <div className="form-field">
          <label htmlFor="card-description">Description (optional)</label>
          <textarea id="card-description" className="input input-area" rows={4} maxLength={10000} value={values.description} onChange={(e) => set('description', e.target.value)} />
        </div>
        <div className="form-row">
          <Field
            id="card-category"
            label="Category"
            autoComplete="off"
            maxLength={40}
            list="card-categories"
            value={values.category}
            onChange={(v) => set('category', v)}
            error={errors.category}
            hint={card ? undefined : 'Its first 3 letters start the card ID.'}
            ref={categoryRef}
          />
          <datalist id="card-categories">
            {categories.map((c) => (
              <option key={c} value={c} />
            ))}
          </datalist>
          <Field id="card-labels" label="Labels (optional)" autoComplete="off" value={labels} onChange={setLabels} hint="Separate them with commas." />
        </div>
        <div className="form-row">
          <div className="form-field">
            <label htmlFor="card-type">Type</label>
            <select id="card-type" className="input" value={values.type} onChange={(e) => set('type', e.target.value as CardType)}>
              {Object.entries(TYPES).map(([id, name]) => (
                <option key={id} value={id}>
                  {name}
                </option>
              ))}
            </select>
          </div>
          <div className="form-field">
            <label htmlFor="card-priority">Priority</label>
            <select id="card-priority" className="input" value={values.priority} onChange={(e) => set('priority', e.target.value as Priority)}>
              {Object.entries(PRIORITIES).map(([id, name]) => (
                <option key={id} value={id}>
                  {name}
                </option>
              ))}
            </select>
          </div>
        </div>
        <div className="form-row">
          <Field id="card-due" label="Due date (optional)" type="date" value={values.dueDate} onChange={(v) => set('dueDate', v)} />
          <Field id="card-estimate" label="Estimate in hours (optional)" type="number" min={0} max={10000} step="any" value={estimate} onChange={setEstimate} error={errors.estimate} ref={estimateRef} />
        </div>
        <div className="form-field">
          <label htmlFor="card-blocker">Blocked by (optional)</label>
          <select id="card-blocker" className="input" value={values.blockedById} onChange={(e) => set('blockedById', e.target.value)}>
            <option value="">Nothing</option>
            {blockers.map((c) => (
              <option key={c.id} value={c.id}>
                {c.publicId} {c.title}
              </option>
            ))}
          </select>
        </div>
        <fieldset className="access-section">
          <legend>Assigned to</legend>
          <ul className="people-picker">
            {people.map((p) => (
              <li key={p.id}>
                <label className="check">
                  <input
                    type="checkbox"
                    checked={values.assigneeIds.includes(p.id)}
                    onChange={(e) => set('assigneeIds', e.target.checked ? [...values.assigneeIds, p.id] : values.assigneeIds.filter((id) => id !== p.id))}
                  />
                  <span>{personName(p)}</span>
                  <span className="muted-small">@{p.username}</span>
                </label>
              </li>
            ))}
          </ul>
        </fieldset>
        <div className="dialog-actions">
          <button type="button" className="button" onClick={requestClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className="button button-primary" disabled={busy}>
            {busy && <span className="spinner" aria-hidden="true" />}
            {busy ? 'Saving…' : card ? 'Save card' : 'Create card'}
          </button>
        </div>
      </form>
      {confirmingClose && <DiscardChangesDialog onKeep={() => setConfirmingClose(false)} onDiscard={onClose} />}
    </Dialog>
  )
}
