package users

import (
	"errors"
	"fmt"
)

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrEmailTaken       = errors.New("email already in use")
	ErrUsernameTaken    = errors.New("username already taken")
	ErrInvalidInput     = errors.New("invalid input")
	ErrCannotDeleteSelf = errors.New("you can't delete your own account")
	ErrManagesProjects  = errors.New("this user manages a project; choose another manager for it first")
	ErrWrongPassword    = errors.New("current password is incorrect")
	ErrFileTooLarge     = errors.New("file is larger than 2 MB")
	ErrAvatarNotFound   = errors.New("this user has no profile picture")
	ErrUnsupportedImage = errors.New("file must be a PNG, JPEG or WebP image")

	ErrUnknownRole          = fmt.Errorf("%w: unknown role", ErrInvalidInput)
	ErrUnknownPermission    = fmt.Errorf("%w: unknown permission", ErrInvalidInput)
	ErrCannotRemoveOwnAdmin = errors.New("you can't remove the Admin role from your own account")
)
