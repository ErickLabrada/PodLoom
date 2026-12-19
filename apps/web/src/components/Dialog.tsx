import { useEffect, useId, useRef, type ReactNode } from 'react'
import { CloseIcon } from './icons'

type Props = {
  title: string
  onClose: () => void
  children: ReactNode
  // Blocks closing (Escape, close button) while a request is running.
  busy?: boolean
  // Room for checklists and side-by-side fields.
  wide?: boolean
}

// A native modal <dialog>: the browser traps focus and handles Escape.
// Render it only while open; focus goes back to the opener when it unmounts.
export default function Dialog({ title, onClose, children, busy = false, wide = false }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  const titleId = useId()
  const onCloseRef = useRef(onClose)
  const busyRef = useRef(busy)
  useEffect(() => {
    onCloseRef.current = onClose
    busyRef.current = busy
  })

  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    const opener = document.activeElement as HTMLElement | null
    dialog.showModal()

    const onCancel = (e: Event) => {
      e.preventDefault()
      if (!busyRef.current) onCloseRef.current()
    }
    dialog.addEventListener('cancel', onCancel)
    return () => {
      dialog.removeEventListener('cancel', onCancel)
      if (dialog.open) dialog.close()
      if (opener?.isConnected) opener.focus()
    }
  }, [])

  return (
    <dialog ref={ref} className={`dialog${wide ? ' dialog-wide' : ''}`} aria-labelledby={titleId}>
      <div className="dialog-head">
        <h2 id={titleId}>{title}</h2>
        <button type="button" className="icon-button icon-button-quiet" aria-label="Close" title="Close" onClick={onClose} disabled={busy}>
          <CloseIcon size={16} />
        </button>
      </div>
      {children}
    </dialog>
  )
}
