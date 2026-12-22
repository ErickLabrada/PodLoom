import { useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import Dialog from './Dialog'

describe('Dialog', () => {
  it('starts in the first field of a form', () => {
    render(
      <Dialog title="New thing" onClose={() => {}}>
        <form>
          <input aria-label="Name" />
          <input aria-label="Other" />
        </form>
      </Dialog>,
    )
    expect(screen.getByLabelText('Name')).toHaveFocus()
  })

  it('starts at the title when there is only something to read', () => {
    render(
      <Dialog title="Details" onClose={() => {}}>
        <div>
          <p>Text</p>
          <form>
            <input aria-label="Comment" />
          </form>
        </div>
      </Dialog>,
    )
    expect(screen.getByRole('heading', { name: 'Details' })).toHaveFocus()
  })

  it('starts at the title of a form that can only be read', () => {
    render(
      <Dialog title="Admin" onClose={() => {}}>
        <form>
          <input aria-label="Name" readOnly value="Admin" />
        </form>
      </Dialog>,
    )
    expect(screen.getByRole('heading', { name: 'Admin' })).toHaveFocus()
  })

  function Item({ inDialog }: { inDialog: boolean }) {
    const [asking, setAsking] = useState(false)
    const [deleted, setDeleted] = useState(false)
    const content = (
      <>
        {!deleted && <button onClick={() => setAsking(true)}>Delete item</button>}
        {asking && (
          <Dialog title="Delete it?" onClose={() => setAsking(false)}>
            <button
              onClick={() => {
                setDeleted(true)
                setAsking(false)
              }}
            >
              Confirm
            </button>
          </Dialog>
        )}
      </>
    )
    return (
      <>
        <h1 tabIndex={-1}>Items</h1>
        {inDialog ? (
          <Dialog title="Card" onClose={() => {}}>
            {content}
          </Dialog>
        ) : (
          content
        )}
      </>
    )
  }

  it.each([
    [false, 'Items'],
    [true, 'Card'],
  ])('goes on at the nearest title when what opened it was deleted (in a dialog: %s)', async (inDialog, title) => {
    const user = userEvent.setup()
    render(<Item inDialog={inDialog} />)
    await user.click(screen.getByRole('button', { name: 'Delete item' }))
    await user.click(screen.getByRole('button', { name: 'Confirm' }))
    expect(screen.getByRole('heading', { name: title })).toHaveFocus()
  })
})
