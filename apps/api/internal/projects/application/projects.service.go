package projects

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	commonService "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application"
	commonInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
)

const (
	createPermission = "projects:create"
	// Edit the projects one manages.
	managePermission = "projects:manage"
	// See and edit every project, choose managers and delete projects.
	adminPermission = "projects:admin"

	maxTitleLength       = 120
	maxDescriptionLength = 5000
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type Service struct {
	repository interfaces.ProjectsRepository
	access     interfaces.AccessChecker
	storage    commonInterfaces.StorageRepository
}

func NewService(repository interfaces.ProjectsRepository, access interfaces.AccessChecker, storage commonInterfaces.StorageRepository) interfaces.ProjectsInterface {
	return &Service{repository: repository, access: access, storage: storage}
}

func (s *Service) ListProjects(ctx context.Context, req input.ListProjectsRequest) ([]dtos.ProjectDto, error) {
	actor, err := s.actor(ctx, req.ActorID)
	if err != nil {
		return nil, err
	}
	userID := req.ActorID
	if actor.admin {
		userID = ""
	}
	projects, err := s.repository.ListProjects(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range projects {
		actor.present(&projects[i])
	}
	return projects, nil
}

func (s *Service) GetProject(ctx context.Context, req input.GetProjectRequest) (*dtos.ProjectDto, error) {
	project, _, err := s.project(ctx, req.ID, req.ActorID)
	return project, err
}

func (s *Service) CreateProject(ctx context.Context, req input.CreateProjectRequest) (*dtos.ProjectDto, error) {
	actor, err := s.actor(ctx, req.ActorID)
	if err != nil {
		return nil, err
	}
	title, description, err := validateProject(req.Title, req.Description)
	if err != nil {
		return nil, err
	}

	managerID := strings.ToLower(strings.TrimSpace(req.ManagerID))
	if managerID == "" {
		managerID = req.ActorID
	}
	if managerID != req.ActorID && !actor.admin {
		return nil, ErrForbidden
	}
	if err := s.checkManager(ctx, managerID); err != nil {
		return nil, err
	}
	memberIDs, err := s.memberIDs(ctx, req.MemberIDs, managerID)
	if err != nil {
		return nil, err
	}

	project, err := s.repository.CreateProject(ctx, dtos.NewProjectDto{Title: title, Description: description, ManagerID: managerID, MemberIDs: memberIDs})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUnknownUser
	}
	return presented(actor, project, err)
}

func (s *Service) UpdateProject(ctx context.Context, req input.UpdateProjectRequest) (*dtos.ProjectDto, error) {
	project, actor, err := s.editable(ctx, req.ID, req.ActorID)
	if err != nil {
		return nil, err
	}
	title, description := project.Title, project.Description
	if req.Title != nil {
		title = *req.Title
	}
	if req.Description != nil {
		description = *req.Description
	}
	if title, description, err = validateProject(title, description); err != nil {
		return nil, err
	}
	project, err = s.repository.UpdateProject(ctx, project.ID, title, description)
	return presented(actor, project, err)
}

func (s *Service) SetProjectMembers(ctx context.Context, req input.SetProjectMembersRequest) (*dtos.ProjectDto, error) {
	project, actor, err := s.editable(ctx, req.ID, req.ActorID)
	if err != nil {
		return nil, err
	}
	memberIDs, err := s.memberIDs(ctx, req.MemberIDs, project.Manager.ID)
	if err != nil {
		return nil, err
	}
	project, err = s.repository.SetMembers(ctx, project.ID, memberIDs)
	return presented(actor, project, err)
}

func (s *Service) SetProjectManager(ctx context.Context, req input.SetProjectManagerRequest) (*dtos.ProjectDto, error) {
	project, actor, err := s.administrable(ctx, req.ID, req.ActorID)
	if err != nil {
		return nil, err
	}
	managerID := strings.ToLower(strings.TrimSpace(req.ManagerID))
	if err := s.checkManager(ctx, managerID); err != nil {
		return nil, err
	}
	project, err = s.repository.SetManager(ctx, project.ID, managerID)
	return presented(actor, project, err)
}

func (s *Service) DeleteProject(ctx context.Context, req input.DeleteProjectRequest) error {
	project, _, err := s.administrable(ctx, req.ID, req.ActorID)
	if err != nil {
		return err
	}
	return mapRepositoryError(s.repository.DeleteProject(ctx, project.ID))
}

// For choosing managers and members, so managers don't need users:read.
func (s *Service) ListPeople(ctx context.Context, req input.ListPeopleRequest) ([]dtos.PersonDto, error) {
	allowed := false
	for _, permission := range []string{createPermission, managePermission, adminPermission} {
		ok, err := s.access.HasPermissions(ctx, req.ActorID, permission)
		if err != nil {
			return nil, err
		}
		allowed = allowed || ok
	}
	if !allowed {
		return nil, ErrForbidden
	}
	people, err := s.repository.ListPeople(ctx)
	if err != nil {
		return nil, err
	}
	for i := range people {
		presentPerson(&people[i])
	}
	return people, nil
}

func (s *Service) AddDocumentLink(ctx context.Context, req input.AddDocumentLinkRequest) (*dtos.ProjectDto, error) {
	project, actor, err := s.editable(ctx, req.ProjectID, req.ActorID)
	if err != nil {
		return nil, err
	}
	title, link, err := commonService.ParseDocumentLink(req.Title, req.Url)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	project, err = s.repository.AddDocument(ctx, project.ID, dtos.DocumentDto{Title: title, Url: link})
	return presented(actor, project, err)
}

func (s *Service) UploadDocument(ctx context.Context, req input.UploadDocumentRequest) (*dtos.ProjectDto, error) {
	project, actor, err := s.editable(ctx, req.ProjectID, req.ActorID)
	if err != nil {
		return nil, err
	}
	stored, err := commonService.StoreDocument(ctx, s.storage, "projects/"+project.ID, req.FileName, req.File, req.Size)
	if err != nil {
		return nil, err
	}
	project, err = s.repository.AddDocument(ctx, project.ID, dtos.DocumentDto{Title: stored.FileName, StorageKey: stored.StorageKey, FileName: stored.FileName, ContentType: stored.ContentType, Size: stored.Size})
	if err != nil {
		commonService.DiscardDocument(ctx, s.storage, stored.StorageKey)
	}
	return presented(actor, project, err)
}

func (s *Service) GetDocumentFile(ctx context.Context, req input.GetDocumentFileRequest) (*commonDtos.FileDto, error) {
	project, _, err := s.project(ctx, req.ProjectID, req.ActorID)
	if err != nil {
		return nil, err
	}
	for _, d := range project.Documents {
		if d.ID != strings.ToLower(req.ID) || d.StorageKey == "" {
			continue
		}
		body, err := s.storage.Get(ctx, d.StorageKey)
		if errors.Is(err, commonInterfaces.ErrObjectNotFound) {
			return nil, ErrDocumentNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("reading document: %w", err)
		}
		return &commonDtos.FileDto{Body: body, Name: d.FileName, ContentType: d.ContentType, Size: d.Size}, nil
	}
	return nil, ErrDocumentNotFound
}

func (s *Service) DeleteDocument(ctx context.Context, req input.DeleteDocumentRequest) (*dtos.ProjectDto, error) {
	project, actor, err := s.editable(ctx, req.ProjectID, req.ActorID)
	if err != nil {
		return nil, err
	}
	if !uuidPattern.MatchString(req.ID) {
		return nil, ErrDocumentNotFound
	}
	project, err = s.repository.DeleteDocument(ctx, project.ID, req.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDocumentNotFound
	}
	return presented(actor, project, err)
}

// What the caller may do across projects.
type actor struct {
	id     string
	manage bool
	admin  bool
}

func (s *Service) actor(ctx context.Context, id string) (actor, error) {
	manage, err := s.access.HasPermissions(ctx, id, managePermission)
	if err != nil {
		return actor{}, err
	}
	admin, err := s.access.HasPermissions(ctx, id, adminPermission)
	if err != nil {
		return actor{}, err
	}
	return actor{id: id, manage: manage, admin: admin}, nil
}

func (a actor) present(p *dtos.ProjectDto) {
	p.CanAdmin = a.admin
	p.CanEdit = a.admin || (a.manage && p.Manager.ID == a.id)
	presentPerson(&p.Manager)
	for i := range p.Members {
		presentPerson(&p.Members[i])
	}
	for i, d := range p.Documents {
		if d.StorageKey != "" {
			p.Documents[i].Url = "/projects/" + p.ID + "/documents/" + d.ID + "/file"
		}
	}
}

func presentPerson(p *dtos.PersonDto) {
	p.ProfilePictureUrl = commonMappers.ToAvatarUrl(p.ID, p.ProfilePictureKey)
}

func presented(a actor, project *dtos.ProjectDto, err error) (*dtos.ProjectDto, error) {
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	a.present(project)
	return project, nil
}

// Projects the caller can't see look like they don't exist.
func (s *Service) project(ctx context.Context, id, actorID string) (*dtos.ProjectDto, actor, error) {
	if !uuidPattern.MatchString(id) {
		return nil, actor{}, ErrProjectNotFound
	}
	a, err := s.actor(ctx, actorID)
	if err != nil {
		return nil, actor{}, err
	}
	project, err := s.repository.GetProject(ctx, id)
	if err != nil {
		return nil, actor{}, mapRepositoryError(err)
	}
	if !a.admin && !project.Involves(actorID) {
		return nil, actor{}, ErrProjectNotFound
	}
	a.present(project)
	return project, a, nil
}

func (s *Service) editable(ctx context.Context, id, actorID string) (*dtos.ProjectDto, actor, error) {
	project, a, err := s.project(ctx, id, actorID)
	if err == nil && !project.CanEdit {
		return nil, a, ErrForbidden
	}
	return project, a, err
}

func (s *Service) administrable(ctx context.Context, id, actorID string) (*dtos.ProjectDto, actor, error) {
	project, a, err := s.project(ctx, id, actorID)
	if err == nil && !project.CanAdmin {
		return nil, a, ErrForbidden
	}
	return project, a, err
}

func (s *Service) checkManager(ctx context.Context, id string) error {
	if !uuidPattern.MatchString(id) {
		return ErrUnknownUser
	}
	found, err := s.repository.FindPeople(ctx, []string{id})
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return ErrUnknownUser
	}
	if !found[0].CanManage {
		return ErrCannotManage
	}
	return nil
}

// Removes duplicates and the manager, and checks everyone exists.
func (s *Service) memberIDs(ctx context.Context, ids []string, managerID string) ([]string, error) {
	unique := []string{}
	seen := map[string]bool{managerID: true}
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if !uuidPattern.MatchString(id) {
			return nil, ErrUnknownUser
		}
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	if len(unique) == 0 {
		return unique, nil
	}
	found, err := s.repository.FindPeople(ctx, unique)
	if err != nil {
		return nil, err
	}
	if len(found) != len(unique) {
		return nil, ErrUnknownUser
	}
	return unique, nil
}

func validateProject(title, description string) (string, string, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	switch {
	case title == "":
		return "", "", fmt.Errorf("%w: title is required", ErrInvalidInput)
	case utf8.RuneCountInString(title) > maxTitleLength:
		return "", "", fmt.Errorf("%w: title must be at most %d characters", ErrInvalidInput, maxTitleLength)
	case utf8.RuneCountInString(description) > maxDescriptionLength:
		return "", "", fmt.Errorf("%w: description must be at most %d characters", ErrInvalidInput, maxDescriptionLength)
	}
	return title, description, nil
}

func mapRepositoryError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrProjectNotFound
	}
	return err
}
