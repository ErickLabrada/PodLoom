import type { InputHTMLAttributes, Ref } from 'react'

type Props = {
  id: string
  label: string
  value: string
  onChange: (value: string) => void
  error?: string
  hint?: string
  ref?: Ref<HTMLInputElement>
  // For a field already named by a visible heading right above it.
  hideLabel?: boolean
} & Omit<InputHTMLAttributes<HTMLInputElement>, 'id' | 'value' | 'onChange'>

// A labelled input whose error (or hint) is linked with aria-describedby.
export default function Field({ id, label, value, onChange, error, hint, ref, hideLabel = false, ...rest }: Props) {
  const note = error || hint
  return (
    <div className="form-field">
      <label htmlFor={id} className={hideLabel ? 'sr-only' : undefined}>
        {label}
      </label>
      <input
        ref={ref}
        id={id}
        className="input"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        aria-invalid={error ? true : undefined}
        aria-describedby={note ? `${id}-note` : undefined}
        {...rest}
      />
      {note && (
        <p id={`${id}-note`} className={error ? 'field-error' : 'field-hint'}>
          {note}
        </p>
      )}
    </div>
  )
}
