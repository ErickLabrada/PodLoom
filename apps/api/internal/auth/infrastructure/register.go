package auth

import (
	"net/http"

	service "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	handler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/http"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/persistance"
	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
	"github.com/go-chi/chi/v5"
)

func Register(c *infrastructure.Container) (string, http.Handler) {
	r := chi.NewRouter()
	svc := NewAuthService(c)
	h := handler.NewHandler(svc)
	r.Post("/login", h.Login)
	r.Post("/refresh", h.Refresh)
	r.With(handler.RequireAuthAllowingPasswordChange(svc)).Post("/logout", h.Logout)
	return "/auth", r
}

// Other modules use it for RequireAuth / RequirePermission.
func NewAuthService(c *infrastructure.Container) interfaces.AuthInterface {
	repo := repository.NewRepository(c.Db)
	cache := repository.NewCacheRepository(c.Cache)
	return service.NewService(c.Config.JwtSecret, c.Config.AccessTokenTTL, c.Config.RefreshTokenTTL, c.Config.PermissionCacheGrace, repo, cache, c.Storage)
}
