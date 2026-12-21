package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
)

const apiKeyPrefix = "key-"

// Returns the key itself; only its hash is stored, so it can't be shown again.
func (s *Service) GenerateApiKey(ctx context.Context, req input.GenerateApiKeyRequest) (string, error) {
	if err := s.checkPassword(ctx, req.UserID, req.Password); err != nil {
		return "", err
	}

	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	key := apiKeyPrefix + base64.RawURLEncoding.EncodeToString(b)

	err := s.repository.CreateApiKey(ctx, req.UserID, hashApiKey(key))
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidToken
	}
	if err != nil {
		return "", fmt.Errorf("storing api key: %w", err)
	}
	return key, nil
}

func (s *Service) DeleteApiKey(ctx context.Context, req input.DeleteApiKeyRequest) error {
	if err := s.checkPassword(ctx, req.UserID, req.Password); err != nil {
		return err
	}

	found, err := s.repository.DeactivateApiKey(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("deleting api key: %w", err)
	}
	if !found {
		return ErrNoApiKey
	}
	return nil
}

func (s *Service) checkPassword(ctx context.Context, userID, password string) error {
	user, err := s.repository.GetUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidToken
	}
	if err != nil {
		return fmt.Errorf("loading user: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return ErrWrongPassword
	}
	return nil
}

func (s *Service) ValidateApiKey(ctx context.Context, key string) (*dtos.TokenClaimsDto, error) {
	apiKey, err := s.repository.UseApiKey(ctx, hashApiKey(key))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidApiKey
	}
	if err != nil {
		return nil, fmt.Errorf("checking api key: %w", err)
	}

	return &dtos.TokenClaimsDto{
		UserID:   apiKey.UserID,
		Username: apiKey.Username,
		ID:       apiKey.ID,
		Type:     dtos.ApiKeyType,
	}, nil
}

// Keys are 256 random bits, so a fast hash is safe (unlike for passwords)
// and lets the key be looked up by its hash.
func hashApiKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
