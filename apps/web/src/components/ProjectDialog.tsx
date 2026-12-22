import { useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import { personName, type NewProject, type Person, type Project } from '../api/projects'
import { ApiError } from '../api/request'
import { useUnsavedChanges } from '../hooks/useUnsavedChanges'
import Dialog from './Dialog'
import DiscardChangesDialog from './DiscardChangesDialog'
import Field from './Field'
import { SearchIcon } from './icons'

export type ProjectChanges = { details: boolean; members: boolean; manager: boolean }

type Props = {
  // Missing for a new project.
  project?: Project
  loadPeople: () => Promise<Person[]>
  // Who manages the project unless someone else is chosen.
  managerId: string
  canChooseManager: boolean
  onClose: () => void
  onSubmit: (values: NewProject, changed: ProjectChanges) => Promise<void>
}

export default function ProjectDialog({ project, loadPeople, managerId: initialManager, canChooseManager, onClose, onSubmit }: Props) {
  const initialMembers = useMemo(() => new Set(project?.members.map((m) => m.id)), [project])
  const [title, setTitle] = useState(project?.title ?? '')
  const [description, setDescription] = useState(project?.description ?? '')
  const [managerId, setManagerId] = useState(initialManager)
  const [selected, setSelected] = useState(initialMembers)
  const [people, setPeople] = useState<Person[] | null>(null)
  const [query, setQuery] = useState('')
  const [titleError, setTitleError] = useState('')
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const [confirmingClose, setConfirmingClose] = useState(false)
  const titleRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (!project) titleRef.current?.focus()
  }, [project])

  useEffect(() => {
    let cancelled = false
    loadPeople()
      .then((list) => !cancelled && setPeople(list))
      .catch((e: unknown) => !cancelled && setFormError(e instanceof ApiError ? e.message : 'Could not load the people to choose from.'))
    return () => {
      cancelled = true
    }
  }, [loadPeople])

  // The manager is never listed as a member too.
  const memberIds = [...selected].filter((id) => id !== managerId)
  const changed: ProjectChanges = {
    details: title.trim() !== (project?.title ?? '') || description.trim() !== (project?.description ?? ''),
    members: memberIds.length !== initialMembers.size || memberIds.some((id) => !initialMembers.has(id)),
    manager: managerId !== initialManager,
  }
  const dirty = changed.details || changed.members || changed.manager
  useUnsavedChanges(dirty)
  const requestClose = () => (dirty ? setConfirmingClose(true) : onClose())

  const candidates = (people ?? []).filter((p) => p.id !== managerId)
  const q = query.trim().toLowerCase()
  const shown = candidates.filter((p) => `${personName(p)} @${p.username}`.toLowerCase().includes(q))

  function toggle(id: string, on: boolean) {
    setSelected((current) => {
      const next = new Set(current)
      if (on) next.add(id)
      else next.delete(id)
      return next
    })
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setFormError('')
    if (!title.trim()) {
      setTitleError('Enter the title.')
      titleRef.current?.focus()
      return
    }
    setTitleError('')
    if (project && !dirty) return onClose()

    setBusy(true)
    try {
      await onSubmit({ title: title.trim(), description: description.trim(), memberIds, managerId: canChooseManager ? managerId : undefined }, changed)
    } catch (err) {
      setBusy(false)
      setFormError(err instanceof ApiError ? err.message : 'Something went wrong. Try again.')
    }
  }

  return (
    <Dialog title={project ? `Edit ${project.title}` : 'New project'} onClose={requestClose} busy={busy} wide>
      <form className="dialog-form" onSubmit={submit} noValidate>
        {formError && (
          <p className="form-alert" role="alert">
            {formError}
          </p>
        )}
        <Field id="project-title" label="Title" autoComplete="off" maxLength={120} value={title} onChange={setTitle} error={titleError} ref={titleRef} />
        <div className="form-field">
          <label htmlFor="project-description">Description (optional)</label>
          <textarea id="project-description" className="input input-area" rows={3} maxLength={5000} value={description} onChange={(e) => setDescription(e.target.value)} />
        </div>
        {canChooseManager && (
          <div className="form-field">
            <label htmlFor="project-manager">Project manager</label>
            <select id="project-manager" className="input" value={managerId} disabled={!people} onChange={(e) => setManagerId(e.target.value)}>
              {(people ?? (project ? [project.manager] : []))
                .filter((p) => p.canManage || p.id === initialManager)
                .map((p) => (
                  <option key={p.id} value={p.id}>
                    {personName(p)} (@{p.username})
                  </option>
                ))}
            </select>
          </div>
        )}

        <fieldset className="access-section">
          <legend>
            Members
            <span className="muted-small" aria-live="polite">
              {memberIds.length} selected
            </span>
          </legend>
          {!people ? (
            !formError && (
              <p className="muted-small" role="status">
                Loading people…
              </p>
            )
          ) : (
            <>
              <div className="search">
                <SearchIcon size={14} />
                <label htmlFor="member-search" className="sr-only">
                  Search people
                </label>
                <input
                  id="member-search"
                  type="search"
                  className="input"
                  placeholder="Search people"
                  autoComplete="off"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && e.preventDefault()}
                />
              </div>
              <ul className="people-picker">
                {shown.map((p) => (
                  <li key={p.id}>
                    <label className="check">
                      <input type="checkbox" checked={selected.has(p.id)} onChange={(e) => toggle(p.id, e.target.checked)} />
                      <span>{personName(p)}</span>
                      <span className="muted-small">@{p.username}</span>
                    </label>
                  </li>
                ))}
              </ul>
              {shown.length === 0 && <p className="muted-small">{q ? `Nobody matches “${query.trim()}”.` : 'There is nobody else to add yet.'}</p>}
            </>
          )}
        </fieldset>

        <div className="dialog-actions">
          <button type="button" className="button" onClick={requestClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className="button button-primary" disabled={busy}>
            {busy && <span className="spinner" aria-hidden="true" />}
            {busy ? 'Saving…' : project ? 'Save project' : 'Create project'}
          </button>
        </div>
      </form>
      {confirmingClose && <DiscardChangesDialog onKeep={() => setConfirmingClose(false)} onDiscard={onClose} />}
    </Dialog>
  )
}
