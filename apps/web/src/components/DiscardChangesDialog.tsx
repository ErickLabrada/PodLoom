import { useEffect, useRef } from 'react'
import Dialog from './Dialog'

// Asked before leaving a form with unsaved changes. Keeping is the default.
export default function DiscardChangesDialog({ onKeep, onDiscard }: { onKeep: () => void; onDiscard: () => void }) {
  const keep = useRef<HTMLButtonElement>(null)
  useEffect(() => keep.current?.focus(), [])

  return (
    <Dialog title="Discard changes?" onClose={onKeep}>
      <div className="dialog-form">
        <p>You have unsaved changes. If you leave now, they'll be lost.</p>
        <div className="dialog-actions">
          <button ref={keep} type="button" className="button" onClick={onKeep}>
            Keep editing
          </button>
          <button type="button" className="button button-danger" onClick={onDiscard}>
            Discard changes
          </button>
        </div>
      </div>
    </Dialog>
  )
}
