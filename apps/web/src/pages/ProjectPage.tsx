import { useEffect, useState, type ReactNode } from 'react'
import { type Project, type ProjectDocument, type ProjectsApi } from '../api/projects'
import ConfirmDialog from '../components/ConfirmDialog'
import Documents from '../components/Documents'
import { ArrowLeftIcon, PencilIcon, TrashIcon } from '../components/icons'
import LoadError from '../components/LoadError'
import PersonRow from '../components/PersonRow'
import ProjectDialog from '../components/ProjectDialog'
import { useNotice } from '../hooks/useNotice'
import { usePageTitle } from '../hooks/usePageTitle'

type Props = {
  id: string
  api: Omit<ProjectsApi, 'list' | 'create'>
  download: (path: string, name: string) => Promise<void>
  onBack: () => void
  // Draws the project's board; without it the details are shown.
  board?: (project: Project) => ReactNode
  onView?: (view?: 'board') => void
}

// How many people show before "Show all".
const FIRST_PEOPLE = 6

type DialogState = { kind: 'edit' } | { kind: 'delete' } | { kind: 'remove'; document: ProjectDocument } | null

export default function ProjectPage({ id, api, download, onBack, board, onView }: Props) {
  const [project, setProject] = useState<Project | null>(null)
  const [loadError, setLoadError] = useState<unknown>(null)
  const [attempt, setAttempt] = useState(0)
  const [dialog, setDialog] = useState<DialogState>(null)
  const [allPeople, setAllPeople] = useState(false)
  const [notice, setNotice] = useNotice()

  useEffect(() => {
    let cancelled = false
    api
      .get(id)
      .then((p) => !cancelled && setProject(p))
      .catch((e: unknown) => !cancelled && setLoadError(e))
    return () => {
      cancelled = true
    }
  }, [api, id, attempt])

  usePageTitle(project?.title)

  const back = (
    <button type="button" className="icon-button icon-button-quiet back-button" aria-label="All projects" title="All projects" onClick={onBack}>
      <ArrowLeftIcon size={16} />
    </button>
  )

  if (loadError) {
    return (
      <LoadError
        error={loadError}
        onRetry={() => {
          setLoadError(null)
          setAttempt((n) => n + 1)
        }}
      >
        <button type="button" className="button" onClick={onBack}>
          All projects
        </button>
      </LoadError>
    )
  }

  if (!project) {
    return (
      <p className="page-message" role="status">
        <span className="spinner" aria-hidden="true" />
        Loading project…
      </p>
    )
  }

  const people = [project.manager, ...project.members]
  const shownPeople = allPeople ? people : people.slice(0, FIRST_PEOPLE)

  return (
    <div className="page">
      <div className="project-head">
        {back}
        <h2 className="project-title">{project.title}</h2>
        {onView && (
          <nav className="tabs" aria-label="Project">
            <button type="button" className="tab" aria-current={board ? 'page' : undefined} onClick={() => onView('board')}>
              Board
            </button>
            <button type="button" className="tab" aria-current={board ? undefined : 'page'} onClick={() => onView()}>
              Details
            </button>
          </nav>
        )}
        <p className="notice" aria-live="polite">
          {notice}
        </p>
        {!board && project.canEdit && (
          <button type="button" className="button" onClick={() => setDialog({ kind: 'edit' })}>
            <PencilIcon size={14} />
            Edit project
          </button>
        )}
        {!board && project.canAdmin && (
          <button type="button" className="icon-button icon-button-quiet icon-button-danger" aria-label="Delete project" title="Delete project" onClick={() => setDialog({ kind: 'delete' })}>
            <TrashIcon size={14} />
          </button>
        )}
      </div>

      {board ? (
        board(project)
      ) : (
        <div className="project-overview">
          {project.description ? <p className="project-description project-lead">{project.description}</p> : <p className="muted-small document-empty">No description.</p>}
          <section className="card-section">
            <h3>Architecture</h3>
            <Documents
              id="document"
              label="Architecture documents"
              documents={project.documents}
              canEdit={project.canEdit}
              addLabel="Add document"
              addLink={async (link) => setProject(await api.addLink(id, link))}
              uploadFile={async (file) => setProject(await api.uploadFile(id, file))}
              download={download}
              onRemove={(document) => setDialog({ kind: 'remove', document })}
            />
          </section>
          <section className="card-section">
            <h3>People</h3>
            <ul className="people-list" aria-label="People">
              {shownPeople.map((p) => (
                <li key={p.id}>
                  <PersonRow person={p} />
                  {p.id === project.manager.id && <span className="muted-small">Manager</span>}
                </li>
              ))}
            </ul>
            {shownPeople.length < people.length && (
              <button type="button" className="link-button add-button" onClick={() => setAllPeople(true)}>
                {`Show all ${people.length}`}
              </button>
            )}
          </section>
        </div>
      )}

      {dialog?.kind === 'edit' && (
        <ProjectDialog
          project={project}
          loadPeople={api.people}
          managerId={project.manager.id}
          canChooseManager={project.canAdmin}
          onClose={() => setDialog(null)}
          onSubmit={async (next, changed) => {
            // Each part has its own endpoint; show what was saved even if a
            // later part fails.
            if (changed.details) setProject(await api.update(id, { title: next.title, description: next.description }))
            if (changed.manager && next.managerId) setProject(await api.setManager(id, next.managerId))
            if (changed.members) setProject(await api.setMembers(id, next.memberIds))
            setDialog(null)
            setNotice('Project saved')
          }}
        />
      )}
      {dialog?.kind === 'delete' && (
        <ConfirmDialog
          title={`Delete ${project.title}?`}
          keepLabel="Keep project"
          confirmLabel="Delete project"
          busyLabel="Deleting…"
          onClose={() => setDialog(null)}
          onConfirm={async () => {
            await api.remove(id)
            onBack()
          }}
        >
          Nobody will be able to open it any more, including its members and documents.
        </ConfirmDialog>
      )}
      {dialog?.kind === 'remove' && (
        <ConfirmDialog
          title={`Remove ${dialog.document.title}?`}
          keepLabel="Keep document"
          confirmLabel="Remove document"
          busyLabel="Removing…"
          onClose={() => setDialog(null)}
          onConfirm={async () => {
            setProject(await api.removeDocument(id, dialog.document.id))
            setDialog(null)
            setNotice('Document removed')
          }}
        >
          It will no longer be listed in this project.
        </ConfirmDialog>
      )}
    </div>
  )
}
