import type { Card, CardRef, DocumentKind } from '../api/cards'
import CommitList from './CommitList'
import { DocumentList } from './Documents'

type Props = {
  id: string
  // What the review knows of the card, shown until the rest is here.
  summary: CardRef
  card: Card | null
  error: string
  download: (path: string, name: string) => Promise<void>
}

const KINDS: [DocumentKind, string][] = [
  ['architecture', 'Architecture'],
  ['prototype', 'Prototype'],
]

// The card as its reviewer needs it: what was asked, and the work. To read only.
export default function ReviewCard({ id, summary, card, error, download }: Props) {
  return (
    <section id={id} className="review-card" aria-labelledby={`${id}-title`}>
      <h3 id={`${id}-title`}>
        <span className="card-id">{summary.publicId}</span> {summary.title}
      </h3>
      {error ? (
        <p className="form-alert" role="alert">
          {error}
        </p>
      ) : !card ? (
        <p className="muted-small" role="status">
          Loading card…
        </p>
      ) : (
        <>
          {card.description ? <p className="project-description">{card.description}</p> : <p className="muted-small">No description.</p>}
          {card.documents.length === 0 && (
            <div className="card-section">
              <h4>Documents</h4>
              <p className="muted-small">No documents.</p>
            </div>
          )}
          {KINDS.map(([kind, name]) => {
            const documents = card.documents.filter((d) => d.kind === kind)
            return (
              documents.length > 0 && (
                <div key={kind} className="card-section">
                  <h4>{name}</h4>
                  <DocumentList label={`${name} documents`} documents={documents} download={download} />
                </div>
              )
            )
          })}
          <div className="card-section">
            <h4>Commits</h4>
            {card.commits.length === 0 ? <p className="muted-small">No commits.</p> : <CommitList commits={card.commits} />}
          </div>
        </>
      )}
    </section>
  )
}
