package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/output"
)

func testTokens() *dtos.AuthTokensDto {
	return &dtos.AuthTokensDto{
		UserID:             testUserID,
		Username:           "alice",
		Roles:              []string{"Dev", "Reviewer"},
		Permissions:        []string{"users:read"},
		ProfilePictureUrl:  "https://cdn.test/a.png",
		MustChangePassword: true,
		AccessToken:        "new-access",
		RefreshToken:       "new-refresh",
		RefreshExpiresAt:   time.Now().Add(time.Hour),
	}
}

func cookieNamed(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("response is not the expected JSON: %v", err)
	}
	return v
}

func TestLoginRespondsWithLoginResponse(t *testing.T) {
	svc := &fakeService{tokens: testTokens()}
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"Email":"alice@podloom.com","Password":"secret"}`))
	rec := httptest.NewRecorder()
	h.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if svc.loginReq != (input.LoginRequest{Email: "alice@podloom.com", Password: "secret"}) {
		t.Fatalf("service got %+v", svc.loginReq)
	}
	res := decode[output.LoginResponse](t, rec)
	if !res.Success || res.Data.AccessToken != "new-access" || res.Data.UserID != testUserID || res.Data.Username != "alice" || !reflect.DeepEqual(res.Data.Roles, []string{"Dev", "Reviewer"}) || !reflect.DeepEqual(res.Data.Permissions, []string{"users:read"}) || res.Data.ProfilePictureUrl != "https://cdn.test/a.png" || !res.Data.MustChangePassword {
		t.Fatalf("body = %+v", res)
	}
	if c := cookieNamed(rec, "refresh_token"); c == nil || c.Value != "new-refresh" || !c.HttpOnly {
		t.Fatalf("refresh cookie = %+v", c)
	}
}

func TestRefreshRespondsWithRefreshResponse(t *testing.T) {
	svc := &fakeService{tokens: testTokens()}
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "old-refresh"})
	rec := httptest.NewRecorder()
	h.Refresh(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if svc.refreshReq != (input.RefreshRequest{RefreshToken: "old-refresh"}) {
		t.Fatalf("service got %+v, want the cookie's refresh token", svc.refreshReq)
	}
	res := decode[output.RefreshResponse](t, rec)
	if !res.Success || res.Msg == "" {
		t.Fatalf("envelope = %+v", res)
	}
	if res.Data.AccessToken != "new-access" || res.Data.UserID != testUserID || res.Data.Username != "alice" || !reflect.DeepEqual(res.Data.Roles, []string{"Dev", "Reviewer"}) || !reflect.DeepEqual(res.Data.Permissions, []string{"users:read"}) || res.Data.ProfilePictureUrl != "https://cdn.test/a.png" || !res.Data.MustChangePassword {
		t.Fatalf("data = %+v", res.Data)
	}
	if c := cookieNamed(rec, "refresh_token"); c == nil || c.Value != "new-refresh" {
		t.Fatalf("rotated refresh cookie = %+v", c)
	}
}

func TestRefreshWithoutCookieIsUnauthorized(t *testing.T) {
	svc := &fakeService{tokens: testTokens()}
	rec := httptest.NewRecorder()
	NewHandler(svc).Refresh(rec, httptest.NewRequest(http.MethodPost, "/refresh", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestLogoutRespondsWithLogoutResponse(t *testing.T) {
	svc := &fakeService{}
	h := RequireAuth(svc)(http.HandlerFunc(NewHandler(svc).Logout))

	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.Header.Set("Authorization", "Bearer good")
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "old-refresh"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !svc.logoutCalled || svc.logoutClaims.UserID != testUserID {
		t.Fatalf("logout called=%v for %+v", svc.logoutCalled, svc.logoutClaims)
	}
	if svc.logoutReq != (input.LogoutRequest{RefreshToken: "old-refresh"}) {
		t.Fatalf("service got %+v, want the cookie's refresh token", svc.logoutReq)
	}
	res := decode[output.LogoutResponse](t, rec)
	if !res.Success || res.Msg == "" {
		t.Fatalf("body = %+v", res)
	}
	if c := cookieNamed(rec, "refresh_token"); c == nil || c.MaxAge >= 0 {
		t.Fatalf("refresh cookie should be cleared, got %+v", c)
	}
}

func TestLogoutWithoutRefreshCookie(t *testing.T) {
	svc := &fakeService{}
	h := RequireAuth(svc)(http.HandlerFunc(NewHandler(svc).Logout))

	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.Header.Set("Authorization", "Bearer good")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if svc.logoutReq != (input.LogoutRequest{}) {
		t.Fatalf("service got %+v, want an empty refresh token", svc.logoutReq)
	}
}
