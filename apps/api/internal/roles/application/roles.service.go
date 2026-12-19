package roles

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto/input"
)

const (
	// The seed creates it with every permission; it can't be changed here.
	SystemRoleName = "Admin"

	maxNameLength        = 50
	maxDescriptionLength = 200
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type Service struct {
	repository interfaces.RolesRepository
	cache      interfaces.CacheRepository
}

func NewService(repository interfaces.RolesRepository, cache interfaces.CacheRepository) interfaces.RolesInterface {
	return &Service{repository: repository, cache: cache}
}

func (s *Service) ListRoles(ctx context.Context, _ input.ListRolesRequest) ([]dtos.RoleDto, error) {
	roles, err := s.repository.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		roles = []dtos.RoleDto{}
	}
	for i := range roles {
		markSystem(&roles[i])
	}
	return roles, nil
}

func (s *Service) GetRole(ctx context.Context, req input.GetRoleRequest) (*dtos.RoleDto, error) {
	return s.role(ctx, req.ID)
}

func (s *Service) CreateRole(ctx context.Context, req input.CreateRoleRequest) (*dtos.RoleDto, error) {
	name, description, err := validateRole(req.Name, req.Description)
	if err != nil {
		return nil, err
	}
	permissionIDs, err := s.permissionIDs(ctx, req.PermissionIDs)
	if err != nil {
		return nil, err
	}
	role, err := s.repository.CreateRole(ctx, name, description, permissionIDs)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	markSystem(role)
	return role, nil
}

func (s *Service) UpdateRole(ctx context.Context, req input.UpdateRoleRequest) (*dtos.RoleDto, error) {
	role, err := s.role(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	name, description := role.Name, role.Description
	if req.Name != nil {
		name = *req.Name
	}
	if req.Description != nil {
		description = *req.Description
	}
	name, description, err = validateRole(name, description)
	if err != nil {
		return nil, err
	}
	if role.System && name != role.Name {
		return nil, ErrSystemRole
	}

	updated, err := s.repository.UpdateRole(ctx, role.ID, name, description)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	// The auth cache keeps the role's name too.
	if err := s.cache.DeleteRole(ctx, role.ID); err != nil {
		return nil, fmt.Errorf("clearing cached role: %w", err)
	}
	markSystem(updated)
	return updated, nil
}

func (s *Service) SetRolePermissions(ctx context.Context, req input.SetRolePermissionsRequest) (*dtos.RoleDto, error) {
	role, err := s.role(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if role.System {
		return nil, ErrSystemRole
	}
	permissionIDs, err := s.permissionIDs(ctx, req.PermissionIDs)
	if err != nil {
		return nil, err
	}

	updated, err := s.repository.SetRolePermissions(ctx, role.ID, permissionIDs)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	// Cached roles never expire, so the change only applies once this is gone.
	if err := s.cache.DeleteRole(ctx, role.ID); err != nil {
		return nil, fmt.Errorf("clearing cached role: %w", err)
	}
	markSystem(updated)
	return updated, nil
}

func (s *Service) DeleteRole(ctx context.Context, req input.DeleteRoleRequest) (*dtos.DeletedRoleDto, error) {
	role, err := s.role(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if role.System {
		return nil, ErrSystemRole
	}

	affected, err := s.repository.DeleteRole(ctx, role.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.cache.DeleteRole(ctx, role.ID); err != nil {
		return nil, fmt.Errorf("clearing cached role: %w", err)
	}
	for _, userID := range affected {
		if err := s.cache.DeleteUserAccess(ctx, userID); err != nil {
			return nil, fmt.Errorf("clearing cached access: %w", err)
		}
	}
	return &dtos.DeletedRoleDto{AffectedUsers: len(affected)}, nil
}

func (s *Service) role(ctx context.Context, id string) (*dtos.RoleDto, error) {
	if !uuidPattern.MatchString(id) {
		return nil, ErrRoleNotFound
	}
	role, err := s.repository.GetRole(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	markSystem(role)
	return role, nil
}

// Removes duplicates and checks every id names a seeded permission.
func (s *Service) permissionIDs(ctx context.Context, ids []string) ([]string, error) {
	unique := []string{}
	seen := map[string]bool{}
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if !uuidPattern.MatchString(id) {
			return nil, ErrUnknownPermission
		}
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	if len(unique) == 0 {
		return unique, nil
	}
	found, err := s.repository.FindPermissionIDs(ctx, unique)
	if err != nil {
		return nil, err
	}
	if len(found) != len(unique) {
		return nil, ErrUnknownPermission
	}
	return unique, nil
}

func validateRole(name, description string) (string, string, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	switch {
	case name == "":
		return "", "", fmt.Errorf("%w: name is required", ErrInvalidInput)
	case utf8.RuneCountInString(name) > maxNameLength:
		return "", "", fmt.Errorf("%w: name must be at most %d characters", ErrInvalidInput, maxNameLength)
	case utf8.RuneCountInString(description) > maxDescriptionLength:
		return "", "", fmt.Errorf("%w: description must be at most %d characters", ErrInvalidInput, maxDescriptionLength)
	}
	return name, description, nil
}

func markSystem(role *dtos.RoleDto) {
	role.System = role.Name == SystemRoleName
	if role.Permissions == nil {
		role.Permissions = []dtos.PermissionDto{}
	}
}

func mapRepositoryError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRoleNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrRoleNameTaken
	}
	return err
}
