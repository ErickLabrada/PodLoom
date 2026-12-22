package reviews

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto"
)

// Reviews of deleted cards and projects come back as pgx.ErrNoRows.
type ReviewsRepository interface {
	// Open reviews of each user in every project; users without any may be missing.
	OpenReviewCounts(ctx context.Context, userIDs []string) (map[string]int, error)
	// Copies the current questions. Fails with pgx.ErrNoRows when the card left
	// In process or already has an open review.
	CreateReview(ctx context.Context, review dtos.NewReviewDto) (*dtos.ReviewDto, error)
	// Open ones first, oldest first; then the finished ones, newest first.
	ListReviews(ctx context.Context, reviewerID string) ([]dtos.ReviewDto, error)
	GetReview(ctx context.Context, id string) (*dtos.ReviewDto, error)
	// Puts the review in progress. Fails with pgx.ErrNoRows once it is done.
	AnswerQuestion(ctx context.Context, reviewID, id, answer, feedback string) (*dtos.ReviewDto, error)
	// Passing moves the card to Done. Fails with pgx.ErrNoRows when the review is
	// done already or its answers no longer match passed.
	FinishReview(ctx context.Context, review dtos.ReviewDto, passed bool, feedback string) (*dtos.ReviewDto, error)
}
