import type { Commit } from '../api/cards'
import { GitCommitIcon, TrashIcon } from './icons'

// Leave out onRemove for a list that is only read.
export default function CommitList({ commits, onRemove }: { commits: Commit[]; onRemove?: (id: string) => void }) {
  return (
    <ul className="document-list" aria-label="Commits">
      {commits.map((c) => (
        <li key={c.id}>
          <GitCommitIcon size={14} />
          <a className="document-link" href={c.url} target="_blank" rel="noreferrer">
            {c.url.replace(/^https?:\/\//i, '')}
            <span className="sr-only"> (opens in a new tab)</span>
          </a>
          {onRemove && (
            <button type="button" className="icon-button icon-button-quiet icon-button-danger" aria-label={`Remove ${c.url}`} title="Remove" onClick={() => onRemove(c.id)}>
              <TrashIcon size={14} />
            </button>
          )}
        </li>
      ))}
    </ul>
  )
}
