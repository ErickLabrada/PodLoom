package projects

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
)

// Missing or deleted projects, users and documents come back as
// pgx.ErrNoRows. Deletes are soft.
type ProjectsRepository interface {
	// The projects a user manages or belongs to; every project for "".
	ListProjects(ctx context.Context, userID string) ([]dtos.ProjectDto, error)
	GetProject(ctx context.Context, id string) (*dtos.ProjectDto, error)
	CreateProject(ctx context.Context, project dtos.NewProjectDto) (*dtos.ProjectDto, error)
	UpdateProject(ctx context.Context, id, title, description string) (*dtos.ProjectDto, error)
	// A member who becomes the manager stops being listed as a member.
	SetManager(ctx context.Context, id, managerID string) (*dtos.ProjectDto, error)
	SetMembers(ctx context.Context, id string, memberIDs []string) (*dtos.ProjectDto, error)
	DeleteProject(ctx context.Context, id string) error
	AddDocument(ctx context.Context, projectID string, document dtos.DocumentDto) (*dtos.ProjectDto, error)
	DeleteDocument(ctx context.Context, projectID, id string) (*dtos.ProjectDto, error)
	ListPeople(ctx context.Context) ([]dtos.PersonDto, error)
	// Returns the users among the given ids that exist.
	FindPeople(ctx context.Context, ids []string) ([]dtos.PersonDto, error)
}
