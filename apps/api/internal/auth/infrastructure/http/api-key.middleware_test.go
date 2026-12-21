package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	service "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/output"
)

func serveWith(h http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	return serveBody(h, method, path, "", headers)
}

func serveBody(h http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRequireAuthAcceptsAnApiKey(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"valid key", map[string]string{"api-key": "good-key"}, http.StatusOK},
		{"invalid key", map[string]string{"api-key": "old-key"}, http.StatusUnauthorized},
		{"invalid key with a valid token", map[string]string{"api-key": "old-key", "Authorization": "Bearer good"}, http.StatusUnauthorized},
		{"empty key falls back to the token", map[string]string{"api-key": "", "Authorization": "Bearer good"}, http.StatusOK},
		{"a key is not an access token", map[string]string{"Authorization": "Bearer good-key"}, http.StatusUnauthorized},
		{"a token is not a key", map[string]string{"api-key": "good"}, http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveWith(RequireAuth(&fakeService{})(okHandler()), http.MethodGet, "/", tt.headers)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestApiKeyPutsItsUserInTheContext(t *testing.T) {
	var got dtos.TokenClaimsDto
	h := RequireAuth(&fakeService{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = ClaimsFromContext(r.Context())
	}))
	serveWith(h, http.MethodGet, "/", map[string]string{"api-key": "good-key"})
	if got.UserID != testUserID || got.Type != dtos.ApiKeyType {
		t.Fatalf("claims = %+v", got)
	}
}

func TestApiKeyStillNeedsPermissions(t *testing.T) {
	headers := map[string]string{"api-key": "good-key"}
	for granted, want := range map[bool]int{true: http.StatusOK, false: http.StatusForbidden} {
		svc := &fakeService{granted: map[string]bool{"project:read": granted}}
		h := RequireAuth(svc)(RequirePermission(svc, "project:read")(okHandler()))
		if rec := serveWith(h, http.MethodGet, "/", headers); rec.Code != want {
			t.Errorf("granted = %v: status = %d, want %d", granted, rec.Code, want)
		}
	}
}

func TestApiKeyIsBlockedUntilPasswordIsChanged(t *testing.T) {
	h := RequireAuth(&fakeService{mustChange: true})(okHandler())
	if rec := serveWith(h, http.MethodGet, "/", map[string]string{"api-key": "good-key"}); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestApiKeyLookupFailureIsServerError(t *testing.T) {
	h := RequireAuth(&fakeService{apiKeyErr: errors.New("db down")})(okHandler())
	if rec := serveWith(h, http.MethodGet, "/", map[string]string{"api-key": "good-key"}); rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}

func TestGenerateApiKeyReturnsTheKey(t *testing.T) {
	svc := &fakeService{newApiKey: "key-new"}
	rec := serveBody(Routes(NewHandler(svc), svc), http.MethodPost, "/api-key", `{"Password":"secret"}`, map[string]string{"Authorization": "Bearer good"})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if svc.apiKeyReq != (input.GenerateApiKeyRequest{UserID: testUserID, Password: "secret"}) {
		t.Fatalf("service got %+v, want the signed-in user", svc.apiKeyReq)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", cc)
	}
	res := decode[output.GenerateApiKeyResponse](t, rec)
	if !res.Success || res.Msg == "" || res.Data.ApiKey != "key-new" {
		t.Fatalf("body = %+v", res)
	}
}

func TestGenerateApiKeyIsBlockedUntilPasswordIsChanged(t *testing.T) {
	svc := &fakeService{newApiKey: "key-new", mustChange: true}
	rec := serveBody(Routes(NewHandler(svc), svc), http.MethodPost, "/api-key", `{"Password":"secret"}`, map[string]string{"Authorization": "Bearer good"})
	if rec.Code != http.StatusForbidden || svc.apiKeyReq.UserID != "" {
		t.Fatalf("status = %d, service got %+v; want 403 and no key", rec.Code, svc.apiKeyReq)
	}
}

// A leaked key must not be able to replace itself, and logging out only
// means something for a signed-in session.
func TestSessionRoutesRejectApiKeys(t *testing.T) {
	for _, route := range [][2]string{{"POST", "/api-key"}, {"DELETE", "/api-key"}, {"POST", "/logout"}} {
		svc := &fakeService{newApiKey: "key-new"}
		rec := serveBody(Routes(NewHandler(svc), svc), route[0], route[1], `{"Password":"secret"}`, map[string]string{"api-key": "good-key"})
		if rec.Code != http.StatusUnauthorized || svc.apiKeyReq.UserID != "" || svc.deleteReq.UserID != "" || svc.logoutCalled {
			t.Errorf("%v: status = %d, want 401 without reaching the service", route, rec.Code)
		}
	}
}

func TestDeleteApiKey(t *testing.T) {
	svc := &fakeService{}
	rec := serveBody(Routes(NewHandler(svc), svc), http.MethodDelete, "/api-key", `{"Password":"secret"}`, map[string]string{"Authorization": "Bearer good"})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if svc.deleteReq != (input.DeleteApiKeyRequest{UserID: testUserID, Password: "secret"}) {
		t.Fatalf("service got %+v", svc.deleteReq)
	}
	if res := decode[output.DeleteApiKeyResponse](t, rec); !res.Success || res.Msg == "" {
		t.Fatalf("body = %+v", res)
	}
}

// 400 rather than 401, which clients take as an expired session.
func TestApiKeyRequestErrors(t *testing.T) {
	tests := []struct {
		name, body string
		err        error
		want       int
	}{
		{"wrong password", `{"Password":"nope"}`, service.ErrWrongPassword, http.StatusBadRequest},
		{"no active key", `{"Password":"secret"}`, service.ErrNoApiKey, http.StatusNotFound},
		{"no body", "", nil, http.StatusBadRequest},
	}
	for _, tt := range tests {
		for _, method := range []string{http.MethodPost, http.MethodDelete} {
			svc := &fakeService{apiKeyErr: tt.err}
			rec := serveBody(Routes(NewHandler(svc), svc), method, "/api-key", tt.body, map[string]string{"Authorization": "Bearer good"})
			if rec.Code != tt.want {
				t.Errorf("%s %s: status = %d, want %d", method, tt.name, rec.Code, tt.want)
			}
		}
	}
}

// The body can't choose whose key is changed.
func TestApiKeyRequestIgnoresAUserIDInTheBody(t *testing.T) {
	svc := &fakeService{}
	h := Routes(NewHandler(svc), svc)
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		serveBody(h, method, "/api-key", `{"UserID":"someone-else","Password":"secret"}`, map[string]string{"Authorization": "Bearer good"})
	}
	if svc.apiKeyReq.UserID != testUserID || svc.deleteReq.UserID != testUserID {
		t.Fatalf("service got %+v and %+v", svc.apiKeyReq, svc.deleteReq)
	}
}
