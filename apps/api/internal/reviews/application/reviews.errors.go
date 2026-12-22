package reviews

import (
	"errors"

	cardsService "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/application"
)

var (
	ErrReviewNotFound   = errors.New("review not found")
	ErrQuestionNotFound = errors.New("question not found")
	ErrCardNotFound     = cardsService.ErrCardNotFound
	ErrForbidden        = errors.New("you don't have permission to do this with this review")
	ErrInvalidInput     = errors.New("invalid input")
	ErrCommitRequired   = errors.New("add at least one commit link before requesting a review")
	ErrNotInProcess     = errors.New("only cards in In process can be reviewed")
	ErrReviewOpen       = errors.New("this card is already being reviewed")
	ErrReviewDone       = errors.New("this review is already finished")
	ErrUnanswered       = errors.New("answer every question before finishing the review")
	ErrNoReviewer       = errors.New("nobody in this project can review cards")
)
