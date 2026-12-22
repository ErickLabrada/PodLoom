package reviews

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto"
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

const reviewColumns = `
        SELECT rv.id::text, c.project_id::text, pr.title,
            json_build_object('ID', c.id, 'PublicID', c.public_id, 'Title', c.title, 'Column', c.column_name),
            (SELECT ` + personJSON + ` FROM users u WHERE u.id = rv.reviewer_id),
            (SELECT ` + personJSON + ` FROM users u WHERE u.id = rv.requested_by),
            rv.status, COALESCE(rv.result, ''), rv.feedback, rv.created_at, rv.completed_at,
            (SELECT count(*) FROM review_questions q WHERE q.review_id = rv.id),
            (SELECT count(*) FROM review_questions q WHERE q.review_id = rv.id AND q.answer <> '')`

const questionColumns = `,
            COALESCE((
                SELECT json_agg(json_build_object(
                    'ID', q.id, 'Section', q.section, 'Text', q.question, 'Answer', q.answer, 'Feedback', q.feedback
                ) ORDER BY q.section_position, q.section, q.position, q.id)
                FROM review_questions q WHERE q.review_id = rv.id
            ), '[]')`

const fromReviews = `
        FROM reviews rv
        JOIN cards c ON c.id = rv.card_id AND c.deleted_at IS NULL
        JOIN projects pr ON pr.id = c.project_id AND pr.deleted_at IS NULL
        WHERE rv.deleted_at IS NULL`

// Whoever leaves a project, or is deleted, loses their reviews there.
const reviewerInProject = ` (pr.manager_id = rv.reviewer_id OR EXISTS (
            SELECT 1 FROM project_members pm JOIN users u ON u.id = pm.user_id AND u.deleted_at IS NULL
            WHERE pm.project_id = pr.id AND pm.user_id = rv.reviewer_id AND pm.deleted_at IS NULL
        ))`

func scanTargets(r *dtos.ReviewDto) []any {
	return []any{
		&r.ID, &r.ProjectID, &r.ProjectTitle, &r.Card, &r.Reviewer, &r.RequestedBy,
		&r.Status, &r.Result, &r.Feedback, &r.CreatedAt, &r.CompletedAt, &r.QuestionCount, &r.AnsweredCount,
	}
}

func (r *Repository) OpenReviewCounts(ctx context.Context, userIDs []string) (map[string]int, error) {
	rows, err := r.db.Query(ctx, `SELECT rv.reviewer_id::text, count(*)`+fromReviews+` AND rv.status <> 'done' AND rv.reviewer_id = ANY($1::uuid[]) AND`+reviewerInProject+`
        GROUP BY rv.reviewer_id`, userIDs)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	var id string
	var count int
	_, err = pgx.ForEachRow(rows, []any{&id, &count}, func() error {
		counts[id] = count
		return nil
	})
	return counts, err
}

func (r *Repository) ListReviews(ctx context.Context, reviewerID string) ([]dtos.ReviewDto, error) {
	rows, err := r.db.Query(ctx, reviewColumns+fromReviews+` AND rv.reviewer_id = $1 AND`+reviewerInProject+`
        ORDER BY rv.status = 'done', rv.completed_at DESC, rv.created_at, rv.id
        LIMIT 200`, reviewerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dtos.ReviewDto, error) {
		var review dtos.ReviewDto
		err := row.Scan(scanTargets(&review)...)
		return review, err
	})
}

func (r *Repository) GetReview(ctx context.Context, id string) (*dtos.ReviewDto, error) {
	var review dtos.ReviewDto
	targets := append(scanTargets(&review), &review.Questions)
	if err := r.db.QueryRow(ctx, reviewColumns+questionColumns+fromReviews+` AND rv.id = $1`, id).Scan(targets...); err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *Repository) CreateReview(ctx context.Context, n dtos.NewReviewDto) (*dtos.ReviewDto, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := lockProject(ctx, tx, n.ProjectID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
            UPDATE reviews rv SET deleted_at = now()
            FROM cards c JOIN projects pr ON pr.id = c.project_id
            WHERE c.id = rv.card_id AND rv.card_id = $1 AND rv.status <> 'done' AND rv.deleted_at IS NULL AND NOT `+reviewerInProject, n.CardID)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
            INSERT INTO reviews (card_id, reviewer_id, requested_by)
            SELECT c.id, $3, $4 FROM cards c
            WHERE c.id = $2 AND c.project_id = $1 AND c.column_name = 'in_process' AND c.deleted_at IS NULL
            ON CONFLICT (card_id) WHERE status <> 'done' AND deleted_at IS NULL DO NOTHING
            RETURNING id::text
        `, n.ProjectID, n.CardID, n.ReviewerID, n.RequestedBy).Scan(&id)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
            INSERT INTO review_questions (review_id, section, section_position, question, position)
            SELECT $1, s.title, s.position, q.question, q.position
            FROM review_question_templates q JOIN review_section_templates s ON s.id = q.section_id
            WHERE q.deleted_at IS NULL AND s.deleted_at IS NULL
        `, id)
		if err != nil {
			return err
		}
		return record(ctx, tx, n.CardID, n.RequestedBy, "requested", "review", "", n.ReviewerUsername)
	})
	if err != nil {
		return nil, err
	}
	return r.GetReview(ctx, id)
}

func (r *Repository) AnswerQuestion(ctx context.Context, reviewID, id, answer, feedback string) (*dtos.ReviewDto, error) {
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := affected(ctx, tx, `UPDATE reviews SET status = 'in_progress' WHERE id = $1 AND status <> 'done' AND deleted_at IS NULL`, reviewID); err != nil {
			return err
		}
		return affected(ctx, tx, `UPDATE review_questions SET answer = $3, feedback = $4 WHERE id = $2 AND review_id = $1`, reviewID, id, answer, feedback)
	})
	if err != nil {
		return nil, err
	}
	return r.GetReview(ctx, reviewID)
}

func (r *Repository) FinishReview(ctx context.Context, review dtos.ReviewDto, passed bool, feedback string) (*dtos.ReviewDto, error) {
	result := dtos.ResultFailed
	if passed {
		result = dtos.ResultPassed
	}
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := lockProject(ctx, tx, review.ProjectID); err != nil {
			return err
		}
		// Waits for an answer being saved, so the next statement sees it.
		if err := affected(ctx, tx, `SELECT 1 FROM reviews WHERE id = $1 AND status <> 'done' AND deleted_at IS NULL FOR UPDATE`, review.ID); err != nil {
			return err
		}
		err := affected(ctx, tx, `
            UPDATE reviews SET status = 'done', result = $2, feedback = $3, completed_at = now()
            WHERE id = $1
                AND NOT EXISTS (SELECT 1 FROM review_questions q WHERE q.review_id = $1 AND q.answer = '')
                AND $4 <> EXISTS (SELECT 1 FROM review_questions q WHERE q.review_id = $1 AND q.answer = 'not_comply')
        `, review.ID, result, feedback, passed)
		if err != nil {
			return err
		}
		if err := record(ctx, tx, review.Card.ID, review.Reviewer.ID, result, "review", "", ""); err != nil {
			return err
		}
		if !passed {
			return nil
		}
		return moveToDone(ctx, tx, review)
	})
	if err != nil {
		return nil, err
	}
	return r.GetReview(ctx, review.ID)
}

// Last in Done. A card someone put back in Backlog meanwhile moves too.
func moveToDone(ctx context.Context, tx pgx.Tx, review dtos.ReviewDto) error {
	var from string
	err := tx.QueryRow(ctx, `SELECT column_name FROM cards WHERE id = $1 AND deleted_at IS NULL`, review.Card.ID).Scan(&from)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
        UPDATE cards SET column_name = 'done', updated_at = now(),
            position = (SELECT COALESCE(max(position), -1) + 1 FROM cards WHERE project_id = $2 AND column_name = 'done' AND deleted_at IS NULL)
        WHERE id = $1
    `, review.Card.ID, review.ProjectID)
	if err != nil {
		return err
	}
	return record(ctx, tx, review.Card.ID, review.Reviewer.ID, "moved", "", from, "done")
}

// The same lock the cards module takes to change a board.
func lockProject(ctx context.Context, tx pgx.Tx, id string) error {
	return affected(ctx, tx, `SELECT 1 FROM projects WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id)
}

// Fails with pgx.ErrNoRows when the statement matches nothing.
func affected(ctx context.Context, tx pgx.Tx, query string, args ...any) error {
	tag, err := tx.Exec(ctx, query, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func record(ctx context.Context, tx pgx.Tx, cardID, userID, action, field, from, to string) error {
	_, err := tx.Exec(ctx, `
        INSERT INTO card_activity (card_id, user_id, action, field, from_value, to_value) VALUES ($1, $2, $3, $4, $5, $6)
    `, cardID, userID, action, field, from, to)
	return err
}
