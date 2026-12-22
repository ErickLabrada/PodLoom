import { useEffect, useId, useRef, type ReactNode } from 'react'
import { CloseIcon } from './icons'

type Props = {
  title: ReactNode
  onClose: () => void
  children: ReactNode
  // Blocks closing (Escape, close button) while a request is running.
  busy?: boolean
  // Room for checklists and side-by-side fields.
  wide?: boolean
  className?: string
}

// A native modal <dialog>: the browser traps focus and handles Escape.
// Render it only while open; focus goes back to the opener when it unmounts.
export default function Dialog({ title, onClose, children, busy = false, wide = false, className = '' }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  const heading = useRef<HTMLHeadingElement>(null)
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
    // Forms start in their first field, anything else at its title.
    const field = dialog.querySelector<HTMLElement>(':scope > form :is(input, textarea, select):not(:disabled, [readonly])')
    ;(field ?? heading.current)?.focus()

    const onCancel = (e: Event) => {
      // Closing a file picker sends a cancel event that bubbles up to here.
      if (e.target !== dialog) return
      e.preventDefault()
      if (!busyRef.current) onCloseRef.current()
    }
    dialog.addEventListener('cancel', onCancel)
    return () => {
      dialog.removeEventListener('cancel', onCancel)
      if (dialog.open) dialog.close()
      // What opened it may be gone (deleted): go on at the nearest title.
      const back = opener?.isConnected ? opener : ([...document.querySelectorAll<HTMLElement>('dialog[open] > .dialog-head h2')].pop() ?? document.querySelector<HTMLElement>('h1'))
      back?.focus()
    }
  }, [])

  return (
    <dialog ref={ref} className={`dialog${wide ? ' dialog-wide' : ''} ${className}`.trim()} aria-labelledby={titleId}>
      <div className="dialog-head">
        <h2 ref={heading} id={titleId} tabIndex={-1}>{title}</h2>
        <button type="button" className="icon-button icon-button-quiet" aria-label="Close" title="Close" onClick={onClose} disabled={busy}>
          <CloseIcon size={16} />
        </button>
      </div>
      {children}
    </dialog>
  )
}
