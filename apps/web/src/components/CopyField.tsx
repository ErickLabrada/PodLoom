import { useRef, useState } from 'react'
import { CheckIcon, CopyIcon } from './icons'

type Props = {
  id: string
  label: string
  // What the button and messages call it, e.g. "password".
  what: string
  value: string
}

// A read-only secret with a copy button.
export default function CopyField({ id, label, what, value }: Props) {
  const [copyState, setCopyState] = useState<'idle' | 'copied' | 'failed'>('idle')
  const field = useRef<HTMLInputElement>(null)

  async function copy() {
    try {
      await navigator.clipboard.writeText(value)
      setCopyState('copied')
    } catch {
      field.current?.select()
      setCopyState('failed')
    }
  }

  return (
    <div className="form-field">
      <label htmlFor={id}>{label}</label>
      <div className="input-with-button">
        <input ref={field} id={id} className="input input-mono" readOnly value={value} onFocus={(e) => e.target.select()} />
        <button type="button" className="button" aria-label={`Copy ${what}`} onClick={copy}>
          {copyState === 'copied' ? <CheckIcon size={14} /> : <CopyIcon size={14} />}
          {copyState === 'copied' ? 'Copied' : 'Copy'}
        </button>
      </div>
      <p className="field-hint" role="status">
        {copyState === 'copied' ? 'Copied to the clipboard.' : copyState === 'failed' ? `Couldn't copy automatically. The ${what} is selected in the field, so you can copy it from there.` : ''}
      </p>
    </div>
  )
}
