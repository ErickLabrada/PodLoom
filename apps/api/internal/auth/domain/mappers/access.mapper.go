package auth

import (
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
)

func ToUserAccess(user *dtos.UserDto) dtos.UserAccessDto {
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roles = append(roles, role.ID)
	}

	return dtos.UserAccessDto{
		UserID:             user.ID,
		Roles:              roles,
		Permissions:        user.Permissions,
		MustChangePassword: user.MustChangePassword,
	}
}
