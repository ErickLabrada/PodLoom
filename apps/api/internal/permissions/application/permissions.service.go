package permissions

import (
	"context"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto/input"
)

type Service struct {
	repository interfaces.PermissionsRepository
}

func NewService(repository interfaces.PermissionsRepository) interfaces.PermissionsInterface {
	return &Service{repository: repository}
}

func (s *Service) ListPermissions(ctx context.Context, _ input.ListPermissionsRequest) ([]dtos.PermissionDto, error) {
	permissions, err := s.repository.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	if permissions == nil {
		permissions = []dtos.PermissionDto{}
	}
	return permissions, nil
}
