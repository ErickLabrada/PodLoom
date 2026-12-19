package roles

import (
	"errors"
	"fmt"
)

var (
	ErrRoleNotFound      = errors.New("role not found")
	ErrRoleNameTaken     = errors.New("a role with this name already exists")
	ErrSystemRole        = errors.New("the Admin role can't be renamed, deleted or have its permissions changed")
	ErrInvalidInput      = errors.New("invalid input")
	ErrUnknownPermission = fmt.Errorf("%w: unknown permission", ErrInvalidInput)
)
