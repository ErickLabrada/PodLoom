package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	service "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
)

const testUserID = "6f1c2e4a-1b2c-4d5e-8f90-a1b2c3d4e5f6"

type fakeService struct {
	granted     map[string]bool
	mustChange  bool
	mustErr     error
	err         error
	checkedUser string

	tokens       *dtos.AuthTokensDto
	loginReq     input.LoginRequest
	refreshReq   input.RefreshRequest
	logoutReq    input.LogoutRequest
	logoutClaims dtos.TokenClaimsDto
	logoutCalled bool

	newApiKey string
	apiKeyReq input.GenerateApiKeyRequest
	apiKeyErr error
	deleteReq input.DeleteApiKeyRequest
}

func (f *fakeService) DeleteApiKey(_ context.Context, req input.DeleteApiKeyRequest) error {
	f.deleteReq = req
	return f.apiKeyErr
}

func (f *fakeService) GenerateApiKey(_ context.Context, req input.GenerateApiKeyRequest) (string, error) {
	f.apiKeyReq = req
	return f.newApiKey, f.apiKeyErr
}

func (f *fakeService) ValidateApiKey(_ context.Context, key string) (*dtos.TokenClaimsDto, error) {
	if f.apiKeyErr != nil {
		return nil, f.apiKeyErr
	}
	if key != "good-key" {
		return nil, service.ErrInvalidApiKey
	}
	return &dtos.TokenClaimsDto{UserID: testUserID, Username: "alice", ID: "key-id", Type: dtos.ApiKeyType}, nil
}

func (f *fakeService) Login(_ context.Context, req input.LoginRequest) (*dtos.AuthTokensDto, error) {
	f.loginReq = req
	if f.tokens == nil {
		return nil, service.ErrInvalidCredentials
	}
	return f.tokens, nil
}

func (f *fakeService) Refresh(_ context.Context, req input.RefreshRequest) (*dtos.AuthTokensDto, error) {
	f.refreshReq = req
	if f.tokens == nil {
		return nil, service.ErrInvalidToken
	}
	return f.tokens, nil
}

func (f *fakeService) Logout(_ context.Context, claims dtos.TokenClaimsDto, req input.LogoutRequest) error {
	f.logoutCalled = true
	f.logoutClaims = claims
	f.logoutReq = req
	return f.err
}

func (f *fakeService) ValidateAccessToken(_ context.Context, token string) (*dtos.TokenClaimsDto, error) {
	if token != "good" {
		return nil, service.ErrInvalidToken
	}
	return &dtos.TokenClaimsDto{UserID: testUserID, Username: "alice", ID: "jti", Type: dtos.AccessTokenType, ExpiresAt: time.Now().Add(time.Minute)}, nil
}

func (f *fakeService) MustChangePassword(context.Context, string) (bool, error) {
	return f.mustChange, f.mustErr
}

func (f *fakeService) HasPermissions(_ context.Context, username string, permissions ...string) (bool, error) {
	f.checkedUser = username
	if f.err != nil {
		return false, f.err
	}
	for _, p := range permissions {
		if !f.granted[p] {
			return false, nil
		}
	}
	return true, nil
}

func serve(t *testing.T, h http.Handler, token string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
}

func TestRequirePermission(t *testing.T) {
	tests := []struct {
		name     string
		granted  map[string]bool
		err      error
		required []string
		token    string
		want     int
	}{
		{"granted", map[string]bool{"project:read": true}, nil, []string{"project:read"}, "good", http.StatusOK},
		{"missing permission", map[string]bool{}, nil, []string{"project:read"}, "good", http.StatusForbidden},
		{"needs all permissions", map[string]bool{"project:read": true}, nil, []string{"project:read", "project:delete"}, "good", http.StatusForbidden},
		{"lookup error", nil, errors.New("redis down"), []string{"project:read"}, "good", http.StatusInternalServerError},
		{"no token", map[string]bool{"project:read": true}, nil, []string{"project:read"}, "", http.StatusUnauthorized},
		{"bad token", map[string]bool{"project:read": true}, nil, []string{"project:read"}, "bad", http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeService{granted: tt.granted, err: tt.err}
			h := RequireAuth(svc)(RequirePermission(svc, tt.required...)(okHandler()))

			if got := serve(t, h, tt.token); got != tt.want {
				t.Fatalf("status = %d, want %d", got, tt.want)
			}
			if tt.want == http.StatusOK && svc.checkedUser != testUserID {
				t.Fatalf("permissions checked for %q, want the user id %s", svc.checkedUser, testUserID)
			}
		})
	}
}

func TestRequirePermissionWithoutRequireAuthIsUnauthorized(t *testing.T) {
	svc := &fakeService{granted: map[string]bool{"project:read": true}}
	h := RequirePermission(svc, "project:read")(okHandler())

	if got := serve(t, h, "good"); got != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 when no authenticated user is in the context", got)
	}
}

func TestRequireAuthBlocksUntilPasswordIsChanged(t *testing.T) {
	h := RequireAuth(&fakeService{mustChange: true})(okHandler())

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer good")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	var body struct {
		Success bool
		Msg     string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %q", rec.Body.String())
	}
	if body.Success || body.Msg != "password change required" {
		t.Fatalf("body = %+v", body)
	}
}

func TestRequireAuthAllowingPasswordChangeLetsTheUserThrough(t *testing.T) {
	h := RequireAuthAllowingPasswordChange(&fakeService{mustChange: true})(okHandler())
	if code := serve(t, h, "good"); code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	if code := serve(t, h, "bad"); code != http.StatusUnauthorized {
		t.Fatalf("bad token: status = %d, want 401", code)
	}
}

func TestRequireAuthPasswordCheckFailureIsServerError(t *testing.T) {
	h := RequireAuth(&fakeService{mustErr: errors.New("redis down")})(okHandler())
	if code := serve(t, h, "good"); code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", code)
	}
}
