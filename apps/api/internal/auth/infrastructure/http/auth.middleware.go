package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	service "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
)

const apiKeyHeader = "api-key"

type claimsKey struct{}

// Accepts an API key in the api-key header or a bearer access token; a key
// that is sent but not valid is rejected without trying the token.
//
// Accounts still on a temporary password get 403 until they change it; see
// RequireAuthAllowingPasswordChange for the routes they may use meanwhile.
func RequireAuth(service interfaces.AuthInterface) func(http.Handler) http.Handler {
	return requireAuth(service, true, true)
}

func RequireAuthAllowingPasswordChange(service interfaces.AuthInterface) func(http.Handler) http.Handler {
	return requireAuth(service, false, true)
}

// Only an access token will do: for routes an API key must not reach, such
// as replacing the key itself.
func RequireSession(service interfaces.AuthInterface) func(http.Handler) http.Handler {
	return requireAuth(service, true, false)
}

func RequireSessionAllowingPasswordChange(service interfaces.AuthInterface) func(http.Handler) http.Handler {
	return requireAuth(service, false, false)
}

func requireAuth(service interfaces.AuthInterface, blockPendingPasswordChange, allowApiKey bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := authenticate(service, r, allowApiKey)
			if err != nil {
				writeAuthError(w, err)
				return
			}

			if blockPendingPasswordChange {
				must, err := service.MustChangePassword(r.Context(), claims.UserID)
				if err != nil {
					fmt.Println("password change check failed:", err)
					http.Error(w, "internal server error", http.StatusInternalServerError)
					return
				}
				if must {
					w.Header().Set("Content-Type", "application/json")
					w.Header().Set("Cache-Control", "no-store")
					w.WriteHeader(http.StatusForbidden)
					_ = json.NewEncoder(w).Encode(commonMappers.ToBaseResponse(false, "password change required"))
					return
				}
			}

			ctx := context.WithValue(r.Context(), claimsKey{}, *claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func authenticate(auth interfaces.AuthInterface, r *http.Request, allowApiKey bool) (*dtos.TokenClaimsDto, error) {
	if key := r.Header.Get(apiKeyHeader); allowApiKey && key != "" {
		return auth.ValidateApiKey(r.Context(), key)
	}
	token, ok := bearerToken(r)
	if !ok {
		return nil, service.ErrInvalidToken
	}
	return auth.ValidateAccessToken(r.Context(), token)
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
