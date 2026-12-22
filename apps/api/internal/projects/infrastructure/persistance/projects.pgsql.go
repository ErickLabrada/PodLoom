package projects

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const personJSON = `json_build_object(
            'ID', u.id, 'Username', u.username, 'Names', u.names, 'LastNames', u.last_names,
            'ProfilePictureKey', COALESCE(u.profile_picture_key, ''),
            'CanManage', EXISTS (
                SELECT 1 FROM user_roles ur
                JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
                JOIN role_permissions rp ON rp.role_id = r.id
                JOIN permissions p ON p.id = rp.permission_id
                WHERE ur.user_id = u.id AND p.name = 'projects:manage'
            ) OR EXISTS (
                SELECT 1 FROM user_permissions up JOIN permissions p ON p.id = up.permission_id
                WHERE up.user_id = u.id AND up.expires_at > now() AND p.name = 'projects:manage'
            )
        )`

const projectQuery = `
        SELECT pr.id::text, pr.title, pr.description, pr.created_at,
            (SELECT ` + personJSON + ` FROM users u WHERE u.id = pr.manager_id),
            COALESCE((
                SELECT json_agg(` + personJSON + ` ORDER BY lower(u.username))
                FROM project_members pm JOIN users u ON u.id = pm.user_id
                WHERE pm.project_id = pr.id AND pm.deleted_at IS NULL AND u.deleted_at IS NULL
            ), '[]'),
            COALESCE((
                SELECT json_agg(json_build_object(
                    'ID', d.id, 'Title', d.title, 'Url', COALESCE(d.url, ''),
                    'StorageKey', COALESCE(d.storage_key, ''), 'FileName', COALESCE(d.file_name, ''),
                    'ContentType', COALESCE(d.content_type, ''), 'Size', COALESCE(d.size, 0), 'CreatedAt', d.created_at
                ) ORDER BY d.created_at, d.id)
                FROM project_documents d WHERE d.project_id = pr.id AND d.deleted_at IS NULL
            ), '[]')
        FROM projects pr
        WHERE pr.deleted_at IS NULL
    `

func scanProject(row pgx.Row) (*dtos.ProjectDto, error) {
	var p dtos.ProjectDto
	if err := row.Scan(&p.ID, &p.Title, &p.Description, &p.CreatedAt, &p.Manager, &p.Members, &p.Documents); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) ListProjects(ctx context.Context, userID string) ([]dtos.ProjectDto, error) {
	rows, err := r.db.Query(ctx, projectQuery+`
        AND ($1 = '' OR pr.manager_id::text = $1 OR EXISTS (
            SELECT 1 FROM project_members pm WHERE pm.project_id = pr.id AND pm.user_id::text = $1 AND pm.deleted_at IS NULL
        ))
        ORDER BY lower(pr.title), pr.created_at
    `, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dtos.ProjectDto, error) {
		p, err := scanProject(row)
		if err != nil {
			return dtos.ProjectDto{}, err
		}
		return *p, nil
	})
}

func (r *Repository) GetProject(ctx context.Context, id string) (*dtos.ProjectDto, error) {
	return scanProject(r.db.QueryRow(ctx, projectQuery+` AND pr.id = $1`, id))
}

func (r *Repository) CreateProject(ctx context.Context, project dtos.NewProjectDto) (*dtos.ProjectDto, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := lockUsers(ctx, tx, append([]string{project.ManagerID}, project.MemberIDs...)); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
            INSERT INTO projects (title, description, manager_id) VALUES ($1, $2, $3) RETURNING id::text
        `, project.Title, project.Description, project.ManagerID).Scan(&id)
		if err != nil {
			return err
		}
		return addMembers(ctx, tx, id, project.MemberIDs)
	})
	if err != nil {
		return nil, err
	}
	return r.GetProject(ctx, id)
}

func (r *Repository) UpdateProject(ctx context.Context, id, title, description string) (*dtos.ProjectDto, error) {
	return r.change(ctx, id, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE projects SET title = $2, description = $3 WHERE id = $1`, id, title, description)
		return err
	})
}

func (r *Repository) SetManager(ctx context.Context, id, managerID string) (*dtos.ProjectDto, error) {
	return r.change(ctx, id, func(tx pgx.Tx) error {
		if err := lockUsers(ctx, tx, []string{managerID}); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE projects SET manager_id = $2 WHERE id = $1`, id, managerID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
            UPDATE project_members SET deleted_at = now()
            WHERE project_id = $1 AND user_id = $2 AND deleted_at IS NULL
        `, id, managerID)
		return err
	})
}

func (r *Repository) SetMembers(ctx context.Context, id string, memberIDs []string) (*dtos.ProjectDto, error) {
	if memberIDs == nil {
		memberIDs = []string{}
	}
	return r.change(ctx, id, func(tx pgx.Tx) error {
		if err := lockUsers(ctx, tx, memberIDs); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
            UPDATE project_members SET deleted_at = now()
            WHERE project_id = $1 AND deleted_at IS NULL AND NOT (user_id = ANY($2::uuid[]))
        `, id, memberIDs)
		if err != nil {
			return err
		}
		return addMembers(ctx, tx, id, memberIDs)
	})
}

func (r *Repository) DeleteProject(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `UPDATE projects SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *Repository) AddDocument(ctx context.Context, projectID string, d dtos.DocumentDto) (*dtos.ProjectDto, error) {
	return r.change(ctx, projectID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
            INSERT INTO project_documents (project_id, title, url, storage_key, file_name, content_type, size)
            VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7::bigint, 0))
        `, projectID, d.Title, d.Url, d.StorageKey, d.FileName, d.ContentType, d.Size)
		return err
	})
}

func (r *Repository) DeleteDocument(ctx context.Context, projectID, id string) (*dtos.ProjectDto, error) {
	return r.change(ctx, projectID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
            UPDATE project_documents SET deleted_at = now()
            WHERE id = $1 AND project_id = $2 AND deleted_at IS NULL
        `, id, projectID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return nil
	})
}

func (r *Repository) ListPeople(ctx context.Context) ([]dtos.PersonDto, error) {
	return r.people(ctx, `SELECT `+personJSON+` FROM users u WHERE u.deleted_at IS NULL ORDER BY lower(u.username)`)
}

func (r *Repository) FindPeople(ctx context.Context, ids []string) ([]dtos.PersonDto, error) {
	return r.people(ctx, `SELECT `+personJSON+` FROM users u WHERE u.deleted_at IS NULL AND u.id = ANY($1::uuid[]) ORDER BY lower(u.username)`, ids)
}

func (r *Repository) people(ctx context.Context, query string, args ...any) ([]dtos.PersonDto, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[dtos.PersonDto])
}

// Runs a change on a project that must exist, one at a time per project, and
// returns the project as it is afterwards.
func (r *Repository) change(ctx context.Context, id string, apply func(tx pgx.Tx) error) (*dtos.ProjectDto, error) {
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE projects SET updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return apply(tx)
	})
	if err != nil {
		return nil, err
	}
	return r.GetProject(ctx, id)
}

// Keeps the users from being deleted until the change is saved, and fails if
// one is already gone.
func lockUsers(ctx context.Context, tx pgx.Tx, ids []string) error {
	tag, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = ANY($1::uuid[]) AND deleted_at IS NULL ORDER BY id FOR SHARE`, ids)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != len(ids) {
		return pgx.ErrNoRows
	}
	return nil
}

func addMembers(ctx context.Context, tx pgx.Tx, projectID string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `
        INSERT INTO project_members (project_id, user_id)
        SELECT $1, unnest($2::uuid[])
        ON CONFLICT (project_id, user_id) WHERE deleted_at IS NULL DO NOTHING
    `, projectID, userIDs)
	return err
}
