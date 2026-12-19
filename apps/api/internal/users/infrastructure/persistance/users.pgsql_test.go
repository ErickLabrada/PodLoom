//go:build integration

package users

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
)

// Run against a database built from db/init.sql and db/seed.sql:
//   DB_URL=... go test -tags integration ./internal/users/infrastructure/persistance/

func newTestRepository(t *testing.T) (*Repository, *pgxpool.Pool) {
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

	cleanup := func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM users WHERE username LIKE 'it-users-%'`); err != nil {
			t.Fatal(err)
		}
	}
	cleanup()
	t.Cleanup(cleanup)
	return NewRepository(pool), pool
}

func newUser(name string) dtos.UserDto {
	return dtos.UserDto{
		Username: "it-users-" + name, Email: "it-users-" + name + "@podloom.test",
		Password: "hash-" + name, Names: "It", LastNames: name, MustChangePassword: true,
	}
}

var ctx = context.Background()

func TestCreateAndGetUser(t *testing.T) {
	repo, pool := newTestRepository(t)

	created, err := repo.CreateUser(ctx, newUser("create"))
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.CreatedAt.IsZero() || !created.MustChangePassword || created.Password != "hash-create" {
		t.Fatalf("created = %+v", created)
	}

	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE name IN ('Dev', 'Intern')`, created.ID); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetUser(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != "it-users-create@podloom.test" || got.LastNames != "create" || len(got.Roles) != 2 || got.Roles[0].Name != "Dev" || got.Roles[1].Name != "Intern" || got.Roles[0].ID == "" {
		t.Fatalf("got = %+v", got)
	}

	if _, err := repo.GetUser(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("unknown user: err = %v, want pgx.ErrNoRows", err)
	}
}

func uniqueViolation(t *testing.T, err error, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" || pgErr.ConstraintName != constraint {
		t.Fatalf("err = %v, want unique violation on %s", err, constraint)
	}
}

func TestDuplicatesAreUniqueViolations(t *testing.T) {
	repo, _ := newTestRepository(t)
	if _, err := repo.CreateUser(ctx, newUser("dup")); err != nil {
		t.Fatal(err)
	}

	sameEmail := newUser("dup2")
	sameEmail.Email = "IT-USERS-DUP@podloom.test"
	_, err := repo.CreateUser(ctx, sameEmail)
	uniqueViolation(t, err, "users_email_key")

	sameName := newUser("dup3")
	sameName.Username = "it-users-dup"
	_, err = repo.CreateUser(ctx, sameName)
	uniqueViolation(t, err, "users_username_key")
}

func TestListUsersPagesInCreationOrder(t *testing.T) {
	repo, _ := newTestRepository(t)
	for _, n := range []string{"list-a", "list-b", "list-c"} {
		if _, err := repo.CreateUser(ctx, newUser(n)); err != nil {
			t.Fatal(err)
		}
	}

	all, total, err := repo.ListUsers(ctx, 1000, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != len(all) {
		t.Fatalf("total %d, listed %d", total, len(all))
	}
	first := -1
	for i, u := range all {
		if u.Username == "it-users-list-a" {
			first = i
		}
	}
	if first < 0 {
		t.Fatal("created user not listed")
	}

	users, _, err := repo.ListUsers(ctx, 2, first+1)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 || users[0].Username != "it-users-list-b" || users[1].Username != "it-users-list-c" {
		t.Fatalf("page = %+v", users)
	}
	if users[0].Roles == nil {
		t.Fatal("roles should be an empty list, not nil")
	}
}

func TestUpdateUser(t *testing.T) {
	repo, _ := newTestRepository(t)
	created, err := repo.CreateUser(ctx, newUser("upd"))
	if err != nil {
		t.Fatal(err)
	}

	created.Username, created.Email, created.Names, created.LastNames = "it-users-upd2", "it-users-upd2@podloom.test", "New", "Name"
	updated, err := repo.UpdateUser(ctx, *created)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Username != "it-users-upd2" || updated.Email != "it-users-upd2@podloom.test" || updated.Names != "New" || updated.LastNames != "Name" {
		t.Fatalf("updated = %+v", updated)
	}

	other, err := repo.CreateUser(ctx, newUser("upd3"))
	if err != nil {
		t.Fatal(err)
	}
	other.Username = "it-users-upd2"
	_, err = repo.UpdateUser(ctx, *other)
	uniqueViolation(t, err, "users_username_key")

	created.ID = "00000000-0000-4000-8000-000000000000"
	if _, err := repo.UpdateUser(ctx, *created); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("unknown user: err = %v", err)
	}
}

func TestSetPasswordAndProfilePicture(t *testing.T) {
	repo, _ := newTestRepository(t)
	created, err := repo.CreateUser(ctx, newUser("pw"))
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.SetPassword(ctx, created.ID, "new-hash", false); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetProfilePictureKey(ctx, created.ID, "avatars/x/a.png"); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.GetUser(ctx, created.ID)
	if got.Password != "new-hash" || got.MustChangePassword || got.ProfilePictureKey != "avatars/x/a.png" {
		t.Fatalf("got = %+v", got)
	}

	if err := repo.SetProfilePictureKey(ctx, created.ID, ""); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.GetUser(ctx, created.ID)
	if got.ProfilePictureKey != "" {
		t.Fatalf("key = %q, want cleared", got.ProfilePictureKey)
	}

	missing := "00000000-0000-4000-8000-000000000000"
	if err := repo.SetPassword(ctx, missing, "h", false); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("set password on unknown user: err = %v", err)
	}
	if err := repo.SetProfilePictureKey(ctx, missing, "k"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("set avatar on unknown user: err = %v", err)
	}
}

func TestDeleteUserCascades(t *testing.T) {
	repo, pool := newTestRepository(t)
	created, err := repo.CreateUser(ctx, newUser("del"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE name = 'Dev'`, created.ID); err != nil {
		t.Fatal(err)
	}

	if err := repo.DeleteUser(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	var roles int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM user_roles WHERE user_id = $1`, created.ID).Scan(&roles); err != nil || roles != 0 {
		t.Fatalf("role rows left = %d, %v", roles, err)
	}
	if err := repo.DeleteUser(ctx, created.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("second delete: err = %v, want pgx.ErrNoRows", err)
	}
}

func TestUserRolesAndGrants(t *testing.T) {
	repo, pool := newTestRepository(t)
	created, err := repo.CreateUser(ctx, newUser("access"))
	if err != nil {
		t.Fatal(err)
	}
	var devRole, internRole, usersRead, rolesRead string
	if err := pool.QueryRow(ctx, `SELECT
	    (SELECT id::text FROM roles WHERE name = 'Dev'), (SELECT id::text FROM roles WHERE name = 'Intern'),
	    (SELECT id::text FROM permissions WHERE name = 'users:read'), (SELECT id::text FROM permissions WHERE name = 'roles:read')`).
		Scan(&devRole, &internRole, &usersRead, &rolesRead); err != nil {
		t.Fatal(err)
	}

	found, err := repo.FindRoles(ctx, []string{internRole, devRole, "00000000-0000-4000-8000-000000000000"})
	if err != nil || len(found) != 2 || found[0].Name != "Dev" {
		t.Fatalf("found roles = %+v, %v", found, err)
	}

	if err := repo.SetUserRoles(ctx, created.ID, []string{devRole, internRole}); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetUserRoles(ctx, created.ID, []string{internRole}); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.GetUser(ctx, created.ID)
	if len(got.Roles) != 1 || got.Roles[0].ID != internRole {
		t.Fatalf("roles = %+v", got.Roles)
	}

	if ok, err := repo.PermissionExists(ctx, usersRead); !ok || err != nil {
		t.Fatalf("users:read exists = %v, %v", ok, err)
	}
	if ok, _ := repo.PermissionExists(ctx, "00000000-0000-4000-8000-000000000000"); ok {
		t.Fatal("an unknown permission exists")
	}

	soon := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	later := soon.Add(24 * time.Hour)
	if err := repo.UpsertGrant(ctx, created.ID, usersRead, soon); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertGrant(ctx, created.ID, rolesRead, soon); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertGrant(ctx, created.ID, usersRead, later); err != nil {
		t.Fatal(err)
	}
	grants, err := repo.ListGrants(ctx, created.ID)
	if err != nil || len(grants) != 2 || grants[0].Name != "roles:read" || grants[1].Name != "users:read" || !grants[1].ExpiresAt.Equal(later) {
		t.Fatalf("grants = %+v, %v", grants, err)
	}
	got, _ = repo.GetUser(ctx, created.ID)
	if len(got.Permissions) != 2 {
		t.Fatalf("GetUser permissions = %+v", got.Permissions)
	}

	if err := repo.DeleteGrant(ctx, created.ID, rolesRead); err != nil {
		t.Fatal(err)
	}
	if grants, _ = repo.ListGrants(ctx, created.ID); len(grants) != 1 {
		t.Fatalf("after revoke = %+v", grants)
	}
	if _, err := repo.ListGrants(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("unknown user: err = %v", err)
	}
}
