//go:build integration

package auth

import (
	"context"
	"errors"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Run against a database built from db/init.sql and db/seed.sql:
//   DB_URL=... SEED_USER_PASSWORD=... go test -tags integration ./internal/auth/infrastructure/persistance/

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DB_URL")
	if url == "" {
		t.Skip("DB_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

type testIDs struct {
	user, dev, review, empty string
}

func newTestRepository(t *testing.T) (*Repository, testIDs) {
	t.Helper()
	pool := newTestPool(t)
	ctx := context.Background()

	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	id := func(sql string, args ...any) string {
		t.Helper()
		var v string
		if err := pool.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return v
	}
	cleanup := func() {
		exec(`DELETE FROM users WHERE username = 'it-user'`)
		exec(`DELETE FROM roles WHERE name LIKE 'it-%'`)
		exec(`DELETE FROM permissions WHERE name LIKE 'it:%'`)
	}
	cleanup()
	t.Cleanup(cleanup)

	ids := testIDs{
		user: id(`INSERT INTO users (username, email, password, names, last_names, profile_picture_key, must_change_password)
			VALUES ('it-user', 'It.User@PodLoom.test', 'hash', 'It', 'User', 'avatars/it/a.png', true) RETURNING id::text`),
		dev:    id(`INSERT INTO roles (name) VALUES ('it-dev') RETURNING id::text`),
		review: id(`INSERT INTO roles (name) VALUES ('it-review') RETURNING id::text`),
		empty:  id(`INSERT INTO roles (name) VALUES ('it-empty') RETURNING id::text`),
	}
	exec(`INSERT INTO permissions (name) VALUES ('it:read'), ('it:write'), ('it:approve'), ('it:temp'), ('it:old')`)
	exec(`INSERT INTO role_permissions (role_id, permission_id)
		SELECT r.id, p.id FROM roles r, permissions p
		WHERE (r.name, p.name) IN (('it-dev', 'it:read'), ('it-dev', 'it:write'), ('it-review', 'it:approve'))`)
	exec(`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2), ($1, $3)`, ids.user, ids.dev, ids.review)
	exec(`INSERT INTO user_permissions (user_id, permission_id, expires_at)
		SELECT $1::uuid, id, now() + interval '10 minutes' FROM permissions WHERE name = 'it:temp'
		UNION ALL
		SELECT $1::uuid, id, now() - interval '1 minute' FROM permissions WHERE name = 'it:old'`, ids.user)

	return NewRepository(pool), ids
}

func TestGetUserLoadsProfileRolesAndUnexpiredPermissions(t *testing.T) {
	repo, ids := newTestRepository(t)

	u, err := repo.GetUser(context.Background(), ids.user)
	if err != nil {
		t.Fatal(err)
	}

	if u.ID != ids.user || !uuidPattern.MatchString(u.ID) {
		t.Fatalf("id = %q, want UUID %s", u.ID, ids.user)
	}
	if u.Username != "it-user" || u.Email != "It.User@PodLoom.test" || u.Names != "It" || u.LastNames != "User" {
		t.Fatalf("profile = %+v", u)
	}
	if u.ProfilePictureKey != "avatars/it/a.png" || !u.MustChangePassword {
		t.Fatalf("profile picture key = %q, must change = %v", u.ProfilePictureKey, u.MustChangePassword)
	}

	if len(u.Roles) != 2 || u.Roles[0].Name != "it-dev" || u.Roles[1].Name != "it-review" {
		t.Fatalf("roles = %+v, want it-dev and it-review", u.Roles)
	}
	if u.Roles[0].ID != ids.dev || u.Roles[1].ID != ids.review {
		t.Fatalf("role ids = %s/%s, want %s/%s", u.Roles[0].ID, u.Roles[1].ID, ids.dev, ids.review)
	}

	if len(u.Permissions) != 1 || u.Permissions[0].Name != "it:temp" || !uuidPattern.MatchString(u.Permissions[0].ID) {
		t.Fatalf("permissions = %+v, want only the unexpired it:temp", u.Permissions)
	}
	if left := time.Until(u.Permissions[0].ExpiresAt); left < 9*time.Minute || left > 11*time.Minute {
		t.Fatalf("it:temp expires in %v, want about 10m", left)
	}
}

func TestGetUserByEmailIsCaseInsensitive(t *testing.T) {
	repo, ids := newTestRepository(t)
	ctx := context.Background()

	u, err := repo.GetUserByEmail(ctx, "it.user@podloom.test")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID != ids.user || len(u.Roles) != 2 {
		t.Fatalf("user = %+v, want it-user with its roles", u)
	}

	if _, err := repo.GetUserByEmail(ctx, "nobody@podloom.test"); err != pgx.ErrNoRows {
		t.Fatalf("unknown email: err = %v, want pgx.ErrNoRows", err)
	}
}

func TestEmailIsUniqueIgnoringCase(t *testing.T) {
	pool := newTestPool(t)
	newTestRepository(t)

	_, err := pool.Exec(context.Background(), `INSERT INTO users (username, email, password, names, last_names)
		VALUES ('it-user-2', 'it.user@podloom.test', 'hash', 'It', 'Two')`)
	if err == nil {
		pool.Exec(context.Background(), `DELETE FROM users WHERE username = 'it-user-2'`)
		t.Fatal("a second account with the same email in another case must be rejected")
	}
}

func TestGetRoleLoadsPermissions(t *testing.T) {
	repo, ids := newTestRepository(t)
	ctx := context.Background()

	role, err := repo.GetRole(ctx, ids.dev)
	if err != nil {
		t.Fatal(err)
	}
	if role.ID != ids.dev || role.Name != "it-dev" {
		t.Fatalf("role = %+v, want it-dev", role)
	}
	if len(role.Permissions) != 2 || role.Permissions[0].Name != "it:read" || role.Permissions[1].Name != "it:write" {
		t.Fatalf("it-dev permissions = %+v, want it:read and it:write", role.Permissions)
	}

	empty, err := repo.GetRole(ctx, ids.empty)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Name != "it-empty" || len(empty.Permissions) != 0 {
		t.Fatalf("it-empty = %+v, want no permissions", empty)
	}
}

func TestSeededUsersAndRoles(t *testing.T) {
	pool := newTestPool(t)
	password := os.Getenv("SEED_USER_PASSWORD")
	if password == "" {
		t.Skip("SEED_USER_PASSWORD is not set")
	}
	repo := NewRepository(pool)
	ctx := context.Background()

	var roleCount int
	err := pool.QueryRow(ctx, `SELECT count(*) FROM roles WHERE name IN ('Admin', 'Project Manager', 'Dev', 'Intern')`).Scan(&roleCount)
	if err != nil {
		t.Fatal(err)
	}
	if roleCount != 4 {
		t.Fatalf("found %d of the 4 seeded roles", roleCount)
	}

	for email, role := range map[string]string{
		"admin@podloom.com":          "Admin",
		"projectmanager@podloom.com": "Project Manager",
		"dev@podloom.com":            "Dev",
		"intern@podloom.com":         "Intern",
	} {
		u, err := repo.GetUserByEmail(ctx, email)
		if err != nil {
			t.Fatalf("%s: %v", email, err)
		}
		if len(u.Roles) != 1 || u.Roles[0].Name != role {
			t.Errorf("%s roles = %+v, want exactly %s", email, u.Roles, role)
		}
		if u.Names == "" || u.LastNames == "" || !uuidPattern.MatchString(u.ID) {
			t.Errorf("%s profile incomplete: %+v", email, u)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
			t.Errorf("%s: stored hash does not match SEED_USER_PASSWORD: %v", email, err)
		}
		if u.Password == password {
			t.Errorf("%s: password is stored in plain text", email)
		}
	}
}

func TestDeletedUsersAndRolesAreIgnored(t *testing.T) {
	repo, ids := newTestRepository(t)
	ctx := context.Background()
	if err := repo.CreateApiKey(ctx, ids.user, "it-hash-deleted"); err != nil {
		t.Fatal(err)
	}

	if _, err := repo.db.Exec(ctx, `UPDATE roles SET deleted_at = now() WHERE id = $1`, ids.dev); err != nil {
		t.Fatal(err)
	}
	if u, err := repo.GetUser(ctx, ids.user); err != nil || len(u.Roles) != 1 || u.Roles[0].ID != ids.review {
		t.Fatalf("user = %+v, %v; want only the review role", u, err)
	}
	if _, err := repo.GetRole(ctx, ids.dev); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("deleted role: err = %v, want pgx.ErrNoRows", err)
	}

	if _, err := repo.db.Exec(ctx, `UPDATE users SET deleted_at = now() WHERE id = $1`, ids.user); err != nil {
		t.Fatal(err)
	}
	_, byID := repo.GetUser(ctx, ids.user)
	_, byEmail := repo.GetUserByEmail(ctx, "it.user@podloom.test")
	_, byKey := repo.UseApiKey(ctx, "it-hash-deleted")
	for name, err := range map[string]error{
		"by id": byID, "by email": byEmail, "by key": byKey,
		"new key": repo.CreateApiKey(ctx, ids.user, "it-hash-new"),
	} {
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: err = %v, want pgx.ErrNoRows", name, err)
		}
	}
}
