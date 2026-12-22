import { useEffect, useRef, useState, type DragEvent, type FormEvent, type ReactNode } from 'react'
import { ApiError, AVATAR_TYPES, validateAvatar, type ProfileChanges, type User, type UsersApi } from '../api/users'
import Avatar from '../components/Avatar'
import CopyField from '../components/CopyField'
import Dialog from '../components/Dialog'
import DiscardChangesDialog from '../components/DiscardChangesDialog'
import Field from '../components/Field'
import { PencilIcon } from '../components/icons'
import PasswordField from '../components/PasswordField'
import { useNotice } from '../hooks/useNotice'
import { useUnsavedChanges } from '../hooks/useUnsavedChanges'
import { hasErrors, passwordErrors, requiredError, usernameError, type PasswordErrors } from '../validation'

type Props = {
  api: Pick<UsersApi, 'me' | 'updateMe' | 'changePassword' | 'uploadAvatar' | 'removeAvatar' | 'generateApiKey' | 'deleteApiKey'>
  onUserChange: (user: User) => void
}

const message = (err: unknown) => (err instanceof ApiError ? err.message : 'Something went wrong. Try again.')

export default function ProfilePage({ api, onUserChange }: Props) {
  const [me, setMe] = useState<User | null>(null)
  const [loadError, setLoadError] = useState('')
  const [attempt, setAttempt] = useState(0)
  const [dialog, setDialog] = useState<'profile' | 'password' | null>(null)
  const [notice, setNotice] = useNotice()
  const close = () => setDialog(null)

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
      <div className="identity">
        <Picture me={me} api={api} onChange={update} />
        <div className="identity-text">
          <h2>{`${me.names} ${me.lastNames}`.trim() || me.username}</h2>
          <p className="identity-facts">
            <span>@{me.username}</span>
            <span>{me.email}</span>
          </p>
          <div className="chips">
            {me.roles.length === 0 && <span className="muted-small">No roles</span>}
            {me.roles.map((r) => (
              <span key={r} className="chip">
                {r}
              </span>
            ))}
          </div>
        </div>
        <button type="button" className="button" onClick={() => setDialog('profile')}>
          <PencilIcon size={14} />
          Edit profile
        </button>
      </div>
      <div className="settings">
        <p className="notice" aria-live="polite">
          {notice}
        </p>
        <section className="setting">
          <SettingHead title="Password" />
          <button type="button" className="button" onClick={() => setDialog('password')}>
            Change password
          </button>
        </section>
        <ApiKeySetting api={api} onNotice={setNotice} />
      </div>

      {dialog === 'profile' && (
        <ProfileDialog
          me={me}
          onClose={close}
          onSave={async (changes) => {
            update(await api.updateMe(changes))
            close()
            setNotice('Profile saved')
          }}
        />
      )}
      {dialog === 'password' && (
        <ChangePasswordDialog
          onClose={close}
          onSave={async (current, next) => {
            await api.changePassword(current, next)
            close()
            setNotice('Password changed')
          }}
        />
      )}
    </div>
  )
}

function SettingHead({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="setting-head">
      <h3>{title}</h3>
      {children && <p>{children}</p>}
    </div>
  )
}

function Picture({ me, api, onChange }: { me: User; api: Props['api']; onChange: (u: User) => void }) {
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
    <div className="picture">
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
              <label htmlFor="avatar-file" className="link-button" title="PNG, JPEG or WebP, up to 2 MB. You can also drop an image on the picture.">
                Change picture
              </label>
              {me.profilePictureUrl && (
                <button type="button" className="link-button quiet-link" aria-label="Remove picture" onClick={remove} disabled={busy}>
                  Remove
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
  )
}

type Details = { username: string; names: string; lastNames: string }
type DetailsErrors = Partial<Record<keyof Details, string>>
const detailsOrder: (keyof Details)[] = ['username', 'names', 'lastNames']

function ProfileDialog({ me, onClose, onSave }: { me: User; onClose: () => void; onSave: (changes: ProfileChanges) => Promise<void> }) {
  const [values, setValues] = useState<Details>({ username: me.username, names: me.names, lastNames: me.lastNames })
  const [errors, setErrors] = useState<DetailsErrors>({})
  const refs = { username: useRef<HTMLInputElement>(null), names: useRef<HTMLInputElement>(null), lastNames: useRef<HTMLInputElement>(null) }
  const set = (key: keyof Details) => (value: string) => setValues((v) => ({ ...v, [key]: value }))

  function show(next: DetailsErrors) {
    setErrors(next)
    const first = detailsOrder.find((k) => next[k])
    if (first) refs[first].current?.focus()
  }

  async function submit() {
    const trimmed: Details = { username: values.username.trim(), names: values.names.trim(), lastNames: values.lastNames.trim() }
    const found: DetailsErrors = {
      username: usernameError(trimmed.username),
      names: requiredError(trimmed.names, 'first names'),
      lastNames: requiredError(trimmed.lastNames, 'last names'),
    }
    show(found)
    if (hasErrors(found)) return

    const changes: ProfileChanges = {}
    for (const key of detailsOrder) if (trimmed[key] !== me[key]) changes[key] = trimmed[key]
    if (Object.keys(changes).length === 0) return onClose()
    try {
      await onSave(changes)
    } catch (err) {
      if (!(err instanceof ApiError && err.status === 409)) throw err
      show({ username: 'This username is taken.' })
    }
  }

  return (
    <FormDialog title="Edit profile" submitLabel="Save profile" busyLabel="Saving…" dirty={detailsOrder.some((k) => values[k].trim() !== me[k])} onClose={onClose} onSubmit={submit}>
      <div className="form-row">
        <Field id="profile-names" label="First names" autoComplete="given-name" value={values.names} onChange={set('names')} error={errors.names} ref={refs.names} />
        <Field id="profile-last-names" label="Last names" autoComplete="family-name" value={values.lastNames} onChange={set('lastNames')} error={errors.lastNames} ref={refs.lastNames} />
      </div>
      <Field id="profile-username" label="Username" autoComplete="username" spellCheck={false} value={values.username} onChange={set('username')} error={errors.username} ref={refs.username} />
      <p className="muted-small">Your email and roles are set by an admin.</p>
    </FormDialog>
  )
}

function ChangePasswordDialog({ onClose, onSave }: { onClose: () => void; onSave: (current: string, next: string) => Promise<void> }) {
  const [values, setValues] = useState({ current: '', next: '', confirm: '' })
  const [errors, setErrors] = useState<PasswordErrors>({})
  const refs = { current: useRef<HTMLInputElement>(null), next: useRef<HTMLInputElement>(null), confirm: useRef<HTMLInputElement>(null) }
  const set = (key: keyof typeof values) => (value: string) => setValues((v) => ({ ...v, [key]: value }))
  const first = refs.current
  useEffect(() => first.current?.focus(), [first])

  function show(next: PasswordErrors) {
    setErrors(next)
    const wrong = (['current', 'next', 'confirm'] as const).find((k) => next[k])
    if (wrong) refs[wrong].current?.focus()
  }

  async function submit() {
    const found = passwordErrors(values.current, values.next, values.confirm)
    show(found)
    if (hasErrors(found)) return
    try {
      await onSave(values.current, values.next)
    } catch (err) {
      if (!(err instanceof ApiError)) throw err
      if (/current password/i.test(err.message)) show({ current: err.message })
      else if (err.status === 400) show({ next: err.message })
      else throw err
    }
  }

  return (
    <FormDialog title="Change password" submitLabel="Change password" busyLabel="Saving…" dirty={Object.values(values).some((v) => v !== '')} onClose={onClose} onSubmit={submit}>
      <PasswordField id="current-password" label="Current password" autoComplete="current-password" value={values.current} onChange={set('current')} error={errors.current} ref={refs.current} />
      <PasswordField id="new-password" label="New password" autoComplete="new-password" value={values.next} onChange={set('next')} error={errors.next} ref={refs.next} />
      <PasswordField id="confirm-password" label="Confirm new password" autoComplete="new-password" value={values.confirm} onChange={set('confirm')} error={errors.confirm} ref={refs.confirm} />
      <p className="muted-small">At least 8 characters, different from the current one.</p>
    </FormDialog>
  )
}

// Always this text: the page never asks the server about the key.
const API_KEY_MASK = 'key-xxxxxxxxx'

type ApiKeyDialog = { kind: 'generate' } | { kind: 'generated'; key: string } | { kind: 'delete' } | null

function ApiKeySetting({ api, onNotice }: { api: Props['api']; onNotice: (text: string) => void }) {
  const [dialog, setDialog] = useState<ApiKeyDialog>(null)
  const [deleted, setDeleted] = useState(false)
  const close = () => setDialog(null)

  return (
    <section className="setting">
      <SettingHead title="API key">{deleted ? 'No key' : <code>{API_KEY_MASK}</code>}</SettingHead>
      <div className="button-row">
        <button type="button" className="button" onClick={() => setDialog({ kind: 'generate' })}>
          Generate new key
        </button>
        {!deleted && (
          <button type="button" className="button button-quiet-danger" onClick={() => setDialog({ kind: 'delete' })}>
            Delete key
          </button>
        )}
      </div>
      {dialog?.kind === 'generate' && (
        <PasswordDialog
          key="generate"
          title="Generate a new API key?"
          description="A key lets scripts and tools act as you. If you already have one, it stops working right away."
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
            onNotice('API key deleted')
          }}
        />
      )}
      {dialog?.kind === 'generated' && (
        <Dialog title="API key generated" onClose={close}>
          <div className="dialog-form">
            <p>Copy it now and keep it somewhere safe. It won't be shown again.</p>
            <p>Send it in the <code>api-key</code> header.</p>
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
  const field = useRef<HTMLInputElement>(null)
  useEffect(() => field.current?.focus(), [])

  function reject(text: string) {
    setError(text)
    field.current?.focus()
  }

  async function submit() {
    if (!password) return reject('Enter your password.')
    try {
      await onSubmit(password)
    } catch (err) {
      if (!(err instanceof ApiError && err.status === 400)) throw err
      reject(err.message)
    }
  }

  return (
    <FormDialog title={title} submitLabel={submitLabel} busyLabel={busyLabel} danger={danger} onClose={onClose} onSubmit={submit}>
      <p>{description}</p>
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
    </FormDialog>
  )
}

type FormDialogProps = {
  title: string
  submitLabel: string
  busyLabel: string
  danger?: boolean
  // Asks before closing.
  dirty?: boolean
  onClose: () => void
  // What it throws is shown above the fields.
  onSubmit: () => Promise<void> | void
  children: ReactNode
}

function FormDialog({ title, submitLabel, busyLabel, danger = false, dirty = false, onClose, onSubmit, children }: FormDialogProps) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [confirmingClose, setConfirmingClose] = useState(false)
  useUnsavedChanges(dirty)
  const requestClose = () => (dirty ? setConfirmingClose(true) : onClose())

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (busy) return
    setError('')
    setBusy(true)
    try {
      await onSubmit()
    } catch (err) {
      setError(message(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog title={title} onClose={requestClose} busy={busy}>
      <form className="dialog-form" onSubmit={submit} noValidate>
        {error && (
          <p className="form-alert" role="alert">
            {error}
          </p>
        )}
        {children}
        <div className="dialog-actions">
          <button type="button" className="button" onClick={requestClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className={`button ${danger ? 'button-danger' : 'button-primary'}`} disabled={busy}>
            {busy && <span className="spinner" aria-hidden="true" />}
            {busy ? busyLabel : submitLabel}
          </button>
        </div>
      </form>
      {confirmingClose && <DiscardChangesDialog onKeep={() => setConfirmingClose(false)} onDiscard={onClose} />}
    </Dialog>
  )
}
