//go:build integration

package permissions

import (
	"context"
	"os"
	"sort"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestListPermissionsIsSortedAndComplete(t *testing.T) {
	db, err := pgxpool.New(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	got, err := NewRepository(db).ListPermissions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var total int
	if err := db.QueryRow(context.Background(), "SELECT count(*) FROM permissions").Scan(&total); err != nil {
		t.Fatal(err)
	}
	if len(got) != total || total == 0 {
		t.Fatalf("got %d permissions, table has %d", len(got), total)
	}
	if !sort.SliceIsSorted(got, func(i, j int) bool { return got[i].Name < got[j].Name }) {
		t.Fatal("permissions are not sorted by name")
	}
	if got[0].ID == "" || got[0].Description == "" {
		t.Fatalf("first permission = %+v", got[0])
	}
}
