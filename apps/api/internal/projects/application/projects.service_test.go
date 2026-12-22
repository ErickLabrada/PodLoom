package projects

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	commonService "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application"
	commonInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
)

const (
	adminID   = "11111111-1111-4111-8111-111111111111"
	managerID = "22222222-2222-4222-8222-222222222222"
	devID     = "33333333-3333-4333-8333-333333333333"
	internID  = "44444444-4444-4444-8444-444444444444"
	otherPMID = "55555555-5555-4555-8555-555555555555"
	unknownID = "99999999-9999-4999-8999-999999999999"
	projectID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	linkID    = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

var ctx = context.Background()

// Fakes

type fakeAccess map[string][]string

func (f fakeAccess) HasPermissions(_ context.Context, userID string, permissions ...string) (bool, error) {
	granted := map[string]bool{}
	for _, p := range f[userID] {
		granted[p] = true
	}
	for _, p := range permissions {
		if !granted[p] {
			return false, nil
		}
	}
	return true, nil
}

type fakeRepo struct {
	people   map[string]dtos.PersonDto
	projects map[string]*dtos.ProjectDto
	nextID   int
	failAdd  bool
}

func (f *fakeRepo) id() string {
	f.nextID++
	return fmt.Sprintf("cccccccc-cccc-4ccc-8ccc-%012d", f.nextID)
}

func (f *fakeRepo) pick(ids []string) []dtos.PersonDto {
	out := []dtos.PersonDto{}
	for _, id := range ids {
		if p, ok := f.people[id]; ok {
			out = append(out, p)
		}
	}
	return out
}

func (f *fakeRepo) ListProjects(_ context.Context, userID string) ([]dtos.ProjectDto, error) {
	out := []dtos.ProjectDto{}
	for _, p := range f.projects {
		if userID == "" || p.Involves(userID) {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (f *fakeRepo) GetProject(_ context.Context, id string) (*dtos.ProjectDto, error) {
	p, ok := f.projects[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	cp := *p
	return &cp, nil
}

func (f *fakeRepo) CreateProject(_ context.Context, n dtos.NewProjectDto) (*dtos.ProjectDto, error) {
	p := &dtos.ProjectDto{ID: f.id(), Title: n.Title, Description: n.Description, Manager: f.people[n.ManagerID], Members: f.pick(n.MemberIDs)}
	f.projects[p.ID] = p
	cp := *p
	return &cp, nil
}

func (f *fakeRepo) UpdateProject(ctx context.Context, id, title, description string) (*dtos.ProjectDto, error) {
	f.projects[id].Title, f.projects[id].Description = title, description
	return f.GetProject(ctx, id)
}

func (f *fakeRepo) SetManager(ctx context.Context, id, managerID string) (*dtos.ProjectDto, error) {
	f.projects[id].Manager = f.people[managerID]
	return f.GetProject(ctx, id)
}

func (f *fakeRepo) SetMembers(ctx context.Context, id string, memberIDs []string) (*dtos.ProjectDto, error) {
	f.projects[id].Members = f.pick(memberIDs)
	return f.GetProject(ctx, id)
}

func (f *fakeRepo) DeleteProject(_ context.Context, id string) error {
	delete(f.projects, id)
	return nil
}

func (f *fakeRepo) AddDocument(ctx context.Context, id string, d dtos.DocumentDto) (*dtos.ProjectDto, error) {
	if f.failAdd {
		return nil, errors.New("database down")
	}
	d.ID = f.id()
	f.projects[id].Documents = append(f.projects[id].Documents, d)
	return f.GetProject(ctx, id)
}

func (f *fakeRepo) DeleteDocument(ctx context.Context, id, documentID string) (*dtos.ProjectDto, error) {
	kept := []dtos.DocumentDto{}
	for _, d := range f.projects[id].Documents {
		if d.ID != documentID {
			kept = append(kept, d)
		}
	}
	if len(kept) == len(f.projects[id].Documents) {
		return nil, pgx.ErrNoRows
	}
	f.projects[id].Documents = kept
	return f.GetProject(ctx, id)
}

func (f *fakeRepo) ListPeople(context.Context) ([]dtos.PersonDto, error) {
	return f.pick([]string{adminID, managerID, devID, internID, otherPMID}), nil
}

func (f *fakeRepo) FindPeople(_ context.Context, ids []string) ([]dtos.PersonDto, error) {
	return f.pick(ids), nil
}

type fakeStorage struct {
	objects map[string][]byte
}

func (f *fakeStorage) Put(_ context.Context, key string, body io.Reader, size int64, _ string) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if int64(len(data)) != size {
		return fmt.Errorf("size %d does not match %d bytes", size, len(data))
	}
	f.objects[key] = data
	return nil
}

func (f *fakeStorage) Get(_ context.Context, key string) (io.ReadCloser, error) {
	data, ok := f.objects[key]
	if !ok {
		return nil, commonInterfaces.ErrObjectNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (f *fakeStorage) Delete(_ context.Context, key string) error {
	delete(f.objects, key)
	return nil
}

type fixture struct {
	svc     *Service
	repo    *fakeRepo
	storage *fakeStorage
}

// One project, "Apollo": managerID manages it and devID and internID are members.
func newFixture() fixture {
	person := func(id, name string, canManage bool) dtos.PersonDto {
		return dtos.PersonDto{ID: id, Username: name, Names: name, CanManage: canManage}
	}
	repo := &fakeRepo{
		people: map[string]dtos.PersonDto{
			adminID: person(adminID, "admin", true), managerID: person(managerID, "manager", true), otherPMID: person(otherPMID, "other", true),
			devID: person(devID, "dev", false), internID: person(internID, "intern", false),
		},
	}
	repo.projects = map[string]*dtos.ProjectDto{projectID: {
		ID: projectID, Title: "Apollo", Description: "Moon", Manager: repo.people[managerID],
		Members:   []dtos.PersonDto{repo.people[devID], repo.people[internID]},
		Documents: []dtos.DocumentDto{{ID: linkID, Title: "Diagram", Url: "https://example.com/d"}},
	}}
	access := fakeAccess{
		adminID:   {"projects:read", "projects:create", "projects:manage", "projects:admin"},
		managerID: {"projects:read", "projects:create", "projects:manage"},
		otherPMID: {"projects:read", "projects:create", "projects:manage"},
		devID:     {"projects:read"},
		internID:  {"projects:read"},
	}
	storage := &fakeStorage{objects: map[string][]byte{}}
	return fixture{svc: NewService(repo, access, storage).(*Service), repo: repo, storage: storage}
}

func ids(people []dtos.PersonDto) string {
	out := []string{}
	for _, p := range people {
		out = append(out, p.Username)
	}
	return strings.Join(out, ",")
}

// Who sees what

func TestProjectsAreVisibleToTheirPeopleAndAdmins(t *testing.T) {
	f := newFixture()
	for id, want := range map[string]int{adminID: 1, managerID: 1, devID: 1, internID: 1, otherPMID: 0} {
		list, err := f.svc.ListProjects(ctx, input.ListProjectsRequest{ActorID: id})
		if err != nil || len(list) != want {
			t.Errorf("%s lists %d projects, %v; want %d", id, len(list), err, want)
		}
		_, err = f.svc.GetProject(ctx, input.GetProjectRequest{ID: projectID, ActorID: id})
		if want == 1 && err != nil || want == 0 && !errors.Is(err, ErrProjectNotFound) {
			t.Errorf("%s gets the project: err = %v", id, err)
		}
	}
	for _, id := range []string{unknownID, "x", ""} {
		if _, err := f.svc.GetProject(ctx, input.GetProjectRequest{ID: id, ActorID: adminID}); !errors.Is(err, ErrProjectNotFound) {
			t.Errorf("%q: err = %v, want ErrProjectNotFound", id, err)
		}
	}
}

func TestProjectsSayWhatTheCallerCanDo(t *testing.T) {
	f := newFixture()
	for id, want := range map[string][2]bool{adminID: {true, true}, managerID: {true, false}, devID: {false, false}} {
		p, err := f.svc.GetProject(ctx, input.GetProjectRequest{ID: projectID, ActorID: id})
		if err != nil || p.CanEdit != want[0] || p.CanAdmin != want[1] {
			t.Errorf("%s: edit %v, admin %v, %v; want %v", id, p.CanEdit, p.CanAdmin, err, want)
		}
	}
}

func TestManagersWithoutThePermissionOnlyView(t *testing.T) {
	f := newFixture()
	f.repo.projects[projectID].Manager = f.repo.people[devID]

	p, err := f.svc.GetProject(ctx, input.GetProjectRequest{ID: projectID, ActorID: devID})
	if err != nil || p.CanEdit {
		t.Fatalf("project = %+v, %v; want view only", p, err)
	}
}

func TestPicturesBecomeApiPaths(t *testing.T) {
	f := newFixture()
	dev := f.repo.people[devID]
	dev.ProfilePictureKey = "avatars/dev/a.png"
	f.repo.projects[projectID].Members = []dtos.PersonDto{dev}

	p, err := f.svc.GetProject(ctx, input.GetProjectRequest{ID: projectID, ActorID: devID})
	if err != nil || p.Members[0].ProfilePictureUrl != "/users/"+devID+"/avatar?v=a" {
		t.Fatalf("project = %+v, %v", p, err)
	}
}

// Create

func TestManagersCreateTheirOwnProjects(t *testing.T) {
	f := newFixture()
	p, err := f.svc.CreateProject(ctx, input.CreateProjectRequest{
		ActorID: managerID, Title: "  Gemini ", Description: " Two seats ",
		MemberIDs: []string{devID, devID, managerID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Gemini" || p.Description != "Two seats" || p.Manager.ID != managerID || ids(p.Members) != "dev" || !p.CanEdit {
		t.Fatalf("project = %+v; want trimmed text, the creator as manager and dev once", p)
	}

	_, err = f.svc.CreateProject(ctx, input.CreateProjectRequest{ActorID: managerID, Title: "X", ManagerID: otherPMID})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("choosing another manager: err = %v, want ErrForbidden", err)
	}
}

func TestAdminsChooseTheManager(t *testing.T) {
	f := newFixture()
	p, err := f.svc.CreateProject(ctx, input.CreateProjectRequest{ActorID: adminID, Title: "Gemini", ManagerID: otherPMID})
	if err != nil || p.Manager.ID != otherPMID {
		t.Fatalf("project = %+v, %v", p, err)
	}
	if p, err = f.svc.CreateProject(ctx, input.CreateProjectRequest{ActorID: adminID, Title: "Mercury"}); err != nil || p.Manager.ID != adminID {
		t.Fatalf("no manager given = %+v, %v; want the admin", p, err)
	}
}

func TestCreateProjectValidates(t *testing.T) {
	f := newFixture()
	valid := input.CreateProjectRequest{ActorID: adminID, Title: "Gemini", ManagerID: managerID}
	cases := map[string]struct {
		change func(*input.CreateProjectRequest)
		want   error
	}{
		"no title":            {func(r *input.CreateProjectRequest) { r.Title = "  " }, ErrInvalidInput},
		"long title":          {func(r *input.CreateProjectRequest) { r.Title = strings.Repeat("a", 121) }, ErrInvalidInput},
		"long description":    {func(r *input.CreateProjectRequest) { r.Description = strings.Repeat("a", 5001) }, ErrInvalidInput},
		"unknown manager":     {func(r *input.CreateProjectRequest) { r.ManagerID = unknownID }, ErrUnknownUser},
		"manager can't":       {func(r *input.CreateProjectRequest) { r.ManagerID = devID }, ErrCannotManage},
		"unknown member":      {func(r *input.CreateProjectRequest) { r.MemberIDs = []string{unknownID} }, ErrUnknownUser},
		"malformed member id": {func(r *input.CreateProjectRequest) { r.MemberIDs = []string{"x"} }, ErrUnknownUser},
	}
	for name, c := range cases {
		req := valid
		c.change(&req)
		if _, err := f.svc.CreateProject(ctx, req); !errors.Is(err, c.want) || !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: err = %v, want %v", name, err, c.want)
		}
	}
	if len(f.repo.projects) != 1 {
		t.Fatal("an invalid project was stored")
	}
}

// Change

func strPtr(s string) *string { return &s }

func TestOnlyTheManagerAndAdminsChangeAProject(t *testing.T) {
	link := input.AddDocumentLinkRequest{ProjectID: projectID, Url: "https://example.com"}
	file := func(actor string) input.UploadDocumentRequest {
		return input.UploadDocumentRequest{ProjectID: projectID, ActorID: actor, FileName: "a.md", File: strings.NewReader("# hi"), Size: 4}
	}
	actions := map[string]func(f fixture, actor string) error{
		"update": func(f fixture, a string) error {
			_, err := f.svc.UpdateProject(ctx, input.UpdateProjectRequest{ID: projectID, ActorID: a, Title: strPtr("New")})
			return err
		},
		"members": func(f fixture, a string) error {
			_, err := f.svc.SetProjectMembers(ctx, input.SetProjectMembersRequest{ID: projectID, ActorID: a, MemberIDs: []string{devID}})
			return err
		},
		"link": func(f fixture, a string) error {
			req := link
			req.ActorID = a
			_, err := f.svc.AddDocumentLink(ctx, req)
			return err
		},
		"file": func(f fixture, a string) error {
			_, err := f.svc.UploadDocument(ctx, file(a))
			return err
		},
		"remove document": func(f fixture, a string) error {
			_, err := f.svc.DeleteDocument(ctx, input.DeleteDocumentRequest{ProjectID: projectID, ID: linkID, ActorID: a})
			return err
		},
	}
	for name, act := range actions {
		for actor, want := range map[string]error{adminID: nil, managerID: nil, devID: ErrForbidden, otherPMID: ErrProjectNotFound} {
			f := newFixture()
			if err := act(f, actor); !errors.Is(err, want) {
				t.Errorf("%s by %s: err = %v, want %v", name, f.repo.people[actor].Username, err, want)
			}
			if want != nil && len(f.storage.objects) != 0 {
				t.Errorf("%s by %s stored a file", name, f.repo.people[actor].Username)
			}
		}
	}
}

func TestOnlyAdminsChangeTheManagerOrDelete(t *testing.T) {
	for actor, want := range map[string]error{adminID: nil, managerID: ErrForbidden, devID: ErrForbidden, otherPMID: ErrProjectNotFound} {
		f := newFixture()
		_, err := f.svc.SetProjectManager(ctx, input.SetProjectManagerRequest{ID: projectID, ActorID: actor, ManagerID: otherPMID})
		if !errors.Is(err, want) {
			t.Errorf("manager by %s: err = %v, want %v", actor, err, want)
		}
		f = newFixture()
		if err := f.svc.DeleteProject(ctx, input.DeleteProjectRequest{ID: projectID, ActorID: actor}); !errors.Is(err, want) {
			t.Errorf("delete by %s: err = %v, want %v", actor, err, want)
		}
	}
}

func TestUpdateProjectChangesOnlyGivenFields(t *testing.T) {
	f := newFixture()
	p, err := f.svc.UpdateProject(ctx, input.UpdateProjectRequest{ID: projectID, ActorID: managerID, Description: strPtr(" Mars ")})
	if err != nil || p.Title != "Apollo" || p.Description != "Mars" || !p.CanEdit {
		t.Fatalf("project = %+v, %v", p, err)
	}
	if _, err := f.svc.UpdateProject(ctx, input.UpdateProjectRequest{ID: projectID, ActorID: managerID, Title: strPtr(" ")}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("blank title: err = %v", err)
	}
}

func TestMembersNeverIncludeTheManager(t *testing.T) {
	f := newFixture()
	p, err := f.svc.SetProjectMembers(ctx, input.SetProjectMembersRequest{ID: projectID, ActorID: managerID, MemberIDs: []string{managerID, strings.ToUpper(internID)}})
	if err != nil || ids(p.Members) != "intern" {
		t.Fatalf("members = %v, %v", ids(p.Members), err)
	}
	if _, err := f.svc.SetProjectMembers(ctx, input.SetProjectMembersRequest{ID: projectID, ActorID: managerID, MemberIDs: []string{unknownID}}); !errors.Is(err, ErrUnknownUser) {
		t.Fatalf("unknown member: err = %v", err)
	}
}

func TestTheNewManagerMustBeAbleToManage(t *testing.T) {
	f := newFixture()
	if _, err := f.svc.SetProjectManager(ctx, input.SetProjectManagerRequest{ID: projectID, ActorID: adminID, ManagerID: devID}); !errors.Is(err, ErrCannotManage) {
		t.Fatalf("err = %v, want ErrCannotManage", err)
	}
}

func TestPeopleAreListedForThoseWhoPickThem(t *testing.T) {
	f := newFixture()
	people, err := f.svc.ListPeople(ctx, input.ListPeopleRequest{ActorID: managerID})
	if err != nil || len(people) != 5 {
		t.Fatalf("people = %v, %v", people, err)
	}
	if _, err := f.svc.ListPeople(ctx, input.ListPeopleRequest{ActorID: devID}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("dev: err = %v, want ErrForbidden", err)
	}
}

// Documents

func TestDocumentLinks(t *testing.T) {
	f := newFixture()
	p, err := f.svc.AddDocumentLink(ctx, input.AddDocumentLinkRequest{ProjectID: projectID, ActorID: managerID, Url: " https://figma.com/file/1 "})
	if err != nil || len(p.Documents) != 2 || p.Documents[1].Url != "https://figma.com/file/1" || p.Documents[1].Title != "figma.com" {
		t.Fatalf("documents = %+v, %v; want the host as the title", p, err)
	}
	p, err = f.svc.AddDocumentLink(ctx, input.AddDocumentLinkRequest{ProjectID: projectID, ActorID: managerID, Title: " C4 model ", Url: "http://x.test"})
	if err != nil || p.Documents[2].Title != "C4 model" {
		t.Fatalf("documents = %+v, %v", p, err)
	}

	for _, url := range []string{"", "figma.com/file", "javascript:alert(1)", "ftp://x.test", "https://", "https://x.test/" + strings.Repeat("a", 2000)} {
		if _, err := f.svc.AddDocumentLink(ctx, input.AddDocumentLinkRequest{ProjectID: projectID, ActorID: managerID, Url: url}); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%.30q: err = %v, want ErrInvalidInput", url, err)
		}
	}
}

func upload(f fixture, name string, data []byte) (*dtos.ProjectDto, error) {
	return f.svc.UploadDocument(ctx, input.UploadDocumentRequest{ProjectID: projectID, ActorID: managerID, FileName: name, File: bytes.NewReader(data), Size: int64(len(data))})
}

func TestUploadedDocumentsAreStoredPrivately(t *testing.T) {
	f := newFixture()
	files := map[string][]byte{
		"spec.PDF":  []byte("%PDF-1.7 body"),
		"notes.md":  []byte("<h1>Title</h1>\n\ntext"),
		"flow.png":  []byte("\x89PNG\r\n\x1a\n...."),
		"plan.docx": []byte("PK\x03\x04......"),
	}
	for name, data := range files {
		p, err := upload(f, name, data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		d := p.Documents[len(p.Documents)-1]
		if d.Title != name || d.FileName != name || d.Size != int64(len(data)) || d.Url != "/projects/"+projectID+"/documents/"+d.ID+"/file" {
			t.Fatalf("%s: document = %+v", name, d)
		}
		if !strings.HasPrefix(d.StorageKey, "projects/"+projectID+"/") || !bytes.Equal(f.storage.objects[d.StorageKey], data) {
			t.Fatalf("%s: stored under %q", name, d.StorageKey)
		}

		file, err := f.svc.GetDocumentFile(ctx, input.GetDocumentFileRequest{ProjectID: projectID, ID: d.ID, ActorID: devID})
		if err != nil {
			t.Fatalf("%s: a member downloads it: %v", name, err)
		}
		got, _ := io.ReadAll(file.Body)
		if !bytes.Equal(got, data) || file.Name != name || file.ContentType == "" || file.Size != int64(len(data)) {
			t.Fatalf("%s: file = %+v", name, file)
		}

		if _, err := f.svc.GetDocumentFile(ctx, input.GetDocumentFileRequest{ProjectID: projectID, ID: d.ID, ActorID: otherPMID}); !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("%s: an outsider: err = %v, want ErrProjectNotFound", name, err)
		}
	}
	for _, id := range []string{linkID, unknownID, "x"} {
		if _, err := f.svc.GetDocumentFile(ctx, input.GetDocumentFileRequest{ProjectID: projectID, ID: id, ActorID: devID}); !errors.Is(err, ErrDocumentNotFound) {
			t.Errorf("%s: err = %v, want ErrDocumentNotFound", id, err)
		}
	}
}

func TestUploadDocumentRejectsOtherFiles(t *testing.T) {
	f := newFixture()
	for name, data := range map[string][]byte{
		"run.exe":  []byte("MZ...."),
		"page.htm": []byte("<html>"),
		"fake.pdf": []byte("<html>not a pdf"),
		"fake.md":  []byte("\x89PNG\r\n\x1a\n"),
		"empty.md": {},
		"noext":    []byte("text"),
	} {
		if _, err := upload(f, name, data); !errors.Is(err, ErrUnsupportedFile) {
			t.Errorf("%s: err = %v, want ErrUnsupportedFile", name, err)
		}
	}
	big := input.UploadDocumentRequest{ProjectID: projectID, ActorID: managerID, FileName: "a.pdf", File: strings.NewReader("%PDF-"), Size: commonService.MaxDocumentBytes + 1}
	if _, err := f.svc.UploadDocument(ctx, big); !errors.Is(err, ErrFileTooLarge) {
		t.Errorf("too large: err = %v", err)
	}
	if len(f.storage.objects) != 0 {
		t.Fatal("a rejected file was stored")
	}
}

func TestUploadedFileNamesAreCleaned(t *testing.T) {
	f := newFixture()
	p, err := upload(f, `C:\docs\my "plan"`+"\r\n.md", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Documents[1].FileName; got != `my "plan".md` {
		t.Fatalf("file name = %q", got)
	}
}

func TestAFileThatCannotBeSavedIsRemovedFromStorage(t *testing.T) {
	f := newFixture()
	f.repo.failAdd = true
	if _, err := upload(f, "a.md", []byte("x")); err == nil {
		t.Fatal("expected an error")
	}
	if len(f.storage.objects) != 0 {
		t.Fatal("the file was left in storage")
	}
}

func TestDeletedDocumentsKeepTheirFile(t *testing.T) {
	f := newFixture()
	p, err := upload(f, "a.md", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	id := p.Documents[1].ID
	if p, err = f.svc.DeleteDocument(ctx, input.DeleteDocumentRequest{ProjectID: projectID, ID: id, ActorID: managerID}); err != nil || len(p.Documents) != 1 {
		t.Fatalf("project = %+v, %v", p, err)
	}
	if len(f.storage.objects) != 1 {
		t.Fatal("soft delete keeps the file")
	}
	if _, err := f.svc.DeleteDocument(ctx, input.DeleteDocumentRequest{ProjectID: projectID, ID: id, ActorID: managerID}); !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("again: err = %v, want ErrDocumentNotFound", err)
	}
}
