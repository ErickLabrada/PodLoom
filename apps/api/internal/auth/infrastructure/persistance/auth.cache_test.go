package auth

import (
	"context"
	"testing"
	"time"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
)

type memoryCache struct{ entries map[string]string }

func (m *memoryCache) Set(_ context.Context, key, value string, _ time.Duration) error {
	m.entries[key] = value
	return nil
}
func (m *memoryCache) SetIfNotExists(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	if _, ok := m.entries[key]; ok {
		return false, nil
	}
	return true, m.Set(ctx, key, value, ttl)
}
func (m *memoryCache) Get(_ context.Context, key string) (string, error) { return m.entries[key], nil }
func (m *memoryCache) Exists(_ context.Context, key string) (bool, error) {
	_, ok := m.entries[key]
	return ok, nil
}
func (m *memoryCache) Delete(_ context.Context, keys ...string) error {
	for _, k := range keys {
		delete(m.entries, k)
	}
	return nil
}
func (m *memoryCache) Ping(context.Context) error { return nil }
func (m *memoryCache) Close() error               { return nil }

func TestDeleteRoleRemovesOnlyThatRole(t *testing.T) {
	ctx := context.Background()
	mem := &memoryCache{entries: map[string]string{}}
	c := NewCacheRepository(mem)
	for _, id := range []string{"r1", "r2"} {
		if err := c.SetRole(ctx, dtos.Role{ID: id, Name: id}); err != nil {
			t.Fatal(err)
		}
	}

	if err := c.DeleteRole(ctx, "r1"); err != nil {
		t.Fatal(err)
	}
	if _, ok := mem.entries["auth:role:r1"]; ok {
		t.Fatal("auth:role:r1 is still cached")
	}
	if _, ok := mem.entries["auth:role:r2"]; !ok {
		t.Fatal("auth:role:r2 was removed too")
	}
}
