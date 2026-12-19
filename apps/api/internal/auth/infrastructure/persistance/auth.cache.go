package auth

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	commonInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
)

const (
	keyPrefix          = "auth:"
	revokedTokenPrefix = keyPrefix + "blacklist:"
	userAccessPrefix   = keyPrefix + "user:"
	rolePrefix         = keyPrefix + "role:"
)

type CacheRepository struct {
	cache commonInterfaces.CacheRepository
}

func NewCacheRepository(cache commonInterfaces.CacheRepository) *CacheRepository {
	return &CacheRepository{
		cache: cache,
	}
}

// The entry's TTL is the token's remaining lifetime, so the cache deletes it
// once the token has expired anyway.
func (c *CacheRepository) RevokeToken(ctx context.Context, jti string, ttl time.Duration) (bool, error) {
	if ttl <= 0 {
		return true, nil
	}
	return c.cache.SetIfNotExists(ctx, revokedTokenPrefix+jti, "1", ttl)
}

func (c *CacheRepository) IsTokenRevoked(ctx context.Context, jti string) (bool, error) {
	return c.cache.Exists(ctx, revokedTokenPrefix+jti)
}

func (c *CacheRepository) SetUserAccess(ctx context.Context, access dtos.UserAccessDto, ttl time.Duration) error {
	return c.setJSON(ctx, userAccessPrefix+access.UserID, access, ttl)
}

func (c *CacheRepository) GetUserAccess(ctx context.Context, userID string) (*dtos.UserAccessDto, bool, error) {
	var access dtos.UserAccessDto
	found, err := c.getJSON(ctx, userAccessPrefix+userID, &access)
	if !found || err != nil {
		return nil, false, err
	}
	return &access, true, nil
}

func (c *CacheRepository) DeleteUserAccess(ctx context.Context, userID string) error {
	return c.cache.Delete(ctx, userAccessPrefix+userID)
}

func (c *CacheRepository) SetRole(ctx context.Context, role dtos.Role) error {
	return c.setJSON(ctx, rolePrefix+role.ID, role, 0)
}

func (c *CacheRepository) GetRole(ctx context.Context, id string) (*dtos.Role, bool, error) {
	var role dtos.Role
	found, err := c.getJSON(ctx, rolePrefix+id, &role)
	if !found || err != nil {
		return nil, false, err
	}
	return &role, true, nil
}

func (c *CacheRepository) DeleteRole(ctx context.Context, id string) error {
	return c.cache.Delete(ctx, rolePrefix+id)
}

func (c *CacheRepository) setJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.cache.Set(ctx, key, string(data), ttl)
}

func (c *CacheRepository) getJSON(ctx context.Context, key string, value any) (bool, error) {
	data, err := c.cache.Get(ctx, key)
	if errors.Is(err, commonInterfaces.ErrCacheMiss) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal([]byte(data), value)
}
