import { useState, type Ref } from 'react'
import { EyeIcon, EyeOffIcon } from './icons'

type Props = {
  id: string
  label: string
  value: string
  onChange: (value: string) => void
  error?: string
  autoComplete: 'current-password' | 'new-password'
  ref?: Ref<HTMLInputElement>
}

export default function PasswordField({ id, label, value, onChange, error, autoComplete, ref }: Props) {
  const [visible, setVisible] = useState(false)
  const action = `${visible ? 'Hide' : 'Show'} ${label.toLowerCase()}`
  return (
    <div className="form-field">
      <label htmlFor={id}>{label}</label>
      <div className="input-with-button">
        <input
          ref={ref}
          id={id}
          className="input"
          type={visible ? 'text' : 'password'}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          autoComplete={autoComplete}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? `${id}-note` : undefined}
        />
        <button type="button" className="input-button" aria-label={action} title={action} onClick={() => setVisible((v) => !v)}>
          {visible ? <EyeOffIcon size={16} /> : <EyeIcon size={16} />}
        </button>
      </div>
      {error && (
        <p id={`${id}-note`} className="field-error">
          {error}
        </p>
      )}
    </div>
  )
}
