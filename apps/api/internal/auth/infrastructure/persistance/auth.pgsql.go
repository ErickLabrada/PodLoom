package auth

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) GetUser(ctx context.Context, username string) (*dtos.UserDto, error) {
	var u dtos.UserDto

	err := r.db.QueryRow(ctx, `
        SELECT username, password FROM users WHERE username=$1
    `, username).Scan(&u.Username, &u.Password)

	if err != nil {
		return nil, err
	}

	return &u, nil
}
