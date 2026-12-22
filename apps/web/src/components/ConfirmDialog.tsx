import { useEffect, useRef, useState, type ReactNode } from 'react'
import { ApiError } from '../api/request'
import Dialog from './Dialog'

type Props = {
  title: string
  children: ReactNode
  keepLabel: string
  confirmLabel: string
  busyLabel: string
  onClose: () => void
  onConfirm: () => Promise<void>
}

// Asks before something destructive; the safe choice has the focus.
export default function ConfirmDialog({ title, children, keepLabel, confirmLabel, busyLabel, onClose, onConfirm }: Props) {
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
    <Dialog title={title} onClose={onClose} busy={busy}>
      <div className="dialog-form">
        <p>{children}</p>
        {error && (
          <p className="form-alert" role="alert">
            {error}
          </p>
        )}
        <div className="dialog-actions">
          <button ref={keep} type="button" className="button" onClick={onClose} disabled={busy}>
            {keepLabel}
          </button>
          <button type="button" className="button button-danger" onClick={confirm} disabled={busy}>
            {busy && <span className="spinner" aria-hidden="true" />}
            {busy ? busyLabel : confirmLabel}
          </button>
        </div>
      </div>
    </Dialog>
  )
}
