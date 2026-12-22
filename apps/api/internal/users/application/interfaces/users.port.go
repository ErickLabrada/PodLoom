package users

import (
	"context"

	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto/input"
)

type UsersInterface interface {
	ListUsers(ctx context.Context, req input.ListUsersRequest) (*dtos.UserPageDto, error)
	GetUser(ctx context.Context, req input.GetUserRequest) (*dtos.UserDto, error)
	CreateUser(ctx context.Context, req input.CreateUserRequest) (*dtos.CreatedUserDto, error)
	DeleteUser(ctx context.Context, req input.DeleteUserRequest) error
	SetUserRoles(ctx context.Context, req input.SetUserRolesRequest) (*dtos.UserDto, error)
	ListUserPermissions(ctx context.Context, req input.ListUserPermissionsRequest) ([]dtos.GrantDto, error)
	GrantUserPermission(ctx context.Context, req input.GrantUserPermissionRequest) ([]dtos.GrantDto, error)
	RevokeUserPermission(ctx context.Context, req input.RevokeUserPermissionRequest) ([]dtos.GrantDto, error)
	GetMe(ctx context.Context, req input.GetMeRequest) (*dtos.UserDto, error)
	UpdateMe(ctx context.Context, req input.UpdateMeRequest) (*dtos.UserDto, error)
	ChangePassword(ctx context.Context, req input.ChangePasswordRequest) error
	UploadAvatar(ctx context.Context, req input.UploadAvatarRequest) (*dtos.UserDto, error)
	GetAvatar(ctx context.Context, req input.GetAvatarRequest) (*commonDtos.FileDto, error)
	DeleteAvatar(ctx context.Context, req input.DeleteAvatarRequest) (*dtos.UserDto, error)
}
