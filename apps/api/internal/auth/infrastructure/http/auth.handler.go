package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	service "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/mappers"
)

const (
	refreshCookieName = "refresh_token"
	refreshCookiePath = "/auth"
)

type Handler struct {
	service interfaces.AuthInterface
}

func NewHandler(service interfaces.AuthInterface) *Handler {
	return &Handler{service: service}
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
	writeJSON(w, mappers.ToLoginResponse(true, "Access Granted", tokens.AccessToken, tokens.UserID, tokens.Username, tokens.Roles))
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
	writeJSON(w, mappers.ToRefreshResponse(true, "Token Refreshed", tokens.AccessToken, tokens.UserID, tokens.Username, tokens.Roles))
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
		errors.Is(err, service.ErrTokenRevoked):
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	default:
		fmt.Println("auth error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
