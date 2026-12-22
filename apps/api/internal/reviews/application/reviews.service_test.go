package reviews

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	cardsService "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/application"
	cardsDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
	cardsInput "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto/input"
	projectsService "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application"
	projectsDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	projectsInput "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto/input"
)

const (
	managerID  = "22222222-2222-4222-8222-222222222222"
	anaID      = "33333333-3333-4333-8333-333333333331"
	benID      = "33333333-3333-4333-8333-333333333332"
	carID      = "33333333-3333-4333-8333-333333333333"
	internID   = "44444444-4444-4444-8444-444444444444"
	outsiderID = "55555555-5555-4555-8555-555555555555"
	projectID  = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	cardID     = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	reviewID   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	questionID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeee1"
	secondID   = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeee2"
	unknownID  = "99999999-9999-4999-8999-999999999999"
)

var ctx = context.Background()

// Fakes

type fakeAccess map[string]bool

func (f fakeAccess) HasPermissions(_ context.Context, userID string, permissions ...string) (bool, error) {
	return f[userID] && slices.Equal(permissions, []string{"reviews:perform"}), nil
}

type fakeProjects struct{ members []string }

func (f *fakeProjects) GetProject(_ context.Context, req projectsInput.GetProjectRequest) (*projectsDtos.ProjectDto, error) {
	p := projectsDtos.ProjectDto{ID: projectID, Manager: projectsDtos.PersonDto{ID: managerID, Username: "pm"}}
	for _, id := range f.members {
		p.Members = append(p.Members, projectsDtos.PersonDto{ID: id, Username: "u" + id[len(id)-1:]})
	}
	if req.ID != projectID || !p.Involves(req.ActorID) {
		return nil, projectsService.ErrProjectNotFound
	}
	return &p, nil
}

type fakeCards struct{ card cardsDtos.CardDto }

func (f *fakeCards) GetCard(_ context.Context, req cardsInput.GetCardRequest) (*cardsDtos.CardDto, error) {
	if req.ProjectID != projectID {
		return nil, cardsService.ErrProjectNotFound
	}
	if req.ID != cardID {
		return nil, cardsService.ErrCardNotFound
	}
	c := f.card
	c.CanCommit = req.ActorID != internID
	return &c, nil
}

type fakeRepo struct {
	open       map[string]int
	review     *dtos.ReviewDto
	created    dtos.NewReviewDto
	passed     bool
	createFail error
}

func (f *fakeRepo) OpenReviewCounts(_ context.Context, _ []string) (map[string]int, error) {
	return f.open, nil
}

func (f *fakeRepo) CreateReview(_ context.Context, n dtos.NewReviewDto) (*dtos.ReviewDto, error) {
	if f.createFail != nil {
		return nil, f.createFail
	}
	f.created = n
	return &dtos.ReviewDto{ID: reviewID, ProjectID: n.ProjectID, Status: dtos.StatusPending, Reviewer: dtos.PersonDto{ID: n.ReviewerID, ProfilePictureKey: "avatars/x/v1.png"}}, nil
}

func (f *fakeRepo) ListReviews(_ context.Context, userID string) ([]dtos.ReviewDto, error) {
	if f.review.Reviewer.ID != userID {
		return nil, nil
	}
	return []dtos.ReviewDto{*f.review}, nil
}

func (f *fakeRepo) GetReview(_ context.Context, id string) (*dtos.ReviewDto, error) {
	if id != reviewID {
		return nil, pgx.ErrNoRows
	}
	r := *f.review
	r.Questions = slices.Clone(r.Questions)
	return &r, nil
}

func (f *fakeRepo) AnswerQuestion(_ context.Context, _, id, answer, feedback string) (*dtos.ReviewDto, error) {
	f.review.Status = dtos.StatusInProgress
	for i := range f.review.Questions {
		if q := &f.review.Questions[i]; q.ID == id {
			q.Answer, q.Feedback = answer, feedback
		}
	}
	return f.GetReview(ctx, reviewID)
}

func (f *fakeRepo) FinishReview(_ context.Context, r dtos.ReviewDto, passed bool, feedback string) (*dtos.ReviewDto, error) {
	f.passed = passed
	f.review.Status, f.review.Feedback = dtos.StatusDone, feedback
	return f.GetReview(ctx, reviewID)
}

func setup() (*Service, *fakeRepo, *fakeCards, *fakeProjects, fakeAccess) {
	repo := &fakeRepo{open: map[string]int{}, review: &dtos.ReviewDto{
		ID: reviewID, ProjectID: projectID, Status: dtos.StatusPending, Reviewer: dtos.PersonDto{ID: benID},
		Questions: []dtos.QuestionDto{{ID: questionID, Section: "Tests"}, {ID: secondID, Section: "Tests"}},
	}}
	cards := &fakeCards{card: cardsDtos.CardDto{ID: cardID, Column: "in_process", CommitCount: 1, Assignees: []cardsDtos.PersonDto{{ID: anaID}}}}
	projects := &fakeProjects{members: []string{anaID, benID, carID, internID}}
	access := fakeAccess{anaID: true, benID: true, carID: true}
	return NewService(repo, cards, projects, access).(*Service), repo, cards, projects, access
}

func wantErr(t *testing.T, name string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("%s: err = %v, want %v", name, err, want)
	}
}

func request(s *Service, actor string) (*dtos.ReviewDto, error) {
	return s.RequestReview(ctx, input.RequestReviewRequest{ActorID: actor, ProjectID: projectID, CardID: cardID})
}

func TestTheReviewerWithTheFewestOpenReviewsIsPicked(t *testing.T) {
	s, repo, _, _, _ := setup()
	repo.open = map[string]int{benID: 2, carID: 1}
	r, err := request(s, anaID)
	if err != nil || repo.created != (dtos.NewReviewDto{ProjectID: projectID, CardID: cardID, ReviewerID: carID, ReviewerUsername: "u3", RequestedBy: anaID}) {
		t.Fatalf("created = %+v, %v", repo.created, err)
	}
	if r.Reviewer.ProfilePictureUrl == "" || r.CanReview {
		t.Errorf("review = %+v", r)
	}
}

func TestTiesArePickedAtRandom(t *testing.T) {
	s, repo, _, _, _ := setup()
	seen := map[string]bool{}
	for range 200 {
		if _, err := request(s, anaID); err != nil {
			t.Fatal(err)
		}
		seen[repo.created.ReviewerID] = true
	}
	if len(seen) != 2 || !seen[benID] || !seen[carID] {
		t.Fatalf("picked %v", seen)
	}
}

func TestWhoReviewsWhenFewCan(t *testing.T) {
	for name, tc := range map[string]struct {
		members []string
		can     fakeAccess
		want    string
		err     error
	}{
		"only the assigned dev":      {[]string{anaID, internID}, fakeAccess{anaID: true}, anaID, nil},
		"the manager before them":    {[]string{anaID}, fakeAccess{anaID: true, managerID: true}, managerID, nil},
		"members before the manager": {[]string{anaID, benID}, fakeAccess{benID: true, managerID: true}, benID, nil},
		"permission, not membership": {[]string{anaID, internID, carID}, fakeAccess{carID: true}, carID, nil},
		"nobody with the permission": {[]string{anaID, internID}, fakeAccess{}, "", ErrNoReviewer},
		"never someone from outside": {[]string{anaID}, fakeAccess{outsiderID: true}, "", ErrNoReviewer},
	} {
		s, repo, _, projects, _ := setup()
		projects.members, s.access = tc.members, tc.can
		_, err := request(s, anaID)
		if !errors.Is(err, tc.err) || repo.created.ReviewerID != tc.want {
			t.Errorf("%s: picked %q, %v", name, repo.created.ReviewerID, err)
		}
	}
}

func TestWhenAReviewCanBeRequested(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(c *cardsDtos.CardDto)
		want   error
	}{
		"backlog":     {func(c *cardsDtos.CardDto) { c.Column = "backlog" }, ErrNotInProcess},
		"done":        {func(c *cardsDtos.CardDto) { c.Column = "done" }, ErrNotInProcess},
		"no commits":  {func(c *cardsDtos.CardDto) { c.CommitCount = 0 }, ErrCommitRequired},
		"pending":     {func(c *cardsDtos.CardDto) { c.ReviewState = "pending" }, ErrReviewOpen},
		"in progress": {func(c *cardsDtos.CardDto) { c.ReviewState = "in_progress" }, ErrReviewOpen},
		"failed":      {func(c *cardsDtos.CardDto) { c.ReviewState = "failed" }, nil},
	} {
		s, _, cards, _, _ := setup()
		tc.change(&cards.card)
		_, err := request(s, anaID)
		wantErr(t, name, err, tc.want)
	}

	s, repo, _, _, _ := setup()
	_, err := request(s, internID)
	wantErr(t, "intern", err, ErrForbidden)
	_, err = s.RequestReview(ctx, input.RequestReviewRequest{ActorID: anaID, ProjectID: projectID, CardID: unknownID})
	wantErr(t, "unknown card", err, ErrCardNotFound)
	_, err = s.RequestReview(ctx, input.RequestReviewRequest{ActorID: anaID, ProjectID: unknownID, CardID: cardID})
	wantErr(t, "unknown project", err, ErrCardNotFound)
	repo.createFail = pgx.ErrNoRows
	_, err = request(s, anaID)
	wantErr(t, "moved meanwhile", err, ErrNotInProcess)
}

func TestWhoSeesAndAnswersAReview(t *testing.T) {
	s, _, _, _, access := setup()
	get := func(actor, id string) (*dtos.ReviewDto, error) {
		return s.GetReview(ctx, input.GetReviewRequest{ActorID: actor, ID: id})
	}
	for actor, want := range map[string]bool{benID: true, anaID: false, managerID: false} {
		r, err := get(actor, reviewID)
		if err != nil || r.CanReview != want {
			t.Errorf("%s: %+v, %v", actor, r, err)
		}
	}
	for _, id := range []string{unknownID, "nope"} {
		_, err := get(benID, id)
		wantErr(t, id, err, ErrReviewNotFound)
	}
	_, err := get(outsiderID, reviewID)
	wantErr(t, "outsider", err, ErrReviewNotFound)

	list, err := s.ListReviews(ctx, input.ListReviewsRequest{ActorID: benID})
	if err != nil || len(list) != 1 || !list[0].CanReview {
		t.Fatalf("list = %+v, %v", list, err)
	}
	delete(access, benID)
	if r, _ := get(benID, reviewID); r.CanReview {
		t.Error("still reviews without the permission")
	}
}

func answer(s *Service, actor, id, value, feedback string) (*dtos.ReviewDto, error) {
	return s.AnswerQuestion(ctx, input.AnswerQuestionRequest{ActorID: actor, ReviewID: reviewID, ID: id, Answer: value, Feedback: feedback})
}

func TestAnswerQuestion(t *testing.T) {
	s, repo, _, _, _ := setup()
	_, err := answer(s, anaID, questionID, "comply", "")
	wantErr(t, "someone else", err, ErrForbidden)
	_, err = answer(s, benID, unknownID, "comply", "")
	wantErr(t, "unknown question", err, ErrQuestionNotFound)
	_, err = answer(s, benID, questionID, "maybe", "")
	wantErr(t, "unknown answer", err, ErrInvalidInput)
	_, err = answer(s, benID, questionID, "comply", strings.Repeat("a", 5001))
	wantErr(t, "long feedback", err, ErrInvalidInput)

	r, err := answer(s, benID, questionID, "not_comply", "  Missing a test ")
	if err != nil || r.Status != "in_progress" || r.Questions[0].Answer != "not_comply" || r.Questions[0].Feedback != "Missing a test" || !r.CanReview {
		t.Fatalf("review = %+v, %v", r, err)
	}
	if _, err = answer(s, benID, questionID, "", "Still looking"); err != nil {
		t.Errorf("clearing an answer: %v", err)
	}
	repo.review.Status = dtos.StatusDone
	_, err = answer(s, benID, questionID, "comply", "")
	wantErr(t, "done", err, ErrReviewDone)
}

func TestFinishReview(t *testing.T) {
	finish := func(s *Service, actor, feedback string) (*dtos.ReviewDto, error) {
		return s.FinishReview(ctx, input.FinishReviewRequest{ActorID: actor, ID: reviewID, Feedback: feedback})
	}
	for name, tc := range map[string]struct {
		first, second string
		passed        bool
		err           error
	}{
		"all comply":     {"comply", "comply", true, nil},
		"does not apply": {"comply", "not_applicable", true, nil},
		"one fails":      {"comply", "not_comply", false, nil},
		"unanswered":     {"comply", "", false, ErrUnanswered},
	} {
		s, repo, _, _, _ := setup()
		repo.review.Questions[0].Answer, repo.review.Questions[1].Answer = tc.first, tc.second
		r, err := finish(s, benID, " Nice work ")
		wantErr(t, name, err, tc.err)
		if err == nil && (r.Status != "done" || r.Feedback != "Nice work" || repo.passed != tc.passed || r.CanReview) {
			t.Errorf("%s: %+v, passed = %v", name, r, repo.passed)
		}
	}

	s, repo, _, _, _ := setup()
	_, err := finish(s, anaID, "")
	wantErr(t, "someone else", err, ErrForbidden)
	repo.review.Questions = nil
	_, err = finish(s, benID, "")
	wantErr(t, "no questions", err, ErrUnanswered)
	_, err = finish(s, benID, strings.Repeat("a", 5001))
	wantErr(t, "long feedback", err, ErrInvalidInput)
	repo.review.Status = dtos.StatusDone
	_, err = finish(s, benID, "")
	wantErr(t, "done", err, ErrReviewDone)
}
