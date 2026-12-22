package reviews

import (
	"context"

	cardsDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
	cardsInput "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto/input"
	projectsDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	projectsInput "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
)

// Implemented by the auth module's service.
type AccessChecker interface {
	HasPermissions(ctx context.Context, userID string, permissions ...string) (bool, error)
}

// Implemented by the projects module's service.
type ProjectReader interface {
	GetProject(ctx context.Context, req projectsInput.GetProjectRequest) (*projectsDtos.ProjectDto, error)
}

// Implemented by the cards module's service.
type CardReader interface {
	GetCard(ctx context.Context, req cardsInput.GetCardRequest) (*cardsDtos.CardDto, error)
}
