package cards

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	authService "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	authInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	authDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/application"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto/input"
	commonService "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application"
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

const (
	devID     = "22222222-2222-4222-8222-222222222222"
	outsideID = "33333333-3333-4333-8333-333333333333"
	base      = "/projects/p1/cards"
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

// Fake service: records the last request and returns err when set.
type fakeCards struct {
	err  error
	last any
	file string
}

func (f *fakeCards) card(req any) (*dtos.CardDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return &dtos.CardDto{
		ID: "c1", PublicID: "WEB-1", Column: "backlog", CardFieldsDto: dtos.CardFieldsDto{Title: "Login", Description: "Long"},
		Assignees: []dtos.PersonDto{{ID: devID, Username: "dev", ProfilePictureKey: "secret-key"}},
		Documents: []dtos.DocumentDto{{ID: "d1", Kind: "prototype", Title: "a.pdf", Url: "/x", StorageKey: "secret-key"}},
		CanMove:   true, ReviewState: "failed", Reviews: []dtos.CardReviewDto{{ID: "r1", State: "failed", Reviewer: dtos.PersonDto{ID: devID, ProfilePictureKey: "secret-key"}}}, CanRequestReview: true,
	}, nil
}

func (f *fakeCards) ListCards(_ context.Context, req input.ListCardsRequest) (*dtos.BoardDto, error) {
	c, err := f.card(req)
	if err != nil {
		return nil, err
	}
	return &dtos.BoardDto{Cards: []dtos.CardDto{*c}, CanMove: true}, nil
}
func (f *fakeCards) CreateCard(_ context.Context, req input.CreateCardRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) GetCard(_ context.Context, req input.GetCardRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) UpdateCard(_ context.Context, req input.UpdateCardRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) DeleteCard(_ context.Context, req input.DeleteCardRequest) error {
	_, err := f.card(req)
	return err
}
func (f *fakeCards) MoveCard(_ context.Context, req input.MoveCardRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) AddCommit(_ context.Context, req input.AddCommitRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) DeleteCommit(_ context.Context, req input.DeleteCommitRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) AddComment(_ context.Context, req input.AddCommentRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) DeleteComment(_ context.Context, req input.DeleteCommentRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) AddSubtask(_ context.Context, req input.AddSubtaskRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) UpdateSubtask(_ context.Context, req input.UpdateSubtaskRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) DeleteSubtask(_ context.Context, req input.DeleteSubtaskRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) AddCardDocumentLink(_ context.Context, req input.AddCardDocumentLinkRequest) (*dtos.CardDto, error) {
	return f.card(req)
}
func (f *fakeCards) UploadCardDocument(_ context.Context, req input.UploadCardDocumentRequest) (*dtos.CardDto, error) {
	b, _ := io.ReadAll(req.File)
	f.file = string(b)
	req.File = nil
	return f.card(req)
}
func (f *fakeCards) GetCardDocumentFile(_ context.Context, req input.GetCardDocumentFileRequest) (*commonDtos.FileDto, error) {
	if _, err := f.card(req); err != nil {
		return nil, err
	}
	return &commonDtos.FileDto{Body: io.NopCloser(strings.NewReader("abc")), Name: "a.pdf", ContentType: "application/pdf", Size: 3}, nil
}
func (f *fakeCards) DeleteCardDocument(_ context.Context, req input.DeleteCardDocumentRequest) (*dtos.CardDto, error) {
	return f.card(req)
}

// Mounted next to the projects module's routes, as in cmd/api.go.
func serve(cards *fakeCards, req *http.Request, token string) *httptest.ResponseRecorder {
	projects := chi.NewRouter()
	projects.Get("/{id}", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "project "+chi.URLParam(r, "id")) })
	r := chi.NewRouter()
	r.Mount("/projects", projects)
	r.Mount(Prefix, Routes(NewHandler(cards), fakeAuth{}))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func ptr[T any](v T) *T { return &v }

func TestRoutesPassTheRequestOn(t *testing.T) {
	for _, tc := range []struct {
		method, path, body string
		want               any
	}{
		{"GET", "", "", input.ListCardsRequest{ProjectID: "p1", ActorID: devID}},
		{"POST", "", `{"Title":"x","Category":"Web","Labels":["a"],"Estimate":1.5,"ActorID":"hax","ProjectID":"hax"}`, input.CreateCardRequest{ProjectID: "p1", ActorID: devID, Title: "x", Category: "Web", Labels: []string{"a"}, Estimate: 1.5}},
		{"GET", "/c1", "", input.GetCardRequest{ProjectID: "p1", ActorID: devID, ID: "c1"}},
		{"PATCH", "/c1", `{"DueDate":"","ID":"hax"}`, input.UpdateCardRequest{ProjectID: "p1", ActorID: devID, ID: "c1", DueDate: ptr("")}},
		{"DELETE", "/c1", "", input.DeleteCardRequest{ProjectID: "p1", ActorID: devID, ID: "c1"}},
		{"PUT", "/c1/position", `{"Column":"qa","Index":2}`, input.MoveCardRequest{ProjectID: "p1", ActorID: devID, ID: "c1", Column: "qa", Index: 2}},
		{"POST", "/c1/commits", `{"Url":"https://x.test"}`, input.AddCommitRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", Url: "https://x.test"}},
		{"DELETE", "/c1/commits/x1", "", input.DeleteCommitRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", ID: "x1"}},
		{"POST", "/c1/comments", `{"Body":"hi"}`, input.AddCommentRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", Body: "hi"}},
		{"DELETE", "/c1/comments/x1", "", input.DeleteCommentRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", ID: "x1"}},
		{"POST", "/c1/subtasks", `{"Title":"a"}`, input.AddSubtaskRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", Title: "a"}},
		{"PATCH", "/c1/subtasks/x1", `{"Done":true}`, input.UpdateSubtaskRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", ID: "x1", Done: ptr(true)}},
		{"DELETE", "/c1/subtasks/x1", "", input.DeleteSubtaskRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", ID: "x1"}},
		{"POST", "/c1/documents", `{"Kind":"prototype","Url":"https://x.test"}`, input.AddCardDocumentLinkRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", Kind: "prototype", Url: "https://x.test"}},
		{"DELETE", "/c1/documents/x1", "", input.DeleteCardDocumentRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", ID: "x1"}},
	} {
		cards := &fakeCards{}
		w := serve(cards, httptest.NewRequest(tc.method, base+tc.path, strings.NewReader(tc.body)), devID)
		if w.Code != http.StatusOK || !reflect.DeepEqual(cards.last, tc.want) {
			t.Errorf("%s %s = %d, %+v; want %+v", tc.method, tc.path, w.Code, cards.last, tc.want)
		}
		var res struct{ Success bool }
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || !res.Success || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s body = %s", tc.method, tc.path, w.Body)
		}
		if strings.Contains(w.Body.String(), "secret-key") {
			t.Errorf("%s %s leaks a storage key", tc.method, tc.path)
		}
	}
}

func TestResponses(t *testing.T) {
	w := serve(&fakeCards{}, httptest.NewRequest("GET", base, nil), devID)
	body := w.Body.String()
	if !strings.Contains(body, `"PublicID":"WEB-1"`) || !strings.Contains(body, `"Labels":[]`) || !strings.Contains(body, `"CanMove":true`) || !strings.Contains(body, `"ReviewState":"failed"`) || strings.Contains(body, "Description") {
		t.Errorf("board = %s", body)
	}
	w = serve(&fakeCards{}, httptest.NewRequest("GET", base+"/c1", nil), devID)
	body = w.Body.String()
	if !strings.Contains(body, `"Description":"Long"`) || !strings.Contains(body, `"IsFile":true`) || !strings.Contains(body, `"Comments":[]`) || !strings.Contains(body, `"Reviews":[{"ID":"r1"`) || !strings.Contains(body, `"CanRequestReview":true`) {
		t.Errorf("card = %s", body)
	}
}

func TestProjectRoutesStillWork(t *testing.T) {
	if w := serve(&fakeCards{}, httptest.NewRequest("GET", "/projects/people", nil), devID); w.Body.String() != "project people" {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
}

func TestAccess(t *testing.T) {
	for token, want := range map[string]int{"": http.StatusUnauthorized, "nope": http.StatusUnauthorized, outsideID: http.StatusForbidden} {
		cards := &fakeCards{}
		if w := serve(cards, httptest.NewRequest("GET", base, nil), token); w.Code != want || cards.last != nil {
			t.Errorf("%q = %d, want %d", token, w.Code, want)
		}
	}
}

func upload(field, body string) *http.Request {
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	_ = form.WriteField("kind", "prototype")
	part, _ := form.CreateFormFile(field, "a.md")
	_, _ = part.Write([]byte(body))
	_ = form.Close()
	req := httptest.NewRequest("POST", base+"/c1/documents/file", &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return req
}

func TestFiles(t *testing.T) {
	cards := &fakeCards{}
	w := serve(cards, upload("file", "# Hi"), devID)
	want := input.UploadCardDocumentRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", Kind: "prototype", FileName: "a.md", Size: 4}
	if w.Code != http.StatusOK || cards.last != want || cards.file != "# Hi" {
		t.Fatalf("upload = %d, %+v", w.Code, cards.last)
	}
	if w := serve(cards, upload("other", "x"), devID); w.Code != http.StatusBadRequest {
		t.Errorf("without a file = %d", w.Code)
	}
	if w := serve(cards, upload("file", strings.Repeat("a", commonService.MaxDocumentBytes+100<<10)), devID); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("too large = %d", w.Code)
	}

	w = serve(cards, httptest.NewRequest("GET", base+"/c1/documents/d1/file", nil), devID)
	if w.Body.String() != "abc" || w.Header().Get("Content-Disposition") != `attachment; filename=a.pdf` || cards.last != (input.GetCardDocumentFileRequest{ProjectID: "p1", ActorID: devID, CardID: "c1", ID: "d1"}) {
		t.Fatalf("download = %v %s", w.Header(), w.Body)
	}
}

func TestErrors(t *testing.T) {
	for err, want := range map[error]int{
		service.ErrProjectNotFound:  http.StatusNotFound,
		service.ErrCardNotFound:     http.StatusNotFound,
		service.ErrCardPartNotFound: http.StatusNotFound,
		service.ErrForbidden:        http.StatusForbidden,
		service.ErrNotInProject:     http.StatusBadRequest,
		service.ErrCommitRequired:   http.StatusConflict,
		service.ErrReviewRequired:   http.StatusConflict,
		service.ErrFileTooLarge:     http.StatusRequestEntityTooLarge,
		service.ErrUnsupportedFile:  http.StatusUnsupportedMediaType,
		errors.New("db password"):   http.StatusInternalServerError,
	} {
		w := serve(&fakeCards{err: err}, httptest.NewRequest("GET", base+"/c1", nil), devID)
		if w.Code != want || strings.Contains(w.Body.String(), "db password") {
			t.Errorf("%v = %d %s, want %d", err, w.Code, w.Body, want)
		}
	}
	if w := serve(&fakeCards{}, httptest.NewRequest("POST", base, strings.NewReader("{")), devID); w.Code != http.StatusBadRequest {
		t.Errorf("bad JSON = %d", w.Code)
	}
}
