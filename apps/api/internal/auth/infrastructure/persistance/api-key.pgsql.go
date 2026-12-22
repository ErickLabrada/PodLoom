package auth

import (
	"context"

	"github.com/jackc/pgx/v5"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
)

func (r *Repository) CreateApiKey(ctx context.Context, userID, hashedKey string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		// Locking the user makes simultaneous requests take turns, so only
		// the last key stays active.
		var id string
		err := tx.QueryRow(ctx, `SELECT id::text FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, userID).Scan(&id)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `UPDATE api_keys SET active = FALSE WHERE user_id = $1 AND active`, userID)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `INSERT INTO api_keys (user_id, hashed_key) VALUES ($1, $2)`, userID, hashedKey)
		return err
	})
}

// Reports whether the user had an active key.
func (r *Repository) DeactivateApiKey(ctx context.Context, userID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `UPDATE api_keys SET active = FALSE WHERE user_id = $1 AND active`, userID)
	return tag.RowsAffected() > 0, err
}

// Finds an active key and records that it was used.
func (r *Repository) UseApiKey(ctx context.Context, hashedKey string) (*dtos.ApiKeyDto, error) {
	var key dtos.ApiKeyDto
	err := r.db.QueryRow(ctx, `
        UPDATE api_keys k SET last_used_at = now()
        FROM users u
        WHERE k.hashed_key = $1 AND k.active AND u.id = k.user_id AND u.deleted_at IS NULL
        RETURNING k.id::text, u.id::text, u.username
    `, hashedKey).Scan(&key.ID, &key.UserID, &key.Username)
	if err != nil {
		return nil, err
	}
	return &key, nil
}
