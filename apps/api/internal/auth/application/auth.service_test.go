package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/persistance"
	commonInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
)

const (
	testAccessTTL  = 15 * time.Minute
	testRefreshTTL = 7 * 24 * time.Hour
	testGrace      = time.Minute
)

const (
	aliceID    = "6f1c2e4a-1b2c-4d5e-8f90-a1b2c3d4e5f6"
	devID      = "0a1b2c3d-0000-4000-8000-000000000001"
	reviewerID = "0a1b2c3d-0000-4000-8000-000000000002"
	userKey    = "auth:user:" + aliceID
)

type fakeRepo struct {
	now          func() time.Time
	users        map[string]*dtos.UserDto
	roles        map[string][]string
	getUserCalls int
	getRoleCalls int
	deletedRoles map[string]bool
	apiKeys      map[string]string // active hash by user id
	apiKeyErr    error
}

func (f *fakeRepo) CreateApiKey(_ context.Context, userID, hashedKey string) error {
	if _, ok := f.users[userID]; !ok {
		return pgx.ErrNoRows
	}
	if f.apiKeys == nil {
		f.apiKeys = map[string]string{}
	}
	f.apiKeys[userID] = hashedKey
	return nil
}

func (f *fakeRepo) DeactivateApiKey(_ context.Context, userID string) (bool, error) {
	_, ok := f.apiKeys[userID]
	delete(f.apiKeys, userID)
	return ok, nil
}

func (f *fakeRepo) UseApiKey(_ context.Context, hashedKey string) (*dtos.ApiKeyDto, error) {
	if f.apiKeyErr != nil {
		return nil, f.apiKeyErr
	}
	for userID, hash := range f.apiKeys {
		if hash == hashedKey {
			return &dtos.ApiKeyDto{ID: "key-id", UserID: userID, Username: f.users[userID].Username}, nil
		}
	}
	return nil, pgx.ErrNoRows
}

func (f *fakeRepo) GetUserByEmail(ctx context.Context, email string) (*dtos.UserDto, error) {
	for id, u := range f.users {
		if u.Email == email {
			return f.GetUser(ctx, id)
		}
	}
	return nil, pgx.ErrNoRows
}

func (f *fakeRepo) GetUser(_ context.Context, id string) (*dtos.UserDto, error) {
	f.getUserCalls++
	u, ok := f.users[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	cp := *u
	cp.Permissions = nil
	for _, p := range u.Permissions {
		if p.ExpiresAt.After(f.now()) {
			cp.Permissions = append(cp.Permissions, p)
		}
	}
	return &cp, nil
}

func (f *fakeRepo) GetRole(_ context.Context, id string) (*dtos.Role, error) {
	f.getRoleCalls++
	if f.deletedRoles[id] {
		return nil, pgx.ErrNoRows
	}
	role := &dtos.Role{ID: id}
	for _, p := range f.roles[id] {
		role.Permissions = append(role.Permissions, dtos.Permission{Name: p})
	}
	return role, nil
}

type fakeCache struct {
	mu      sync.Mutex
	now     func() time.Time
	entries map[string]fakeEntry
}

type fakeEntry struct {
	value     string
	expiresAt time.Time
	ttl       time.Duration
}

func newFakeCache(now func() time.Time) *fakeCache {
	return &fakeCache{now: now, entries: map[string]fakeEntry{}}
}

func (c *fakeCache) live(key string) (fakeEntry, bool) {
	e, ok := c.entries[key]
	if ok && !e.expiresAt.IsZero() && !c.now().Before(e.expiresAt) {
		delete(c.entries, key)
		return fakeEntry{}, false
	}
	return e, ok
}

func (c *fakeCache) Set(_ context.Context, key, value string, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := fakeEntry{value: value, ttl: ttl}
	if ttl > 0 {
		e.expiresAt = c.now().Add(ttl)
	}
	c.entries[key] = e
	return nil
}

func (c *fakeCache) SetIfNotExists(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	c.mu.Lock()
	_, exists := c.live(key)
	c.mu.Unlock()
	if exists {
		return false, nil
	}
	return true, c.Set(ctx, key, value, ttl)
}

func (c *fakeCache) Get(_ context.Context, key string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.live(key)
	if !ok {
		return "", commonInterfaces.ErrCacheMiss
	}
	return e.value, nil
}

func (c *fakeCache) Exists(_ context.Context, key string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.live(key)
	return ok, nil
}

func (c *fakeCache) Delete(_ context.Context, keys ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, k := range keys {
		delete(c.entries, k)
	}
	return nil
}

func (c *fakeCache) Ping(context.Context) error { return nil }
func (c *fakeCache) Close() error               { return nil }

func (c *fakeCache) has(key string) bool {
	ok, _ := c.Exists(context.Background(), key)
	return ok
}

type fixture struct {
	svc   *Service
	repo  *fakeRepo
	cache *fakeCache
	clock *time.Time
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	clock := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	now := func() time.Time { return clock }
	c := newFakeCache(now)
	repo := &fakeRepo{
		now: now,
		users: map[string]*dtos.UserDto{
			aliceID: {
				ID:        aliceID,
				Username:  "alice",
				Email:     "alice@podloom.com",
				Names:     "Alice",
				LastNames: "Liddell",
				Password:  string(hash),
				Roles:     []dtos.Role{{ID: devID, Name: "Dev"}, {ID: reviewerID, Name: "Reviewer"}},
				Permissions: []dtos.Permission{
					{Name: "board:admin", ExpiresAt: clock.Add(5 * time.Minute)},
					{Name: "old:grant", ExpiresAt: clock.Add(-time.Minute)},
				},
			},
		},
		roles: map[string][]string{
			devID:      {"project:read", "task:write"},
			reviewerID: {"project:read", "review:approve"},
		},
	}
	svc := NewService("test-secret", testAccessTTL, testRefreshTTL, testGrace, repo, repository.NewCacheRepository(c), fakeStorage{}).(*Service)
	svc.now = now
	return fixture{svc: svc, repo: repo, cache: c, clock: &clock}
}

func (f fixture) login(t *testing.T) *dtos.AuthTokensDto {
	t.Helper()
	tokens, err := f.svc.Login(context.Background(), input.LoginRequest{Email: "alice@podloom.com", Password: "secret"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	return tokens
}

func (f fixture) advance(d time.Duration) {
	*f.clock = f.clock.Add(d)
}

func (f fixture) userAccess(t *testing.T) dtos.UserAccessDto {
	t.Helper()
	e, ok := f.cache.entries[userKey]
	if !ok {
		t.Fatal(userKey + " is not cached")
	}
	var access dtos.UserAccessDto
	if err := json.Unmarshal([]byte(e.value), &access); err != nil {
		t.Fatalf("cached user access is not JSON: %v", err)
	}
	return access
}

func (f fixture) allowed(t *testing.T, permissions ...string) bool {
	t.Helper()
	ok, err := f.svc.HasPermissions(context.Background(), aliceID, permissions...)
	if err != nil {
		t.Fatalf("HasPermissions(%v): %v", permissions, err)
	}
	return ok
}

// Tokens

func TestLoginIssuesBothTokens(t *testing.T) {
	f := newFixture(t)
	tokens := f.login(t)

	if tokens.AccessToken == "" || tokens.RefreshToken == "" || tokens.AccessToken == tokens.RefreshToken {
		t.Fatalf("expected two distinct tokens, got %+v", tokens)
	}
	if want := f.clock.Add(testRefreshTTL); !tokens.RefreshExpiresAt.Equal(want) {
		t.Fatalf("refresh expiry = %v, want %v", tokens.RefreshExpiresAt, want)
	}

	claims, err := f.svc.ValidateAccessToken(context.Background(), tokens.AccessToken)
	if err != nil {
		t.Fatalf("validate access: %v", err)
	}
	if claims.UserID != aliceID || claims.Username != "alice" || claims.Type != dtos.AccessTokenType {
		t.Fatalf("unexpected claims %+v", claims)
	}
	if tokens.UserID != aliceID || tokens.Username != "alice" {
		t.Fatalf("tokens identify %q/%q, want %s/alice", tokens.UserID, tokens.Username, aliceID)
	}
}

func TestLoginEmailIsCaseInsensitive(t *testing.T) {
	f := newFixture(t)

	tokens, err := f.svc.Login(context.Background(), input.LoginRequest{Email: "  Alice@PodLoom.com ", Password: "secret"})
	if err != nil {
		t.Fatalf("login with mixed-case email: %v", err)
	}
	if tokens.UserID != aliceID {
		t.Fatalf("logged in as %q, want %s", tokens.UserID, aliceID)
	}
}

func TestLoginRejectsBadCredentials(t *testing.T) {
	f := newFixture(t)
	for _, req := range []input.LoginRequest{
		{Email: "alice@podloom.com", Password: "wrong"},
		{Email: "nobody@podloom.com", Password: "secret"},
		{Email: "", Password: ""},
	} {
		if _, err := f.svc.Login(context.Background(), req); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("login %q: err = %v, want ErrInvalidCredentials", req.Email, err)
		}
	}
}

func TestRefreshRotatesAndRejectsReuse(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	first := f.login(t)

	second, err := f.svc.Refresh(ctx, input.RefreshRequest{RefreshToken: first.RefreshToken})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if second.RefreshToken == first.RefreshToken || second.AccessToken == first.AccessToken {
		t.Fatal("refresh must issue new tokens")
	}

	if _, err := f.svc.Refresh(ctx, input.RefreshRequest{RefreshToken: first.RefreshToken}); !errors.Is(err, ErrTokenRevoked) {
		t.Fatalf("reused refresh token: err = %v, want ErrTokenRevoked", err)
	}
	if _, err := f.svc.Refresh(ctx, input.RefreshRequest{RefreshToken: second.RefreshToken}); err != nil {
		t.Fatalf("new refresh token should work: %v", err)
	}
}

func TestRefreshRejectsDeletedUser(t *testing.T) {
	f := newFixture(t)
	tokens := f.login(t)
	delete(f.repo.users, aliceID)

	if _, err := f.svc.Refresh(context.Background(), input.RefreshRequest{RefreshToken: tokens.RefreshToken}); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("refresh for deleted user: err = %v, want ErrInvalidToken", err)
	}
}

func TestWrongTokenTypeIsRejected(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	tokens := f.login(t)

	if _, err := f.svc.Refresh(ctx, input.RefreshRequest{RefreshToken: tokens.AccessToken}); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("access token used as refresh: err = %v, want ErrInvalidToken", err)
	}
	if _, err := f.svc.ValidateAccessToken(ctx, tokens.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("refresh token used as access: err = %v, want ErrInvalidToken", err)
	}
}

func TestLogoutBlacklistsUntilExpiry(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	tokens := f.login(t)

	claims, err := f.svc.ValidateAccessToken(ctx, tokens.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Logout(ctx, *claims, input.LogoutRequest{RefreshToken: tokens.RefreshToken}); err != nil {
		t.Fatalf("logout: %v", err)
	}

	if _, err := f.svc.ValidateAccessToken(ctx, tokens.AccessToken); !errors.Is(err, ErrTokenRevoked) {
		t.Fatalf("access after logout: err = %v, want ErrTokenRevoked", err)
	}
	if _, err := f.svc.Refresh(ctx, input.RefreshRequest{RefreshToken: tokens.RefreshToken}); !errors.Is(err, ErrTokenRevoked) {
		t.Fatalf("refresh after logout: err = %v, want ErrTokenRevoked", err)
	}

	entry := f.cache.entries["auth:blacklist:"+claims.ID]
	if entry.ttl != testAccessTTL {
		t.Fatalf("blacklist ttl = %v, want %v", entry.ttl, testAccessTTL)
	}

	f.advance(testAccessTTL + time.Second)
	if f.cache.has("auth:blacklist:" + claims.ID) {
		t.Fatal("blacklist entry should expire with the token")
	}
	if _, err := f.svc.ValidateAccessToken(ctx, tokens.AccessToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired access token: err = %v, want ErrInvalidToken", err)
	}
}

// User access cache

func TestLoginCachesUserAccess(t *testing.T) {
	f := newFixture(t)
	f.login(t)

	e := f.cache.entries[userKey]
	if want := testAccessTTL + testGrace; e.ttl != want {
		t.Fatalf("user access ttl = %v, want %v", e.ttl, want)
	}

	access := f.userAccess(t)
	if len(access.Roles) != 2 || access.Roles[0] != devID || access.Roles[1] != reviewerID {
		t.Fatalf("cached role ids = %v, want [%s %s]", access.Roles, devID, reviewerID)
	}
	if len(access.Permissions) != 1 || access.Permissions[0].Name != "board:admin" {
		t.Fatalf("cached personal permissions = %+v, want only the unexpired board:admin", access.Permissions)
	}
	if want := f.clock.Add(5 * time.Minute); !access.Permissions[0].ExpiresAt.Equal(want) {
		t.Fatalf("board:admin expires at %v, want %v", access.Permissions[0].ExpiresAt, want)
	}
}

func TestUserAccessCacheOutlivesAccessTokenSlightly(t *testing.T) {
	f := newFixture(t)
	f.login(t)

	f.advance(testAccessTTL + testGrace/2)
	if !f.cache.has(userKey) {
		t.Fatal("user access should still be cached right after the access token expires")
	}
	f.advance(testGrace)
	if f.cache.has(userKey) {
		t.Fatal("user access should be gone once the grace period has passed")
	}
}

func TestRefreshReloadsUserAccess(t *testing.T) {
	f := newFixture(t)
	tokens := f.login(t)

	f.repo.users[aliceID].Roles = []dtos.Role{{ID: devID, Name: "Dev"}}
	if _, err := f.svc.Refresh(context.Background(), input.RefreshRequest{RefreshToken: tokens.RefreshToken}); err != nil {
		t.Fatalf("refresh: %v", err)
	}

	access := f.userAccess(t)
	if len(access.Roles) != 1 || access.Roles[0] != devID {
		t.Fatalf("role ids after refresh = %v, want [%s]", access.Roles, devID)
	}
	if e := f.cache.entries[userKey]; e.ttl != testAccessTTL+testGrace {
		t.Fatalf("user access ttl after refresh = %v", e.ttl)
	}
}

func TestLogoutRemovesUserAccess(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	tokens := f.login(t)
	claims, err := f.svc.ValidateAccessToken(ctx, tokens.AccessToken)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.svc.Logout(ctx, *claims, input.LogoutRequest{}); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if f.cache.has(userKey) {
		t.Fatal("logout must remove the user's cached access")
	}
}

// Permissions

func TestRolesGrantTheUnionOfTheirPermissions(t *testing.T) {
	f := newFixture(t)
	f.login(t)

	for _, p := range []string{"project:read", "task:write", "review:approve"} {
		if !f.allowed(t, p) {
			t.Errorf("%s should be granted through alice's roles", p)
		}
	}
	if f.allowed(t, "project:delete") {
		t.Error("project:delete is not granted by any role")
	}
}

func TestAllRequestedPermissionsAreRequired(t *testing.T) {
	f := newFixture(t)
	f.login(t)

	if !f.allowed(t, "project:read", "task:write") {
		t.Error("both permissions are granted")
	}
	if f.allowed(t, "project:read", "project:delete") {
		t.Error("one of the permissions is missing, so access must be denied")
	}
}

func TestPersonalPermissionExpiresWhileCached(t *testing.T) {
	f := newFixture(t)
	f.login(t)

	if !f.allowed(t, "board:admin") {
		t.Fatal("board:admin is granted personally for 5 minutes")
	}
	f.advance(5*time.Minute + time.Second)
	if !f.cache.has(userKey) {
		t.Fatal("user access should still be cached")
	}
	if f.allowed(t, "board:admin") {
		t.Fatal("board:admin expired and must be denied even though it is cached")
	}
}

func TestExpiredPersonalPermissionIsNotGranted(t *testing.T) {
	f := newFixture(t)
	f.login(t)

	if f.allowed(t, "old:grant") {
		t.Fatal("old:grant had already expired")
	}
}

func TestRolePermissionsAreCachedWithoutExpiry(t *testing.T) {
	f := newFixture(t)
	f.login(t)

	f.allowed(t, "project:read")
	calls := f.repo.getRoleCalls
	if calls == 0 {
		t.Fatal("role permissions should be read from the repository on a cache miss")
	}

	e, ok := f.cache.entries["auth:role:"+devID]
	if !ok {
		t.Fatal("the Dev role should be cached by id")
	}
	if e.ttl != 0 {
		t.Fatalf("role cache ttl = %v, want no expiry", e.ttl)
	}

	f.allowed(t, "task:write")
	f.allowed(t, "review:approve")
	if f.repo.getRoleCalls != calls {
		t.Fatalf("cached roles hit the repository again (%d calls, want %d)", f.repo.getRoleCalls, calls)
	}
}

func TestPermissionCheckReloadsUserAccessOnCacheMiss(t *testing.T) {
	f := newFixture(t)
	f.login(t)
	f.cache.Delete(context.Background(), userKey)
	calls := f.repo.getUserCalls

	if !f.allowed(t, "project:read") {
		t.Fatal("a valid user must not be denied because the cache was empty")
	}
	if f.repo.getUserCalls != calls+1 {
		t.Fatalf("expected one repository read on cache miss, got %d", f.repo.getUserCalls-calls)
	}
	if !f.cache.has(userKey) {
		t.Fatal("user access should be cached again after the reload")
	}

	f.allowed(t, "task:write")
	if f.repo.getUserCalls != calls+1 {
		t.Fatal("second check should use the re-cached user access")
	}
}

func TestPermissionCheckForUnknownUserIsDenied(t *testing.T) {
	f := newFixture(t)

	ok, err := f.svc.HasPermissions(context.Background(), "00000000-0000-4000-8000-000000000000", "project:read")
	if err != nil {
		t.Fatalf("unknown user: %v", err)
	}
	if ok {
		t.Fatal("unknown user must be denied")
	}
}

func TestLoginAndRefreshReturnRoleNames(t *testing.T) {
	f := newFixture(t)
	tokens := f.login(t)

	want := []string{"Dev", "Reviewer"}
	if !reflect.DeepEqual(tokens.Roles, want) {
		t.Fatalf("login roles = %v, want %v", tokens.Roles, want)
	}

	refreshed, err := f.svc.Refresh(context.Background(), input.RefreshRequest{RefreshToken: tokens.RefreshToken})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if !reflect.DeepEqual(refreshed.Roles, want) {
		t.Fatalf("refresh roles = %v, want %v", refreshed.Roles, want)
	}
}

type fakeStorage struct{}

func (fakeStorage) Put(context.Context, string, io.Reader, int64, string) error { return nil }
func (fakeStorage) Delete(context.Context, string) error                        { return nil }
func (fakeStorage) URL(key string) string {
	if key == "" {
		return ""
	}
	return "https://cdn.test/" + key
}

func TestLoginAndRefreshReturnEffectivePermissions(t *testing.T) {
	f := newFixture(t)
	tokens := f.login(t)

	want := []string{"board:admin", "project:read", "review:approve", "task:write"}
	if !reflect.DeepEqual(tokens.Permissions, want) {
		t.Fatalf("login permissions = %v, want %v", tokens.Permissions, want)
	}

	refreshed, err := f.svc.Refresh(context.Background(), input.RefreshRequest{RefreshToken: tokens.RefreshToken})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if !reflect.DeepEqual(refreshed.Permissions, want) {
		t.Fatalf("refresh permissions = %v, want %v", refreshed.Permissions, want)
	}
}

func TestLoginReturnsAvatarUrlAndPasswordFlag(t *testing.T) {
	f := newFixture(t)
	tokens := f.login(t)
	if tokens.ProfilePictureUrl != "" || tokens.MustChangePassword {
		t.Fatalf("without avatar or flag: url %q, must change %v", tokens.ProfilePictureUrl, tokens.MustChangePassword)
	}

	f.repo.users[aliceID].ProfilePictureKey = "avatars/alice/a.png"
	f.repo.users[aliceID].MustChangePassword = true
	tokens = f.login(t)
	if tokens.ProfilePictureUrl != "https://cdn.test/avatars/alice/a.png" || !tokens.MustChangePassword {
		t.Fatalf("url %q, must change %v", tokens.ProfilePictureUrl, tokens.MustChangePassword)
	}
}

// Password change required

func TestMustChangePasswordFollowsTheUser(t *testing.T) {
	f := newFixture(t)
	f.repo.users[aliceID].MustChangePassword = true
	f.login(t)

	if !f.userAccess(t).MustChangePassword {
		t.Fatal("the cached user access must carry the must-change flag")
	}
	must, err := f.svc.MustChangePassword(context.Background(), aliceID)
	if err != nil || !must {
		t.Fatalf("MustChangePassword = %v, %v; want true", must, err)
	}

	// The users module clears the cached access after a password change.
	f.repo.users[aliceID].MustChangePassword = false
	if err := f.cache.Delete(context.Background(), userKey); err != nil {
		t.Fatal(err)
	}
	must, err = f.svc.MustChangePassword(context.Background(), aliceID)
	if err != nil || must {
		t.Fatalf("after the change MustChangePassword = %v, %v; want false", must, err)
	}
}

func TestMustChangePasswordForUnknownUserIsFalse(t *testing.T) {
	f := newFixture(t)
	must, err := f.svc.MustChangePassword(context.Background(), "99999999-9999-4999-8999-999999999999")
	if err != nil || must {
		t.Fatalf("MustChangePassword = %v, %v; want false, nil", must, err)
	}
}

// A role deleted after the user's access was cached grants nothing; it must
// not turn every permission check into an error.
func TestADeletedRoleIsSkipped(t *testing.T) {
	f := newFixture(t)
	f.login(t)
	f.allowed(t, "review:approve")
	f.repo.deletedRoles = map[string]bool{reviewerID: true}
	f.cache.Delete(context.Background(), "auth:role:"+reviewerID)

	if !f.allowed(t, "project:read") {
		t.Fatal("the Dev role still grants project:read")
	}
	if f.allowed(t, "review:approve") {
		t.Fatal("review:approve came only from the deleted role")
	}
}
