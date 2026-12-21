//go:build integration

package auth

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestCreateApiKeyKeepsOneActiveKeyPerUser(t *testing.T) {
	repo, ids := newTestRepository(t)
	ctx := context.Background()

	for _, hash := range []string{"it-hash-1", "it-hash-2"} {
		if err := repo.CreateApiKey(ctx, ids.user, hash); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := repo.UseApiKey(ctx, "it-hash-1"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("previous key: err = %v, want pgx.ErrNoRows", err)
	}
	key, err := repo.UseApiKey(ctx, "it-hash-2")
	if err != nil {
		t.Fatal(err)
	}
	if key.UserID != ids.user || key.Username != "it-user" || !uuidPattern.MatchString(key.ID) {
		t.Fatalf("key = %+v, want it-user's", key)
	}

	var total int
	if err := repo.db.QueryRow(ctx, `SELECT count(*) FROM api_keys WHERE user_id = $1`, ids.user).Scan(&total); err != nil {
		t.Fatal(err)
	}
	if total != 2 {
		t.Fatalf("%d keys stored, want the previous one kept as inactive", total)
	}
}

func TestUseApiKeyRecordsLastUse(t *testing.T) {
	repo, ids := newTestRepository(t)
	ctx := context.Background()
	if err := repo.CreateApiKey(ctx, ids.user, "it-hash-1"); err != nil {
		t.Fatal(err)
	}

	lastUsed := func() *time.Time {
		t.Helper()
		var v *time.Time
		if err := repo.db.QueryRow(ctx, `SELECT last_used_at FROM api_keys WHERE hashed_key = 'it-hash-1'`).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	if v := lastUsed(); v != nil {
		t.Fatalf("last_used_at = %v before any use, want NULL", v)
	}
	if _, err := repo.UseApiKey(ctx, "it-hash-1"); err != nil {
		t.Fatal(err)
	}
	if lastUsed() == nil {
		t.Fatal("last_used_at is still NULL after a use")
	}
}

func TestConcurrentCreateApiKeyLeavesOneActive(t *testing.T) {
	repo, ids := newTestRepository(t)
	ctx := context.Background()

	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = repo.CreateApiKey(ctx, ids.user, fmt.Sprintf("it-hash-%d", i))
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	var active int
	if err := repo.db.QueryRow(ctx, `SELECT count(*) FROM api_keys WHERE user_id = $1 AND active`, ids.user).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 1 {
		t.Fatalf("%d active keys, want 1", active)
	}
}

func TestDeactivateApiKey(t *testing.T) {
	repo, ids := newTestRepository(t)
	ctx := context.Background()
	if err := repo.CreateApiKey(ctx, ids.user, "it-hash-1"); err != nil {
		t.Fatal(err)
	}

	for _, want := range []bool{true, false} {
		found, err := repo.DeactivateApiKey(ctx, ids.user)
		if err != nil || found != want {
			t.Fatalf("found = %v, err = %v; want %v", found, err, want)
		}
	}
	if _, err := repo.UseApiKey(ctx, "it-hash-1"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("err = %v, want pgx.ErrNoRows", err)
	}
}

func TestCreateApiKeyForUnknownUser(t *testing.T) {
	repo, _ := newTestRepository(t)
	err := repo.CreateApiKey(context.Background(), "99999999-9999-4999-8999-999999999999", "it-hash-1")
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("err = %v, want pgx.ErrNoRows", err)
	}
}
