package auth

import (
	"net/http"

	service "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	handler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/http"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/persistance"
	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
	"github.com/go-chi/chi/v5"
)

func Register(c *infrastructure.Container) (string, http.Handler) {
	r := chi.NewRouter()
	repo := repository.NewRepository(c.Db)
	cache := repository.NewCacheRepository(c.Cache)
	svc := service.NewService(c.Config.JwtSecret, c.Config.AccessTokenTTL, c.Config.RefreshTokenTTL, c.Config.PermissionCacheGrace, repo, cache)
	h := handler.NewHandler(svc)
	r.Post("/login", h.Login)
	r.Post("/refresh", h.Refresh)
	r.With(handler.RequireAuth(svc)).Post("/logout", h.Logout)
	return "/auth", r
}
