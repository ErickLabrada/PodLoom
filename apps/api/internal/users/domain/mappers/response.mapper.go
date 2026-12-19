package users

import (
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto/output"
)

func ToUserData(user dtos.UserDto) output.UserData {
	roles := make([]output.RoleData, len(user.Roles))
	for i, r := range user.Roles {
		roles[i] = output.RoleData{ID: r.ID, Name: r.Name}
	}
	return output.UserData{
		ID:                 user.ID,
		Username:           user.Username,
		Email:              user.Email,
		Names:              user.Names,
		LastNames:          user.LastNames,
		ProfilePictureUrl:  user.ProfilePictureUrl,
		Roles:              roles,
		Permissions:        ToGrantData(user.Permissions),
		MustChangePassword: user.MustChangePassword,
		CreatedAt:          user.CreatedAt,
	}
}

func ToListUsersResponse(success bool, msg string, page dtos.UserPageDto) output.ListUsersResponse {
	users := make([]output.UserData, len(page.Users))
	for i, user := range page.Users {
		users[i] = ToUserData(user)
	}
	return output.ListUsersResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
		Data: output.ListUsersData{
			Users:  users,
			Total:  page.Total,
			Limit:  page.Limit,
			Offset: page.Offset,
		},
	}
}

func ToGetUserResponse(success bool, msg string, user dtos.UserDto) output.GetUserResponse {
	return output.GetUserResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToUserData(user)}
}

func ToCreateUserResponse(success bool, msg string, created dtos.CreatedUserDto) output.CreateUserResponse {
	return output.CreateUserResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
		Data: output.CreateUserData{
			User:     ToUserData(created.User),
			Password: created.Password,
		},
	}
}

func ToDeleteUserResponse(success bool, msg string) output.DeleteUserResponse {
	return output.DeleteUserResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg)}
}

func ToGetMeResponse(success bool, msg string, user dtos.UserDto) output.GetMeResponse {
	return output.GetMeResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToUserData(user)}
}

func ToUpdateMeResponse(success bool, msg string, user dtos.UserDto) output.UpdateMeResponse {
	return output.UpdateMeResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToUserData(user)}
}

func ToChangePasswordResponse(success bool, msg string) output.ChangePasswordResponse {
	return output.ChangePasswordResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg)}
}

func ToUploadAvatarResponse(success bool, msg string, user dtos.UserDto) output.UploadAvatarResponse {
	return output.UploadAvatarResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToUserData(user)}
}

func ToDeleteAvatarResponse(success bool, msg string, user dtos.UserDto) output.DeleteAvatarResponse {
	return output.DeleteAvatarResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToUserData(user)}
}

func ToGrantData(grants []dtos.GrantDto) []output.GrantData {
	data := make([]output.GrantData, len(grants))
	for i, g := range grants {
		data[i] = output.GrantData{PermissionID: g.PermissionID, Name: g.Name, ExpiresAt: g.ExpiresAt}
	}
	return data
}

func ToSetUserRolesResponse(success bool, msg string, user dtos.UserDto) output.SetUserRolesResponse {
	return output.SetUserRolesResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToUserData(user)}
}

func ToListUserPermissionsResponse(success bool, msg string, grants []dtos.GrantDto) output.ListUserPermissionsResponse {
	return output.ListUserPermissionsResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToGrantData(grants)}
}

func ToGrantUserPermissionResponse(success bool, msg string, grants []dtos.GrantDto) output.GrantUserPermissionResponse {
	return output.GrantUserPermissionResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToGrantData(grants)}
}

func ToRevokeUserPermissionResponse(success bool, msg string, grants []dtos.GrantDto) output.RevokeUserPermissionResponse {
	return output.RevokeUserPermissionResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToGrantData(grants)}
}
