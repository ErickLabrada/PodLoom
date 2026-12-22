package reviews

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	authService "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	authInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	authDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/application"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto/input"
)

const (
	devID     = "22222222-2222-4222-8222-222222222222"
	outsideID = "33333333-3333-4333-8333-333333333333"
)

// Fake auth: the bearer token is the user id.
type fakeAuth struct {
	authInterfaces.AuthInterface
}

func (fakeAuth) MustChangePassword(context.Context, string) (bool, error) { return false, nil }

func (fakeAuth) ValidateAccessToken(_ context.Context, token string) (*authDtos.TokenClaimsDto, error) {
	if token != devID && token != outsideID {
		return nil, authService.ErrInvalidToken
	}
	return &authDtos.TokenClaimsDto{UserID: token, Type: authDtos.AccessTokenType}, nil
}

func (fakeAuth) HasPermissions(_ context.Context, userID string, permissions ...string) (bool, error) {
	return userID == devID && slices.Equal(permissions, []string{"projects:read"}), nil
}

type fakeReviews struct {
	err  error
	last any
}

func (f *fakeReviews) review(req any) (*dtos.ReviewDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return &dtos.ReviewDto{
		ID: "r1", ProjectID: "p1", ProjectTitle: "Apollo", Card: dtos.CardRefDto{ID: "c1", PublicID: "WEB-1"}, Status: "in_progress", CanReview: true,
		Reviewer: dtos.PersonDto{ID: devID, ProfilePictureKey: "secret-key"}, QuestionCount: 3, AnsweredCount: 1,
		Questions: []dtos.QuestionDto{{ID: "q1", Section: "Tests", Text: "One", Answer: "comply"}, {ID: "q2", Section: "Tests", Text: "Two"}, {ID: "q3", Section: "Security", Text: "Three"}},
	}, nil
}

func (f *fakeReviews) ListReviews(_ context.Context, req input.ListReviewsRequest) ([]dtos.ReviewDto, error) {
	r, err := f.review(req)
	if err != nil {
		return nil, err
	}
	return []dtos.ReviewDto{*r}, nil
}
func (f *fakeReviews) RequestReview(_ context.Context, req input.RequestReviewRequest) (*dtos.ReviewDto, error) {
	return f.review(req)
}
func (f *fakeReviews) GetReview(_ context.Context, req input.GetReviewRequest) (*dtos.ReviewDto, error) {
	return f.review(req)
}
func (f *fakeReviews) AnswerQuestion(_ context.Context, req input.AnswerQuestionRequest) (*dtos.ReviewDto, error) {
	return f.review(req)
}
func (f *fakeReviews) FinishReview(_ context.Context, req input.FinishReviewRequest) (*dtos.ReviewDto, error) {
	return f.review(req)
}

func serve(reviews *fakeReviews, method, path, body, token string) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Mount("/reviews", Routes(NewHandler(reviews), fakeAuth{}))
	req := httptest.NewRequest(method, "/reviews"+path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRoutesPassTheRequestOn(t *testing.T) {
	for _, tc := range []struct {
		method, path, body string
		want               any
	}{
		{"GET", "", "", input.ListReviewsRequest{ActorID: devID}},
		{"POST", "", `{"ProjectID":"p1","CardID":"c1","ActorID":"hax"}`, input.RequestReviewRequest{ActorID: devID, ProjectID: "p1", CardID: "c1"}},
		{"GET", "/r1", "", input.GetReviewRequest{ActorID: devID, ID: "r1"}},
		{"PUT", "/r1/questions/q1", `{"Answer":"comply","Feedback":"ok","ReviewID":"hax"}`, input.AnswerQuestionRequest{ActorID: devID, ReviewID: "r1", ID: "q1", Answer: "comply", Feedback: "ok"}},
		{"POST", "/r1/finish", `{"Feedback":"ok"}`, input.FinishReviewRequest{ActorID: devID, ID: "r1", Feedback: "ok"}},
	} {
		reviews := &fakeReviews{}
		w := serve(reviews, tc.method, tc.path, tc.body, devID)
		if w.Code != http.StatusOK || reviews.last != tc.want {
			t.Errorf("%s %s = %d, %+v; want %+v", tc.method, tc.path, w.Code, reviews.last, tc.want)
		}
		var res struct{ Success bool }
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || !res.Success || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "secret-key") {
			t.Errorf("%s %s body = %s", tc.method, tc.path, w.Body)
		}
	}
}

func TestQuestionsComeInSections(t *testing.T) {
	var res struct {
		Data struct {
			AnsweredCount int
			Card          struct{ PublicID string }
			Sections      []struct {
				Title     string
				Questions []struct{ ID, Text, Answer string }
			}
		}
	}
	w := serve(&fakeReviews{}, "GET", "/r1", "", devID)
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	s := res.Data.Sections
	if len(s) != 2 || s[0].Title != "Tests" || len(s[0].Questions) != 2 || s[1].Title != "Security" || s[1].Questions[0].Text != "Three" || res.Data.Card.PublicID != "WEB-1" || res.Data.AnsweredCount != 1 {
		t.Fatalf("review = %s", w.Body)
	}
	if list := serve(&fakeReviews{}, "GET", "", "", devID).Body.String(); strings.Contains(list, "Sections") || !strings.Contains(list, `"ProjectTitle":"Apollo"`) {
		t.Errorf("list = %s", list)
	}
}

func TestAccess(t *testing.T) {
	for token, want := range map[string]int{"": http.StatusUnauthorized, "nope": http.StatusUnauthorized, outsideID: http.StatusForbidden} {
		reviews := &fakeReviews{}
		if w := serve(reviews, "GET", "", "", token); w.Code != want || reviews.last != nil {
			t.Errorf("%q = %d, want %d", token, w.Code, want)
		}
	}
}

func TestErrors(t *testing.T) {
	for err, want := range map[error]int{
		service.ErrReviewNotFound:   http.StatusNotFound,
		service.ErrQuestionNotFound: http.StatusNotFound,
		service.ErrCardNotFound:     http.StatusNotFound,
		service.ErrForbidden:        http.StatusForbidden,
		service.ErrInvalidInput:     http.StatusBadRequest,
		service.ErrNotInProcess:     http.StatusConflict,
		service.ErrCommitRequired:   http.StatusConflict,
		service.ErrReviewOpen:       http.StatusConflict,
		service.ErrReviewDone:       http.StatusConflict,
		service.ErrUnanswered:       http.StatusConflict,
		service.ErrNoReviewer:       http.StatusConflict,
		errors.New("db password"):   http.StatusInternalServerError,
	} {
		w := serve(&fakeReviews{err: err}, "GET", "/r1", "", devID)
		if w.Code != want || strings.Contains(w.Body.String(), "db password") {
			t.Errorf("%v = %d %s, want %d", err, w.Code, w.Body, want)
		}
	}
	if w := serve(&fakeReviews{}, "POST", "", "{", devID); w.Code != http.StatusBadRequest {
		t.Errorf("bad JSON = %d", w.Code)
	}
}
