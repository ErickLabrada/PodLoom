//go:build integration

package projects

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
)

// Run against a database built from db/init.sql and db/seed.sql:
//   DB_URL=... go test -tags integration ./internal/projects/infrastructure/persistance/

const missing = "00000000-0000-4000-8000-000000000000"

var ctx = context.Background()

func newTestRepository(t *testing.T) (*Repository, func(username string) string) {
	t.Helper()
	db, err := pgxpool.New(ctx, os.Getenv("DB_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	cleanup := func() {
		if _, err := db.Exec(ctx, `DELETE FROM projects WHERE title LIKE 'It %'`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `DELETE FROM users WHERE username LIKE 'it-projects-%'`); err != nil {
			t.Fatal(err)
		}
	}
	cleanup()
	t.Cleanup(cleanup)
	if _, err := db.Exec(ctx, `
	    INSERT INTO users (username, email, password, names, last_names, deleted_at)
	    VALUES ('it-projects-gone', 'it-projects-gone@podloom.test', 'h', 'It', 'Gone', now())`); err != nil {
		t.Fatal(err)
	}
	return NewRepository(db), func(username string) string {
		var id string
		if err := db.QueryRow(ctx, `SELECT id::text FROM users WHERE username = $1`, username).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
}

func usernames(people []dtos.PersonDto) string {
	out := ""
	for _, p := range people {
		out += p.Username + " "
	}
	return out
}

func TestProjectLifecycle(t *testing.T) {
	repo, user := newTestRepository(t)
	pm, dev, intern, admin := user("projectmanager"), user("dev"), user("intern"), user("admin")

	p, err := repo.CreateProject(ctx, dtos.NewProjectDto{Title: "It Apollo", Description: "Moon", ManagerID: pm, MemberIDs: []string{intern, dev}})
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "It Apollo" || p.Description != "Moon" || p.Manager.Username != "projectmanager" || usernames(p.Members) != "dev intern " || p.Documents == nil || len(p.Documents) != 0 || p.CreatedAt.IsZero() {
		t.Fatalf("created = %+v", p)
	}
	if _, err := repo.CreateProject(ctx, dtos.NewProjectDto{Title: "It Alone", ManagerID: admin}); err != nil {
		t.Fatalf("without members: %v", err)
	}

	for id, want := range map[string]int{pm: 1, dev: 1, admin: 1, "": 2} {
		list, err := repo.ListProjects(ctx, id)
		if err != nil || len(list) != want {
			t.Errorf("projects of %q = %d, %v; want %d", id, len(list), err, want)
		}
	}

	if p, err = repo.UpdateProject(ctx, p.ID, "It Apollo 11", ""); err != nil || p.Title != "It Apollo 11" || p.Description != "" {
		t.Fatalf("updated = %+v, %v", p, err)
	}

	if p, err = repo.SetMembers(ctx, p.ID, []string{dev, admin}); err != nil || usernames(p.Members) != "admin dev " {
		t.Fatalf("members = %+v, %v", p, err)
	}
	if p, err = repo.SetMembers(ctx, p.ID, []string{dev, intern}); err != nil || usernames(p.Members) != "dev intern " {
		t.Fatalf("a removed member can come back: %+v, %v", p, err)
	}
	if p, err = repo.SetManager(ctx, p.ID, dev); err != nil || p.Manager.ID != dev || usernames(p.Members) != "intern " {
		t.Fatalf("a member who becomes the manager leaves the members: %+v, %v", p, err)
	}

	if err := repo.DeleteProject(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	var kept bool
	if err := repo.db.QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM projects WHERE id = $1`, p.ID).Scan(&kept); err != nil || !kept {
		t.Fatalf("row kept as deleted = %v, %v", kept, err)
	}
	if list, _ := repo.ListProjects(ctx, dev); len(list) != 0 {
		t.Fatal("a deleted project is still listed")
	}
	_, getErr := repo.GetProject(ctx, p.ID)
	_, updErr := repo.UpdateProject(ctx, p.ID, "x", "")
	_, memErr := repo.SetMembers(ctx, p.ID, nil)
	_, mgrErr := repo.SetManager(ctx, p.ID, pm)
	_, docErr := repo.AddDocument(ctx, p.ID, dtos.DocumentDto{Title: "x", Url: "https://x.test"})
	for name, err := range map[string]error{"get": getErr, "update": updErr, "members": memErr, "manager": mgrErr, "document": docErr, "delete": repo.DeleteProject(ctx, p.ID)} {
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s on a deleted project: err = %v, want pgx.ErrNoRows", name, err)
		}
	}
}

func TestDeletedUsersCannotJoinAndDisappear(t *testing.T) {
	repo, user := newTestRepository(t)
	pm, gone := user("projectmanager"), user("it-projects-gone")

	for name, n := range map[string]dtos.NewProjectDto{
		"manager": {Title: "It X", ManagerID: gone},
		"member":  {Title: "It X", ManagerID: pm, MemberIDs: []string{gone}},
		"unknown": {Title: "It X", ManagerID: pm, MemberIDs: []string{missing}},
	} {
		if _, err := repo.CreateProject(ctx, n); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: err = %v, want pgx.ErrNoRows", name, err)
		}
	}

	p, err := repo.CreateProject(ctx, dtos.NewProjectDto{Title: "It Y", ManagerID: pm})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.db.Exec(ctx, `INSERT INTO project_members (project_id, user_id) VALUES ($1, $2)`, p.ID, gone); err != nil {
		t.Fatal(err)
	}
	if p, _ = repo.GetProject(ctx, p.ID); len(p.Members) != 0 {
		t.Fatalf("members = %+v, want none", p.Members)
	}
	if found, _ := repo.FindPeople(ctx, []string{gone, pm}); len(found) != 1 {
		t.Fatalf("found = %+v", found)
	}
}

func TestPeopleKnowWhoCanManage(t *testing.T) {
	repo, _ := newTestRepository(t)
	people, err := repo.ListPeople(ctx)
	if err != nil {
		t.Fatal(err)
	}
	can := map[string]bool{}
	for _, p := range people {
		can[p.Username] = p.CanManage
	}
	if !can["admin"] || !can["projectmanager"] || can["dev"] || can["intern"] || len(can) < 4 {
		t.Fatalf("can manage = %v", can)
	}
	if _, listed := can["it-projects-gone"]; listed {
		t.Fatal("a deleted user is listed")
	}
}

func TestDocuments(t *testing.T) {
	repo, user := newTestRepository(t)
	p, err := repo.CreateProject(ctx, dtos.NewProjectDto{Title: "It Docs", ManagerID: user("projectmanager")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = repo.AddDocument(ctx, p.ID, dtos.DocumentDto{Title: "Link", Url: "https://x.test"}); err != nil {
		t.Fatal(err)
	}
	p, err = repo.AddDocument(ctx, p.ID, dtos.DocumentDto{Title: "File", StorageKey: "projects/a/b.md", FileName: "b.md", ContentType: "text/markdown", Size: 3})
	if err != nil || len(p.Documents) != 2 {
		t.Fatalf("project = %+v, %v", p, err)
	}
	link, file := p.Documents[0], p.Documents[1]
	if link.Url != "https://x.test" || link.StorageKey != "" || file.StorageKey != "projects/a/b.md" || file.FileName != "b.md" || file.Size != 3 || file.ContentType != "text/markdown" || file.CreatedAt.IsZero() {
		t.Fatalf("documents = %+v", p.Documents)
	}

	if p, err = repo.DeleteDocument(ctx, p.ID, link.ID); err != nil || len(p.Documents) != 1 {
		t.Fatalf("project = %+v, %v", p, err)
	}
	if _, err := repo.DeleteDocument(ctx, p.ID, link.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("again: err = %v, want pgx.ErrNoRows", err)
	}
	if _, err := repo.DeleteDocument(ctx, missing, file.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("through another project: err = %v, want pgx.ErrNoRows", err)
	}
}
