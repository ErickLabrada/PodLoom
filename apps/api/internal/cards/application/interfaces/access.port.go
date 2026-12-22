package cards

import (
	"context"

	projectsDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	projectsInput "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
)

// Implemented by the auth module's service.
type AccessChecker interface {
	HasPermissions(ctx context.Context, userID string, permissions ...string) (bool, error)
}

// Implemented by the projects module's service, which hides the projects the
// caller can't see and says whether they can edit the others.
type ProjectReader interface {
	GetProject(ctx context.Context, req projectsInput.GetProjectRequest) (*projectsDtos.ProjectDto, error)
}
