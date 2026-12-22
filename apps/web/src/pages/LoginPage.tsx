import { useRef, useState, type FormEvent, type ReactNode } from 'react'
import { flushSync } from 'react-dom'
import { AuthError, type Session } from '../api/auth'
import { CodeXmlIcon, FileTextIcon, LayoutGridIcon } from '../components/icons'
import Logo from '../components/Logo'
import { REPO_URL } from '../constants'
import { usePageTitle } from '../hooks/usePageTitle'

type Props = {
  login: (email: string, password: string) => Promise<Session>
  onLogin: (session: Session) => void
  actions?: ReactNode
}

const pillars = [
  {
    title: 'Kanban boards',
    text: 'Plan sprints and move work from backlog to done at a glance.',
    icon: <LayoutGridIcon size={20} />,
  },
  {
    title: 'Centralized documentation',
    text: 'Specs, decisions and onboarding notes live next to the work.',
    icon: <FileTextIcon size={20} />,
  },
  {
    title: 'Code review',
    text: 'Track reviews and approvals without leaving the project.',
    icon: <CodeXmlIcon size={20} />,
  },
]

function errorMessage(error: unknown): string {
  if (error instanceof AuthError) {
    if (error.kind === 'invalid-credentials') return 'Invalid email or password.'
    if (error.kind === 'network') return "Can't reach the server. Check your connection and try again."
  }
  return 'Something went wrong on our side. Please try again.'
}

export default function LoginPage({ login, onLogin, actions }: Props) {
  usePageTitle('Sign in')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const emailField = useRef<HTMLInputElement>(null)
  const passwordField = useRef<HTMLInputElement>(null)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!email.trim() || !password) {
      setError('Enter your email and password.')
      ;(email.trim() ? passwordField : emailField).current?.focus()
      return
    }
    setError('')
    setSubmitting(true)
    try {
      onLogin(await login(email.trim(), password))
    } catch (e) {
      // The fields have to be enabled again before one can take the focus.
      flushSync(() => {
        setPassword('')
        setError(errorMessage(e))
        setSubmitting(false)
      })
      passwordField.current?.focus()
    }
  }

  return (
    <div className="login-layout">
      <header className="topbar">
        <span className="brand">
          <Logo />
          <span>PodLoom</span>
        </span>
        <div className="topbar-actions">
          <a className="ghost-link" href={REPO_URL} target="_blank" rel="noreferrer">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <path d="M12 .5a11.5 11.5 0 0 0-3.64 22.41c.58.1.79-.25.79-.56v-2c-3.2.7-3.88-1.37-3.88-1.37-.52-1.33-1.28-1.69-1.28-1.69-1.04-.71.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.76 2.7 1.25 3.36.96.1-.75.4-1.25.73-1.54-2.55-.29-5.24-1.28-5.24-5.68 0-1.25.45-2.28 1.18-3.08-.12-.29-.51-1.46.11-3.04 0 0 .97-.31 3.17 1.18a11 11 0 0 1 5.77 0c2.2-1.49 3.17-1.18 3.17-1.18.62 1.58.23 2.75.11 3.04.74.8 1.18 1.83 1.18 3.08 0 4.41-2.7 5.38-5.26 5.67.41.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.5 11.5 0 0 0 12 .5z" />
            </svg>
            <span>GitHub</span>
          </a>
          {actions}
        </div>
      </header>

      <main className="login-main">
        <section className="hero" aria-labelledby="hero-title">
          <p className="badge">
            <span className="badge-dot" aria-hidden="true" />
            Open source
          </p>
          <h1 id="hero-title">
            Ship software together with <span className="accent-text">PodLoom</span>
          </h1>
          <p className="lede">
            One open-source home for your team's projects: plan the work, write it down and review the code in the same place.
          </p>
          <ul className="pillars">
            {pillars.map((p) => (
              <li key={p.title} className="pillar">
                <span className="pillar-icon">{p.icon}</span>
                <span>
                  <strong>{p.title}</strong>
                  <span className="pillar-text">{p.text}</span>
                </span>
              </li>
            ))}
          </ul>
        </section>

        <section className="card login-card" aria-labelledby="login-title">
          <h2 id="login-title">Sign in</h2>
          <p className="muted">Welcome back. Use your PodLoom account.</p>
          <form onSubmit={handleSubmit} noValidate>
            <div className="field">
              <label htmlFor="email">Email</label>
              <input
                ref={emailField}
                id="email"
                type="email"
                autoComplete="username"
                inputMode="email"
                placeholder="you@company.com"
                aria-required="true"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                disabled={submitting}
              />
            </div>
            <div className="field">
              <label htmlFor="password">Password</label>
              <input
                ref={passwordField}
                id="password"
                type="password"
                autoComplete="current-password"
                aria-required="true"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                disabled={submitting}
              />
            </div>
            <div className="form-error" aria-live="polite">
              {error && <p role="alert">{error}</p>}
            </div>
            <button type="submit" className="primary-button" disabled={submitting}>
              {submitting && <span className="spinner" aria-hidden="true" />}
              {submitting ? 'Signing in…' : 'Sign in'}
            </button>
          </form>
        </section>
      </main>

      <footer className="footer">
        <span>PodLoom is free and open source.</span>
        <a href={REPO_URL} target="_blank" rel="noreferrer">
          Star and contribute
        </a>
      </footer>
    </div>
  )
}
