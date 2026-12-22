package projects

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
	"strings"
	"testing"

	authService "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	authInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	authDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	commonService "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application"
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/output"
)

const (
	pmID      = "11111111-1111-4111-8111-111111111111"
	devID     = "22222222-2222-4222-8222-222222222222"
	outsideID = "33333333-3333-4333-8333-333333333333"
	projectID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	docID     = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

// Fake auth: the bearer token is the user id. Methods the routes don't use
// panic through the nil embedded interface.
type fakeAuth struct {
	authInterfaces.AuthInterface
	permissions map[string][]string
}

func (f *fakeAuth) MustChangePassword(context.Context, string) (bool, error) { return false, nil }

func (f *fakeAuth) ValidateAccessToken(_ context.Context, token string) (*authDtos.TokenClaimsDto, error) {
	if _, ok := f.permissions[token]; !ok {
		return nil, authService.ErrInvalidToken
	}
	return &authDtos.TokenClaimsDto{UserID: token, Type: authDtos.AccessTokenType}, nil
}

func (f *fakeAuth) HasPermissions(_ context.Context, userID string, permissions ...string) (bool, error) {
	for _, p := range permissions {
		if !strings.Contains(" "+strings.Join(f.permissions[userID], " ")+" ", " "+p+" ") {
			return false, nil
		}
	}
	return true, nil
}

// Fake service: records the last request and returns err when set.
type fakeProjects struct {
	err  error
	last any
	file string
}

func (f *fakeProjects) project(req any) (*dtos.ProjectDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return &dtos.ProjectDto{
		ID: projectID, Title: "Apollo", Manager: dtos.PersonDto{ID: pmID, Username: "pm", ProfilePictureKey: "secret-key"}, CanEdit: true,
		Documents: []dtos.DocumentDto{{ID: docID, Title: "a.pdf", Url: "/x", StorageKey: "secret-key", Size: 3}},
	}, nil
}

func (f *fakeProjects) ListProjects(_ context.Context, req input.ListProjectsRequest) ([]dtos.ProjectDto, error) {
	p, err := f.project(req)
	if err != nil {
		return nil, err
	}
	return []dtos.ProjectDto{*p}, nil
}
func (f *fakeProjects) GetProject(_ context.Context, req input.GetProjectRequest) (*dtos.ProjectDto, error) {
	return f.project(req)
}
func (f *fakeProjects) CreateProject(_ context.Context, req input.CreateProjectRequest) (*dtos.ProjectDto, error) {
	return f.project(req)
}
func (f *fakeProjects) UpdateProject(_ context.Context, req input.UpdateProjectRequest) (*dtos.ProjectDto, error) {
	return f.project(req)
}
func (f *fakeProjects) DeleteProject(_ context.Context, req input.DeleteProjectRequest) error {
	_, err := f.project(req)
	return err
}
func (f *fakeProjects) SetProjectMembers(_ context.Context, req input.SetProjectMembersRequest) (*dtos.ProjectDto, error) {
	return f.project(req)
}
func (f *fakeProjects) SetProjectManager(_ context.Context, req input.SetProjectManagerRequest) (*dtos.ProjectDto, error) {
	return f.project(req)
}
func (f *fakeProjects) ListPeople(_ context.Context, req input.ListPeopleRequest) ([]dtos.PersonDto, error) {
	f.last = req
	return []dtos.PersonDto{{ID: devID, Username: "dev"}}, f.err
}
func (f *fakeProjects) AddDocumentLink(_ context.Context, req input.AddDocumentLinkRequest) (*dtos.ProjectDto, error) {
	return f.project(req)
}
func (f *fakeProjects) UploadDocument(_ context.Context, req input.UploadDocumentRequest) (*dtos.ProjectDto, error) {
	data, _ := io.ReadAll(req.File)
	f.file = string(data)
	req.File = nil
	return f.project(req)
}
func (f *fakeProjects) GetDocumentFile(_ context.Context, req input.GetDocumentFileRequest) (*commonDtos.FileDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return &commonDtos.FileDto{Body: io.NopCloser(strings.NewReader("pdf")), Name: "plan ñ.pdf", ContentType: "application/pdf", Size: 3}, nil
}
func (f *fakeProjects) DeleteDocument(_ context.Context, req input.DeleteDocumentRequest) (*dtos.ProjectDto, error) {
	return f.project(req)
}

func newServer() (http.Handler, *fakeProjects) {
	projects := &fakeProjects{}
	auth := &fakeAuth{permissions: map[string][]string{
		pmID:      {"projects:read", "projects:create", "projects:manage"},
		devID:     {"projects:read"},
		outsideID: {},
	}}
	return Routes(NewHandler(projects), auth), projects
}

func call(h http.Handler, method, path, token, body, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func callJSON(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	return call(h, method, path, token, body, "application/json")
}

func multipartBody(t *testing.T, field string, data string) (string, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile(field, "plan.md")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte(data))
	_ = mw.Close()
	return buf.String(), mw.FormDataContentType()
}

func strPtr(s string) *string { return &s }

func TestRoutesPassTheCallerAndTheUrl(t *testing.T) {
	p, d := "/"+projectID, "/"+projectID+"/documents/"+docID
	// A body can't choose who is acting or on what.
	sneaky := `"ActorID":"` + devID + `","ID":"x","ProjectID":"x"`
	for _, c := range []struct {
		method, path, body string
		want               any
	}{
		{"GET", "/", "", input.ListProjectsRequest{ActorID: pmID}},
		{"GET", "/people", "", input.ListPeopleRequest{ActorID: pmID}},
		{"GET", p, "", input.GetProjectRequest{ID: projectID, ActorID: pmID}},
		{"POST", "/", `{"Title":"A","Description":"B","ManagerID":"m","MemberIDs":["u"],` + sneaky + `}`, input.CreateProjectRequest{ActorID: pmID, Title: "A", Description: "B", ManagerID: "m", MemberIDs: []string{"u"}}},
		{"PATCH", p, `{"Title":"A",` + sneaky + `}`, input.UpdateProjectRequest{ID: projectID, ActorID: pmID, Title: strPtr("A")}},
		{"DELETE", p, "", input.DeleteProjectRequest{ID: projectID, ActorID: pmID}},
		{"PUT", p + "/members", `{"MemberIDs":["u"],` + sneaky + `}`, input.SetProjectMembersRequest{ID: projectID, ActorID: pmID, MemberIDs: []string{"u"}}},
		{"PUT", p + "/manager", `{"ManagerID":"m",` + sneaky + `}`, input.SetProjectManagerRequest{ID: projectID, ActorID: pmID, ManagerID: "m"}},
		{"POST", p + "/documents", `{"Title":"A","Url":"https://x.test",` + sneaky + `}`, input.AddDocumentLinkRequest{ProjectID: projectID, ActorID: pmID, Title: "A", Url: "https://x.test"}},
		{"DELETE", d, "", input.DeleteDocumentRequest{ProjectID: projectID, ID: docID, ActorID: pmID}},
		{"GET", d + "/file", "", input.GetDocumentFileRequest{ProjectID: projectID, ID: docID, ActorID: pmID}},
	} {
		name := c.method + " " + c.path
		h, projects := newServer()
		rec := callJSON(h, c.method, c.path, pmID, c.body)
		if rec.Code != http.StatusOK || !reflect.DeepEqual(projects.last, c.want) {
			t.Errorf("%s: status %d, request %+v; want %+v", name, rec.Code, projects.last, c.want)
		}
		if strings.Contains(rec.Body.String(), "secret-key") {
			t.Errorf("%s leaks a storage key", name)
		}

		for token, want := range map[string]int{"": 401, "forged": 401, outsideID: 403} {
			h, projects := newServer()
			if rec := callJSON(h, c.method, c.path, token, c.body); rec.Code != want || projects.last != nil {
				t.Errorf("%s by %q: status = %d, want %d", name, token, rec.Code, want)
			}
		}
	}
}

func TestCreatingNeedsItsPermission(t *testing.T) {
	h, projects := newServer()
	if rec := callJSON(h, "POST", "/", devID, `{"Title":"A"}`); rec.Code != http.StatusForbidden || projects.last != nil {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestProjectResponse(t *testing.T) {
	h, _ := newServer()
	rec := callJSON(h, "GET", "/"+projectID, devID, "")
	var res output.GetProjectResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	d := res.Data
	if !res.Success || d.Title != "Apollo" || d.Manager.Username != "pm" || d.Members == nil || !d.CanEdit || d.CanAdmin || !d.Documents[0].IsFile || d.Documents[0].Size != 3 {
		t.Fatalf("response = %+v", res)
	}
}

func TestUploadDocument(t *testing.T) {
	h, projects := newServer()
	body, ct := multipartBody(t, "file", "# hi")
	rec := call(h, "POST", "/"+projectID+"/documents/file", pmID, body, ct)
	want := input.UploadDocumentRequest{ProjectID: projectID, ActorID: pmID, FileName: "plan.md", Size: 4}
	if rec.Code != http.StatusOK || projects.last != want || projects.file != "# hi" {
		t.Fatalf("status %d, request %+v, file %q", rec.Code, projects.last, projects.file)
	}

	body, ct = multipartBody(t, "other", "# hi")
	if rec := call(h, "POST", "/"+projectID+"/documents/file", pmID, body, ct); rec.Code != http.StatusBadRequest {
		t.Fatalf("no file field: status = %d, want 400", rec.Code)
	}
	body, ct = multipartBody(t, "file", strings.Repeat("a", commonService.MaxDocumentBytes+128<<10))
	if rec := call(h, "POST", "/"+projectID+"/documents/file", pmID, body, ct); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("too large: status = %d, want 413", rec.Code)
	}
}

func TestFilesAreSentAsPrivateDownloads(t *testing.T) {
	h, _ := newServer()
	rec := callJSON(h, "GET", "/"+projectID+"/documents/"+docID+"/file", devID, "")
	if rec.Body.String() != "pdf" {
		t.Fatalf("body = %q", rec.Body.String())
	}
	for header, want := range map[string]string{
		"Content-Type": "application/pdf", "X-Content-Type-Options": "nosniff", "Cache-Control": "private, no-store", "Content-Length": "3",
		"Content-Disposition": "attachment; filename*=utf-8''plan%20%C3%B1.pdf",
	} {
		if got := rec.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
}

func TestErrorsMapToStatusCodes(t *testing.T) {
	for err, want := range map[error]int{
		service.ErrProjectNotFound: 404, service.ErrDocumentNotFound: 404, service.ErrForbidden: 403,
		service.ErrInvalidInput: 400, service.ErrUnknownUser: 400, service.ErrCannotManage: 400,
		service.ErrFileTooLarge: 413, service.ErrUnsupportedFile: 415,
		fmt.Errorf("wrapped: %w", service.ErrForbidden): 403, errors.New("db password is x"): 500,
	} {
		h, projects := newServer()
		projects.err = err
		rec := callJSON(h, "GET", "/"+projectID, devID, "")
		if rec.Code != want || strings.Contains(rec.Body.String(), "password") {
			t.Errorf("%v: status = %d, body %q; want %d", err, rec.Code, rec.Body.String(), want)
		}
	}
	h, _ := newServer()
	if rec := callJSON(h, "POST", "/", pmID, "{"); rec.Code != http.StatusBadRequest {
		t.Errorf("bad JSON: status = %d, want 400", rec.Code)
	}
}
