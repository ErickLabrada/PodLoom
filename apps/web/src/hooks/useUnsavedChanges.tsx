import { createContext, useCallback, useContext, useEffect, useId, useMemo, useRef, useState } from 'react'
import DiscardChangesDialog from '../components/DiscardChangesDialog'

type Registry = { setDirty: (id: string, dirty: boolean) => void }

export const UnsavedChangesContext = createContext<Registry | null>(null)

// For a form: while dirty, the browser asks before reloading or closing the
// tab, and the app shell (useLeaveGuard) asks before navigating away.
export function useUnsavedChanges(dirty: boolean) {
  const registry = useContext(UnsavedChangesContext)
  const id = useId()

  useEffect(() => {
    registry?.setDirty(id, dirty)
    return () => registry?.setDirty(id, false)
  }, [registry, id, dirty])

  useEffect(() => {
    if (!dirty) return
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      e.preventDefault()
      e.returnValue = ''
    }
    window.addEventListener('beforeunload', onBeforeUnload)
    return () => window.removeEventListener('beforeunload', onBeforeUnload)
  }, [dirty])
}

type Pending = { action: () => void | Promise<void>; done: () => void }

// For the app shell: knows which forms have unsaved changes and runs an
// action that would lose them (navigating, logging out) only after asking.
// guard() resolves once the action ran or the person chose to keep editing.
export function useLeaveGuard() {
  const dirty = useRef(new Set<string>())
  const [pending, setPending] = useState<Pending | null>(null)

  const registry = useMemo<Registry>(
    () => ({
      setDirty: (id, isDirty) => {
        if (isDirty) dirty.current.add(id)
        else dirty.current.delete(id)
      },
    }),
    [],
  )

  const hasUnsavedChanges = useCallback(() => dirty.current.size > 0, [])

  const guard = useCallback((action: () => void | Promise<void>) => {
    if (dirty.current.size === 0) return Promise.resolve(action())
    return new Promise<void>((done) => setPending({ action, done }))
  }, [])

  const dialog = pending && (
    <DiscardChangesDialog
      onKeep={() => {
        setPending(null)
        pending.done()
      }}
      onDiscard={async () => {
        dirty.current.clear()
        setPending(null)
        await pending.action()
        pending.done()
      }}
    />
  )

  return { registry, guard, hasUnsavedChanges, dialog }
}
