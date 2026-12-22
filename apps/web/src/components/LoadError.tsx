import type { ReactNode } from 'react'
import { ApiError, errorMessage } from '../api/request'

// Why a page could not be opened and what to do next. Trying again won't bring
// back something that is gone.
export default function LoadError({ error, onRetry, children }: { error: unknown; onRetry: () => void; children?: ReactNode }) {
  return (
    <div className="page-message" role="alert">
      <p>{errorMessage(error)}</p>
      {!(error instanceof ApiError && error.status === 404) && (
        <button type="button" className="button" onClick={onRetry}>
          Try again
        </button>
      )}
      {children}
    </div>
  )
}
