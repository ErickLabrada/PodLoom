package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/mappers"
	commonInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
)

type Service struct {
	repository      interfaces.AuthRepository
	cache           interfaces.CacheRepository
	storage         commonInterfaces.StorageRepository
	permissionGrace time.Duration
	jwtSecret       string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
	now             func() time.Time
}

func NewService(jwtSecret string, accessTokenTTL time.Duration, refreshTokenTTL time.Duration, permissionGrace time.Duration, repository interfaces.AuthRepository, cache interfaces.CacheRepository, storage commonInterfaces.StorageRepository) interfaces.AuthInterface {
	return &Service{
		repository:      repository,
		cache:           cache,
		storage:         storage,
		jwtSecret:       jwtSecret,
		accessTokenTTL:  accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
		permissionGrace: permissionGrace,
		now:             time.Now,
	}
}

// Subject is the user's UUID.
type tokenClaims struct {
	Type     string `json:"typ"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func (s *Service) Login(ctx context.Context, req input.LoginRequest) (*dtos.AuthTokensDto, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.repository.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		fmt.Println("Error fetching user", err)
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := s.cacheUserAccess(ctx, user); err != nil {
		return nil, err
	}

	return s.issueTokens(ctx, user)
}

func (s *Service) Refresh(ctx context.Context, req input.RefreshRequest) (*dtos.AuthTokensDto, error) {
	claims, err := s.parseToken(req.RefreshToken, dtos.RefreshTokenType)
	if err != nil {
		return nil, err
	}

	// Revoking is atomic, so a refresh token can only be used once even if
	// two requests race with it.
	revoked, err := s.cache.RevokeToken(ctx, claims.ID, s.remaining(claims.ExpiresAt))
	if err != nil {
		return nil, fmt.Errorf("revoking refresh token: %w", err)
	}
	if !revoked {
		return nil, ErrTokenRevoked
	}

	user, err := s.repository.GetUser(ctx, claims.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		fmt.Println("Error fetching user", err)
		return nil, err
	}

	if err := s.cacheUserAccess(ctx, user); err != nil {
		return nil, err
	}

	return s.issueTokens(ctx, user)
}

func (s *Service) Logout(ctx context.Context, access dtos.TokenClaimsDto, req input.LogoutRequest) error {
	_, err := s.cache.RevokeToken(ctx, access.ID, s.remaining(access.ExpiresAt))
	if err != nil {
		return fmt.Errorf("revoking access token: %w", err)
	}

	err = s.cache.DeleteUserAccess(ctx, access.UserID)
	if err != nil {
		return fmt.Errorf("removing user access: %w", err)
	}

	if req.RefreshToken == "" {
		return nil
	}
	refresh, err := s.parseToken(req.RefreshToken, dtos.RefreshTokenType)
	if err != nil || refresh.UserID != access.UserID {
		return nil
	}

	_, err = s.cache.RevokeToken(ctx, refresh.ID, s.remaining(refresh.ExpiresAt))
	if err != nil {
		return fmt.Errorf("revoking refresh token: %w", err)
	}
	return nil
}

func (s *Service) ValidateAccessToken(ctx context.Context, token string) (*dtos.TokenClaimsDto, error) {
	claims, err := s.parseToken(token, dtos.AccessTokenType)
	if err != nil {
		return nil, err
	}

	revoked, err := s.cache.IsTokenRevoked(ctx, claims.ID)
	if err != nil {
		return nil, fmt.Errorf("checking revoked tokens: %w", err)
	}
	if revoked {
		return nil, ErrTokenRevoked
	}
	return claims, nil
}

func (s *Service) HasPermissions(ctx context.Context, userID string, permissions ...string) (bool, error) {
	access, err := s.userAccess(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	granted := map[string]bool{}
	now := s.now()
	for _, p := range access.Permissions {
		if p.ExpiresAt.After(now) {
			granted[p.Name] = true
		}
	}

	for _, roleID := range access.Roles {
		role, err := s.role(ctx, roleID)
		// Deleted after the user's access was cached: it grants nothing.
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return false, err
		}
		for _, p := range role.Permissions {
			granted[p.Name] = true
		}
	}

	for _, p := range permissions {
		if !granted[p] {
			return false, nil
		}
	}
	return true, nil
}

// Read from the cached access, so clearing that cache (as the users module
// does after a password change) applies the new flag on the next request.
func (s *Service) MustChangePassword(ctx context.Context, userID string) (bool, error) {
	access, err := s.userAccess(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return access.MustChangePassword, nil
}

// The user's access is cached a little longer than an access token lives;
// if it is gone while a token is still valid (another device logged out,
// cache restarted) it is loaded again.
func (s *Service) userAccess(ctx context.Context, userID string) (*dtos.UserAccessDto, error) {
	access, found, err := s.cache.GetUserAccess(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("reading user access: %w", err)
	}
	if found {
		return access, nil
	}

	user, err := s.repository.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.cacheUserAccess(ctx, user); err != nil {
		return nil, err
	}

	loaded := mappers.ToUserAccess(user)
	return &loaded, nil
}

func (s *Service) cacheUserAccess(ctx context.Context, user *dtos.UserDto) error {
	err := s.cache.SetUserAccess(ctx, mappers.ToUserAccess(user), s.accessTokenTTL+s.permissionGrace)
	if err != nil {
		return fmt.Errorf("caching user access: %w", err)
	}
	return nil
}

func (s *Service) role(ctx context.Context, id string) (*dtos.Role, error) {
	role, found, err := s.cache.GetRole(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("reading role: %w", err)
	}
	if found {
		return role, nil
	}

	role, err = s.repository.GetRole(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("loading role: %w", err)
	}
	if err := s.cache.SetRole(ctx, *role); err != nil {
		return nil, fmt.Errorf("caching role: %w", err)
	}
	return role, nil
}

func (s *Service) issueTokens(ctx context.Context, user *dtos.UserDto) (*dtos.AuthTokensDto, error) {
	permissions, err := s.effectivePermissions(ctx, user)
	if err != nil {
		return nil, err
	}

	accessToken, _, err := s.generateToken(user, dtos.AccessTokenType, s.accessTokenTTL)
	if err != nil {
		fmt.Println("Error generating AccessToken", err)
		return nil, err
	}

	refreshToken, refreshExpiresAt, err := s.generateToken(user, dtos.RefreshTokenType, s.refreshTokenTTL)
	if err != nil {
		fmt.Println("Error generating RefreshToken", err)
		return nil, err
	}

	return &dtos.AuthTokensDto{
		UserID:             user.ID,
		Username:           user.Username,
		Roles:              roleNames(user.Roles),
		Permissions:        permissions,
		ProfilePictureUrl:  s.storage.URL(user.ProfilePictureKey),
		MustChangePassword: user.MustChangePassword,
		AccessToken:        accessToken,
		RefreshToken:       refreshToken,
		RefreshExpiresAt:   refreshExpiresAt,
	}, nil
}

func (s *Service) generateToken(user *dtos.UserDto, tokenType string, duration time.Duration) (string, time.Time, error) {
	jti, err := newTokenID()
	if err != nil {
		return "", time.Time{}, err
	}

	now := s.now()
	expiresAt := now.Add(duration)
	claims := tokenClaims{
		Type:     tokenType,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

func (s *Service) parseToken(token string, tokenType string) (*dtos.TokenClaimsDto, error) {
	var claims tokenClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return []byte(s.jwtSecret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if claims.Type != tokenType || claims.ID == "" || claims.Subject == "" {
		return nil, ErrInvalidToken
	}

	return &dtos.TokenClaimsDto{
		UserID:    claims.Subject,
		Username:  claims.Username,
		ID:        claims.ID,
		Type:      claims.Type,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}

func (s *Service) remaining(expiresAt time.Time) time.Duration {
	return expiresAt.Sub(s.now())
}

func newTokenID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func roleNames(roles []dtos.Role) []string {
	names := make([]string, len(roles))
	for i, role := range roles {
		names[i] = role.Name
	}
	return names
}

// Names of every permission the user holds now, from roles and unexpired
// personal grants, sorted.
func (s *Service) effectivePermissions(ctx context.Context, user *dtos.UserDto) ([]string, error) {
	granted := map[string]bool{}
	now := s.now()
	for _, p := range user.Permissions {
		if p.ExpiresAt.After(now) {
			granted[p.Name] = true
		}
	}
	for _, r := range user.Roles {
		role, err := s.role(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		for _, p := range role.Permissions {
			granted[p.Name] = true
		}
	}

	names := make([]string, 0, len(granted))
	for name := range granted {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}
