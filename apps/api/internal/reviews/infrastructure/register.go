package reviews

import (
	"net/http"

	authInfrastructure "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure"
	cardsInfrastructure "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/infrastructure"
	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
	projectsInfrastructure "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/infrastructure"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/application"
	handler "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/infrastructure/http"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/infrastructure/persistance"
)

func Register(c *infrastructure.Container) (string, http.Handler) {
	auth := authInfrastructure.NewAuthService(c)
	svc := service.NewService(repository.NewRepository(c.Db), cardsInfrastructure.NewCardsService(c), projectsInfrastructure.NewProjectsService(c), auth)
	return "/reviews", handler.Routes(handler.NewHandler(svc), auth)
}
