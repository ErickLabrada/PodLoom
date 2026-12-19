import { useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import { groupPermissions, type Permission, type Role, type RolesApi } from '../api/roles'
import { ApiError, type CreatedUser, type Grant, type NewUser, type User, type UsersApi } from '../api/users'
import Avatar from '../components/Avatar'
import Dialog from '../components/Dialog'
import DiscardChangesDialog from '../components/DiscardChangesDialog'
import Field from '../components/Field'
import { useUnsavedChanges } from '../hooks/useUnsavedChanges'
import { CheckIcon, CopyIcon, KeyRoundIcon, PlusIcon, SearchIcon, TrashIcon, UsersIcon } from '../components/icons'
import { emailError, hasErrors, requiredError, usernameError } from '../validation'

type Props = {
  api: Pick<UsersApi, 'list' | 'create' | 'remove' | 'setRoles' | 'grant' | 'revoke'>
  // Roles and permissions to pick from in the Access dialog.
  rolesApi: Pick<RolesApi, 'list' | 'permissions'>
  currentUserId: string
  permissions: string[]
}

type DialogState = { kind: 'create' } | { kind: 'access'; userId: string } | { kind: 'created'; created: CreatedUser } | { kind: 'delete'; user: User } | null

const fullName = (u: User) => `${u.names} ${u.lastNames}`.trim()

function matches(u: User, query: string) {
  const q = query.trim().toLowerCase()
  if (!q) return true
  return [fullName(u), u.username, u.email, ...u.roles].some((v) => v.toLowerCase().includes(q))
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

export default function UsersPage({ api, rolesApi, currentUserId, permissions }: Props) {
  const [users, setUsers] = useState<User[] | null>(null)
  const [loadError, setLoadError] = useState('')
  const [attempt, setAttempt] = useState(0)
  const [query, setQuery] = useState('')
  const [dialog, setDialog] = useState<DialogState>(null)
  const [notice, setNotice] = useNotice()

  const can = {
    create: permissions.includes('users:create'),
    remove: permissions.includes('users:delete'),
    access: permissions.includes('users:update'),
  }
  const hasActions = can.remove || can.access
  const replaceUser = (next: User) => setUsers((list) => (list ?? []).map((u) => (u.id === next.id ? next : u)))

  useEffect(() => {
    let cancelled = false
    api
      .list()
      .then((list) => !cancelled && setUsers(list))
      .catch((e: unknown) => !cancelled && setLoadError(e instanceof ApiError ? e.message : 'Could not load users.'))
    return () => {
      cancelled = true
    }
  }, [api, attempt])

  const shown = useMemo(() => (users ?? []).filter((u) => matches(u, query)), [users, query])

  function retry() {
    setLoadError('')
    setUsers(null)
    setAttempt((n) => n + 1)
  }

  if (loadError) {
    return (
      <div className="page-message" role="alert">
        <p>{loadError}</p>
        <button type="button" className="button" onClick={retry}>
          Try again
        </button>
      </div>
    )
  }

  if (!users) {
    return (
      <p className="page-message" role="status">
        <span className="spinner" aria-hidden="true" />
        Loading users…
      </p>
    )
  }

  const count = query.trim() ? `${shown.length} of ${users.length} users` : `${users.length} ${users.length === 1 ? 'user' : 'users'}`

  return (
    <div className="page">
      <div className="toolbar">
        <div className="search">
          <SearchIcon size={14} />
          <label htmlFor="user-search" className="sr-only">
            Search users
          </label>
          <input id="user-search" type="search" className="input" placeholder="Search users" value={query} onChange={(e) => setQuery(e.target.value)} autoComplete="off" />
        </div>
        <span className="toolbar-count">{count}</span>
        <p className="notice" aria-live="polite">
          {notice}
        </p>
        {can.create && (
          <button type="button" className="button button-primary" onClick={() => setDialog({ kind: 'create' })}>
            <PlusIcon size={14} />
            New user
          </button>
        )}
      </div>

      {users.length === 0 ? (
        <div className="empty-state">
          <span className="empty-icon" aria-hidden="true">
            <UsersIcon size={20} />
          </span>
          <h2>No users yet</h2>
          {can.create && <p>Create the first account with New user.</p>}
        </div>
      ) : (
        <div className="table-wrap">
          <table className="table">
            <caption className="sr-only">Users</caption>
            <thead>
              <tr>
                <th scope="col">Name</th>
                <th scope="col">Email</th>
                <th scope="col">Roles</th>
                {hasActions && (
                  <th scope="col">
                    <span className="sr-only">Actions</span>
                  </th>
                )}
              </tr>
            </thead>
            <tbody>
              {shown.map((u) => (
                <tr key={u.id}>
                  <td>
                    <div className="user-cell">
                      <Avatar name={u.username} src={u.profilePictureUrl} size={24} decorative />
                      <div className="user-cell-text">
                        <span className="user-cell-name">{fullName(u)}</span>
                        <span className="muted-small">@{u.username}</span>
                      </div>
                    </div>
                  </td>
                  <td className="cell-email">{u.email}</td>
                  <td>
                    {u.roles.length ? (
                      <span className="chips">
                        {u.roles.map((r) => (
                          <span key={r} className="chip">
                            {r}
                          </span>
                        ))}
                      </span>
                    ) : (
                      <span className="muted-small">No roles</span>
                    )}
                  </td>
                  {hasActions && (
                    <td className="cell-actions">
                      {can.access && (
                        <button
                          type="button"
                          className="icon-button icon-button-quiet"
                          aria-label={`Access for ${u.username}`}
                          title="Roles and permissions"
                          onClick={() => setDialog({ kind: 'access', userId: u.id })}
                        >
                          <KeyRoundIcon size={14} />
                        </button>
                      )}
                      {can.remove && (
                        <button
                          type="button"
                          className="icon-button icon-button-quiet icon-button-danger"
                          aria-label={`Delete ${u.username}`}
                          title={u.id === currentUserId ? "You can't delete your own account" : 'Delete'}
                          disabled={u.id === currentUserId}
                          onClick={() => setDialog({ kind: 'delete', user: u })}
                        >
                          <TrashIcon size={14} />
                        </button>
                      )}
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
          {shown.length === 0 && <p className="table-empty">No users match “{query.trim()}”.</p>}
        </div>
      )}

      {dialog?.kind === 'create' && (
        <UserFormDialog
          title="New user"
          submitLabel="Create user"
          busyLabel="Creating…"
          onClose={() => setDialog(null)}
          onSubmit={async (values) => {
            const created = await api.create(values)
            setUsers((list) => [...(list ?? []), created.user])
            setDialog({ kind: 'created', created })
          }}
        />
      )}
      {dialog?.kind === 'access' && (() => {
        const target = users.find((u) => u.id === dialog.userId)
        return target ? (
          <AccessDialog user={target} isSelf={target.id === currentUserId} api={api} rolesApi={rolesApi} onChange={replaceUser} onClose={() => setDialog(null)} />
        ) : null
      })()}
      {dialog?.kind === 'created' && <CreatedDialog created={dialog.created} onClose={() => setDialog(null)} />}
      {dialog?.kind === 'delete' && (
        <DeleteDialog
          user={dialog.user}
          onClose={() => setDialog(null)}
          onConfirm={async () => {
            await api.remove(dialog.user.id)
            setUsers((list) => (list ?? []).filter((u) => u.id !== dialog.user.id))
            setDialog(null)
            setNotice('User deleted')
          }}
        />
      )}
    </div>
  )
}

type FormErrors = Partial<Record<keyof NewUser, string>>
const order: (keyof NewUser)[] = ['email', 'username', 'names', 'lastNames']

function UserFormDialog({
  title,
  submitLabel,
  busyLabel,
  onClose,
  onSubmit,
}: {
  title: string
  submitLabel: string
  busyLabel: string
  onClose: () => void
  onSubmit: (values: NewUser) => Promise<void>
}) {
  const [values, setValues] = useState<NewUser>({
    email: '',
    username: '',
    names: '',
    lastNames: '',
  })
  const [errors, setErrors] = useState<FormErrors>({})
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const refs = {
    email: useRef<HTMLInputElement>(null),
    username: useRef<HTMLInputElement>(null),
    names: useRef<HTMLInputElement>(null),
    lastNames: useRef<HTMLInputElement>(null),
  }

  const set = (key: keyof NewUser) => (value: string) => setValues((v) => ({ ...v, [key]: value }))
  const dirty = order.some((k) => values[k].trim() !== '')
  const [confirmingClose, setConfirmingClose] = useState(false)
  useUnsavedChanges(dirty)

  const requestClose = () => (dirty ? setConfirmingClose(true) : onClose())

  function show(next: FormErrors) {
    setErrors(next)
    const first = order.find((k) => next[k])
    if (first) refs[first].current?.focus()
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setFormError('')
    const trimmed: NewUser = {
      email: values.email.trim(),
      username: values.username.trim(),
      names: values.names.trim(),
      lastNames: values.lastNames.trim(),
    }
    const found: FormErrors = {
      email: emailError(trimmed.email),
      username: usernameError(trimmed.username),
      names: requiredError(trimmed.names, 'first names'),
      lastNames: requiredError(trimmed.lastNames, 'last names'),
    }
    if (hasErrors(found)) return show(found)

    setBusy(true)
    try {
      await onSubmit(trimmed)
    } catch (err) {
      setBusy(false)
      if (err instanceof ApiError && err.status === 409 && /email/i.test(err.message)) return show({ email: 'This email is already in use.' })
      if (err instanceof ApiError && err.status === 409 && /username/i.test(err.message)) return show({ username: 'This username is taken.' })
      setFormError(err instanceof ApiError ? err.message : 'Something went wrong. Try again.')
    }
  }

  return (
    <Dialog title={title} onClose={requestClose} busy={busy}>
      <form className="dialog-form" onSubmit={submit} noValidate>
        {formError && (
          <p className="form-alert" role="alert">
            {formError}
          </p>
        )}
        <Field id="user-email" label="Email" type="email" autoComplete="off" value={values.email} onChange={set('email')} error={errors.email} ref={refs.email} />
        <Field id="user-username" label="Username" autoComplete="off" spellCheck={false} value={values.username} onChange={set('username')} error={errors.username} ref={refs.username} />
        <div className="form-row">
          <Field id="user-names" label="First names" autoComplete="off" value={values.names} onChange={set('names')} error={errors.names} ref={refs.names} />
          <Field id="user-last-names" label="Last names" autoComplete="off" value={values.lastNames} onChange={set('lastNames')} error={errors.lastNames} ref={refs.lastNames} />
        </div>
        <p className="field-hint">A temporary password is generated for them. They'll choose their own at first sign-in.</p>
        <div className="dialog-actions">
          <button type="button" className="button" onClick={requestClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className="button button-primary" disabled={busy}>
            {busy && <span className="spinner" aria-hidden="true" />}
            {busy ? busyLabel : submitLabel}
          </button>
        </div>
      </form>
      {confirmingClose && <DiscardChangesDialog onKeep={() => setConfirmingClose(false)} onDiscard={onClose} />}
    </Dialog>
  )
}

function CreatedDialog({ created, onClose }: { created: CreatedUser; onClose: () => void }) {
  const [copyState, setCopyState] = useState<'idle' | 'copied' | 'failed'>('idle')
  const field = useRef<HTMLInputElement>(null)

  async function copy() {
    try {
      await navigator.clipboard.writeText(created.password)
      setCopyState('copied')
    } catch {
      field.current?.select()
      setCopyState('failed')
    }
  }

  const { user } = created
  return (
    <Dialog title="User created" onClose={onClose}>
      <div className="dialog-form">
        <p>
          Share this temporary password with <strong>{fullName(user)}</strong> (@{user.username}). It won't be shown again, and they'll be asked to change it when they first
          sign in.
        </p>
        <div className="form-field">
          <label htmlFor="created-password">Temporary password</label>
          <div className="input-with-button">
            <input ref={field} id="created-password" className="input input-mono" readOnly value={created.password} onFocus={(e) => e.target.select()} />
            <button type="button" className="button" aria-label="Copy password" onClick={copy}>
              {copyState === 'copied' ? <CheckIcon size={14} /> : <CopyIcon size={14} />}
              {copyState === 'copied' ? 'Copied' : 'Copy'}
            </button>
          </div>
          <p className="field-hint" role="status">
            {copyState === 'copied' ? 'Copied to the clipboard.' : copyState === 'failed' ? "Couldn't copy automatically. The password is selected in the field, so you can copy it from there." : ''}
          </p>
        </div>
        <div className="dialog-actions">
          <button type="button" className="button button-primary" onClick={onClose}>
            Done
          </button>
        </div>
      </div>
    </Dialog>
  )
}

function DeleteDialog({ user, onClose, onConfirm }: { user: User; onClose: () => void; onConfirm: () => Promise<void> }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const keep = useRef<HTMLButtonElement>(null)

  useEffect(() => keep.current?.focus(), [])

  async function confirm() {
    setBusy(true)
    setError('')
    try {
      await onConfirm()
    } catch (err) {
      setBusy(false)
      setError(err instanceof ApiError ? err.message : 'Something went wrong. Try again.')
    }
  }

  return (
    <Dialog title={`Delete ${fullName(user)}?`} onClose={onClose} busy={busy}>
      <div className="dialog-form">
        <p>
          This removes @{user.username}'s account and profile picture. It can't be undone.
        </p>
        {error && (
          <p className="form-alert" role="alert">
            {error}
          </p>
        )}
        <div className="dialog-actions">
          <button ref={keep} type="button" className="button" onClick={onClose} disabled={busy}>
            Keep user
          </button>
          <button type="button" className="button button-danger" onClick={confirm} disabled={busy}>
            {busy && <span className="spinner" aria-hidden="true" />}
            {busy ? 'Deleting…' : 'Delete user'}
          </button>
        </div>
      </div>
    </Dialog>
  )
}

const DAY = 24 * 60 * 60 * 1000
const DEFAULT_GRANT_DAYS = 7

// The value a datetime-local input shows for a moment, in local time.
function toLocalInput(date: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const formatExpiry = (iso: string) => new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })

function AccessDialog({
  user,
  isSelf,
  api,
  rolesApi,
  onChange,
  onClose,
}: {
  user: User
  isSelf: boolean
  api: Pick<UsersApi, 'setRoles' | 'grant' | 'revoke'>
  rolesApi: Pick<RolesApi, 'list' | 'permissions'>
  onChange: (user: User) => void
  onClose: () => void
}) {
  const [roles, setRoles] = useState<Role[] | null>(null)
  const [catalog, setCatalog] = useState<Permission[]>([])
  const [loadError, setLoadError] = useState('')
  const [selected, setSelected] = useState(() => new Set(user.roleIds))
  const [savedRoles, setSavedRoles] = useState(() => new Set(user.roleIds))
  const [rolesBusy, setRolesBusy] = useState(false)
  const [rolesMessage, setRolesMessage] = useState('')
  const [grants, setGrants] = useState<Grant[]>(user.grants)
  const [permissionId, setPermissionId] = useState('')
  const [expiry, setExpiry] = useState(() => toLocalInput(new Date(Date.now() + DEFAULT_GRANT_DAYS * DAY)))
  const [grantError, setGrantError] = useState('')
  const [grantBusy, setGrantBusy] = useState(false)
  const [confirmingClose, setConfirmingClose] = useState(false)

  useEffect(() => {
    let cancelled = false
    Promise.all([rolesApi.list(), rolesApi.permissions()])
      .then(([r, p]) => {
        if (cancelled) return
        setRoles(r)
        setCatalog(p)
      })
      .catch((e: unknown) => !cancelled && setLoadError(e instanceof ApiError ? e.message : 'Could not load roles and permissions.'))
    return () => {
      cancelled = true
    }
  }, [rolesApi])

  const dirty = selected.size !== savedRoles.size || [...selected].some((id) => !savedRoles.has(id))
  useUnsavedChanges(dirty)
  const requestClose = () => (dirty ? setConfirmingClose(true) : onClose())

  const busy = rolesBusy || grantBusy
  const groups = useMemo(() => groupPermissions(catalog), [catalog])

  function toggleRole(id: string, on: boolean) {
    setRolesMessage('')
    setSelected((current) => {
      const next = new Set(current)
      if (on) next.add(id)
      else next.delete(id)
      return next
    })
  }

  async function saveRoles() {
    setRolesBusy(true)
    setRolesMessage('')
    try {
      const ids = (roles ?? []).filter((r) => selected.has(r.id)).map((r) => r.id)
      const updated = await api.setRoles(user.id, ids)
      setSavedRoles(new Set(updated.roleIds))
      setSelected(new Set(updated.roleIds))
      onChange({ ...updated, grants })
      setRolesMessage('Roles saved')
    } catch (err) {
      setRolesMessage(err instanceof ApiError ? err.message : 'Something went wrong. Try again.')
    } finally {
      setRolesBusy(false)
    }
  }

  async function grant(e: FormEvent) {
    e.preventDefault()
    setGrantError('')
    if (!permissionId) return setGrantError('Choose a permission.')
    const expiresAt = new Date(expiry)
    if (Number.isNaN(expiresAt.getTime()) || expiresAt.getTime() <= Date.now()) return setGrantError('Choose a time in the future.')

    setGrantBusy(true)
    try {
      const next = await api.grant(user.id, permissionId, expiresAt)
      setGrants(next)
      onChange({ ...user, grants: next })
      setPermissionId('')
    } catch (err) {
      setGrantError(err instanceof ApiError ? err.message : 'Something went wrong. Try again.')
    } finally {
      setGrantBusy(false)
    }
  }

  async function revoke(g: Grant) {
    setGrantError('')
    setGrantBusy(true)
    try {
      const next = await api.revoke(user.id, g.permissionId)
      setGrants(next)
      onChange({ ...user, grants: next })
    } catch (err) {
      setGrantError(err instanceof ApiError ? err.message : 'Something went wrong. Try again.')
    } finally {
      setGrantBusy(false)
    }
  }

  const ownAdmin = (r: Role) => isSelf && r.system && savedRoles.has(r.id)

  return (
    <Dialog title={`Access for ${fullName(user)}`} onClose={requestClose} busy={busy} wide>
      <div className="dialog-form access-form">
        {loadError && (
          <p className="form-alert" role="alert">
            {loadError}
          </p>
        )}

        <fieldset className="access-section">
          <legend>Roles</legend>
          {!roles && !loadError ? (
            <p className="muted-small" role="status">
              <span className="spinner" aria-hidden="true" /> Loading roles…
            </p>
          ) : (
            <ul className="check-list">
              {(roles ?? []).map((r) => (
                <li key={r.id}>
                  <label className="check" title={r.description || undefined}>
                    <input type="checkbox" checked={selected.has(r.id)} disabled={ownAdmin(r) || rolesBusy} onChange={(e) => toggleRole(r.id, e.target.checked)} />
                    <span>{r.name}</span>
                  </label>
                </li>
              ))}
            </ul>
          )}
          {(roles ?? []).some(ownAdmin) && <p className="field-hint">You can't remove the Admin role from your own account.</p>}
          <div className="access-actions">
            <p className="notice" aria-live="polite">
              {rolesMessage}
            </p>
            <button type="button" className="button" onClick={saveRoles} disabled={!dirty || rolesBusy}>
              {rolesBusy && <span className="spinner" aria-hidden="true" />}
              Save roles
            </button>
          </div>
        </fieldset>

        <section className="access-section" aria-labelledby="grants-heading">
          <h3 id="grants-heading" className="access-heading">
            Temporary permissions
          </h3>
          <p className="field-hint">Given to this user directly, on top of their roles, until they expire.</p>
          <ul className="grant-list" aria-label="Temporary permissions">
            {grants.map((g) => (
              <li key={g.permissionId}>
                <span className="permission-name">{g.name}</span>
                <span className="muted-small">until {formatExpiry(g.expiresAt)}</span>
                <button type="button" className="link-button link-button-danger" aria-label={`Revoke ${g.name}`} onClick={() => revoke(g)} disabled={grantBusy}>
                  Revoke
                </button>
              </li>
            ))}
          </ul>
          {grants.length === 0 && <p className="muted-small">No temporary permissions.</p>}

          <form className="grant-form" onSubmit={grant} noValidate>
            <div className="form-field">
              <label htmlFor="grant-permission">Permission</label>
              <select id="grant-permission" className="input" value={permissionId} onChange={(e) => setPermissionId(e.target.value)} aria-invalid={grantError === 'Choose a permission.' || undefined}>
                <option value="">Choose…</option>
                {groups.map((g) => (
                  <optgroup key={g.group} label={g.group}>
                    {g.permissions.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name}
                      </option>
                    ))}
                  </optgroup>
                ))}
              </select>
            </div>
            <div className="form-field">
              <label htmlFor="grant-expiry">Expires</label>
              <input
                id="grant-expiry"
                type="datetime-local"
                className="input"
                value={expiry}
                min={toLocalInput(new Date())}
                onChange={(e) => setExpiry(e.target.value)}
                aria-invalid={grantError === 'Choose a time in the future.' || undefined}
                aria-describedby={grantError ? 'grant-error' : undefined}
              />
            </div>
            <button type="submit" className="button" disabled={grantBusy}>
              {grantBusy && <span className="spinner" aria-hidden="true" />}
              Grant
            </button>
          </form>
          {grantError && (
            <p id="grant-error" className="field-error" role="alert">
              {grantError}
            </p>
          )}
        </section>

        <div className="dialog-actions">
          <button type="button" className="button" onClick={requestClose} disabled={busy}>
            Done
          </button>
        </div>
      </div>
      {confirmingClose && <DiscardChangesDialog onKeep={() => setConfirmingClose(false)} onDiscard={onClose} />}
    </Dialog>
  )
}
