package reviews

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	cardsService "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/application"
	cardsDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
	cardsInput "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto/input"
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
	projectsService "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application"
	projectsDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	projectsInput "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto/input"
)

const (
	performPermission = "reviews:perform"
	maxFeedbackLength = 5000
)

var (
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

	// "" takes an answer back.
	answers = []string{"", dtos.AnswerComply, dtos.AnswerNotComply, dtos.AnswerNotApplicable}
)

type Service struct {
	repository interfaces.ReviewsRepository
	cards      interfaces.CardReader
	projects   interfaces.ProjectReader
	access     interfaces.AccessChecker
}

func NewService(repository interfaces.ReviewsRepository, cards interfaces.CardReader, projects interfaces.ProjectReader, access interfaces.AccessChecker) interfaces.ReviewsInterface {
	return &Service{repository: repository, cards: cards, projects: projects, access: access}
}

func (s *Service) ListReviews(ctx context.Context, req input.ListReviewsRequest) ([]dtos.ReviewDto, error) {
	reviews, err := s.repository.ListReviews(ctx, req.ActorID)
	if err != nil {
		return nil, err
	}
	for i := range reviews {
		if err := s.present(ctx, &reviews[i], req.ActorID); err != nil {
			return nil, err
		}
	}
	return reviews, nil
}

func (s *Service) RequestReview(ctx context.Context, req input.RequestReviewRequest) (*dtos.ReviewDto, error) {
	card, err := s.cards.GetCard(ctx, cardsInput.GetCardRequest{ProjectID: req.ProjectID, ActorID: req.ActorID, ID: req.CardID})
	if errors.Is(err, cardsService.ErrProjectNotFound) {
		return nil, ErrCardNotFound
	}
	if err != nil {
		return nil, err
	}
	switch {
	// Editors, and the assigned devs who add the commits.
	case !card.CanCommit:
		return nil, ErrForbidden
	case card.Column != cardsDtos.ColumnInProcess:
		return nil, ErrNotInProcess
	case card.CommitCount == 0:
		return nil, ErrCommitRequired
	case card.InReview():
		return nil, ErrReviewOpen
	}

	project, err := s.projects.GetProject(ctx, projectsInput.GetProjectRequest{ID: req.ProjectID, ActorID: req.ActorID})
	if err != nil {
		return nil, err
	}
	reviewer, err := s.pickReviewer(ctx, project, card)
	if err != nil {
		return nil, err
	}
	review, err := s.repository.CreateReview(ctx, dtos.NewReviewDto{ProjectID: project.ID, CardID: card.ID, ReviewerID: reviewer.ID, ReviewerUsername: reviewer.Username, RequestedBy: req.ActorID})
	return s.presented(ctx, review, err, ErrNotInProcess, req.ActorID)
}

func (s *Service) GetReview(ctx context.Context, req input.GetReviewRequest) (*dtos.ReviewDto, error) {
	if !uuidPattern.MatchString(req.ID) {
		return nil, ErrReviewNotFound
	}
	review, err := s.repository.GetReview(ctx, req.ID)
	if err != nil {
		return nil, mapNoRows(err, ErrReviewNotFound)
	}
	_, err = s.projects.GetProject(ctx, projectsInput.GetProjectRequest{ID: review.ProjectID, ActorID: req.ActorID})
	if errors.Is(err, projectsService.ErrProjectNotFound) {
		return nil, ErrReviewNotFound
	}
	return s.presented(ctx, review, err, ErrReviewNotFound, req.ActorID)
}

func (s *Service) AnswerQuestion(ctx context.Context, req input.AnswerQuestionRequest) (*dtos.ReviewDto, error) {
	review, err := s.reviewable(ctx, req.ReviewID, req.ActorID)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(review.Questions, func(q dtos.QuestionDto) bool { return q.ID == req.ID }) {
		return nil, ErrQuestionNotFound
	}
	if !slices.Contains(answers, req.Answer) {
		return nil, fmt.Errorf("%w: answer must be comply, not_comply or not_applicable", ErrInvalidInput)
	}
	feedback, err := checkFeedback(req.Feedback)
	if err != nil {
		return nil, err
	}
	review, err = s.repository.AnswerQuestion(ctx, review.ID, req.ID, req.Answer, feedback)
	return s.presented(ctx, review, err, ErrReviewDone, req.ActorID)
}

func (s *Service) FinishReview(ctx context.Context, req input.FinishReviewRequest) (*dtos.ReviewDto, error) {
	review, err := s.reviewable(ctx, req.ID, req.ActorID)
	if err != nil {
		return nil, err
	}
	feedback, err := checkFeedback(req.Feedback)
	if err != nil {
		return nil, err
	}
	if len(review.Questions) == 0 {
		return nil, ErrUnanswered
	}
	passed := true
	for _, q := range review.Questions {
		if q.Answer == "" {
			return nil, ErrUnanswered
		}
		passed = passed && q.Answer != dtos.AnswerNotComply
	}
	review, err = s.repository.FinishReview(ctx, *review, passed, feedback)
	return s.presented(ctx, review, err, ErrReviewDone, req.ActorID)
}

// Whoever has the fewest open reviews, at random when tied. The members who
// don't own the card come first, then the manager, then the card's own devs.
func (s *Service) pickReviewer(ctx context.Context, project *projectsDtos.ProjectDto, card *cardsDtos.CardDto) (projectsDtos.PersonDto, error) {
	var others, manager, owners []projectsDtos.PersonDto
	for _, p := range append([]projectsDtos.PersonDto{project.Manager}, project.Members...) {
		can, err := s.access.HasPermissions(ctx, p.ID, performPermission)
		if err != nil {
			return p, err
		}
		switch {
		case !can:
		case card.AssignedTo(p.ID):
			owners = append(owners, p)
		case p.ID == project.Manager.ID:
			manager = append(manager, p)
		default:
			others = append(others, p)
		}
	}
	for _, candidates := range [][]projectsDtos.PersonDto{others, manager, owners} {
		if len(candidates) == 0 {
			continue
		}
		ids := make([]string, len(candidates))
		for i, p := range candidates {
			ids[i] = p.ID
		}
		open, err := s.repository.OpenReviewCounts(ctx, ids)
		if err != nil {
			return projectsDtos.PersonDto{}, err
		}
		rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
		return slices.MinFunc(candidates, func(a, b projectsDtos.PersonDto) int { return open[a.ID] - open[b.ID] }), nil
	}
	return projectsDtos.PersonDto{}, ErrNoReviewer
}

// The review, when the actor is the one doing it and it isn't finished.
func (s *Service) reviewable(ctx context.Context, id, actorID string) (*dtos.ReviewDto, error) {
	review, err := s.GetReview(ctx, input.GetReviewRequest{ID: id, ActorID: actorID})
	switch {
	case err != nil:
		return nil, err
	case review.Reviewer.ID == actorID && review.Status == dtos.StatusDone:
		return nil, ErrReviewDone
	case !review.CanReview:
		return nil, ErrForbidden
	}
	return review, nil
}

func (s *Service) present(ctx context.Context, r *dtos.ReviewDto, actorID string) error {
	for _, p := range []*dtos.PersonDto{&r.Reviewer, &r.RequestedBy} {
		p.ProfilePictureUrl = commonMappers.ToAvatarUrl(p.ID, p.ProfilePictureKey)
	}
	if r.Reviewer.ID != actorID || r.Status == dtos.StatusDone {
		return nil
	}
	var err error
	r.CanReview, err = s.access.HasPermissions(ctx, actorID, performPermission)
	return err
}

func (s *Service) presented(ctx context.Context, review *dtos.ReviewDto, err, missing error, actorID string) (*dtos.ReviewDto, error) {
	if err != nil {
		return nil, mapNoRows(err, missing)
	}
	if err := s.present(ctx, review, actorID); err != nil {
		return nil, err
	}
	return review, nil
}

func checkFeedback(text string) (string, error) {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > maxFeedbackLength {
		return "", fmt.Errorf("%w: feedback must be at most %d characters", ErrInvalidInput, maxFeedbackLength)
	}
	return text, nil
}

func mapNoRows(err, missing error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return missing
	}
	return err
}
