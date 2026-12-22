package projects

import (
	"context"

	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
)

type ProjectsInterface interface {
	ListProjects(ctx context.Context, req input.ListProjectsRequest) ([]dtos.ProjectDto, error)
	GetProject(ctx context.Context, req input.GetProjectRequest) (*dtos.ProjectDto, error)
	CreateProject(ctx context.Context, req input.CreateProjectRequest) (*dtos.ProjectDto, error)
	UpdateProject(ctx context.Context, req input.UpdateProjectRequest) (*dtos.ProjectDto, error)
	DeleteProject(ctx context.Context, req input.DeleteProjectRequest) error
	SetProjectMembers(ctx context.Context, req input.SetProjectMembersRequest) (*dtos.ProjectDto, error)
	SetProjectManager(ctx context.Context, req input.SetProjectManagerRequest) (*dtos.ProjectDto, error)
	ListPeople(ctx context.Context, req input.ListPeopleRequest) ([]dtos.PersonDto, error)
	AddDocumentLink(ctx context.Context, req input.AddDocumentLinkRequest) (*dtos.ProjectDto, error)
	UploadDocument(ctx context.Context, req input.UploadDocumentRequest) (*dtos.ProjectDto, error)
	GetDocumentFile(ctx context.Context, req input.GetDocumentFileRequest) (*commonDtos.FileDto, error)
	DeleteDocument(ctx context.Context, req input.DeleteDocumentRequest) (*dtos.ProjectDto, error)
}
