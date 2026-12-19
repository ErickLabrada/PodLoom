package permissions

import (
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto/output"
)

func ToListPermissionsResponse(success bool, msg string, permissions []dtos.PermissionDto) output.ListPermissionsResponse {
	data := make([]output.PermissionData, len(permissions))
	for i, p := range permissions {
		data[i] = output.PermissionData{ID: p.ID, Name: p.Name, Description: p.Description}
	}
	return output.ListPermissionsResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
		Data:         data,
	}
}
