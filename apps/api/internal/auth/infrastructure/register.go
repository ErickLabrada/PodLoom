package auth

import (
	"net/http"

	service "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	handler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/http"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/persistance"
	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
)

func Register(c *infrastructure.Container) (string, http.Handler) {
	svc := NewAuthService(c)
	return "/auth", handler.Routes(handler.NewHandler(svc), svc)
}

// Other modules use it for RequireAuth / RequirePermission.
func NewAuthService(c *infrastructure.Container) interfaces.AuthInterface {
	repo := repository.NewRepository(c.Db)
	cache := repository.NewCacheRepository(c.Cache)
	return service.NewService(c.Config.JwtSecret, c.Config.AccessTokenTTL, c.Config.RefreshTokenTTL, c.Config.PermissionCacheGrace, repo, cache, c.Storage)
}
