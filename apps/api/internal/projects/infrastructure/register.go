package projects

import (
	"net/http"

	authInfrastructure "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure"
	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application/interfaces"
	handler "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/infrastructure/http"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/infrastructure/persistance"
)

// NewProjectsService is also how other modules check who sees and edits a
// project.
func NewProjectsService(c *infrastructure.Container) interfaces.ProjectsInterface {
	return service.NewService(repository.NewRepository(c.Db), authInfrastructure.NewAuthService(c), c.Storage)
}

func Register(c *infrastructure.Container) (string, http.Handler) {
	return "/projects", handler.Routes(handler.NewHandler(NewProjectsService(c)), authInfrastructure.NewAuthService(c))
}
