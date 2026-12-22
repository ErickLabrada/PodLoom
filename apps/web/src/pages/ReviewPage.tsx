import { useEffect, useRef, useState, type ReactNode } from 'react'
import { flushSync } from 'react-dom'
import type { Card, CardsApi } from '../api/cards'
import { personName } from '../api/projects'
import { errorMessage } from '../api/request'
import { ANSWERS, type Answer, type Question, type Review, type ReviewsApi } from '../api/reviews'
import { ArrowLeftIcon, MessageSquareIcon } from '../components/icons'
import LoadError from '../components/LoadError'
import ReviewCard from '../components/ReviewCard'
import { formatTime } from '../dates'
import { usePageTitle } from '../hooks/usePageTitle'
import { useUnsavedChanges } from '../hooks/useUnsavedChanges'

type Props = {
  id: string
  api: Pick<ReviewsApi, 'get' | 'answer' | 'finish'>
  getCard: CardsApi['get']
  download: (path: string, name: string) => Promise<void>
  // Left out for people without a list of reviews.
  onBack?: () => void
}

type Draft = Pick<Question, 'answer' | 'feedback'>
type Drafts = Record<string, Draft>

const allQuestions = (review: Review) => review.sections.flatMap((s) => s.questions)
const toDrafts = (review: Review): Drafts => Object.fromEntries(allQuestions(review).map(({ id, answer, feedback }) => [id, { answer, feedback }]))
const firstOption = (questionId: string) => `answer-${questionId}-comply`

export default function ReviewPage({ id, api, getCard, download, onBack }: Props) {
  const [review, setReview] = useState<Review | null>(null)
  const [card, setCard] = useState<Card | null>(null)
  const [cardError, setCardError] = useState('')
  const [showCard, setShowCard] = useState(true)
  const [error, setError] = useState('')
  const [loadError, setLoadError] = useState<unknown>(null)
  const [attempt, setAttempt] = useState(0)
  const [drafts, setDrafts] = useState<Drafts>({})
  const [saved, setSaved] = useState<Drafts>({})
  const [overall, setOverall] = useState('')
  const [finishing, setFinishing] = useState(false)
  // The newest values, for saves that end after the page changed again.
  const latest = useRef({ drafts, saved })
  // Answers are saved one after another, in the order they were given.
  const saving = useRef<Promise<void>>(Promise.resolve())
  const title = useRef<HTMLHeadingElement>(null)

  useEffect(() => {
    let cancelled = false
    api
      .get(id)
      .then((r) => {
        if (cancelled) return
        latest.current = { drafts: toDrafts(r), saved: toDrafts(r) }
        setDrafts(latest.current.drafts)
        setSaved(latest.current.saved)
        setReview(r)
        // The review still works without the card's details.
        getCard(r.projectId, r.card.id).then(
          (c) => !cancelled && setCard(c),
          (e: unknown) => !cancelled && setCardError(errorMessage(e)),
        )
      })
      .catch((e: unknown) => !cancelled && setLoadError(e))
    return () => {
      cancelled = true
    }
  }, [api, getCard, id, attempt])

  usePageTitle(review ? `Review of ${review.card.publicId}` : undefined)

  const unsaved = (all = drafts, before = saved) => Object.keys(all).some((q) => all[q].answer !== before[q].answer || all[q].feedback !== before[q].feedback)
  useUnsavedChanges(!!review?.canReview && (unsaved() || overall.trim() !== ''))

  function change(questionId: string, over: Partial<Draft>) {
    const next = { ...latest.current.drafts, [questionId]: { ...latest.current.drafts[questionId], ...over } }
    latest.current.drafts = next
    setDrafts(next)
  }

  function save(questionId: string) {
    const draft = latest.current.drafts[questionId]
    saving.current = saving.current.then(async () => {
      const before = latest.current.saved[questionId]
      if (draft.answer === before.answer && draft.feedback === before.feedback) return
      setError('')
      try {
        await api.answer(id, questionId, draft.answer, draft.feedback)
        latest.current.saved = { ...latest.current.saved, [questionId]: draft }
        setSaved(latest.current.saved)
      } catch (e) {
        setError(errorMessage(e))
        // What was typed stays; an answer that wasn't saved must not look saved.
        if (latest.current.drafts[questionId].answer === draft.answer) change(questionId, { answer: before.answer })
      }
    })
  }

  async function finish() {
    setError('')
    const missing = allQuestions(review!).filter((q) => !latest.current.drafts[q.id].answer)
    if (missing.length > 0) {
      setError(missing.length === 1 ? '1 question left to answer.' : `${missing.length} questions left to answer.`)
      document.getElementById(firstOption(missing[0].id))?.focus()
      return
    }
    setFinishing(true)
    await saving.current
    // A save that failed already said why.
    if (!unsaved(latest.current.drafts, latest.current.saved)) {
      try {
        setReview(await api.finish(id, overall.trim()))
        title.current?.focus()
      } catch (e) {
        setError(errorMessage(e))
      }
    }
    setFinishing(false)
  }

  if (!review) {
    return loadError ? (
      <LoadError
        error={loadError}
        onRetry={() => {
          setLoadError(null)
          setAttempt((n) => n + 1)
        }}
      >
        {onBack && (
          <button type="button" className="button" onClick={onBack}>
            All reviews
          </button>
        )}
      </LoadError>
    ) : (
      <p className="page-message" role="status">
        <span className="spinner" aria-hidden="true" />
        Loading review…
      </p>
    )
  }

  const answers = Object.values(drafts).map((d) => d.answer)
  const answered = answers.filter(Boolean).length
  const failing = answers.filter((a) => a === 'not_comply').length
  const progress = `${answered} of ${answers.length} answered`
  const { publicId } = review.card

  function outlook() {
    if (answered < answers.length) return progress
    if (failing === 0) return `Everything complies. Finishing moves ${publicId} to Done.`
    return `${failing === 1 ? "1 answer doesn't" : `${failing} answers don't`} comply. ${publicId} stays in In process and needs a new review.`
  }

  const notable = (q: Question) => q.answer === 'not_comply' || q.feedback !== ''
  const pick = (keep: (q: Question) => boolean) => review.sections.map((s) => ({ ...s, questions: s.questions.filter(keep) })).filter((s) => s.questions.length > 0)
  const rest = allQuestions(review).filter((q) => !notable(q)).length

  const cardPanel = showCard && <ReviewCard id="review-card" summary={review.card} card={card} error={cardError} download={download} />

  return (
    <div className="page review">
      <header className="review-head">
        <div className="toolbar">
          {onBack && (
            <button type="button" className="icon-button icon-button-quiet back-button" aria-label="All reviews" title="All reviews" onClick={onBack}>
              <ArrowLeftIcon size={16} />
            </button>
          )}
          <h2 ref={title} tabIndex={-1} className="project-title">
            {review.card.title}
          </h2>
          <button type="button" className="link-button review-card-link" aria-expanded={showCard} onClick={() => setShowCard((v) => !v)}>
            {showCard ? 'Hide card' : 'Open card'}
          </button>
        </div>
        <p className="muted-small">{`${publicId} in ${review.projectTitle}, requested by ${personName(review.requestedBy)}`}</p>
      </header>

      {/* On phones the card comes before the questions, but after a result. */}
      <div className={`review-body${showCard ? ' has-card' : ''}`}>
        {review.canReview && cardPanel}
        <div className="review-main">
          {review.status === 'done' ? (
            <div className="review-outcome">
              <p className={`review-result review-${review.result}`}>{review.result === 'passed' ? 'Passed' : 'Changes needed'}</p>
              {review.feedback && <p className="project-description">{review.feedback}</p>}
              <p className="muted-small">{`${personName(review.reviewer)}${review.completedAt && `, ${formatTime(review.completedAt)}`}`}</p>
            </div>
          ) : (
            !review.canReview && <p>{`${personName(review.reviewer)} is reviewing this card. ${progress}.`}</p>
          )}

          {review.canReview ? (
            <Sections sections={review.sections}>{(q) => <QuestionForm question={q} draft={drafts[q.id]} onChange={(over) => change(q.id, over)} onSave={() => save(q.id)} />}</Sections>
          ) : review.status !== 'done' ? (
            <Sections sections={review.sections}>{(q) => <AnsweredQuestion question={q} />}</Sections>
          ) : (
            <>
              {/* What to act on first; the answers without a remark are one click away. */}
              <Sections sections={pick(notable)}>{(q) => <AnsweredQuestion question={q} />}</Sections>
              {rest > 0 && (
                <details className="more-facts">
                  <summary>{`${rest}${rest < allQuestions(review).length ? ' other' : ''} ${rest === 1 ? 'answer' : 'answers'}`}</summary>
                  <div className="review-rest">
                    <Sections sections={pick((q) => !notable(q))}>{(q) => <AnsweredQuestion question={q} />}</Sections>
                  </div>
                </details>
              )}
            </>
          )}

          {review.canReview && (
            <>
              <section className="review-section">
                <h3>
                  <label htmlFor="review-feedback">Overall feedback</label>
                </h3>
                <textarea id="review-feedback" className="input input-area" rows={3} placeholder="Optional" maxLength={5000} value={overall} onChange={(e) => setOverall(e.target.value)} />
              </section>
              <div className="review-bar">
                <progress aria-label="Answered" value={answered} max={answers.length} />
                {error ? (
                  <p className="notice review-failed" role="alert">
                    {error}
                  </p>
                ) : (
                  <p className="notice">{outlook()}</p>
                )}
                <button type="button" className="button button-primary" disabled={finishing} onClick={() => void finish()}>
                  {finishing ? 'Finishing…' : 'Finish review'}
                </button>
              </div>
            </>
          )}
        </div>
        {!review.canReview && cardPanel}
      </div>
    </div>
  )
}

function Sections({ sections, children }: { sections: Review['sections']; children: (question: Question) => ReactNode }) {
  return sections.map((s) => (
    <section key={s.title} className="review-section">
      <h3>{s.title}</h3>
      <ul className="questions" aria-label={s.title}>
        {s.questions.map((q) => (
          <li key={q.id}>{children(q)}</li>
        ))}
      </ul>
    </section>
  ))
}

function AnsweredQuestion({ question: { text, answer, feedback } }: { question: Question }) {
  return (
    <div className="question question-read">
      <p>{text}</p>
      <p className={answer === 'not_comply' ? 'review-failed' : 'question-answer'}>{answer ? ANSWERS[answer] : 'Not answered yet'}</p>
      {feedback && <p className="project-description question-feedback">{feedback}</p>}
    </div>
  )
}

function QuestionForm({ question, draft, onChange, onSave }: { question: Question; draft: Draft; onChange: (over: Partial<Draft>) => void; onSave: () => void }) {
  const [adding, setAdding] = useState(false)
  const feedback = useRef<HTMLTextAreaElement>(null)
  const { id, text } = question
  const failed = draft.answer === 'not_comply'
  const open = failed || adding || draft.feedback !== ''

  return (
    <div className="question" role="group" aria-labelledby={`question-${id}`}>
      <p id={`question-${id}`}>{text}</p>
      <div className="answers">
        {(Object.keys(ANSWERS) as Exclude<Answer, ''>[]).map((a) => (
          <label key={a} className={a === 'not_comply' ? 'answer-failed' : undefined}>
            <input
              id={`answer-${id}-${a}`}
              type="radio"
              className="sr-only"
              name={`answer-${id}`}
              checked={draft.answer === a}
              onChange={() => {
                onChange({ answer: a })
                onSave()
              }}
            />
            <span>{ANSWERS[a]}</span>
          </label>
        ))}
      </div>
      <button
        type="button"
        className="icon-button icon-button-quiet"
        aria-label="Add feedback"
        title="Add feedback"
        aria-expanded={open}
        onClick={() => {
          flushSync(() => setAdding(true))
          feedback.current?.focus()
        }}
      >
        <MessageSquareIcon size={14} />
      </button>
      {open && (
        <textarea
          ref={feedback}
          className="input input-area question-feedback"
          aria-label="Feedback"
          rows={2}
          placeholder={failed ? 'What needs to change?' : 'Feedback'}
          maxLength={5000}
          value={draft.feedback}
          onFocus={() => setAdding(true)}
          onChange={(e) => onChange({ feedback: e.target.value })}
          onBlur={onSave}
        />
      )}
    </div>
  )
}
