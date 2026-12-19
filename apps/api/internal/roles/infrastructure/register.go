package roles

import (
	"net/http"

	authInfrastructure "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure"
	authRepository "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/persistance"
	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/application"
	handler "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/infrastructure/http"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/infrastructure/persistance"
)

func Register(c *infrastructure.Container) (string, http.Handler) {
	// The auth module caches roles and user access; changes here clear them.
	accessCache := authRepository.NewCacheRepository(c.Cache)
	svc := service.NewService(repository.NewRepository(c.Db), accessCache)
	return "/roles", handler.Routes(handler.NewHandler(svc), authInfrastructure.NewAuthService(c))
}
