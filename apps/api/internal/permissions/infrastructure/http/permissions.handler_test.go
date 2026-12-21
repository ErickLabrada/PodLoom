package permissions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	authService "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	authDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	authInput "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto/input"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto/output"
)

// Fake auth: the bearer token is the user id.
type fakeAuth struct{ permissions map[string][]string }

func (f *fakeAuth) Login(context.Context, authInput.LoginRequest) (*authDtos.AuthTokensDto, error) {
	return nil, errors.New("not used")
}
func (f *fakeAuth) Refresh(context.Context, authInput.RefreshRequest) (*authDtos.AuthTokensDto, error) {
	return nil, errors.New("not used")
}
func (f *fakeAuth) Logout(context.Context, authDtos.TokenClaimsDto, authInput.LogoutRequest) error {
	return errors.New("not used")
}
func (f *fakeAuth) ValidateAccessToken(_ context.Context, token string) (*authDtos.TokenClaimsDto, error) {
	if _, ok := f.permissions[token]; !ok {
		return nil, authService.ErrInvalidToken
	}
	return &authDtos.TokenClaimsDto{UserID: token, Type: authDtos.AccessTokenType}, nil
}
func (f *fakeAuth) HasPermissions(_ context.Context, userID string, permissions ...string) (bool, error) {
	granted := map[string]bool{}
	for _, p := range f.permissions[userID] {
		granted[p] = true
	}
	for _, p := range permissions {
		if !granted[p] {
			return false, nil
		}
	}
	return true, nil
}
func (f *fakeAuth) GenerateApiKey(context.Context, authInput.GenerateApiKeyRequest) (string, error) {
	return "", errors.New("not used")
}
func (f *fakeAuth) DeleteApiKey(context.Context, authInput.DeleteApiKeyRequest) error {
	return errors.New("not used")
}
func (f *fakeAuth) ValidateApiKey(context.Context, string) (*authDtos.TokenClaimsDto, error) {
	return nil, errors.New("not used")
}
func (f *fakeAuth) MustChangePassword(context.Context, string) (bool, error) { return false, nil }

type fakePermissions struct{}

func (fakePermissions) ListPermissions(context.Context, input.ListPermissionsRequest) ([]dtos.PermissionDto, error) {
	return []dtos.PermissionDto{{ID: "p1", Name: "roles:read", Description: "View roles"}}, nil
}

func server() http.Handler {
	return Routes(NewHandler(fakePermissions{}), &fakeAuth{permissions: map[string][]string{
		"admin": {"permissions:read"},
		"dev":   {},
	}})
}

func get(h http.Handler, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestListPermissionsNeedsTheReadPermission(t *testing.T) {
	h := server()
	if code := get(h, "").Code; code != http.StatusUnauthorized {
		t.Errorf("no token: %d, want 401", code)
	}
	if code := get(h, "dev").Code; code != http.StatusForbidden {
		t.Errorf("without permissions:read: %d, want 403", code)
	}
}

func TestListPermissionsResponse(t *testing.T) {
	rec := get(server(), "admin")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var res output.ListPermissionsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if !res.Success || len(res.Data) != 1 || res.Data[0] != (output.PermissionData{ID: "p1", Name: "roles:read", Description: "View roles"}) {
		t.Fatalf("response = %+v", res)
	}
}
