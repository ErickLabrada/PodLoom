//go:build integration

package cards

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
)

// Run against a database built from db/init.sql and db/seed.sql:
//   DB_URL=... go test -tags integration ./internal/cards/infrastructure/persistance/

const missing = "00000000-0000-4000-8000-000000000000"

var ctx = context.Background()

type fixture struct {
	*Repository
	t               *testing.T
	project, other  string
	pm, dev, intern string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db, err := pgxpool.New(ctx, os.Getenv("DB_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	f := &fixture{Repository: NewRepository(db), t: t}
	cleanup := func() { f.exec(`DELETE FROM projects WHERE title LIKE 'It cards%'`) }
	cleanup()
	t.Cleanup(cleanup)
	f.pm, f.dev, f.intern = f.one(`SELECT id::text FROM users WHERE username = 'projectmanager'`), f.one(`SELECT id::text FROM users WHERE username = 'dev'`), f.one(`SELECT id::text FROM users WHERE username = 'intern'`)
	f.project = f.one(`INSERT INTO projects (title, manager_id) VALUES ('It cards', $1) RETURNING id::text`, f.pm)
	f.other = f.one(`INSERT INTO projects (title, manager_id) VALUES ('It cards 2', $1) RETURNING id::text`, f.pm)
	f.exec(`INSERT INTO project_members (project_id, user_id) VALUES ($1, $2), ($1, $3)`, f.project, f.dev, f.intern)
	return f
}

func (f *fixture) exec(query string, args ...any) {
	f.t.Helper()
	if _, err := f.db.Exec(ctx, query, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) one(query string, args ...any) string {
	f.t.Helper()
	var v string
	if err := f.db.QueryRow(ctx, query, args...).Scan(&v); err != nil {
		f.t.Fatal(err)
	}
	return v
}

func (f *fixture) by(action string) dtos.ActivityDto {
	return dtos.ActivityDto{Actor: dtos.PersonDto{ID: f.pm}, Action: action}
}

func fields(title string) dtos.CardFieldsDto {
	return dtos.CardFieldsDto{Title: title, Category: "Web", Type: "task", Priority: "medium"}
}

func (f *fixture) create(project, prefix, title string) *dtos.CardDto {
	f.t.Helper()
	c, err := f.CreateCard(ctx, project, prefix, fields(title), f.by("created"))
	if err != nil {
		f.t.Fatal(err)
	}
	return c
}

// "a b | c" is a and b in Backlog, c in In process.
func (f *fixture) board() string {
	f.t.Helper()
	cards, err := f.ListCards(ctx, f.project)
	if err != nil {
		f.t.Fatal(err)
	}
	byColumn := map[string][]string{}
	for _, c := range cards {
		byColumn[c.Column] = append(byColumn[c.Column], c.Title)
	}
	return strings.Join(byColumn["backlog"], " ") + " | " + strings.Join(byColumn["in_process"], " ")
}

func TestCardLifecycle(t *testing.T) {
	f := newFixture(t)
	blocker := f.create(f.project, "API", "Blocker")
	full := dtos.CardFieldsDto{Title: "Login", Description: "Form", Category: "Web", Type: "bug", Priority: "high", DueDate: "2027-01-31", Estimate: 2.5, Labels: []string{"ui", "auth"}, AssigneeIDs: []string{f.intern, f.dev}, BlockedByID: blocker.ID}
	c, err := f.CreateCard(ctx, f.project, "WEB", full, f.by("created"))
	if err != nil {
		t.Fatal(err)
	}
	if c.PublicID != "WEB-1" || c.Column != "backlog" || c.Title != "Login" || c.Description != "Form" || c.Type != "bug" || c.Priority != "high" || c.DueDate != "2027-01-31" || c.Estimate != 2.5 || strings.Join(c.Labels, " ") != "ui auth" || c.CreatedBy.Username != "projectmanager" || c.CreatedAt.IsZero() {
		t.Fatalf("card = %+v", c)
	}
	if len(c.Assignees) != 2 || c.Assignees[0].Username != "dev" || c.BlockedBy == nil || c.BlockedBy.PublicID != "API-1" || c.BlockedBy.Column != "backlog" {
		t.Fatalf("card = %+v", c)
	}
	if len(c.Activity) != 1 || c.Activity[0].Action != "created" || c.Activity[0].Actor.Username != "projectmanager" {
		t.Fatalf("activity = %+v", c.Activity)
	}

	next := fields("Sign in")
	next.AssigneeIDs = []string{f.dev}
	c, err = f.UpdateCard(ctx, f.project, c.ID, next, []dtos.ActivityDto{f.by("updated"), f.by("updated")})
	if err != nil || c.Title != "Sign in" || c.PublicID != "WEB-1" || c.DueDate != "" || c.Estimate != 0 || len(c.Labels) != 0 || len(c.Assignees) != 1 || c.BlockedBy != nil || len(c.Activity) != 3 || c.Activity[0].Action != "updated" {
		t.Fatalf("card = %+v, %v", c, err)
	}
	next.AssigneeIDs = []string{f.dev, f.intern}
	if c, err = f.UpdateCard(ctx, f.project, c.ID, next, nil); err != nil || len(c.Assignees) != 2 {
		t.Fatalf("someone unassigned can come back: %+v, %v", c, err)
	}

	f.exec(`UPDATE project_members SET deleted_at = now() WHERE project_id = $1 AND user_id = $2`, f.project, f.intern)
	if c, _ = f.GetCard(ctx, f.project, c.ID); len(c.Assignees) != 1 {
		t.Fatalf("someone who left the project is still assigned: %+v", c.Assignees)
	}

	if _, err := f.GetCard(ctx, f.other, c.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("through another project: %v", err)
	}
	if err := f.DeleteCard(ctx, f.project, c.ID, f.by("removed")); err != nil {
		t.Fatal(err)
	}
	if f.one(`SELECT (deleted_at IS NOT NULL)::text FROM cards WHERE id = $1`, c.ID) != "true" {
		t.Error("the row is gone")
	}
	_, getErr := f.GetCard(ctx, f.project, c.ID)
	_, updateErr := f.UpdateCard(ctx, f.project, c.ID, next, nil)
	_, moveErr := f.MoveCard(ctx, f.project, c.ID, "qa", 0, nil)
	_, commitErr := f.AddCommit(ctx, f.project, c.ID, "https://x.test", f.by("added"))
	_, createErr := f.CreateCard(ctx, missing, "WEB", next, f.by("created"))
	for name, err := range map[string]error{"get": getErr, "update": updateErr, "move": moveErr, "commit": commitErr, "delete": f.DeleteCard(ctx, f.project, c.ID, f.by("removed")), "create in no project": createErr} {
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: err = %v, want pgx.ErrNoRows", name, err)
		}
	}
}

func TestPublicNumbers(t *testing.T) {
	f := newFixture(t)
	first := f.create(f.project, "WEB", "a")
	second := f.create(f.project, "WEB", "b")
	if first.PublicID != "WEB-1" || second.PublicID != "WEB-2" || f.create(f.project, "API", "c").PublicID != "API-1" || f.create(f.other, "WEB", "d").PublicID != "WEB-1" {
		t.Fatal("wrong numbers")
	}
	if err := f.DeleteCard(ctx, f.project, second.ID, f.by("removed")); err != nil {
		t.Fatal(err)
	}
	if got := f.create(f.project, "WEB", "e").PublicID; got != "WEB-3" {
		t.Fatalf("a deleted card's number came back: %s", got)
	}

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := f.CreateCard(ctx, f.project, "QAX", fields("x"), f.by("created")); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if got := f.create(f.project, "QAX", "last").PublicID; got != "QAX-9" {
		t.Fatalf("after 8 at once: %s", got)
	}
}

func TestMoveCard(t *testing.T) {
	f := newFixture(t)
	ids := map[string]string{}
	for _, title := range []string{"a", "b", "c", "d"} {
		ids[title] = f.create(f.project, "WEB", title).ID
	}
	for _, step := range []struct {
		card, column string
		index        int
		want         string
	}{
		{"d", "backlog", 0, "d a b c | "},
		{"d", "backlog", 2, "a b d c | "},
		{"a", "backlog", 99, "b d c a | "},
		{"b", "in_process", 0, "d c a | b"},
		{"c", "in_process", 1, "d a | b c"},
		{"a", "in_process", 1, "d | b a c"},
		{"b", "backlog", 0, "b d | a c"},
	} {
		if _, err := f.MoveCard(ctx, f.project, ids[step.card], step.column, step.index, nil); err != nil {
			t.Fatal(err)
		}
		if got := f.board(); got != step.want {
			t.Fatalf("%s to %s %d: board = %q, want %q", step.card, step.column, step.index, got, step.want)
		}
	}
	if f.create(f.project, "WEB", "e"); f.board() != "b d e | a c" {
		t.Fatalf("a new card goes last: %q", f.board())
	}
}

func TestCardParts(t *testing.T) {
	f := newFixture(t)
	id := f.create(f.project, "WEB", "a").ID
	check := func(c *dtos.CardDto, err error) *dtos.CardDto {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	gone := func(name string, err error) {
		t.Helper()
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: err = %v, want pgx.ErrNoRows", name, err)
		}
	}

	c := check(f.AddCommit(ctx, f.project, id, "https://x.test/1", f.by("added")))
	c = check(f.AddCommit(ctx, f.project, id, "https://x.test/1", f.by("added")))
	if len(c.Commits) != 1 || c.CommitCount != 1 || len(c.Activity) != 2 || c.Commits[0].CreatedBy.Username != "projectmanager" {
		t.Fatalf("the same commit twice: %+v", c)
	}
	commit := c.Commits[0].ID
	c = check(f.AddComment(ctx, f.project, id, f.dev, "Hi"))
	if len(c.Comments) != 1 || c.Comments[0].Body != "Hi" || c.Comments[0].Author.Username != "dev" || c.Comments[0].CreatedAt.IsZero() {
		t.Fatalf("comments = %+v", c.Comments)
	}
	comment := c.Comments[0].ID
	check(f.AddSubtask(ctx, f.project, id, "One", f.by("added")))
	c = check(f.AddSubtask(ctx, f.project, id, "Two", f.by("added")))
	one, two := c.Subtasks[0], c.Subtasks[1]
	one.Done, one.Title = true, "First"
	c = check(f.UpdateSubtask(ctx, f.project, id, one, nil))
	if c.Subtasks[0] != one || c.Subtasks[1].Title != "Two" {
		t.Fatalf("subtasks = %+v", c.Subtasks)
	}
	check(f.AddDocument(ctx, f.project, id, dtos.DocumentDto{Kind: "prototype", Title: "Figma", Url: "https://x.test"}, f.by("added")))
	c = check(f.AddDocument(ctx, f.project, id, dtos.DocumentDto{Kind: "architecture", Title: "b.md", StorageKey: "projects/a/b.md", FileName: "b.md", ContentType: "text/markdown", Size: 3}, f.by("added")))
	if len(c.Documents) != 2 || c.Documents[0].Url != "https://x.test" || c.Documents[0].Kind != "prototype" || c.Documents[1].StorageKey != "projects/a/b.md" || c.Documents[1].Size != 3 {
		t.Fatalf("documents = %+v", c.Documents)
	}

	list, err := f.ListCards(ctx, f.project)
	if err != nil || len(list) != 1 || list[0].CommitCount != 1 || list[0].CommentCount != 1 || list[0].SubtaskCount != 2 || list[0].SubtasksDone != 1 || list[0].Assignees == nil {
		t.Fatalf("list = %+v, %v", list, err)
	}

	other := f.create(f.project, "WEB", "b").ID
	_, err = f.DeleteCommit(ctx, f.project, other, commit, f.by("removed"))
	gone("another card's commit", err)
	check(f.DeleteCommit(ctx, f.project, id, commit, f.by("removed")))
	check(f.DeleteComment(ctx, f.project, id, comment))
	check(f.DeleteSubtask(ctx, f.project, id, two.ID, f.by("removed")))
	c = check(f.DeleteDocument(ctx, f.project, id, c.Documents[0].ID, f.by("removed")))
	if len(c.Commits) != 0 || len(c.Comments) != 0 || len(c.Subtasks) != 1 || len(c.Documents) != 1 {
		t.Fatalf("card = %+v", c)
	}
	_, err = f.DeleteCommit(ctx, f.project, id, commit, f.by("removed"))
	gone("commit again", err)
	_, err = f.DeleteComment(ctx, f.project, id, comment)
	gone("comment again", err)
	_, err = f.UpdateSubtask(ctx, f.project, id, two, nil)
	gone("removed subtask", err)
	if c, _ = f.GetCard(ctx, f.project, id); len(c.Activity) != 9 {
		t.Errorf("failed changes were recorded: %d", len(c.Activity))
	}
	check(f.AddCommit(ctx, f.project, id, "https://x.test/1", f.by("added")))
}
