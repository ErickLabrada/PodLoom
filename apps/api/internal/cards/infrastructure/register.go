package cards

import (
	"net/http"

	authInfrastructure "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/application/interfaces"
	handler "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/infrastructure/http"
	repository "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/infrastructure/persistance"
	"github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure"
	projectsInfrastructure "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/infrastructure"
)

// NewCardsService is also how the reviews module reads a card.
func NewCardsService(c *infrastructure.Container) interfaces.CardsInterface {
	return service.NewService(repository.NewRepository(c.Db), projectsInfrastructure.NewProjectsService(c), authInfrastructure.NewAuthService(c), c.Storage)
}

func Register(c *infrastructure.Container) (string, http.Handler) {
	return handler.Prefix, handler.Routes(handler.NewHandler(NewCardsService(c)), authInfrastructure.NewAuthService(c))
}
