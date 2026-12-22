import { useEffect, useState } from 'react'
import { personName } from '../api/projects'
import { errorMessage } from '../api/request'
import type { ReviewsApi, ReviewSummary } from '../api/reviews'
import Avatar from '../components/Avatar'
import { ChevronRightIcon, GitPullRequestIcon } from '../components/icons'
import RouteLink from '../components/RouteLink'
import { reviewPath } from '../hooks/useRoute'

type Props = {
  api: Pick<ReviewsApi, 'list'>
  onOpen: (id: string) => void
}

export default function ReviewsPage({ api, onOpen }: Props) {
  const [reviews, setReviews] = useState<ReviewSummary[] | null>(null)
  const [loadError, setLoadError] = useState('')
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    let cancelled = false
    api
      .list()
      .then((list) => !cancelled && setReviews(list))
      .catch((e: unknown) => !cancelled && setLoadError(errorMessage(e)))
    return () => {
      cancelled = true
    }
  }, [api, attempt])

  if (loadError) {
    return (
      <div className="page-message" role="alert">
        <p>{loadError}</p>
        <button
          type="button"
          className="button"
          onClick={() => {
            setLoadError('')
            setAttempt((n) => n + 1)
          }}
        >
          Try again
        </button>
      </div>
    )
  }

  if (!reviews) {
    return (
      <p className="page-message" role="status">
        <span className="spinner" aria-hidden="true" />
        Loading reviews…
      </p>
    )
  }

  const open = reviews.filter((r) => r.status !== 'done')
  const finished = reviews.filter((r) => r.status === 'done')

  return (
    <div className="page">
      {open.length > 0 ? (
        <ReviewsTable caption="Reviews to do" reviews={open} onOpen={onOpen} />
      ) : (
        <div className="empty-state">
          <span className="empty-icon" aria-hidden="true">
            <GitPullRequestIcon size={20} />
          </span>
          <h2>Nothing to review</h2>
          <p>Cards show up here when you're picked to review them.</p>
        </div>
      )}
      {finished.length > 0 && (
        <details className="more-facts">
          <summary>
            Finished<span className="toolbar-count"> {finished.length}</span>
          </summary>
          <ReviewsTable caption="Finished reviews" reviews={finished} onOpen={onOpen} />
        </details>
      )}
    </div>
  )
}

function progress(r: ReviewSummary) {
  if (r.result) return r.result === 'passed' ? 'Passed' : 'Changes needed'
  return r.answeredCount === 0 ? 'Not started' : `${r.answeredCount} of ${r.questionCount} answered`
}

function ReviewsTable({ caption, reviews, onOpen }: { caption: string; reviews: ReviewSummary[]; onOpen: (id: string) => void }) {
  return (
    <div className="table-wrap">
      <table className="table reviews-table">
        <caption className="sr-only">{caption}</caption>
        <thead>
          <tr>
            <th scope="col">Card</th>
            <th scope="col" className="cell-wide">
              Requested by
            </th>
            <th scope="col">Progress</th>
            <td className="cell-wide" />
          </tr>
        </thead>
        <tbody>
          {reviews.map((r) => (
            <tr key={r.id} className="row-open">
              <td className="project-cell">
                <RouteLink className="row-link" href={reviewPath(r.id)} onOpen={() => onOpen(r.id)}>
                  {r.card.title}
                </RouteLink>
                <span className="muted-small project-summary">{`${r.card.publicId} in ${r.projectTitle}`}</span>
              </td>
              <td className="cell-wide">
                <div className="user-cell">
                  <Avatar name={r.requestedBy.username} src={r.requestedBy.profilePictureUrl} size={20} decorative />
                  <span>{personName(r.requestedBy)}</span>
                </div>
              </td>
              <td>{progress(r)}</td>
              <td className="cell-open cell-wide" aria-hidden="true">
                <span>
                  {r.status === 'done' ? 'Open' : r.answeredCount === 0 ? 'Start' : 'Continue'}
                  <ChevronRightIcon size={14} />
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
