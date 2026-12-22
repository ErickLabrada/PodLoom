package cards

import (
	"errors"
	"fmt"

	commonService "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application"
)

var (
	ErrProjectNotFound  = errors.New("project not found")
	ErrCardNotFound     = errors.New("card not found")
	ErrCardPartNotFound = errors.New("this is no longer on the card")
	ErrForbidden        = errors.New("you don't have permission to do this with this card")
	ErrInvalidInput     = errors.New("invalid input")
	ErrCommitRequired   = errors.New("a card needs at least one commit link to go past In process")
	ErrReviewRequired   = errors.New("a card needs to pass a review to go past In process")
	ErrFileTooLarge     = commonService.ErrFileTooLarge
	ErrUnsupportedFile  = commonService.ErrUnsupportedFile

	ErrNotInProject = fmt.Errorf("%w: only the project's manager and members can be assigned", ErrInvalidInput)
)
