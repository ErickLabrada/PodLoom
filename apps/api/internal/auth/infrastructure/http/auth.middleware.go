package auth

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
)

type claimsKey struct{}

func RequireAuth(service interfaces.AuthInterface) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := bearerToken(r)
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			claims, err := service.ValidateAccessToken(r.Context(), token)
			if err != nil {
				writeAuthError(w, err)
				return
			}

			ctx := context.WithValue(r.Context(), claimsKey{}, *claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func ClaimsFromContext(ctx context.Context) (dtos.TokenClaimsDto, bool) {
	claims, ok := ctx.Value(claimsKey{}).(dtos.TokenClaimsDto)
	return claims, ok
}

// Must run after RequireAuth. The caller needs every listed permission.
func RequirePermission(service interfaces.AuthInterface, permissions ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			allowed, err := service.HasPermissions(r.Context(), claims.UserID, permissions...)
			if err != nil {
				fmt.Println("permission check failed:", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			if !allowed {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func bearerToken(r *http.Request) (string, bool) {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}
