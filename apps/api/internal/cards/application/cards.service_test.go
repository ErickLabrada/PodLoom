package cards

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto/input"
	commonInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
	projectsService "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application"
	projectsDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	projectsInput "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
)

const (
	managerID = "22222222-2222-4222-8222-222222222222"
	devID     = "33333333-3333-4333-8333-333333333333"
	internID  = "44444444-4444-4444-8444-444444444444"
	otherID   = "55555555-5555-4555-8555-555555555555"
	projectID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	cardID    = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb1"
	secondID  = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb2"
	unknownID = "99999999-9999-4999-8999-999999999999"
)

var ctx = context.Background()

// Fakes

type fakeAccess map[string][]string

func (f fakeAccess) HasPermissions(_ context.Context, userID string, permissions ...string) (bool, error) {
	for _, p := range permissions {
		if !slices.Contains(f[userID], p) {
			return false, nil
		}
	}
	return true, nil
}

type fakeProjects struct{}

func (fakeProjects) GetProject(_ context.Context, req projectsInput.GetProjectRequest) (*projectsDtos.ProjectDto, error) {
	p := projectsDtos.ProjectDto{ID: projectID, Manager: projectsDtos.PersonDto{ID: managerID, Username: "pm"}, Members: []projectsDtos.PersonDto{{ID: devID, Username: "dev"}, {ID: internID, Username: "intern"}}}
	if req.ID != projectID || !p.Involves(req.ActorID) {
		return nil, projectsService.ErrProjectNotFound
	}
	p.CanEdit = req.ActorID == managerID
	return &p, nil
}

type fakeStorage struct {
	commonInterfaces.StorageRepository
	files map[string]string
}

func (f *fakeStorage) Put(_ context.Context, key string, body io.Reader, _ int64, _ string) error {
	b, err := io.ReadAll(body)
	f.files[key] = string(b)
	return err
}

func (f *fakeStorage) Get(_ context.Context, key string) (io.ReadCloser, error) {
	body, ok := f.files[key]
	if !ok {
		return nil, commonInterfaces.ErrObjectNotFound
	}
	return io.NopCloser(strings.NewReader(body)), nil
}

func (f *fakeStorage) Delete(_ context.Context, key string) error {
	delete(f.files, key)
	return nil
}

type fakeRepo struct {
	cards  map[string]*dtos.CardDto
	by     []dtos.ActivityDto
	prefix string
	index  int
	nextID int
	fail   error
}

func (f *fakeRepo) id() string {
	f.nextID++
	return fmt.Sprintf("cccccccc-cccc-4ccc-8ccc-%012d", f.nextID)
}

func (f *fakeRepo) ListCards(context.Context, string) ([]dtos.CardDto, error) {
	out := []dtos.CardDto{}
	for _, id := range []string{cardID, secondID} {
		if c, ok := f.cards[id]; ok {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (f *fakeRepo) GetCard(_ context.Context, _, id string) (*dtos.CardDto, error) {
	c, ok := f.cards[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	cp := *c
	cp.CommitCount = len(c.Commits)
	return &cp, nil
}

func (f *fakeRepo) save(c *dtos.CardDto, fields dtos.CardFieldsDto) {
	c.CardFieldsDto = fields
	c.Assignees, c.BlockedBy = nil, nil
	for _, id := range fields.AssigneeIDs {
		c.Assignees = append(c.Assignees, dtos.PersonDto{ID: id, ProfilePictureKey: "avatars/x/v1.png"})
	}
	if b := f.cards[fields.BlockedByID]; b != nil {
		c.BlockedBy = &dtos.CardRefDto{ID: b.ID, PublicID: b.PublicID}
	}
}

func (f *fakeRepo) change(id string, by []dtos.ActivityDto, apply func(c *dtos.CardDto) error) (*dtos.CardDto, error) {
	if f.fail != nil {
		return nil, f.fail
	}
	c, ok := f.cards[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	if err := apply(c); err != nil {
		return nil, err
	}
	f.by = append(f.by, by...)
	return f.GetCard(ctx, "", id)
}

func (f *fakeRepo) CreateCard(_ context.Context, _, prefix string, fields dtos.CardFieldsDto, by dtos.ActivityDto) (*dtos.CardDto, error) {
	f.prefix = prefix
	c := &dtos.CardDto{ID: f.id(), PublicID: prefix + "-1", Column: dtos.ColumnBacklog}
	f.save(c, fields)
	f.cards[c.ID] = c
	return f.change(c.ID, []dtos.ActivityDto{by}, func(*dtos.CardDto) error { return nil })
}

func (f *fakeRepo) UpdateCard(_ context.Context, _, id string, fields dtos.CardFieldsDto, by []dtos.ActivityDto) (*dtos.CardDto, error) {
	return f.change(id, by, func(c *dtos.CardDto) error { f.save(c, fields); return nil })
}

func (f *fakeRepo) MoveCard(_ context.Context, _, id, column string, index int, by []dtos.ActivityDto) (*dtos.CardDto, error) {
	f.index = index
	return f.change(id, by, func(c *dtos.CardDto) error { c.Column = column; return nil })
}

func (f *fakeRepo) DeleteCard(_ context.Context, _, id string, by dtos.ActivityDto) error {
	_, err := f.change(id, []dtos.ActivityDto{by}, func(*dtos.CardDto) error { return nil })
	delete(f.cards, id)
	return err
}

func (f *fakeRepo) AddCommit(_ context.Context, _, id, url string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return f.change(id, []dtos.ActivityDto{by}, func(c *dtos.CardDto) error {
		c.Commits = append(c.Commits, dtos.CommitDto{ID: f.id(), Url: url})
		return nil
	})
}

func remove[T any](items *[]T, match func(T) bool) error {
	before := len(*items)
	*items = slices.DeleteFunc(slices.Clone(*items), match)
	if len(*items) == before {
		return pgx.ErrNoRows
	}
	return nil
}

func (f *fakeRepo) DeleteCommit(_ context.Context, _, id, commitID string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return f.change(id, []dtos.ActivityDto{by}, func(c *dtos.CardDto) error {
		return remove(&c.Commits, func(x dtos.CommitDto) bool { return x.ID == commitID })
	})
}

func (f *fakeRepo) AddComment(_ context.Context, _, id, userID, body string) (*dtos.CardDto, error) {
	return f.change(id, nil, func(c *dtos.CardDto) error {
		c.Comments = append(c.Comments, dtos.CommentDto{ID: f.id(), Body: body, Author: dtos.PersonDto{ID: userID}})
		return nil
	})
}

func (f *fakeRepo) DeleteComment(_ context.Context, _, id, commentID string) (*dtos.CardDto, error) {
	return f.change(id, nil, func(c *dtos.CardDto) error {
		return remove(&c.Comments, func(x dtos.CommentDto) bool { return x.ID == commentID })
	})
}

func (f *fakeRepo) AddSubtask(_ context.Context, _, id, title string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return f.change(id, []dtos.ActivityDto{by}, func(c *dtos.CardDto) error {
		c.Subtasks = append(c.Subtasks, dtos.SubtaskDto{ID: f.id(), Title: title})
		return nil
	})
}

func (f *fakeRepo) UpdateSubtask(_ context.Context, _, id string, s dtos.SubtaskDto, by []dtos.ActivityDto) (*dtos.CardDto, error) {
	return f.change(id, by, func(c *dtos.CardDto) error {
		for i := range c.Subtasks {
			if c.Subtasks[i].ID == s.ID {
				c.Subtasks[i] = s
			}
		}
		return nil
	})
}

func (f *fakeRepo) DeleteSubtask(_ context.Context, _, id, subtaskID string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return f.change(id, []dtos.ActivityDto{by}, func(c *dtos.CardDto) error {
		return remove(&c.Subtasks, func(x dtos.SubtaskDto) bool { return x.ID == subtaskID })
	})
}

func (f *fakeRepo) AddDocument(_ context.Context, _, id string, d dtos.DocumentDto, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return f.change(id, []dtos.ActivityDto{by}, func(c *dtos.CardDto) error {
		d.ID = f.id()
		c.Documents = append(c.Documents, d)
		return nil
	})
}

func (f *fakeRepo) DeleteDocument(_ context.Context, _, id, documentID string, by dtos.ActivityDto) (*dtos.CardDto, error) {
	return f.change(id, []dtos.ActivityDto{by}, func(c *dtos.CardDto) error {
		return remove(&c.Documents, func(x dtos.DocumentDto) bool { return x.ID == documentID })
	})
}

// The dev is assigned to the first card and nobody to the second.
func setup() (*Service, *fakeRepo, *fakeStorage) {
	fields := dtos.CardFieldsDto{Title: "Login", Category: "Web", Type: "task", Priority: "medium"}
	repo := &fakeRepo{cards: map[string]*dtos.CardDto{
		cardID:   {ID: cardID, PublicID: "WEB-1", Column: dtos.ColumnBacklog, CardFieldsDto: fields, Assignees: []dtos.PersonDto{{ID: devID, Username: "dev"}}},
		secondID: {ID: secondID, PublicID: "WEB-2", Column: dtos.ColumnBacklog, CardFieldsDto: fields},
	}}
	access := fakeAccess{
		managerID: {"projects:read", "projects:manage", "cards:move", "cards:comment"},
		devID:     {"projects:read", "cards:move", "cards:comment", "cards:commit"},
		internID:  {"projects:read", "cards:move"},
	}
	storage := &fakeStorage{files: map[string]string{}}
	return NewService(repo, fakeProjects{}, access, storage).(*Service), repo, storage
}

func ptr[T any](v T) *T { return &v }

func wantErr(t *testing.T, name string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("%s: err = %v, want %v", name, err, want)
	}
}

func TestOnlyPeopleInTheProjectSeeItsCards(t *testing.T) {
	s, _, _ := setup()
	_, err := s.ListCards(ctx, input.ListCardsRequest{ProjectID: projectID, ActorID: otherID})
	wantErr(t, "list", err, ErrProjectNotFound)
	_, err = s.GetCard(ctx, input.GetCardRequest{ProjectID: projectID, ActorID: otherID, ID: cardID})
	wantErr(t, "get", err, ErrProjectNotFound)
	_, err = s.MoveCard(ctx, input.MoveCardRequest{ProjectID: projectID, ActorID: otherID, ID: cardID, Column: "in_process"})
	wantErr(t, "move", err, ErrProjectNotFound)
	_, err = s.GetCard(ctx, input.GetCardRequest{ProjectID: projectID, ActorID: devID, ID: unknownID})
	wantErr(t, "unknown", err, ErrCardNotFound)
	_, err = s.GetCard(ctx, input.GetCardRequest{ProjectID: projectID, ActorID: devID, ID: "nope"})
	wantErr(t, "not an id", err, ErrCardNotFound)
}

func TestWhatEachPersonMayDo(t *testing.T) {
	s, _, _ := setup()
	for name, tc := range map[string]struct {
		actor, card                 string
		edit, move, commit, comment bool
	}{
		"manager":          {managerID, secondID, true, true, true, true},
		"assigned dev":     {devID, cardID, false, true, true, true},
		"dev on any other": {devID, secondID, false, true, false, true},
		"intern":           {internID, cardID, false, true, false, false},
	} {
		c, err := s.GetCard(ctx, input.GetCardRequest{ProjectID: projectID, ActorID: tc.actor, ID: tc.card})
		if err != nil {
			t.Fatal(err)
		}
		if c.CanEdit != tc.edit || c.CanMove != tc.move || c.CanCommit != tc.commit || c.CanComment != tc.comment {
			t.Errorf("%s: %v %v %v %v", name, c.CanEdit, c.CanMove, c.CanCommit, c.CanComment)
		}
	}
	board, err := s.ListCards(ctx, input.ListCardsRequest{ProjectID: projectID, ActorID: internID})
	if err != nil || len(board.Cards) != 2 || board.CanEdit || !board.CanMove {
		t.Fatalf("board = %+v, %v", board, err)
	}
}

func TestOnlyManagersEditCards(t *testing.T) {
	s, repo, _ := setup()
	calls := map[string]func(actor string) error{
		"create": func(a string) error {
			_, err := s.CreateCard(ctx, input.CreateCardRequest{ProjectID: projectID, ActorID: a, Title: "x", Category: "Web"})
			return err
		},
		"update": func(a string) error {
			_, err := s.UpdateCard(ctx, input.UpdateCardRequest{ProjectID: projectID, ActorID: a, ID: cardID, Title: ptr("x")})
			return err
		},
		"subtask": func(a string) error {
			_, err := s.AddSubtask(ctx, input.AddSubtaskRequest{ProjectID: projectID, ActorID: a, CardID: cardID, Title: "x"})
			return err
		},
		"document": func(a string) error {
			_, err := s.AddCardDocumentLink(ctx, input.AddCardDocumentLinkRequest{ProjectID: projectID, ActorID: a, CardID: cardID, Kind: "prototype", Url: "https://x.test"})
			return err
		},
		"delete": func(a string) error {
			return s.DeleteCard(ctx, input.DeleteCardRequest{ProjectID: projectID, ActorID: a, ID: secondID})
		},
	}
	for name, call := range calls {
		wantErr(t, name+" by dev", call(devID), ErrForbidden)
		if len(repo.by) != 0 {
			t.Fatalf("%s changed something", name)
		}
	}
	for name, call := range calls {
		if err := call(managerID); err != nil {
			t.Errorf("%s by manager: %v", name, err)
		}
	}
	if repo.cards[secondID] != nil {
		t.Error("card not deleted")
	}
}

func TestCreateCard(t *testing.T) {
	s, repo, _ := setup()
	c, err := s.CreateCard(ctx, input.CreateCardRequest{
		ProjectID: projectID, ActorID: managerID, Title: "  Sign up ", Category: " Web app ", DueDate: "2027-01-31", Estimate: 2.5,
		Labels: []string{" ui ", "UI", "", "auth"}, AssigneeIDs: []string{devID, devID, managerID}, BlockedByID: cardID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.Title != "Sign up" || c.Category != "Web app" || c.Type != "task" || c.Priority != "medium" || c.DueDate != "2027-01-31" || c.Estimate != 2.5 {
		t.Errorf("card = %+v", c)
	}
	if !slices.Equal(c.Labels, []string{"ui", "auth"}) || len(c.Assignees) != 2 || c.BlockedBy == nil {
		t.Errorf("card = %+v", c)
	}
	if want := "/users/" + devID + "/avatar?v=v1"; c.Assignees[0].ProfilePictureUrl != want {
		t.Errorf("picture = %q", c.Assignees[0].ProfilePictureUrl)
	}
	if len(repo.by) != 1 || repo.by[0].Action != "created" || repo.by[0].Actor.ID != managerID {
		t.Errorf("activity = %+v", repo.by)
	}
}

func TestPublicIDPrefix(t *testing.T) {
	for category, want := range map[string]string{"Backend": "BAC", "web": "WEB", "UI": "UI", "Q & A tests": "QAT", "3D models": "3DM", "Ñandú": "ÑAN"} {
		s, repo, _ := setup()
		if _, err := s.CreateCard(ctx, input.CreateCardRequest{ProjectID: projectID, ActorID: managerID, Title: "x", Category: category}); err != nil || repo.prefix != want {
			t.Errorf("%q: prefix = %q, %v; want %q", category, repo.prefix, err, want)
		}
	}
}

func TestInvalidCards(t *testing.T) {
	valid := input.CreateCardRequest{ProjectID: projectID, ActorID: managerID, Title: "x", Category: "Web"}
	for name, change := range map[string]func(r *input.CreateCardRequest){
		"no title":          func(r *input.CreateCardRequest) { r.Title = "  " },
		"long title":        func(r *input.CreateCardRequest) { r.Title = strings.Repeat("a", 201) },
		"long description":  func(r *input.CreateCardRequest) { r.Description = strings.Repeat("a", 10001) },
		"no category":       func(r *input.CreateCardRequest) { r.Category = "" },
		"no letters":        func(r *input.CreateCardRequest) { r.Category = "--" },
		"long category":     func(r *input.CreateCardRequest) { r.Category = strings.Repeat("a", 41) },
		"type":              func(r *input.CreateCardRequest) { r.Type = "epic" },
		"priority":          func(r *input.CreateCardRequest) { r.Priority = "max" },
		"date":              func(r *input.CreateCardRequest) { r.DueDate = "2027-02-30" },
		"negative estimate": func(r *input.CreateCardRequest) { r.Estimate = -1 },
		"huge estimate":     func(r *input.CreateCardRequest) { r.Estimate = 10001 },
		"long label":        func(r *input.CreateCardRequest) { r.Labels = []string{strings.Repeat("a", 31)} },
		"many labels":       func(r *input.CreateCardRequest) { r.Labels = strings.Split("a b c d e f g h i j k", " ") },
		"outsider":          func(r *input.CreateCardRequest) { r.AssigneeIDs = []string{otherID} },
		"unknown blocker":   func(r *input.CreateCardRequest) { r.BlockedByID = unknownID },
	} {
		s, repo, _ := setup()
		req := valid
		change(&req)
		_, err := s.CreateCard(ctx, req)
		wantErr(t, name, err, ErrInvalidInput)
		if len(repo.cards) != 2 {
			t.Errorf("%s: saved", name)
		}
	}
}

func TestUpdateCardKeepsTheRestAndRecordsChanges(t *testing.T) {
	s, repo, _ := setup()
	c, err := s.UpdateCard(ctx, input.UpdateCardRequest{ProjectID: projectID, ActorID: managerID, ID: cardID, Priority: ptr("high"), Description: ptr("Secret plan"), Title: ptr("Login"), DueDate: ptr("2027-01-31")})
	if err != nil {
		t.Fatal(err)
	}
	if c.Title != "Login" || c.Category != "Web" || c.Priority != "high" || c.PublicID != "WEB-1" || !c.AssignedTo(devID) {
		t.Fatalf("card = %+v", c)
	}
	got := []string{}
	for _, a := range repo.by {
		got = append(got, a.Action+" "+a.Field+" "+a.From+">"+a.To)
	}
	if want := []string{"updated description >", "updated priority medium>high", "updated due date >2027-01-31"}; !slices.Equal(got, want) {
		t.Fatalf("activity = %q", got)
	}

	repo.by = nil
	if c, err = s.UpdateCard(ctx, input.UpdateCardRequest{ProjectID: projectID, ActorID: managerID, ID: cardID, AssigneeIDs: ptr([]string{internID}), BlockedByID: ptr(secondID), DueDate: ptr("")}); err != nil {
		t.Fatal(err)
	}
	if c.AssignedTo(devID) || !c.AssignedTo(internID) || c.BlockedBy == nil || c.DueDate != "" {
		t.Fatalf("card = %+v", c)
	}
	if len(repo.by) != 3 || repo.by[1].From != "dev" || repo.by[1].To != "intern" || repo.by[2].To != "WEB-2" {
		t.Fatalf("activity = %+v", repo.by)
	}

	repo.by = nil
	if _, err = s.UpdateCard(ctx, input.UpdateCardRequest{ProjectID: projectID, ActorID: managerID, ID: cardID, Title: ptr("Login")}); err != nil || len(repo.by) != 0 {
		t.Fatalf("nothing changed but recorded %+v, %v", repo.by, err)
	}
}

func TestCardsCannotBlockEachOther(t *testing.T) {
	s, _, _ := setup()
	block := func(id, by string) error {
		_, err := s.UpdateCard(ctx, input.UpdateCardRequest{ProjectID: projectID, ActorID: managerID, ID: id, BlockedByID: &by})
		return err
	}
	wantErr(t, "itself", block(cardID, cardID), ErrInvalidInput)
	if err := block(cardID, secondID); err != nil {
		t.Fatal(err)
	}
	wantErr(t, "in a circle", block(secondID, cardID), ErrInvalidInput)
}

func TestMoveCard(t *testing.T) {
	s, repo, _ := setup()
	move := func(actor, column string) error {
		_, err := s.MoveCard(ctx, input.MoveCardRequest{ProjectID: projectID, ActorID: actor, ID: cardID, Column: column, Index: 3})
		return err
	}
	wantErr(t, "unknown column", move(managerID, "later"), ErrInvalidInput)
	if err := move(internID, dtos.ColumnInProcess); err != nil {
		t.Fatal(err)
	}
	if len(repo.by) != 1 || repo.by[0].Action != "moved" || repo.by[0].From != "backlog" || repo.by[0].To != "in_process" || repo.index != 3 {
		t.Fatalf("activity = %+v, index = %d", repo.by, repo.index)
	}
	if err := move(internID, dtos.ColumnInProcess); err != nil || len(repo.by) != 1 {
		t.Fatalf("reordering is not recorded: %+v, %v", repo.by, err)
	}
	for _, column := range []string{dtos.ColumnDone, dtos.ColumnQA, dtos.ColumnApproved} {
		wantErr(t, column+" without commits", move(managerID, column), ErrCommitRequired)
	}
	repo.cards[cardID].Commits = []dtos.CommitDto{{ID: unknownID, Url: "https://x.test"}}
	// Only a passed review takes a card past In process; after that it moves freely.
	for _, from := range []string{dtos.ColumnBacklog, dtos.ColumnInProcess} {
		repo.cards[cardID].Column = from
		for _, column := range []string{dtos.ColumnDone, dtos.ColumnQA, dtos.ColumnApproved} {
			wantErr(t, from+" to "+column, move(managerID, column), ErrReviewRequired)
		}
	}
	repo.cards[cardID].Column = dtos.ColumnDone
	for _, column := range []string{dtos.ColumnQA, dtos.ColumnApproved, dtos.ColumnDone, dtos.ColumnInProcess} {
		if err := move(devID, column); err != nil {
			t.Fatalf("to %s: %v", column, err)
		}
	}

	s.access = fakeAccess{internID: {"projects:read"}}
	wantErr(t, "without cards:move", move(internID, dtos.ColumnBacklog), ErrForbidden)
}

func TestCommits(t *testing.T) {
	s, repo, _ := setup()
	add := func(actor, card, url string) (*dtos.CardDto, error) {
		return s.AddCommit(ctx, input.AddCommitRequest{ProjectID: projectID, ActorID: actor, CardID: card, Url: url})
	}
	_, err := add(devID, secondID, "https://x.test/1")
	wantErr(t, "dev not assigned", err, ErrForbidden)
	_, err = add(internID, cardID, "https://x.test/1")
	wantErr(t, "intern", err, ErrForbidden)
	_, err = add(devID, cardID, "javascript:alert(1)")
	wantErr(t, "not a link", err, ErrInvalidInput)

	c, err := add(devID, cardID, " https://x.test/1 ")
	if err != nil || len(c.Commits) != 1 || c.Commits[0].Url != "https://x.test/1" || repo.by[0].Field != "commit" || repo.by[0].To != "https://x.test/1" {
		t.Fatalf("card = %+v, %v", c, err)
	}

	repo.cards[cardID].Column = dtos.ColumnQA
	remove := input.DeleteCommitRequest{ProjectID: projectID, ActorID: devID, CardID: cardID, ID: c.Commits[0].ID}
	_, err = s.DeleteCommit(ctx, remove)
	wantErr(t, "the last one past In process", err, ErrCommitRequired)
	repo.cards[cardID].Column, repo.cards[cardID].ReviewState = dtos.ColumnInProcess, dtos.ReviewPending
	_, err = s.DeleteCommit(ctx, remove)
	wantErr(t, "the last one during a review", err, ErrCommitRequired)
	repo.cards[cardID].ReviewState = dtos.ReviewFailed
	if c, err = s.DeleteCommit(ctx, remove); err != nil || len(c.Commits) != 0 {
		t.Fatalf("card = %+v, %v", c, err)
	}
	_, err = s.DeleteCommit(ctx, remove)
	wantErr(t, "already gone", err, ErrCardPartNotFound)
}

func TestWhoCanRequestAReview(t *testing.T) {
	for name, tc := range map[string]struct {
		actor, column, state string
		commits              int
		want                 bool
	}{
		"assigned dev":   {devID, "in_process", "", 1, true},
		"manager":        {managerID, "in_process", "", 1, true},
		"intern":         {internID, "in_process", "", 1, false},
		"no commits":     {devID, "in_process", "", 0, false},
		"backlog":        {devID, "backlog", "", 1, false},
		"already done":   {devID, "done", "passed", 1, false},
		"pending":        {devID, "in_process", "pending", 1, false},
		"in progress":    {devID, "in_process", "in_progress", 1, false},
		"after a fail":   {devID, "in_process", "failed", 1, true},
		"after a return": {devID, "in_process", "passed", 1, true},
	} {
		s, repo, _ := setup()
		c := repo.cards[cardID]
		c.Column, c.ReviewState, c.Commits = tc.column, tc.state, make([]dtos.CommitDto, tc.commits)
		c.Reviews = []dtos.CardReviewDto{{Reviewer: dtos.PersonDto{ID: devID, ProfilePictureKey: "avatars/x/v1.png"}}}
		got, err := s.GetCard(ctx, input.GetCardRequest{ProjectID: projectID, ActorID: tc.actor, ID: cardID})
		if err != nil || got.CanRequestReview != tc.want {
			t.Errorf("%s: %v, %v", name, got.CanRequestReview, err)
		}
		if got.Reviews[0].Reviewer.ProfilePictureUrl == "" {
			t.Error("no reviewer picture")
		}
	}
}

func TestComments(t *testing.T) {
	s, _, _ := setup()
	add := func(actor, body string) (*dtos.CardDto, error) {
		return s.AddComment(ctx, input.AddCommentRequest{ProjectID: projectID, ActorID: actor, CardID: cardID, Body: body})
	}
	_, err := add(internID, "hi")
	wantErr(t, "intern", err, ErrForbidden)
	_, err = add(devID, " ")
	wantErr(t, "empty", err, ErrInvalidInput)
	_, err = add(devID, strings.Repeat("a", 5001))
	wantErr(t, "too long", err, ErrInvalidInput)

	if _, err = add(managerID, "From the manager"); err != nil {
		t.Fatal(err)
	}
	c, err := add(devID, " Looks good ")
	if err != nil || len(c.Comments) != 2 || c.Comments[1].Body != "Looks good" || c.Comments[0].CanDelete || !c.Comments[1].CanDelete {
		t.Fatalf("card = %+v, %v", c, err)
	}
	remove := func(actor string, i int) error {
		_, err := s.DeleteComment(ctx, input.DeleteCommentRequest{ProjectID: projectID, ActorID: actor, CardID: cardID, ID: c.Comments[i].ID})
		return err
	}
	wantErr(t, "someone else's", remove(devID, 0), ErrForbidden)
	if err := remove(devID, 1); err != nil {
		t.Fatal(err)
	}
	wantErr(t, "again", remove(devID, 1), ErrCardPartNotFound)
	if err := remove(managerID, 0); err != nil {
		t.Fatal(err)
	}
}

func TestSubtasks(t *testing.T) {
	s, repo, _ := setup()
	_, err := s.AddSubtask(ctx, input.AddSubtaskRequest{ProjectID: projectID, ActorID: managerID, CardID: cardID, Title: " "})
	wantErr(t, "no title", err, ErrInvalidInput)
	c, err := s.AddSubtask(ctx, input.AddSubtaskRequest{ProjectID: projectID, ActorID: managerID, CardID: cardID, Title: " Form "})
	if err != nil || len(c.Subtasks) != 1 || c.Subtasks[0].Title != "Form" {
		t.Fatalf("card = %+v, %v", c, err)
	}
	id := c.Subtasks[0].ID
	update := func(actor string, title *string, done *bool) (*dtos.CardDto, error) {
		return s.UpdateSubtask(ctx, input.UpdateSubtaskRequest{ProjectID: projectID, ActorID: actor, CardID: cardID, ID: id, Title: title, Done: done})
	}
	_, err = update(devID, nil, ptr(true))
	wantErr(t, "dev", err, ErrForbidden)
	if c, err = update(managerID, nil, ptr(true)); err != nil || !c.Subtasks[0].Done || c.Subtasks[0].Title != "Form" || repo.by[1].Action != "completed" {
		t.Fatalf("card = %+v, %v, %+v", c, err, repo.by)
	}
	if c, err = update(managerID, ptr("Forms"), ptr(false)); err != nil || c.Subtasks[0].Done || c.Subtasks[0].Title != "Forms" || len(repo.by) != 4 {
		t.Fatalf("card = %+v, %v, %+v", c, err, repo.by)
	}
	remove := input.DeleteSubtaskRequest{ProjectID: projectID, ActorID: managerID, CardID: cardID, ID: id}
	if c, err = s.DeleteSubtask(ctx, remove); err != nil || len(c.Subtasks) != 0 {
		t.Fatalf("card = %+v, %v", c, err)
	}
	_, err = s.DeleteSubtask(ctx, remove)
	wantErr(t, "again", err, ErrCardPartNotFound)
	_, err = update(managerID, nil, ptr(true))
	wantErr(t, "update a removed one", err, ErrCardPartNotFound)
}

func TestDocuments(t *testing.T) {
	s, repo, storage := setup()
	_, err := s.AddCardDocumentLink(ctx, input.AddCardDocumentLinkRequest{ProjectID: projectID, ActorID: managerID, CardID: cardID, Kind: "other", Url: "https://x.test"})
	wantErr(t, "kind", err, ErrInvalidInput)
	_, err = s.AddCardDocumentLink(ctx, input.AddCardDocumentLinkRequest{ProjectID: projectID, ActorID: managerID, CardID: cardID, Kind: "prototype", Url: "ftp://x.test"})
	wantErr(t, "link", err, ErrInvalidInput)
	c, err := s.AddCardDocumentLink(ctx, input.AddCardDocumentLinkRequest{ProjectID: projectID, ActorID: managerID, CardID: cardID, Kind: "prototype", Url: "https://figma.com/x"})
	if err != nil || c.Documents[0].Title != "figma.com" || c.Documents[0].Kind != "prototype" {
		t.Fatalf("card = %+v, %v", c, err)
	}

	upload := func(name, body string) (*dtos.CardDto, error) {
		return s.UploadCardDocument(ctx, input.UploadCardDocumentRequest{ProjectID: projectID, ActorID: managerID, CardID: cardID, Kind: "architecture", FileName: name, File: strings.NewReader(body), Size: int64(len(body))})
	}
	_, err = upload("run.exe", "MZ")
	wantErr(t, "file type", err, ErrUnsupportedFile)
	if c, err = upload("notes.md", "# Hi"); err != nil || len(storage.files) != 1 {
		t.Fatalf("card = %+v, %v", c, err)
	}
	file := c.Documents[1]
	if want := "/projects/" + projectID + "/cards/" + cardID + "/documents/" + file.ID + "/file"; file.Url != want || !strings.HasPrefix(file.StorageKey, "projects/"+projectID+"/cards/"+cardID+"/") {
		t.Fatalf("file = %+v", file)
	}

	get := func(actor, id string) (string, error) {
		f, err := s.GetCardDocumentFile(ctx, input.GetCardDocumentFileRequest{ProjectID: projectID, ActorID: actor, CardID: cardID, ID: id})
		if err != nil {
			return "", err
		}
		b, _ := io.ReadAll(f.Body)
		return f.Name + " " + string(b), nil
	}
	if got, err := get(internID, file.ID); err != nil || got != "notes.md # Hi" {
		t.Fatalf("file = %q, %v", got, err)
	}
	_, err = get(otherID, file.ID)
	wantErr(t, "outsider", err, ErrProjectNotFound)
	_, err = get(internID, c.Documents[0].ID)
	wantErr(t, "a link has no file", err, ErrCardPartNotFound)

	repo.fail = errors.New("database down")
	if _, err = upload("more.md", "x"); err == nil || len(storage.files) != 1 {
		t.Fatalf("a file that wasn't saved stays stored: %v, %v", storage.files, err)
	}
	repo.fail = nil

	remove := input.DeleteCardDocumentRequest{ProjectID: projectID, ActorID: managerID, CardID: cardID, ID: file.ID}
	if c, err = s.DeleteCardDocument(ctx, remove); err != nil || len(c.Documents) != 1 {
		t.Fatalf("card = %+v, %v", c, err)
	}
	_, err = s.DeleteCardDocument(ctx, remove)
	wantErr(t, "again", err, ErrCardPartNotFound)
}
