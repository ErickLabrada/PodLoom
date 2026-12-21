package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
)

func (f fixture) generateApiKey(t *testing.T) string {
	t.Helper()
	key, err := f.svc.GenerateApiKey(context.Background(), input.GenerateApiKeyRequest{UserID: aliceID, Password: "secret"})
	if err != nil {
		t.Fatalf("generate api key: %v", err)
	}
	return key
}

func TestGeneratedApiKeyAuthenticatesItsUser(t *testing.T) {
	f := newFixture(t)

	key := f.generateApiKey(t)
	if !strings.HasPrefix(key, "key-") || len(key) < 40 {
		t.Fatalf("api key has an unexpected format (length %d)", len(key))
	}

	claims, err := f.svc.ValidateApiKey(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != aliceID || claims.Username != "alice" || claims.Type != dtos.ApiKeyType {
		t.Fatalf("claims = %+v, want alice's with type %q", claims, dtos.ApiKeyType)
	}
}

func TestApiKeyIsStoredOnlyAsAHash(t *testing.T) {
	f := newFixture(t)

	key := f.generateApiKey(t)
	stored := f.repo.apiKeys[aliceID]
	if stored == "" || strings.Contains(stored, key) || strings.Contains(stored, strings.TrimPrefix(key, "key-")) {
		t.Fatalf("stored value %q must be a hash of the key", stored)
	}
	if _, err := f.svc.ValidateApiKey(context.Background(), stored); !errors.Is(err, ErrInvalidApiKey) {
		t.Fatalf("using the stored hash as a key: err = %v, want ErrInvalidApiKey", err)
	}
}

func TestGeneratingANewApiKeyDeactivatesThePreviousOne(t *testing.T) {
	f := newFixture(t)

	first := f.generateApiKey(t)
	second := f.generateApiKey(t)
	if first == second {
		t.Fatal("both api keys are the same")
	}

	if _, err := f.svc.ValidateApiKey(context.Background(), first); !errors.Is(err, ErrInvalidApiKey) {
		t.Fatalf("previous key: err = %v, want ErrInvalidApiKey", err)
	}
	if _, err := f.svc.ValidateApiKey(context.Background(), second); err != nil {
		t.Fatalf("new key: %v", err)
	}
}

func TestUnknownApiKeyIsRejected(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.ValidateApiKey(context.Background(), "key-nope"); !errors.Is(err, ErrInvalidApiKey) {
		t.Fatalf("err = %v, want ErrInvalidApiKey", err)
	}
}

func TestApiKeyLookupFailureIsNotAnInvalidKey(t *testing.T) {
	f := newFixture(t)
	f.repo.apiKeyErr = errors.New("db down")
	if _, err := f.svc.ValidateApiKey(context.Background(), "key-any"); err == nil || errors.Is(err, ErrInvalidApiKey) {
		t.Fatalf("err = %v, want the database error", err)
	}
}

func TestApiKeyChangesNeedThePassword(t *testing.T) {
	f := newFixture(t)
	key := f.generateApiKey(t)
	ctx := context.Background()

	for _, password := range []string{"", "wrong"} {
		if _, err := f.svc.GenerateApiKey(ctx, input.GenerateApiKeyRequest{UserID: aliceID, Password: password}); !errors.Is(err, ErrWrongPassword) {
			t.Errorf("generate with %q: err = %v, want ErrWrongPassword", password, err)
		}
		if err := f.svc.DeleteApiKey(ctx, input.DeleteApiKeyRequest{UserID: aliceID, Password: password}); !errors.Is(err, ErrWrongPassword) {
			t.Errorf("delete with %q: err = %v, want ErrWrongPassword", password, err)
		}
	}
	if _, err := f.svc.ValidateApiKey(ctx, key); err != nil {
		t.Fatalf("the key must be left alone: %v", err)
	}
}

func TestDeletedApiKeyStopsWorking(t *testing.T) {
	f := newFixture(t)
	key := f.generateApiKey(t)
	ctx := context.Background()
	req := input.DeleteApiKeyRequest{UserID: aliceID, Password: "secret"}

	if err := f.svc.DeleteApiKey(ctx, req); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ValidateApiKey(ctx, key); !errors.Is(err, ErrInvalidApiKey) {
		t.Fatalf("deleted key: err = %v, want ErrInvalidApiKey", err)
	}
	if err := f.svc.DeleteApiKey(ctx, req); !errors.Is(err, ErrNoApiKey) {
		t.Fatalf("deleting again: err = %v, want ErrNoApiKey", err)
	}
}

func TestDeletedUserCannotGenerateAnApiKey(t *testing.T) {
	f := newFixture(t)
	delete(f.repo.users, aliceID)
	_, err := f.svc.GenerateApiKey(context.Background(), input.GenerateApiKeyRequest{UserID: aliceID, Password: "secret"})
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}
