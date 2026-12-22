import { useRef, useState, type FormEvent } from 'react'
import { DOCUMENT_EXTENSIONS, validateDocument, type ProjectDocument } from '../api/projects'
import { errorMessage, isLink, LINK_ERROR } from '../api/request'
import { useUnsavedChanges } from '../hooks/useUnsavedChanges'
import Field from './Field'
import { FileTextIcon, LinkIcon, PlusIcon, TrashIcon, UploadIcon } from './icons'

type Props<D extends ProjectDocument> = {
  // Prefix for the ids of the fields.
  id: string
  // Names the list for screen readers.
  label: string
  documents: D[]
  canEdit: boolean
  // Keeps the form behind a button with this text.
  addLabel?: string
  addLink: (link: { title: string; url: string }) => Promise<void>
  uploadFile: (file: File) => Promise<void>
  download: (path: string, name: string) => Promise<void>
  onRemove: (document: D) => void
}

function formatSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`
  return `${Number((bytes / 1024 / 1024).toFixed(1))} MB`
}

// Leave out onRemove for a list that is only read.
export function DocumentList<D extends ProjectDocument>({ label, documents, download, onRemove }: Pick<Props<D>, 'label' | 'documents' | 'download'> & { onRemove?: (document: D) => void }) {
  const [error, setError] = useState('')

  async function open(d: D) {
    setError('')
    try {
      await download(d.url, d.title)
    } catch (e) {
      setError(errorMessage(e))
    }
  }

  return (
    <>
      <ul className="document-list" aria-label={label}>
        {documents.map((d) => (
          <li key={d.id}>
            {d.isFile ? <FileTextIcon size={14} /> : <LinkIcon size={14} />}
            {d.isFile ? (
              <button type="button" className="link-button document-link" title="Download" onClick={() => void open(d)}>
                {d.title}
              </button>
            ) : (
              <a className="document-link" href={d.url} target="_blank" rel="noreferrer">
                {d.title}
                <span className="sr-only"> (opens in a new tab)</span>
              </a>
            )}
            {d.isFile && <span className="muted-small">{formatSize(d.size)}</span>}
            {onRemove && (
              <button type="button" className="icon-button icon-button-quiet icon-button-danger" aria-label={`Remove ${d.title}`} title="Remove" onClick={() => onRemove(d)}>
                <TrashIcon size={14} />
              </button>
            )}
          </li>
        ))}
      </ul>
      {error && (
        <p className="form-alert" role="alert">
          {error}
        </p>
      )}
    </>
  )
}

// Links and uploaded files, with the form to add more.
export default function Documents<D extends ProjectDocument>({ id, label, documents, canEdit, addLabel, addLink, uploadFile, download, onRemove }: Props<D>) {
  const [open, setOpen] = useState(!addLabel)
  const [url, setUrl] = useState('')
  const [title, setTitle] = useState('')
  const [urlError, setUrlError] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState<'link' | 'file' | null>(null)
  const urlRef = useRef<HTMLInputElement>(null)
  useUnsavedChanges(url.trim() !== '' || title.trim() !== '')

  async function run(action: () => Promise<void>) {
    setError('')
    try {
      await action()
    } catch (e) {
      setError(errorMessage(e))
    }
  }

  async function submitLink(e: FormEvent) {
    e.preventDefault()
    if (!isLink(url)) {
      setUrlError(LINK_ERROR)
      urlRef.current?.focus()
      return
    }
    setUrlError('')
    setBusy('link')
    await run(async () => {
      await addLink({ title: title.trim(), url: url.trim() })
      setUrl('')
      setTitle('')
    })
    setBusy(null)
  }

  async function upload(file: File) {
    const problem = validateDocument(file)
    if (problem) return setError(problem)
    setBusy('file')
    await run(() => uploadFile(file))
    setBusy(null)
  }

  return (
    <div className="section-form">
      {documents.length === 0 ? (
        (open || !canEdit) && <p className="muted-small document-empty">No documents yet.</p>
      ) : (
        <DocumentList label={label} documents={documents} download={download} onRemove={canEdit ? onRemove : undefined} />
      )}

      {error && (
        <p className="form-alert" role="alert">
          {error}
        </p>
      )}

      {canEdit && !open && (
        <button type="button" className="link-button add-button" onClick={() => setOpen(true)}>
          <PlusIcon size={14} />
          {addLabel}
        </button>
      )}
      {canEdit && open && (
        <>
          <form className="link-form" onSubmit={submitLink} noValidate>
            <Field
              id={`${id}-url`}
              label="Link"
              type="url"
              autoComplete="off"
              autoFocus={!!addLabel}
              placeholder="https://"
              maxLength={2000}
              value={url}
              onChange={setUrl}
              error={urlError}
              ref={urlRef}
            />
            <Field id={`${id}-title`} label="Name (optional)" autoComplete="off" maxLength={200} value={title} onChange={setTitle} />
            <button type="submit" className="button" disabled={busy !== null}>
              {busy === 'link' && <span className="spinner" aria-hidden="true" />}
              Add link
            </button>
          </form>
          <div className="button-row">
            <input
              id={`${id}-file`}
              type="file"
              className="sr-only file-input"
              accept={DOCUMENT_EXTENSIONS.join(',')}
              aria-label="Upload file"
              aria-describedby={`${id}-file-hint`}
              disabled={busy !== null}
              onChange={(e) => {
                const file = e.target.files?.[0]
                e.target.value = ''
                if (file) void upload(file)
              }}
            />
            <label htmlFor={`${id}-file`} className="button">
              {busy === 'file' ? <span className="spinner" aria-hidden="true" /> : <UploadIcon size={14} />}
              {busy === 'file' ? 'Uploading…' : 'Upload file'}
            </label>
            <span id={`${id}-file-hint`} className="field-hint">
              PDF, image, DOCX or Markdown, up to 20 MB
            </span>
          </div>
        </>
      )}
    </div>
  )
}
