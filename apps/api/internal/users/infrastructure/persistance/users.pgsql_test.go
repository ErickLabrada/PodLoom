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

func TestDeleteUserIsASoftDelete(t *testing.T) {
	repo, pool := newTestRepository(t)
	created, err := repo.CreateUser(ctx, newUser("del"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE name = 'Dev'`, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO api_keys (user_id, hashed_key) VALUES ($1, 'it-users-del-key')`, created.ID); err != nil {
		t.Fatal(err)
	}
	_, before, _ := repo.ListUsers(ctx, 1, 0)

	if err := repo.DeleteUser(ctx, created.ID); err != nil {
		t.Fatal(err)
	}

	var deleted, keyActive bool
	var roles int
	err = pool.QueryRow(ctx, `
	    SELECT deleted_at IS NOT NULL,
	        (SELECT count(*) FROM user_roles WHERE user_id = u.id),
	        (SELECT bool_or(active) FROM api_keys WHERE user_id = u.id)
	    FROM users u WHERE id = $1`, created.ID).Scan(&deleted, &roles, &keyActive)
	if err != nil || !deleted || roles != 1 || keyActive {
		t.Fatalf("row kept as deleted = %v, role rows = %d, key active = %v, %v", deleted, roles, keyActive, err)
	}

	if _, total, _ := repo.ListUsers(ctx, 1, 0); total != before-1 {
		t.Fatalf("total = %d, want %d", total, before-1)
	}
	all, _, _ := repo.ListUsers(ctx, 1000, 0)
	for _, u := range all {
		if u.ID == created.ID {
			t.Fatal("a deleted user is still listed")
		}
	}

	_, listErr := repo.ListGrants(ctx, created.ID)
	_, updErr := repo.UpdateUser(ctx, *created)
	_, getErr := repo.GetUser(ctx, created.ID)
	for name, err := range map[string]error{
		"get":          getErr,
		"update":       updErr,
		"grants":       listErr,
		"delete again": repo.DeleteUser(ctx, created.ID),
		"password":     repo.SetPassword(ctx, created.ID, "h", false),
		"picture":      repo.SetProfilePictureKey(ctx, created.ID, "k"),
		"roles":        repo.SetUserRoles(ctx, created.ID, nil),
	} {
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s on a deleted user: err = %v, want pgx.ErrNoRows", name, err)
		}
	}

	if _, err := repo.CreateUser(ctx, newUser("del")); err != nil {
		t.Fatalf("the username and email of a deleted user can be used again: %v", err)
	}
}

func TestUsersWhoManageAProjectCannotBeDeleted(t *testing.T) {
	repo, pool := newTestRepository(t)
	created, err := repo.CreateUser(ctx, newUser("mgr"))
	if err != nil {
		t.Fatal(err)
	}
	var projectID string
	if err := pool.QueryRow(ctx, `INSERT INTO projects (title, manager_id) VALUES ('It users', $1) RETURNING id::text`, created.ID).Scan(&projectID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, projectID) })

	if manages, err := repo.ManagesProjects(ctx, created.ID); err != nil || !manages {
		t.Fatalf("manages = %v, %v", manages, err)
	}
	if err := repo.DeleteUser(ctx, created.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("deleting a manager: err = %v, want pgx.ErrNoRows", err)
	}

	if _, err := pool.Exec(ctx, `UPDATE projects SET deleted_at = now() WHERE id = $1`, projectID); err != nil {
		t.Fatal(err)
	}
	if manages, _ := repo.ManagesProjects(ctx, created.ID); manages {
		t.Fatal("a deleted project still counts")
	}
	if err := repo.DeleteUser(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	// Projects hold their manager, so the cleanup needs it gone first.
	if _, err := pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, projectID); err != nil {
		t.Fatal(err)
	}
}

func TestDeletedRolesAreHiddenFromUsers(t *testing.T) {
	repo, pool := newTestRepository(t)
	created, err := repo.CreateUser(ctx, newUser("gone-role"))
	if err != nil {
		t.Fatal(err)
	}
	var roleID string
	if err := pool.QueryRow(ctx, `INSERT INTO roles (name, deleted_at) VALUES ('it-users-gone', now()) RETURNING id::text`).Scan(&roleID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM roles WHERE id = $1`, roleID) })
	if _, err := pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, created.ID, roleID); err != nil {
		t.Fatal(err)
	}

	if got, err := repo.GetUser(ctx, created.ID); err != nil || len(got.Roles) != 0 {
		t.Fatalf("got = %+v, %v", got, err)
	}
	if found, _ := repo.FindRoles(ctx, []string{roleID}); len(found) != 0 {
		t.Fatalf("a deleted role can be assigned: %+v", found)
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
