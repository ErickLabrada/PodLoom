import { useEffect, useRef, useState, type DragEvent, type FormEvent } from 'react'
import { ApiError, AVATAR_TYPES, validateAvatar, type ProfileChanges, type User, type UsersApi } from '../api/users'
import Avatar from '../components/Avatar'
import CopyField from '../components/CopyField'
import Dialog from '../components/Dialog'
import Field from '../components/Field'
import { UploadIcon } from '../components/icons'
import PasswordField from '../components/PasswordField'
import { useUnsavedChanges } from '../hooks/useUnsavedChanges'
import { hasErrors, passwordErrors, requiredError, usernameError, type PasswordErrors } from '../validation'

type Props = {
  api: Pick<UsersApi, 'me' | 'updateMe' | 'changePassword' | 'uploadAvatar' | 'removeAvatar' | 'generateApiKey' | 'deleteApiKey'>
  onUserChange: (user: User) => void
}

function useNotice() {
  const [notice, setNotice] = useState('')
  useEffect(() => {
    if (!notice) return
    const t = setTimeout(() => setNotice(''), 4000)
    return () => clearTimeout(t)
  }, [notice])
  return [notice, setNotice] as const
}

const message = (err: unknown) => (err instanceof ApiError ? err.message : 'Something went wrong. Try again.')

export default function ProfilePage({ api, onUserChange }: Props) {
  const [me, setMe] = useState<User | null>(null)
  const [loadError, setLoadError] = useState('')
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    let cancelled = false
    api
      .me()
      .then((u) => !cancelled && setMe(u))
      .catch((e: unknown) => !cancelled && setLoadError(message(e)))
    return () => {
      cancelled = true
    }
  }, [api, attempt])

  function update(user: User) {
    setMe(user)
    onUserChange(user)
  }

  if (loadError) {
    return (
      <div className="page-message" role="alert">
        <p>{loadError}</p>
        <button
          type="button"
          className="button"
          onClick={() => {
            setLoadError('')
            setAttempt((n) => n + 1)
          }}
        >
          Try again
        </button>
      </div>
    )
  }
  if (!me) {
    return (
      <p className="page-message" role="status">
        <span className="spinner" aria-hidden="true" />
        Loading your profile…
      </p>
    )
  }

  return (
    <div className="page profile">
      <PictureSection me={me} api={api} onChange={update} />
      <section className="profile-section">
        <SectionHead title="Account" description="Your email and roles are set by an admin." />
        <dl className="details">
          <dt>Name</dt>
          <dd>{`${me.names} ${me.lastNames}`.trim()}</dd>
          <dt>Email</dt>
          <dd>{me.email}</dd>
          <dt>Roles</dt>
          <dd>
            {me.roles.length ? (
              <span className="chips">
                {me.roles.map((r) => (
                  <span key={r} className="chip">
                    {r}
                  </span>
                ))}
              </span>
            ) : (
              'No roles'
            )}
          </dd>
        </dl>
      </section>
      <DetailsSection me={me} api={api} onChange={update} />
      <PasswordSection api={api} />
      <ApiKeySection api={api} />
    </div>
  )
}

function SectionHead({ title, description }: { title: string; description: string }) {
  return (
    <div className="section-head">
      <h2>{title}</h2>
      <p>{description}</p>
    </div>
  )
}

function PictureSection({ me, api, onChange }: { me: User; api: Props['api']; onChange: (u: User) => void }) {
  const [pending, setPending] = useState<{ file: File; url: string } | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [dragging, setDragging] = useState(false)
  const [notice, setNotice] = useNotice()
  const input = useRef<HTMLInputElement>(null)
  useUnsavedChanges(pending !== null)

  useEffect(() => () => {
    if (pending) URL.revokeObjectURL(pending.url)
  }, [pending])

  function choose(file: File | undefined) {
    if (input.current) input.current.value = ''
    if (!file) return
    const problem = validateAvatar(file)
    setError(problem ?? '')
    if (problem) return
    setPending({ file, url: URL.createObjectURL(file) })
  }

  function onDrop(e: DragEvent) {
    e.preventDefault()
    setDragging(false)
    if (!busy) choose(e.dataTransfer.files[0])
  }

  async function save() {
    if (!pending) return
    setBusy(true)
    setError('')
    try {
      onChange(await api.uploadAvatar(pending.file))
      setPending(null)
      setNotice('Profile picture updated')
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  async function remove() {
    setBusy(true)
    setError('')
    try {
      onChange(await api.removeAvatar())
      setNotice('Profile picture removed')
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="profile-section">
      <SectionHead title="Profile picture" description="PNG, JPEG or WebP, up to 2 MB. Drop an image on the picture or choose one." />
      <div className="picture-row">
        <div
          className={`drop-zone${dragging ? ' is-dragging' : ''}`}
          data-testid="avatar-drop"
          onDragOver={(e) => {
            e.preventDefault()
            setDragging(true)
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={onDrop}
        >
          {pending ? (
            <img className="avatar" style={{ width: 64, height: 64 }} src={pending.url} alt="New profile picture preview" />
          ) : (
            <Avatar key={me.profilePictureUrl} name={me.username} src={me.profilePictureUrl} size={64} />
          )}
        </div>
        <div className="picture-controls">
          <div className="button-row">
            {pending ? (
              <>
                <button type="button" className="button button-primary" onClick={save} disabled={busy}>
                  {busy && <span className="spinner" aria-hidden="true" />}
                  {busy ? 'Uploading…' : 'Save picture'}
                </button>
                <button type="button" className="button" onClick={() => setPending(null)} disabled={busy}>
                  Cancel
                </button>
              </>
            ) : (
              <>
                <input
                  ref={input}
                  id="avatar-file"
                  className="sr-only file-input"
                  type="file"
                  accept={AVATAR_TYPES.join(',')}
                  onChange={(e) => choose(e.target.files?.[0])}
                  disabled={busy}
                />
                <label htmlFor="avatar-file" className="button">
                  <UploadIcon size={14} />
                  Choose a picture
                </label>
                {me.profilePictureUrl && (
                  <button type="button" className="button button-quiet-danger" onClick={remove} disabled={busy}>
                    Remove picture
                  </button>
                )}
              </>
            )}
          </div>
          {error && (
            <p className="field-error" role="alert">
              {error}
            </p>
          )}
          <p className="notice" aria-live="polite">
            {notice}
          </p>
        </div>
      </div>
    </section>
  )
}

type Details = { username: string; names: string; lastNames: string }
type DetailsErrors = Partial<Record<keyof Details, string>>
const detailsOrder: (keyof Details)[] = ['username', 'names', 'lastNames']

function DetailsSection({ me, api, onChange }: { me: User; api: Props['api']; onChange: (u: User) => void }) {
  const [values, setValues] = useState<Details>({ username: me.username, names: me.names, lastNames: me.lastNames })
  const [errors, setErrors] = useState<DetailsErrors>({})
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useNotice()
  const refs = { username: useRef<HTMLInputElement>(null), names: useRef<HTMLInputElement>(null), lastNames: useRef<HTMLInputElement>(null) }

  const set = (key: keyof Details) => (value: string) => setValues((v) => ({ ...v, [key]: value }))
  useUnsavedChanges(detailsOrder.some((k) => values[k].trim() !== me[k]))

  function show(next: DetailsErrors) {
    setErrors(next)
    const first = detailsOrder.find((k) => next[k])
    if (first) refs[first].current?.focus()
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setFormError('')
    const trimmed: Details = { username: values.username.trim(), names: values.names.trim(), lastNames: values.lastNames.trim() }
    const found: DetailsErrors = {
      username: usernameError(trimmed.username),
      names: requiredError(trimmed.names, 'first names'),
      lastNames: requiredError(trimmed.lastNames, 'last names'),
    }
    if (hasErrors(found)) return show(found)
    setErrors({})

    const changes: ProfileChanges = {}
    for (const key of detailsOrder) if (trimmed[key] !== me[key]) changes[key] = trimmed[key]
    if (Object.keys(changes).length === 0) return setNotice('Nothing to save')

    setBusy(true)
    try {
      onChange(await api.updateMe(changes))
      setNotice('Details saved')
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) show({ username: 'This username is taken.' })
      else setFormError(message(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="profile-section">
      <SectionHead title="Details" description="How you appear to your team." />
      <form className="section-form" onSubmit={submit} noValidate>
        {formError && (
          <p className="form-alert" role="alert">
            {formError}
          </p>
        )}
        <div className="field-grid">
          <Field id="profile-username" label="Username" autoComplete="username" spellCheck={false} value={values.username} onChange={set('username')} error={errors.username} ref={refs.username} />
          <Field id="profile-names" label="First names" autoComplete="given-name" value={values.names} onChange={set('names')} error={errors.names} ref={refs.names} />
          <Field id="profile-last-names" label="Last names" autoComplete="family-name" value={values.lastNames} onChange={set('lastNames')} error={errors.lastNames} ref={refs.lastNames} />
        </div>
        <div className="button-row">
          <button type="submit" className="button button-primary" disabled={busy}>
            {busy ? 'Saving…' : 'Save details'}
          </button>
          <p className="notice" aria-live="polite">
            {notice}
          </p>
        </div>
      </form>
    </section>
  )
}

function PasswordSection({ api }: { api: Props['api'] }) {
  const [values, setValues] = useState({ current: '', next: '', confirm: '' })
  const [errors, setErrors] = useState<PasswordErrors>({})
  const [busy, setBusy] = useState(false)
  const [formError, setFormError] = useState('')
  const [notice, setNotice] = useNotice()
  const refs = { current: useRef<HTMLInputElement>(null), next: useRef<HTMLInputElement>(null), confirm: useRef<HTMLInputElement>(null) }

  function show(next: PasswordErrors) {
    setErrors(next)
    const first = (['current', 'next', 'confirm'] as const).find((k) => next[k])
    if (first) refs[first].current?.focus()
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setFormError('')
    const found = passwordErrors(values.current, values.next, values.confirm)
    if (hasErrors(found)) return show(found)
    show({})
    setBusy(true)
    try {
      await api.changePassword(values.current, values.next)
      setValues({ current: '', next: '', confirm: '' })
      setNotice('Password changed')
    } catch (err) {
      if (err instanceof ApiError && /current password/i.test(err.message)) show({ current: err.message })
      else if (err instanceof ApiError && err.status === 400) show({ next: err.message })
      else setFormError(message(err))
    } finally {
      setBusy(false)
    }
  }

  const set = (key: keyof typeof values) => (value: string) => setValues((v) => ({ ...v, [key]: value }))
  useUnsavedChanges(Object.values(values).some((v) => v !== ''))

  return (
    <section className="profile-section">
      <SectionHead title="Password" description="At least 8 characters, different from the current one." />
      <form className="section-form" onSubmit={submit} noValidate>
        {formError && (
          <p className="form-alert" role="alert">
            {formError}
          </p>
        )}
        <div className="field-grid">
          <PasswordField id="current-password" label="Current password" autoComplete="current-password" value={values.current} onChange={set('current')} error={errors.current} ref={refs.current} />
        <PasswordField id="new-password" label="New password" autoComplete="new-password" value={values.next} onChange={set('next')} error={errors.next} ref={refs.next} />
        <PasswordField id="confirm-password" label="Confirm new password" autoComplete="new-password" value={values.confirm} onChange={set('confirm')} error={errors.confirm} ref={refs.confirm} />
        </div>
        <div className="button-row">
          <button type="submit" className="button button-primary" disabled={busy}>
            {busy ? 'Saving…' : 'Change password'}
          </button>
          <p className="notice" aria-live="polite">
            {notice}
          </p>
        </div>
      </form>
    </section>
  )
}

// Always this text: the page never asks the server about the key.
const API_KEY_MASK = 'key-xxxxxxxxx'

type ApiKeyDialog = { kind: 'generate' } | { kind: 'generated'; key: string } | { kind: 'delete' } | null

function ApiKeySection({ api }: { api: Props['api'] }) {
  const [dialog, setDialog] = useState<ApiKeyDialog>(null)
  const [deleted, setDeleted] = useState(false)
  const [notice, setNotice] = useNotice()
  const close = () => setDialog(null)

  return (
    <section className="profile-section">
      <SectionHead title="API key" description="Lets scripts and tools act as you. Send it in the api-key header. You can have one at a time." />
      <div className="button-row">
        {deleted ? <span className="muted api-key">No key</span> : <code className="api-key">{API_KEY_MASK}</code>}
        <button type="button" className="button" onClick={() => setDialog({ kind: 'generate' })}>
          Generate new key
        </button>
        {!deleted && (
          <button type="button" className="button button-quiet-danger" onClick={() => setDialog({ kind: 'delete' })}>
            Delete key
          </button>
        )}
        <p className="notice" aria-live="polite">
          {notice}
        </p>
      </div>
      {dialog?.kind === 'generate' && (
        <PasswordDialog
          key="generate"
          title="Generate a new API key?"
          description="If you already have a key, it stops working right away."
          submitLabel="Generate key"
          busyLabel="Generating…"
          onClose={close}
          onSubmit={async (password) => {
            const key = await api.generateApiKey(password)
            setDeleted(false)
            setDialog({ kind: 'generated', key })
          }}
        />
      )}
      {dialog?.kind === 'delete' && (
        <PasswordDialog
          key="delete"
          title="Delete your API key?"
          description="Anything using it stops working right away. This can't be undone."
          submitLabel="Delete key"
          busyLabel="Deleting…"
          danger
          onClose={close}
          onSubmit={async (password) => {
            await api.deleteApiKey(password)
            setDeleted(true)
            setDialog(null)
            setNotice('API key deleted')
          }}
        />
      )}
      {dialog?.kind === 'generated' && (
        <Dialog title="API key generated" onClose={close}>
          <div className="dialog-form">
            <p>Copy it now and keep it somewhere safe. It won't be shown again.</p>
            <CopyField id="api-key" label="API key" what="API key" value={dialog.key} />
            <div className="dialog-actions">
              <button type="button" className="button button-primary" onClick={close}>
                Done
              </button>
            </div>
          </div>
        </Dialog>
      )}
    </section>
  )
}

type PasswordDialogProps = {
  title: string
  description: string
  submitLabel: string
  busyLabel: string
  danger?: boolean
  onClose: () => void
  onSubmit: (password: string) => Promise<void>
}

// Asks for the password again before a sensitive change.
function PasswordDialog({ title, description, submitLabel, busyLabel, danger = false, onClose, onSubmit }: PasswordDialogProps) {
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const field = useRef<HTMLInputElement>(null)
  useEffect(() => field.current?.focus(), [])

  function reject(text: string) {
    setError(text)
    field.current?.focus()
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (busy) return
    setFormError('')
    if (!password) return reject('Enter your password.')
    setBusy(true)
    try {
      await onSubmit(password)
    } catch (err) {
      if (err instanceof ApiError && err.status === 400) reject(err.message)
      else setFormError(message(err))
      setBusy(false)
    }
  }

  return (
    <Dialog title={title} onClose={onClose} busy={busy}>
      <form className="dialog-form" onSubmit={submit} noValidate>
        <p>{description}</p>
        {formError && (
          <p className="form-alert" role="alert">
            {formError}
          </p>
        )}
        <PasswordField
          id="api-key-password"
          label="Your password"
          autoComplete="current-password"
          value={password}
          onChange={(value) => {
            setPassword(value)
            setError('')
          }}
          error={error}
          ref={field}
        />
        <div className="dialog-actions">
          <button type="button" className="button" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className={`button ${danger ? 'button-danger' : 'button-primary'}`} disabled={busy}>
            {busy && <span className="spinner" aria-hidden="true" />}
            {busy ? busyLabel : submitLabel}
          </button>
        </div>
      </form>
    </Dialog>
  )
}
