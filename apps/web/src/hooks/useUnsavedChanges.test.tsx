import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { UnsavedChangesContext, useLeaveGuard, useUnsavedChanges } from './useUnsavedChanges'

function fireBeforeUnload() {
  const event = new Event('beforeunload', { cancelable: true })
  window.dispatchEvent(event)
  return event.defaultPrevented
}

function Form({ dirty }: { dirty: boolean }) {
  useUnsavedChanges(dirty)
  return null
}

function Shell({ dirty, onLeave }: { dirty: boolean; onLeave: () => void }) {
  const leave = useLeaveGuard()
  return (
    <UnsavedChangesContext.Provider value={leave.registry}>
      <Form dirty={dirty} />
      <button type="button" onClick={() => void leave.guard(onLeave)}>
        Leave
      </button>
      {leave.dialog}
    </UnsavedChangesContext.Provider>
  )
}

describe('useUnsavedChanges', () => {
  it('only asks the browser to confirm closing while there are unsaved changes', () => {
    const { rerender, unmount } = render(<Form dirty={false} />)
    expect(fireBeforeUnload()).toBe(false)

    rerender(<Form dirty />)
    expect(fireBeforeUnload()).toBe(true)

    rerender(<Form dirty={false} />)
    expect(fireBeforeUnload()).toBe(false)

    rerender(<Form dirty />)
    unmount()
    expect(fireBeforeUnload()).toBe(false)
  })
})

describe('useLeaveGuard', () => {
  it('leaves at once when nothing is unsaved', async () => {
    let left = 0
    render(<Shell dirty={false} onLeave={() => left++} />)
    await userEvent.setup().click(screen.getByRole('button', { name: 'Leave' }))

    expect(left).toBe(1)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('asks first, and Keep editing stays', async () => {
    let left = 0
    render(<Shell dirty onLeave={() => left++} />)
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Leave' }))

    const dialog = screen.getByRole('dialog', { name: 'Discard changes?' })
    expect(screen.getByRole('button', { name: 'Keep editing' })).toHaveFocus()
    expect(dialog).toHaveTextContent(/unsaved changes/i)

    await user.click(screen.getByRole('button', { name: 'Keep editing' }))
    expect(left).toBe(0)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('Discard changes leaves', async () => {
    let left = 0
    render(<Shell dirty onLeave={() => left++} />)
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Leave' }))
    await act(async () => {
      await user.click(screen.getByRole('button', { name: 'Discard changes' }))
    })

    expect(left).toBe(1)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })
})
