package roles

import (
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto/output"
)

func ToRoleData(role dtos.RoleDto) output.RoleData {
	permissions := make([]output.PermissionData, len(role.Permissions))
	for i, p := range role.Permissions {
		permissions[i] = output.PermissionData{ID: p.ID, Name: p.Name, Description: p.Description}
	}
	return output.RoleData{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		System:      role.System,
		UserCount:   role.UserCount,
		Permissions: permissions,
	}
}

func ToListRolesResponse(success bool, msg string, roles []dtos.RoleDto) output.ListRolesResponse {
	data := make([]output.RoleData, len(roles))
	for i, role := range roles {
		data[i] = ToRoleData(role)
	}
	return output.ListRolesResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: data}
}

func ToGetRoleResponse(success bool, msg string, role dtos.RoleDto) output.GetRoleResponse {
	return output.GetRoleResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToRoleData(role)}
}

func ToCreateRoleResponse(success bool, msg string, role dtos.RoleDto) output.CreateRoleResponse {
	return output.CreateRoleResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToRoleData(role)}
}

func ToUpdateRoleResponse(success bool, msg string, role dtos.RoleDto) output.UpdateRoleResponse {
	return output.UpdateRoleResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToRoleData(role)}
}

func ToSetRolePermissionsResponse(success bool, msg string, role dtos.RoleDto) output.SetRolePermissionsResponse {
	return output.SetRolePermissionsResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToRoleData(role)}
}

func ToDeleteRoleResponse(success bool, msg string, deleted dtos.DeletedRoleDto) output.DeleteRoleResponse {
	return output.DeleteRoleResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
		Data:         output.DeletedRoleData{AffectedUsers: deleted.AffectedUsers},
	}
}
