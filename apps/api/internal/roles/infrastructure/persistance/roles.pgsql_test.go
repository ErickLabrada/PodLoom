//go:build integration

package roles

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func connect(t *testing.T) *pgxpool.Pool {
	t.Helper()
	db, err := pgxpool.New(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

func permissionIDs(t *testing.T, db *pgxpool.Pool, names ...string) []string {
	t.Helper()
	rows, err := db.Query(context.Background(), "SELECT id::text FROM permissions WHERE name = ANY($1) ORDER BY name", names)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(ids) != len(names) {
		t.Fatalf("permission ids for %v = %v, %v", names, ids, err)
	}
	return ids
}

func TestRoleLifecycle(t *testing.T) {
	ctx := context.Background()
	db := connect(t)
	repo := NewRepository(db)
	ids := permissionIDs(t, db, "roles:read", "users:read")

	created, err := repo.CreateRole(ctx, "Integration Reviewer", "Reviews", ids[:1])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(ctx, "DELETE FROM roles WHERE id = $1", created.ID) })
	if created.Name != "Integration Reviewer" || len(created.Permissions) != 1 || created.Permissions[0].Name != "roles:read" || created.UserCount != 0 {
		t.Fatalf("created = %+v", created)
	}

	if _, err := repo.CreateRole(ctx, "integration REVIEWER", "", nil); !isUnique(err) {
		t.Fatalf("duplicate name in another case: err = %v, want a unique violation", err)
	}

	updated, err := repo.UpdateRole(ctx, created.ID, "Integration Reviewers", "Reviews code")
	if err != nil || updated.Name != "Integration Reviewers" || updated.Description != "Reviews code" {
		t.Fatalf("updated = %+v, %v", updated, err)
	}

	set, err := repo.SetRolePermissions(ctx, created.ID, ids)
	if err != nil || len(set.Permissions) != 2 {
		t.Fatalf("permissions = %+v, %v", set, err)
	}
	set, err = repo.SetRolePermissions(ctx, created.ID, nil)
	if err != nil || len(set.Permissions) != 0 {
		t.Fatalf("cleared permissions = %+v, %v", set, err)
	}

	found, err := repo.FindPermissionIDs(ctx, append(ids, "00000000-0000-4000-8000-000000000000"))
	if err != nil || len(found) != 2 {
		t.Fatalf("found = %v, %v", found, err)
	}

	var userID string
	if err := db.QueryRow(ctx, "SELECT id::text FROM users WHERE username = 'dev'").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)", userID, created.ID); err != nil {
		t.Fatal(err)
	}
	listed, err := repo.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var seen bool
	for _, r := range listed {
		if r.ID == created.ID {
			seen = r.UserCount == 1
		}
	}
	if !seen {
		t.Fatalf("listed roles = %+v", listed)
	}

	affected, err := repo.DeleteRole(ctx, created.ID)
	if err != nil || len(affected) != 1 || affected[0] != userID {
		t.Fatalf("affected = %v, %v", affected, err)
	}
	if _, err := repo.GetRole(ctx, created.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("deleted role: err = %v", err)
	}
	if _, err := repo.DeleteRole(ctx, created.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("second delete: err = %v", err)
	}
	if _, err := repo.UpdateRole(ctx, created.ID, "Back", ""); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("updating a deleted role: err = %v", err)
	}
	if _, err := repo.SetRolePermissions(ctx, created.ID, ids); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("setting permissions of a deleted role: err = %v", err)
	}
	listed, _ = repo.ListRoles(ctx)
	for _, r := range listed {
		if r.ID == created.ID {
			t.Fatal("a deleted role is still listed")
		}
	}

	var kept bool
	if err := db.QueryRow(ctx, "SELECT deleted_at IS NOT NULL FROM roles WHERE id = $1", created.ID).Scan(&kept); err != nil || !kept {
		t.Fatalf("row kept as deleted = %v, %v", kept, err)
	}
	again, err := repo.CreateRole(ctx, "Integration Reviewers", "", nil)
	if err != nil {
		t.Fatalf("the name of a deleted role can be used again: %v", err)
	}
	t.Cleanup(func() { _, _ = db.Exec(ctx, "DELETE FROM roles WHERE id = $1", again.ID) })
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
