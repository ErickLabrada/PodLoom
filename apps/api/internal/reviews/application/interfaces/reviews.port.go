package reviews

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto/input"
)

type ReviewsInterface interface {
	// The ones assigned to whoever is asking.
	ListReviews(ctx context.Context, req input.ListReviewsRequest) ([]dtos.ReviewDto, error)
	RequestReview(ctx context.Context, req input.RequestReviewRequest) (*dtos.ReviewDto, error)
	GetReview(ctx context.Context, req input.GetReviewRequest) (*dtos.ReviewDto, error)
	AnswerQuestion(ctx context.Context, req input.AnswerQuestionRequest) (*dtos.ReviewDto, error)
	FinishReview(ctx context.Context, req input.FinishReviewRequest) (*dtos.ReviewDto, error)
}
