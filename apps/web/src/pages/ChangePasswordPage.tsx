import { useRef, useState, type FormEvent, type ReactNode } from 'react'
import { ApiError } from '../api/users'
import Logo from '../components/Logo'
import PasswordField from '../components/PasswordField'
import { usePageTitle } from '../hooks/usePageTitle'
import { hasErrors, passwordErrors, type PasswordErrors } from '../validation'

type Props = {
  username: string
  changePassword: (current: string, next: string) => Promise<void>
  onDone: () => void
  onLogout: () => void
  actions?: ReactNode
}

// Shown right after signing in with a password an admin generated.
export default function ChangePasswordPage({ username, changePassword, onDone, onLogout, actions }: Props) {
  usePageTitle('Set a new password')
  const [values, setValues] = useState({ current: '', next: '', confirm: '' })
  const [errors, setErrors] = useState<PasswordErrors>({})
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const refs = { current: useRef<HTMLInputElement>(null), next: useRef<HTMLInputElement>(null), confirm: useRef<HTMLInputElement>(null) }

  function show(next: PasswordErrors) {
    setErrors(next)
    const first = (['current', 'next', 'confirm'] as const).find((k) => next[k])
    if (first) refs[first].current?.focus()
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setFormError('')
    const found = passwordErrors(values.current, values.next, values.confirm, 'the temporary password')
    if (hasErrors(found)) return show(found)
    show({})
    setBusy(true)
    try {
      await changePassword(values.current, values.next)
      onDone()
    } catch (err) {
      setBusy(false)
      if (err instanceof ApiError && /current password/i.test(err.message)) show({ current: err.message })
      else if (err instanceof ApiError && err.status === 400) show({ next: err.message })
      else setFormError(err instanceof ApiError ? err.message : 'Something went wrong. Try again.')
    }
  }

  const set = (key: keyof typeof values) => (value: string) => setValues((v) => ({ ...v, [key]: value }))

  return (
    <div className="focus-layout">
      <div className="focus-top">
        <span className="brand brand-small">
          <Logo size={20} />
          <span>PodLoom</span>
        </span>
        <div className="app-corner">{actions}</div>
      </div>
      <main className="focus-main">
        <section className="focus-panel" aria-labelledby="set-password-title">
          <h1 id="set-password-title">Set a new password</h1>
          <p className="muted">
            Hi @{username}. You signed in with a temporary password; choose your own to continue.
          </p>
          <form className="stack-form" onSubmit={submit} noValidate>
            {formError && (
              <p className="form-alert" role="alert">
                {formError}
              </p>
            )}
            <PasswordField id="temp-password" label="Temporary password" autoComplete="current-password" value={values.current} onChange={set('current')} error={errors.current} ref={refs.current} />
            <PasswordField id="first-password" label="New password" autoComplete="new-password" value={values.next} onChange={set('next')} error={errors.next} ref={refs.next} />
            <PasswordField id="first-password-confirm" label="Confirm new password" autoComplete="new-password" value={values.confirm} onChange={set('confirm')} error={errors.confirm} ref={refs.confirm} />
            <button type="submit" className="button button-primary button-block" disabled={busy}>
              {busy && <span className="spinner" aria-hidden="true" />}
              {busy ? 'Saving…' : 'Save and continue'}
            </button>
          </form>
          <button type="button" className="link-button" onClick={onLogout} disabled={busy}>
            Sign out instead
          </button>
        </section>
      </main>
    </div>
  )
}
