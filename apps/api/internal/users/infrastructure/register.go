package users

import (
	"net/http"

	authInfrastructure "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure"
	authRepository "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/persistance"
	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/users/application"
	handler "github.com/ErickLabrada/PodLoom/apps/api/internal/users/infrastructure/http"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/users/infrastructure/persistance"
)

func Register(c *infrastructure.Container) (string, http.Handler) {
	repo := repository.NewRepository(c.Db)
	// The auth module owns the cached user access; deleting a user clears it.
	accessCache := authRepository.NewCacheRepository(c.Cache)
	svc := service.NewService(repo, c.Storage, accessCache)
	h := handler.NewHandler(svc)
	return "/users", handler.Routes(h, authInfrastructure.NewAuthService(c))
}
