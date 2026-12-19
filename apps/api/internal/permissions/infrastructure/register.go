package permissions

import (
	"net/http"

	authInfrastructure "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure"
	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/application"
	handler "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/infrastructure/http"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/infrastructure/persistance"
)

func Register(c *infrastructure.Container) (string, http.Handler) {
	svc := service.NewService(repository.NewRepository(c.Db))
	return "/permissions", handler.Routes(handler.NewHandler(svc), authInfrastructure.NewAuthService(c))
}
