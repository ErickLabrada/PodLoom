import { useEffect, useState, type MouseEvent } from 'react'
import { personName, type Project, type ProjectsApi } from '../api/projects'
import { ApiError } from '../api/request'
import Avatar from '../components/Avatar'
import { ChevronRightIcon, FolderKanbanIcon, PlusIcon, SearchIcon } from '../components/icons'
import ProjectDialog from '../components/ProjectDialog'
import { boardPath } from '../hooks/useRoute'

type Props = {
  api: Pick<ProjectsApi, 'list' | 'people' | 'create'>
  permissions: string[]
  currentUserId: string
  onOpen: (id: string) => void
}

const plural = (n: number, one: string) => `${n} ${n === 1 ? one : `${one}s`}`

export default function ProjectsPage({ api, permissions, currentUserId, onOpen }: Props) {
  const [projects, setProjects] = useState<Project[] | null>(null)
  const [loadError, setLoadError] = useState('')
  const [attempt, setAttempt] = useState(0)
  const [query, setQuery] = useState('')
  const [creating, setCreating] = useState(false)
  const canCreate = permissions.includes('projects:create')

  useEffect(() => {
    let cancelled = false
    api
      .list()
      .then((list) => !cancelled && setProjects(list))
      .catch((e: unknown) => !cancelled && setLoadError(e instanceof ApiError ? e.message : 'Could not load projects.'))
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

  if (!projects) {
    return (
      <p className="page-message" role="status">
        <span className="spinner" aria-hidden="true" />
        Loading projects…
      </p>
    )
  }

  const q = query.trim().toLowerCase()
  const shown = projects.filter((p) => [p.title, p.description, personName(p.manager), p.manager.username].some((v) => v.toLowerCase().includes(q)))

  // A real link, so it can also be opened in a new tab.
  function open(e: MouseEvent, id: string) {
    if (e.ctrlKey || e.metaKey || e.shiftKey || e.button !== 0) return
    e.preventDefault()
    onOpen(id)
  }

  return (
    <div className="page">
      <div className="toolbar">
        <div className="search">
          <SearchIcon size={14} />
          <label htmlFor="project-search" className="sr-only">
            Search projects
          </label>
          <input id="project-search" type="search" className="input" placeholder="Search projects" autoComplete="off" value={query} onChange={(e) => setQuery(e.target.value)} />
        </div>
        <span className="toolbar-count">{q ? `${shown.length} of ${plural(projects.length, 'project')}` : plural(projects.length, 'project')}</span>
        {canCreate && (
          <button type="button" className="button button-primary toolbar-end" onClick={() => setCreating(true)}>
            <PlusIcon size={14} />
            New project
          </button>
        )}
      </div>

      {projects.length === 0 ? (
        <div className="empty-state">
          <span className="empty-icon" aria-hidden="true">
            <FolderKanbanIcon size={20} />
          </span>
          <h2>No projects yet</h2>
          <p>{canCreate ? 'Create the first one with New project.' : "Projects show up here when you're added to one."}</p>
        </div>
      ) : (
        <div className="table-wrap">
          <table className="table">
            <caption className="sr-only">Projects</caption>
            <thead>
              <tr>
                <th scope="col">Project</th>
                <th scope="col" className="cell-wide">
                  Manager
                </th>
                <th scope="col" className="cell-number cell-wide">
                  Members
                </th>
                <td />
              </tr>
            </thead>
            <tbody>
              {shown.map((p) => (
                <tr key={p.id} className="row-open">
                  <td className="project-cell">
                    <a className="row-link" href={boardPath(p.id)} onClick={(e) => open(e, p.id)}>
                      {p.title}
                    </a>
                    {p.description && <span className="muted-small project-summary">{p.description}</span>}
                  </td>
                  <td className="cell-wide">
                    <div className="user-cell">
                      <Avatar name={p.manager.username} src={p.manager.profilePictureUrl} size={20} decorative />
                      <span>{personName(p.manager)}</span>
                    </div>
                  </td>
                  <td className="cell-number cell-wide">{plural(p.members.length, 'member')}</td>
                  <td className="cell-open" aria-hidden="true">
                    <span>
                      Open board
                      <ChevronRightIcon size={14} />
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {shown.length === 0 && <p className="table-empty">No projects match “{query.trim()}”.</p>}
        </div>
      )}

      {creating && (
        <ProjectDialog
          loadPeople={api.people}
          managerId={currentUserId}
          canChooseManager={permissions.includes('projects:admin')}
          onClose={() => setCreating(false)}
          onSubmit={async (values) => {
            const created = await api.create(values)
            setCreating(false)
            onOpen(created.id)
          }}
        />
      )}
    </div>
  )
}
