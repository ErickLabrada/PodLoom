package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	service "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/mappers"
)

const (
	refreshCookieName = "refresh_token"
	refreshCookiePath = "/auth"

	maxJSONBytes = 64 << 10
)

type Handler struct {
	service interfaces.AuthInterface
}

func NewHandler(service interfaces.AuthInterface) *Handler {
	return &Handler{service: service}
}

func Routes(h *Handler, auth interfaces.AuthInterface) http.Handler {
	r := chi.NewRouter()
	r.Post("/login", h.Login)
	r.Post("/refresh", h.Refresh)
	r.With(RequireSessionAllowingPasswordChange(auth)).Post("/logout", h.Logout)
	r.With(RequireSession(auth)).Post("/api-key", h.GenerateApiKey)
	r.With(RequireSession(auth)).Delete("/api-key", h.DeleteApiKey)
	return r
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req input.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	tokens, err := h.service.Login(r.Context(), req)
	if err != nil {
		writeAuthError(w, err)
		return
	}

	setRefreshCookie(w, tokens.RefreshToken, tokens.RefreshExpiresAt)
	writeJSON(w, mappers.ToLoginResponse(true, "Access Granted", *tokens))
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil || cookie.Value == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	tokens, err := h.service.Refresh(r.Context(), input.RefreshRequest{RefreshToken: cookie.Value})
	if err != nil {
		clearRefreshCookie(w)
		writeAuthError(w, err)
		return
	}

	setRefreshCookie(w, tokens.RefreshToken, tokens.RefreshExpiresAt)
	writeJSON(w, mappers.ToRefreshResponse(true, "Token Refreshed", *tokens))
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	refreshToken := ""
	if cookie, err := r.Cookie(refreshCookieName); err == nil {
		refreshToken = cookie.Value
	}

	if err := h.service.Logout(r.Context(), claims, input.LogoutRequest{RefreshToken: refreshToken}); err != nil {
		writeAuthError(w, err)
		return
	}

	clearRefreshCookie(w)
	writeJSON(w, mappers.ToLogoutResponse(true, "Logged Out"))
}

func (h *Handler) GenerateApiKey(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req input.GenerateApiKeyRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.UserID = claims.UserID

	key, err := h.service.GenerateApiKey(r.Context(), req)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, mappers.ToGenerateApiKeyResponse(true, "API Key Generated", key))
}

func (h *Handler) DeleteApiKey(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.DeleteApiKeyRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.UserID = claims.UserID

	if err := h.service.DeleteApiKey(r.Context(), req); err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteApiKeyResponse(true, "API Key Deleted"))
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBytes)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, res any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(res)
}

func setRefreshCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     refreshCookiePath,
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		// Secure is off so the cookie works over plain http in local
		// development. Turn it on when the API is served over HTTPS.
		Secure: false,
	})
}

func clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidCredentials),
		errors.Is(err, service.ErrInvalidToken),
		errors.Is(err, service.ErrTokenRevoked),
		errors.Is(err, service.ErrInvalidApiKey):
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	case errors.Is(err, service.ErrWrongPassword):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, service.ErrNoApiKey):
		http.Error(w, err.Error(), http.StatusNotFound)
	default:
		fmt.Println("auth error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
