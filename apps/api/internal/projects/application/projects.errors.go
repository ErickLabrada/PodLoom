package projects

import (
	"errors"
	"fmt"

	commonService "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application"
)

var (
	ErrProjectNotFound  = errors.New("project not found")
	ErrDocumentNotFound = errors.New("document not found")
	ErrForbidden        = errors.New("you don't have permission to do this in this project")
	ErrInvalidInput     = errors.New("invalid input")
	ErrFileTooLarge     = commonService.ErrFileTooLarge
	ErrUnsupportedFile  = commonService.ErrUnsupportedFile

	ErrUnknownUser  = fmt.Errorf("%w: unknown user", ErrInvalidInput)
	ErrCannotManage = fmt.Errorf("%w: this user doesn't have permission to manage projects", ErrInvalidInput)
)
