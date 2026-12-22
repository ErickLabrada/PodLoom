package cards

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const personJSON = `json_build_object(
            'ID', u.id, 'Username', u.username, 'Names', u.names, 'LastNames', u.last_names,
            'ProfilePictureKey', COALESCE(u.profile_picture_key, '')
        )`

// Someone who left the project keeps their row, but is not shown as assigned.
const cardColumns = `
            c.id::text, c.project_id::text, c.public_id, c.column_name, c.title, c.description, c.category, c.type, c.priority,
            COALESCE(c.due_date::text, ''), COALESCE(c.estimate, 0), c.labels, c.created_at, c.updated_at,
            (SELECT ` + personJSON + ` FROM users u WHERE u.id = c.created_by),
            COALESCE((
                SELECT json_agg(` + personJSON + ` ORDER BY lower(u.username))
                FROM card_assignees ca JOIN users u ON u.id = ca.user_id
                WHERE ca.card_id = c.id AND ca.deleted_at IS NULL AND u.deleted_at IS NULL AND (
                    u.id = pr.manager_id OR EXISTS (
                        SELECT 1 FROM project_members pm WHERE pm.project_id = pr.id AND pm.user_id = u.id AND pm.deleted_at IS NULL
                    )
                )
            ), '[]'),
            (SELECT json_build_object('ID', b.id, 'PublicID', b.public_id, 'Title', b.title, 'Column', b.column_name)
                FROM cards b WHERE b.id = c.blocked_by AND b.deleted_at IS NULL),
            (SELECT count(*) FROM card_commits x WHERE x.card_id = c.id AND x.deleted_at IS NULL),
            (SELECT count(*) FROM card_comments x WHERE x.card_id = c.id AND x.deleted_at IS NULL),
            (SELECT count(*) FROM card_subtasks x WHERE x.card_id = c.id AND x.deleted_at IS NULL),
            (SELECT count(*) FROM card_subtasks x WHERE x.card_id = c.id AND x.deleted_at IS NULL AND x.done),
            COALESCE((SELECT ` + reviewState + fromReviews + ` ORDER BY rv.created_at DESC LIMIT 1), '')`

// An open review whose reviewer left the project no longer counts, so another
// one can be requested.
const fromReviews = `
                FROM reviews rv JOIN users u ON u.id = rv.reviewer_id
                WHERE rv.card_id = c.id AND rv.deleted_at IS NULL AND (rv.status = 'done' OR u.id = pr.manager_id OR EXISTS (
                    SELECT 1 FROM project_members pm WHERE pm.project_id = pr.id AND pm.user_id = u.id AND pm.deleted_at IS NULL AND u.deleted_at IS NULL
                ))`

const reviewState = `CASE WHEN rv.status = 'done' THEN rv.result ELSE rv.status END`

const detailColumns = `,
            COALESCE((
                SELECT json_agg(json_build_object('ID', x.id, 'Url', x.url, 'CreatedBy', ` + personJSON + `, 'CreatedAt', x.created_at) ORDER BY x.created_at, x.id)
                FROM card_commits x JOIN users u ON u.id = x.created_by WHERE x.card_id = c.id AND x.deleted_at IS NULL
            ), '[]'),
            COALESCE((
                SELECT json_agg(json_build_object('ID', x.id, 'Body', x.body, 'Author', ` + personJSON + `, 'CreatedAt', x.created_at) ORDER BY x.created_at, x.id)
                FROM card_comments x JOIN users u ON u.id = x.user_id WHERE x.card_id = c.id AND x.deleted_at IS NULL
            ), '[]'),
            COALESCE((
                SELECT json_agg(json_build_object('ID', x.id, 'Title', x.title, 'Done', x.done) ORDER BY x.created_at, x.id)
                FROM card_subtasks x WHERE x.card_id = c.id AND x.deleted_at IS NULL
            ), '[]'),
            COALESCE((
                SELECT json_agg(json_build_object(
                    'ID', x.id, 'Kind', x.kind, 'Title', x.title, 'Url', COALESCE(x.url, ''),
                    'StorageKey', COALESCE(x.storage_key, ''), 'FileName', COALESCE(x.file_name, ''),
                    'ContentType', COALESCE(x.content_type, ''), 'Size', COALESCE(x.size, 0)
                ) ORDER BY x.created_at, x.id)
                FROM card_documents x WHERE x.card_id = c.id AND x.deleted_at IS NULL
            ), '[]'),
            COALESCE((
                SELECT json_agg(json_build_object(
                    'Actor', ` + personJSON + `, 'Action', x.action, 'Field', x.field, 'From', x.from_value, 'To', x.to_value, 'CreatedAt', x.created_at
                ) ORDER BY x.id DESC)
                FROM (SELECT * FROM card_activity a WHERE a.card_id = c.id ORDER BY a.id DESC LIMIT 100) x JOIN users u ON u.id = x.user_id
            ), '[]'),
            COALESCE((
                SELECT json_agg(json_build_object(
                    'ID', rv.id, 'State', ` + reviewState + `, 'Reviewer', ` + personJSON + `, 'Feedback', rv.feedback, 'CreatedAt', rv.created_at
                ) ORDER BY rv.created_at DESC)` + fromReviews + `
            ), '[]')`

const fromCards = `
        FROM cards c JOIN projects pr ON pr.id = c.project_id AND pr.deleted_at IS NULL
        WHERE c.project_id = $1 AND c.deleted_at IS NULL`

func scanTargets(c *dtos.CardDto) []any {
	return []any{
		&c.ID, &c.ProjectID, &c.PublicID, &c.Column, &c.Title, &c.Description, &c.Category, &c.Type, &c.Priority,
		&c.DueDate, &c.Estimate, &c.Labels, &c.CreatedAt, &c.UpdatedAt,
		&c.CreatedBy, &c.Assignees, &c.BlockedBy,
		&c.CommitCount, &c.CommentCount, &c.SubtaskCount, &c.SubtasksDone, &c.ReviewState,
	}
}

func (r *Repository) ListCards(ctx context.Context, projectID string) ([]dtos.CardDto, error) {
	rows, err := r.db.Query(ctx, `SELECT `+cardColumns+fromCards+` ORDER BY c.position, c.created_at, c.id`, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dtos.CardDto, error) {
		var c dtos.CardDto
		err := row.Scan(scanTargets(&c)...)
		return c, err
	})
}

func (r *Repository) GetCard(ctx context.Context, projectID, id string) (*dtos.CardDto, error) {
	var c dtos.CardDto
	targets := append(scanTargets(&c), &c.Commits, &c.Comments, &c.Subtasks, &c.Documents, &c.Activity, &c.Reviews)
	if err := r.db.QueryRow(ctx, `SELECT `+cardColumns+detailColumns+fromCards+` AND c.id = $2`, projectID, id).Scan(targets...); err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) CreateCard(ctx context.Context, projectID, prefix string, fields dtos.CardFieldsDto, by dtos.ActivityDto) (*dtos.CardDto, error) {
	var id string
	err := r.locked(ctx, projectID, func(tx pgx.Tx) error {
		// Deleted cards count too, so their numbers are never used again.
		err := tx.QueryRow(ctx, `
            WITH next AS (
                SELECT COALESCE(max(public_number), 0) + 1 AS number FROM cards WHERE project_id = $1 AND public_prefix = $2
            )
            INSERT INTO cards (project_id, public_prefix, public_number, public_id, position, created_by, title, description, category, type, priority, due_date, estimate, labels, blocked_by)
            SELECT $1, $2::text, next.number, $2::text || '-' || next.number,
                (SELECT COALESCE(max(position), -1) + 1 FROM cards WHERE project_id = $1 AND column_name = 'backlog' AND deleted_at IS NULL),
                $3, $4, $5, $6, $7, $8, NULLIF($9::text, '')::date, NULLIF($10::double precision, 0), $11, NULLIF($12::text, '')::uuid
            FROM next
            RETURNING id::text
        `, projectID, prefix, by.Actor.ID, fields.Title, fields.Description, fields.Category, fields.Type, fields.Priority, fields.DueDate, fields.Estimate, labels(fields), fields.BlockedByID).Scan(&id)
		if err != nil {
			return err
		}
		if err := setAssignees(ctx, tx, id, fields.AssigneeIDs); err != nil {
			return err
		}
		return record(ctx, tx, id, by)
	})
	if err != nil {
		return nil, err
	}
	return r.GetCard(ctx, projectID, id)
}

func (r *Repository) UpdateCard(ctx context.Context, projectID, id string, fields dtos.CardFieldsDto, by []dtos.ActivityDto) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, by, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
            UPDATE cards SET title = $2, description = $3, category = $4, type = $5, priority = $6,
                due_date = NULLIF($7::text, '')::date, estimate = NULLIF($8::double precision, 0), labels = $9, blocked_by = NULLIF($10::text, '')::uuid
            WHERE id = $1
        `, id, fields.Title, fields.Description, fields.Category, fields.Type, fields.Priority, fields.DueDate, fields.Estimate, labels(fields), fields.BlockedByID)
		if err != nil {
			return err
		}
		return setAssignees(ctx, tx, id, fields.AssigneeIDs)
	})
}

func (r *Repository) MoveCard(ctx context.Context, projectID, id, column string, index int, by []dtos.ActivityDto) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, by, func(tx pgx.Tx) error {
		// Numbers the target column again, leaving a gap at index for the card.
		_, err := tx.Exec(ctx, `
            WITH others AS (
                SELECT id, row_number() OVER (ORDER BY position, created_at, id) - 1 AS place
                FROM cards WHERE project_id = $1 AND column_name = $3 AND deleted_at IS NULL AND id <> $2
            ), spot AS (
                SELECT LEAST($4::bigint, (SELECT count(*) FROM others)) AS place
            ), placed AS (
                SELECT o.id, CASE WHEN o.place >= s.place THEN o.place + 1 ELSE o.place END AS place FROM others o, spot s
                UNION ALL SELECT $2::uuid, s.place FROM spot s
            )
            UPDATE cards c SET position = p.place, column_name = $3 FROM placed p WHERE c.id = p.id
        `, projectID, id, column, index)
		return err
	})
}

func (r *Repository) DeleteCard(ctx context.Context, projectID, id string, by dtos.ActivityDto) error {
	return r.locked(ctx, projectID, func(tx pgx.Tx) error {
		if err := affected(ctx, tx, `UPDATE cards SET deleted_at = now(), updated_at = now() WHERE id = $1 AND project_id = $2 AND deleted_at IS NULL`, id, projectID); err != nil {
			return err
		}
		return record(ctx, tx, id, by)
	})
}

func (r *Repository) AddCommit(ctx context.Context, projectID, id, url string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, nil, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
            INSERT INTO card_commits (card_id, url, created_by) VALUES ($1, $2, $3)
            ON CONFLICT (card_id, url) WHERE deleted_at IS NULL DO NOTHING
        `, id, url, by.Actor.ID)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return record(ctx, tx, id, by)
	})
}

func (r *Repository) DeleteCommit(ctx context.Context, projectID, id, commitID string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, []dtos.ActivityDto{by}, func(tx pgx.Tx) error {
		return affected(ctx, tx, `UPDATE card_commits SET deleted_at = now() WHERE id = $1 AND card_id = $2 AND deleted_at IS NULL`, commitID, id)
	})
}

func (r *Repository) AddComment(ctx context.Context, projectID, id, userID, body string) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, nil, func(tx pgx.Tx) error {
		return affected(ctx, tx, `INSERT INTO card_comments (card_id, user_id, body) VALUES ($1, $2, $3)`, id, userID, body)
	})
}

func (r *Repository) DeleteComment(ctx context.Context, projectID, id, commentID string) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, nil, func(tx pgx.Tx) error {
		return affected(ctx, tx, `UPDATE card_comments SET deleted_at = now() WHERE id = $1 AND card_id = $2 AND deleted_at IS NULL`, commentID, id)
	})
}

func (r *Repository) AddSubtask(ctx context.Context, projectID, id, title string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, []dtos.ActivityDto{by}, func(tx pgx.Tx) error {
		return affected(ctx, tx, `INSERT INTO card_subtasks (card_id, title) VALUES ($1, $2)`, id, title)
	})
}

func (r *Repository) UpdateSubtask(ctx context.Context, projectID, id string, subtask dtos.SubtaskDto, by []dtos.ActivityDto) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, by, func(tx pgx.Tx) error {
		return affected(ctx, tx, `UPDATE card_subtasks SET title = $3, done = $4 WHERE id = $1 AND card_id = $2 AND deleted_at IS NULL`, subtask.ID, id, subtask.Title, subtask.Done)
	})
}

func (r *Repository) DeleteSubtask(ctx context.Context, projectID, id, subtaskID string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, []dtos.ActivityDto{by}, func(tx pgx.Tx) error {
		return affected(ctx, tx, `UPDATE card_subtasks SET deleted_at = now() WHERE id = $1 AND card_id = $2 AND deleted_at IS NULL`, subtaskID, id)
	})
}

func (r *Repository) AddDocument(ctx context.Context, projectID, id string, d dtos.DocumentDto, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, []dtos.ActivityDto{by}, func(tx pgx.Tx) error {
		return affected(ctx, tx, `
            INSERT INTO card_documents (card_id, kind, title, url, storage_key, file_name, content_type, size)
            VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), NULLIF($8::bigint, 0))
        `, id, d.Kind, d.Title, d.Url, d.StorageKey, d.FileName, d.ContentType, d.Size)
	})
}

func (r *Repository) DeleteDocument(ctx context.Context, projectID, id, documentID string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return r.change(ctx, projectID, id, []dtos.ActivityDto{by}, func(tx pgx.Tx) error {
		return affected(ctx, tx, `UPDATE card_documents SET deleted_at = now() WHERE id = $1 AND card_id = $2 AND deleted_at IS NULL`, documentID, id)
	})
}

// Runs a change with the project locked, so a board changes one step at a
// time and numbers and positions never clash.
func (r *Repository) locked(ctx context.Context, projectID string, apply func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := affected(ctx, tx, `SELECT 1 FROM projects WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, projectID); err != nil {
			return err
		}
		return apply(tx)
	})
}

func (r *Repository) change(ctx context.Context, projectID, id string, by []dtos.ActivityDto, apply func(tx pgx.Tx) error) (*dtos.CardDto, error) {
	err := r.locked(ctx, projectID, func(tx pgx.Tx) error {
		if err := affected(ctx, tx, `UPDATE cards SET updated_at = now() WHERE id = $1 AND project_id = $2 AND deleted_at IS NULL`, id, projectID); err != nil {
			return err
		}
		if err := apply(tx); err != nil {
			return err
		}
		return record(ctx, tx, id, by...)
	})
	if err != nil {
		return nil, err
	}
	return r.GetCard(ctx, projectID, id)
}

// Fails with pgx.ErrNoRows when the statement matches nothing.
func affected(ctx context.Context, tx pgx.Tx, query string, args ...any) error {
	tag, err := tx.Exec(ctx, query, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func record(ctx context.Context, tx pgx.Tx, cardID string, by ...dtos.ActivityDto) error {
	for _, a := range by {
		_, err := tx.Exec(ctx, `
            INSERT INTO card_activity (card_id, user_id, action, field, from_value, to_value) VALUES ($1, $2, $3, $4, $5, $6)
        `, cardID, a.Actor.ID, a.Action, a.Field, a.From, a.To)
		if err != nil {
			return err
		}
	}
	return nil
}

func setAssignees(ctx context.Context, tx pgx.Tx, cardID string, userIDs []string) error {
	if userIDs == nil {
		userIDs = []string{}
	}
	_, err := tx.Exec(ctx, `
        UPDATE card_assignees SET deleted_at = now()
        WHERE card_id = $1 AND deleted_at IS NULL AND NOT (user_id = ANY($2::uuid[]))
    `, cardID, userIDs)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
        INSERT INTO card_assignees (card_id, user_id) SELECT $1, unnest($2::uuid[])
        ON CONFLICT (card_id, user_id) WHERE deleted_at IS NULL DO NOTHING
    `, cardID, userIDs)
	return err
}

func labels(fields dtos.CardFieldsDto) []string {
	if fields.Labels == nil {
		return []string{}
	}
	return fields.Labels
}
