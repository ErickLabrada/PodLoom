import { useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import { groupPermissions, type NewRole, type Permission, type Role, type RoleDetails, type RolesApi } from '../api/roles'
import { ApiError } from '../api/users'
import Dialog from '../components/Dialog'
import DiscardChangesDialog from '../components/DiscardChangesDialog'
import Field from '../components/Field'
import { EyeIcon, PencilIcon, PlusIcon, ShieldIcon, TrashIcon } from '../components/icons'
import { useUnsavedChanges } from '../hooks/useUnsavedChanges'

type Props = {
  api: Pick<RolesApi, 'list' | 'permissions' | 'create' | 'update' | 'setPermissions' | 'remove'>
  permissions: string[]
}

type DialogState = { kind: 'create' } | { kind: 'edit'; role: Role } | { kind: 'view'; role: Role } | { kind: 'delete'; role: Role } | null

const plural = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`

function useNotice() {
  const [notice, setNotice] = useState('')
  useEffect(() => {
    if (!notice) return
    const t = setTimeout(() => setNotice(''), 4000)
    return () => clearTimeout(t)
  }, [notice])
  return [notice, setNotice] as const
}

// Without permissions:read the full list can't be loaded; the permissions the
// roles already use are the best available stand-in for viewing them.
function knownPermissions(roles: Role[]): Permission[] {
  const byId = new Map<string, Permission>()
  for (const r of roles) for (const p of r.permissions) byId.set(p.id, p)
  return [...byId.values()]
}

export default function RolesPage({ api, permissions }: Props) {
  const [roles, setRoles] = useState<Role[] | null>(null)
  const [catalog, setCatalog] = useState<Permission[]>([])
  const [loadError, setLoadError] = useState('')
  const [attempt, setAttempt] = useState(0)
  const [dialog, setDialog] = useState<DialogState>(null)
  const [notice, setNotice] = useNotice()

  const can = {
    create: permissions.includes('roles:create'),
    update: permissions.includes('roles:update'),
    remove: permissions.includes('roles:delete'),
  }

  useEffect(() => {
    let cancelled = false
    Promise.all([api.list(), api.permissions().catch(() => null)])
      .then(([list, all]) => {
        if (cancelled) return
        setRoles(list)
        setCatalog(all ?? knownPermissions(list))
      })
      .catch((e: unknown) => !cancelled && setLoadError(e instanceof ApiError ? e.message : 'Could not load roles.'))
    return () => {
      cancelled = true
    }
  }, [api, attempt])

  function retry() {
    setLoadError('')
    setRoles(null)
    setAttempt((n) => n + 1)
  }

  const replace = (role: Role) => setRoles((list) => (list ?? []).map((r) => (r.id === role.id ? role : r)))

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

  if (!roles) {
    return (
      <p className="page-message" role="status">
        <span className="spinner" aria-hidden="true" />
        Loading roles…
      </p>
    )
  }

  return (
    <div className="page">
      <div className="toolbar">
        <span className="toolbar-count">{plural(roles.length, 'role')}</span>
        <p className="notice" aria-live="polite">
          {notice}
        </p>
        {can.create && (
          <button type="button" className="button button-primary" onClick={() => setDialog({ kind: 'create' })}>
            <PlusIcon size={14} />
            New role
          </button>
        )}
      </div>

      {roles.length === 0 ? (
        <div className="empty-state">
          <span className="empty-icon" aria-hidden="true">
            <ShieldIcon size={20} />
          </span>
          <h2>No roles yet</h2>
          {can.create && <p>Create the first role with New role.</p>}
        </div>
      ) : (
        <div className="table-wrap">
          <table className="table">
            <caption className="sr-only">Roles</caption>
            <thead>
              <tr>
                <th scope="col">Role</th>
                <th scope="col">Description</th>
                <th scope="col" className="cell-number">
                  Permissions
                </th>
                <th scope="col" className="cell-number">
                  Users
                </th>
                <th scope="col">
                  <span className="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {roles.map((r) => {
                const editable = can.update && !r.system
                return (
                  <tr key={r.id}>
                    <td>
                      <span className="role-name">
                        {r.name}
                        {r.system && (
                          <span className="badge-subtle" title="Built-in role with every permission. It can't be changed or deleted.">
                            System
                          </span>
                        )}
                      </span>
                    </td>
                    <td className="cell-muted">{r.description || <span className="sr-only">No description</span>}</td>
                    <td className="cell-number">{r.system ? 'All' : plural(r.permissions.length, 'permission')}</td>
                    <td className="cell-number">{plural(r.userCount, 'user')}</td>
                    <td className="cell-actions">
                      <button
                        type="button"
                        className="icon-button icon-button-quiet"
                        aria-label={`View ${r.name}`}
                        title="View"
                        onClick={() => setDialog({ kind: 'view', role: r })}
                      >
                        <EyeIcon size={14} />
                      </button>
                      {editable && (
                        <button
                          type="button"
                          className="icon-button icon-button-quiet"
                          aria-label={`Edit ${r.name}`}
                          title="Edit"
                          onClick={() => setDialog({ kind: 'edit', role: r })}
                        >
                          <PencilIcon size={14} />
                        </button>
                      )}
                      {can.remove && !r.system && (
                        <button
                          type="button"
                          className="icon-button icon-button-quiet icon-button-danger"
                          aria-label={`Delete ${r.name}`}
                          title="Delete"
                          onClick={() => setDialog({ kind: 'delete', role: r })}
                        >
                          <TrashIcon size={14} />
                        </button>
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}

      {dialog?.kind === 'create' && (
        <RoleDialog
          title="New role"
          catalog={catalog}
          submitLabel="Create role"
          onClose={() => setDialog(null)}
          onSubmit={async (role) => {
            const created = await api.create(role)
            setRoles((list) => [...(list ?? []), created])
            setDialog(null)
            setNotice('Role created')
          }}
        />
      )}
      {dialog?.kind === 'edit' && (
        <RoleDialog
          title={`Edit ${dialog.role.name}`}
          role={dialog.role}
          catalog={catalog}
          submitLabel="Save role"
          onClose={() => setDialog(null)}
          onSubmit={async (next, changed) => {
            let saved = dialog.role
            if (changed.details) saved = await api.update(saved.id, { name: next.name, description: next.description })
            if (changed.permissions) saved = await api.setPermissions(saved.id, next.permissionIds)
            replace({ ...saved, userCount: dialog.role.userCount })
            setDialog(null)
            setNotice('Role saved')
          }}
        />
      )}
      {dialog?.kind === 'view' && <RoleDialog title={dialog.role.name} role={dialog.role} catalog={catalog} readOnly onClose={() => setDialog(null)} />}
      {dialog?.kind === 'delete' && (
        <DeleteRoleDialog
          role={dialog.role}
          onClose={() => setDialog(null)}
          onConfirm={async () => {
            await api.remove(dialog.role.id)
            setRoles((list) => (list ?? []).filter((r) => r.id !== dialog.role.id))
            setDialog(null)
            setNotice('Role deleted')
          }}
        />
      )}
    </div>
  )
}

type Changed = { details: boolean; permissions: boolean }

function RoleDialog({
  title,
  role,
  catalog,
  readOnly = false,
  submitLabel = 'Save',
  onClose,
  onSubmit,
}: {
  title: string
  role?: Role
  catalog: Permission[]
  readOnly?: boolean
  submitLabel?: string
  onClose: () => void
  onSubmit?: (role: NewRole, changed: Changed) => Promise<void>
}) {
  const initial = useMemo<RoleDetails>(() => ({ name: role?.name ?? '', description: role?.description ?? '' }), [role])
  const initialIds = useMemo(() => new Set((role?.system ? catalog : (role?.permissions ?? [])).map((p) => p.id)), [role, catalog])
  const [details, setDetails] = useState(initial)
  const [selected, setSelected] = useState(initialIds)
  const [nameError, setNameError] = useState('')
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const [confirmingClose, setConfirmingClose] = useState(false)
  const nameRef = useRef<HTMLInputElement>(null)

  // A new role starts with its name (the dialog would focus its close button).
  useEffect(() => {
    if (!role) nameRef.current?.focus()
  }, [role])

  const groups = useMemo(() => groupPermissions(catalog), [catalog])
  const ordered = useMemo(() => groups.flatMap((g) => g.permissions), [groups])

  const changed: Changed = {
    details: details.name.trim() !== initial.name || details.description.trim() !== initial.description,
    permissions: selected.size !== initialIds.size || [...selected].some((id) => !initialIds.has(id)),
  }
  const dirty = !readOnly && (changed.details || changed.permissions)
  useUnsavedChanges(dirty)

  const requestClose = () => (dirty ? setConfirmingClose(true) : onClose())

  function toggle(ids: string[], on: boolean) {
    setSelected((current) => {
      const next = new Set(current)
      for (const id of ids) {
        if (on) next.add(id)
        else next.delete(id)
      }
      return next
    })
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!onSubmit) return
    setFormError('')
    const name = details.name.trim()
    if (!name) {
      setNameError('Enter a name.')
      nameRef.current?.focus()
      return
    }
    setNameError('')
    if (role && !dirty) return onClose()

    setBusy(true)
    try {
      await onSubmit({ name, description: details.description.trim(), permissionIds: ordered.filter((p) => selected.has(p.id)).map((p) => p.id) }, changed)
    } catch (err) {
      setBusy(false)
      if (err instanceof ApiError && err.status === 409 && /name/i.test(err.message)) {
        setNameError('A role with this name already exists.')
        nameRef.current?.focus()
        return
      }
      setFormError(err instanceof ApiError ? err.message : 'Something went wrong. Try again.')
    }
  }

  return (
    <Dialog title={title} onClose={requestClose} busy={busy} wide>
      <form className="dialog-form" onSubmit={submit} noValidate>
        {formError && (
          <p className="form-alert" role="alert">
            {formError}
          </p>
        )}
        {readOnly && role && <p className="muted-small">Assigned to {plural(role.userCount, 'user')}</p>}
        {role?.system && <p>The Admin role always has every permission, including new ones added later. It can't be renamed, changed or deleted.</p>}
        <div className="form-row form-row-role">
          <Field
            id="role-name"
            label="Name"
            autoComplete="off"
            maxLength={50}
            value={details.name}
            onChange={(name) => setDetails((d) => ({ ...d, name }))}
            error={nameError}
            readOnly={readOnly}
            ref={nameRef}
          />
          <Field
            id="role-description"
            label="Description (optional)"
            autoComplete="off"
            maxLength={200}
            value={details.description}
            onChange={(description) => setDetails((d) => ({ ...d, description }))}
            readOnly={readOnly}
          />
        </div>

        <fieldset className="permission-picker" disabled={readOnly}>
          <legend>
            Permissions
            <span className="muted-small" aria-live="polite">
              {selected.size} of {catalog.length} selected
            </span>
          </legend>
          {groups.length === 0 ? (
            <p className="muted-small">No permissions to show.</p>
          ) : (
            groups.map((g) => (
              <PermissionGroup key={g.group} group={g.group} permissions={g.permissions} selected={selected} onToggle={toggle} />
            ))
          )}
        </fieldset>

        <div className="dialog-actions">
          {readOnly ? (
            <button type="button" className="button" onClick={onClose}>
              Close
            </button>
          ) : (
            <>
              <button type="button" className="button" onClick={requestClose} disabled={busy}>
                Cancel
              </button>
              <button type="submit" className="button button-primary" disabled={busy}>
                {busy && <span className="spinner" aria-hidden="true" />}
                {busy ? 'Saving…' : submitLabel}
              </button>
            </>
          )}
        </div>
      </form>
      {confirmingClose && <DiscardChangesDialog onKeep={() => setConfirmingClose(false)} onDiscard={onClose} />}
    </Dialog>
  )
}

function PermissionGroup({
  group,
  permissions,
  selected,
  onToggle,
}: {
  group: string
  permissions: Permission[]
  selected: Set<string>
  onToggle: (ids: string[], on: boolean) => void
}) {
  const ids = permissions.map((p) => p.id)
  const count = ids.filter((id) => selected.has(id)).length
  const all = count === ids.length
  const groupBox = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (groupBox.current) groupBox.current.indeterminate = count > 0 && !all
  }, [count, all])

  return (
    <div className="permission-group">
      <label className="check check-group">
        <input ref={groupBox} type="checkbox" checked={all} aria-label={`All ${group} permissions`} onChange={() => onToggle(ids, !all)} />
        <span className="permission-group-name">{group}</span>
        <span className="muted-small">
          {count}/{ids.length}
        </span>
      </label>
      <ul className="permission-list">
        {permissions.map((p) => (
          <li key={p.id}>
            <label className="check">
              <input type="checkbox" checked={selected.has(p.id)} onChange={(e) => onToggle([p.id], e.target.checked)} />
              <span className="permission-name">{p.name}</span>
              {p.description && <span className="muted-small">{p.description}</span>}
            </label>
          </li>
        ))}
      </ul>
    </div>
  )
}

function DeleteRoleDialog({ role, onClose, onConfirm }: { role: Role; onClose: () => void; onConfirm: () => Promise<void> }) {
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

  const impact =
    role.userCount === 0
      ? 'No users have this role.'
      : `${plural(role.userCount, 'user')} ${role.userCount === 1 ? 'has' : 'have'} this role and will lose the permissions it gives them.`

  return (
    <Dialog title={`Delete ${role.name}?`} onClose={onClose} busy={busy}>
      <div className="dialog-form">
        <p>
          {impact} This can't be undone.
        </p>
        {error && (
          <p className="form-alert" role="alert">
            {error}
          </p>
        )}
        <div className="dialog-actions">
          <button ref={keep} type="button" className="button" onClick={onClose} disabled={busy}>
            Keep role
          </button>
          <button type="button" className="button button-danger" onClick={confirm} disabled={busy}>
            {busy && <span className="spinner" aria-hidden="true" />}
            {busy ? 'Deleting…' : 'Delete role'}
          </button>
        </div>
      </div>
    </Dialog>
  )
}
