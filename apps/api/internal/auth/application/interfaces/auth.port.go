package auth

import (
	"context"

	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/output"
)

type AuthInterface interface {
	Login(ctx context.Context, req input.LoginRequest) (*output.LoginResponse, error)
}
