//go:build integration

package reviews

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	cardsRepository "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/infrastructure/persistance"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto"
)

// Run against a database built from db/init.sql and db/seed.sql:
//   DB_URL=... go test -tags integration ./internal/reviews/infrastructure/persistance/

const missing = "00000000-0000-4000-8000-000000000000"

var ctx = context.Background()

type fixture struct {
	*Repository
	t                      *testing.T
	project, card          string
	pm, dev, intern, admin string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db, err := pgxpool.New(ctx, os.Getenv("DB_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	f := &fixture{Repository: NewRepository(db), t: t}
	cleanup := func() { f.exec(`DELETE FROM projects WHERE title = 'It reviews'`) }
	cleanup()
	t.Cleanup(cleanup)
	for name, id := range map[string]*string{"projectmanager": &f.pm, "dev": &f.dev, "intern": &f.intern, "admin": &f.admin} {
		*id = f.one(`SELECT id::text FROM users WHERE username = $1`, name)
	}
	f.project = f.one(`INSERT INTO projects (title, manager_id) VALUES ('It reviews', $1) RETURNING id::text`, f.pm)
	f.exec(`INSERT INTO project_members (project_id, user_id) VALUES ($1, $2), ($1, $3)`, f.project, f.dev, f.intern)
	f.card = f.newCard(1, "in_process")
	return f
}

func (f *fixture) newCard(number int, column string) string {
	return f.one(`
        INSERT INTO cards (project_id, public_id, public_prefix, public_number, title, category, type, priority, column_name, position, created_by)
        VALUES ($1, 'WEB-' || $2::int, 'WEB', $2::int, 'Card', 'Web', 'task', 'medium', $3, $2::int, $4) RETURNING id::text`, f.project, number, column, f.pm)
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

func (f *fixture) create(card, reviewer string) (*dtos.ReviewDto, error) {
	return f.CreateReview(ctx, dtos.NewReviewDto{ProjectID: f.project, CardID: card, ReviewerID: reviewer, ReviewerUsername: "someone", RequestedBy: f.pm})
}

func (f *fixture) must(r *dtos.ReviewDto, err error) *dtos.ReviewDto {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
	return r
}

func (f *fixture) answerAll(r *dtos.ReviewDto, answer string) *dtos.ReviewDto {
	f.t.Helper()
	for _, q := range r.Questions {
		r = f.must(f.AnswerQuestion(ctx, r.ID, q.ID, answer, ""))
	}
	return r
}

func (f *fixture) wantState(name, column, state string, reviews int) {
	f.t.Helper()
	c, err := cardsRepository.NewRepository(f.db).GetCard(ctx, f.project, f.card)
	if err != nil {
		f.t.Fatal(err)
	}
	if c.Column != column || c.ReviewState != state || len(c.Reviews) != reviews {
		f.t.Fatalf("%s: %s %q %d; want %s %q %d", name, c.Column, c.ReviewState, len(c.Reviews), column, state, reviews)
	}
}

func TestReviewLifecycle(t *testing.T) {
	f := newFixture(t)
	f.wantState("before", "in_process", "", 0)
	r := f.must(f.create(f.card, f.dev))
	if r.Status != "pending" || r.Result != "" || r.ProjectTitle != "It reviews" || r.Card.PublicID != "WEB-1" || r.Reviewer.Username != "dev" || r.RequestedBy.Username != "projectmanager" || r.QuestionCount != 14 || r.AnsweredCount != 0 || len(r.Questions) != 14 || r.CreatedAt.IsZero() || r.CompletedAt != nil {
		t.Fatalf("review = %+v", r)
	}
	sections := []string{}
	for _, q := range r.Questions {
		if len(sections) == 0 || sections[len(sections)-1] != q.Section {
			sections = append(sections, q.Section)
		}
	}
	if strings.Join(sections, ", ") != "Requirements, Code quality, Tests, Security" || !strings.HasPrefix(r.Questions[1].Text, "The change does nothing") {
		t.Fatalf("questions = %+v", r.Questions)
	}
	f.wantState("requested", "in_process", "pending", 1)

	if _, err := f.create(f.card, f.dev); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("a second open review: %v", err)
	}
	if _, err := f.AnswerQuestion(ctx, r.ID, missing, "comply", ""); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("unknown question: %v", err)
	}
	r = f.must(f.AnswerQuestion(ctx, r.ID, r.Questions[2].ID, "not_comply", "Broken"))
	if r.Status != "in_progress" || r.AnsweredCount != 1 || r.Questions[2].Answer != "not_comply" || r.Questions[2].Feedback != "Broken" {
		t.Fatalf("review = %+v", r)
	}
	f.wantState("answering", "in_process", "in_progress", 1)
	if _, err := f.FinishReview(ctx, *r, false, ""); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("unanswered: %v", err)
	}
	r = f.answerAll(r, "comply")
	r = f.must(f.AnswerQuestion(ctx, r.ID, r.Questions[0].ID, "not_comply", ""))
	if _, err := f.FinishReview(ctx, *r, true, ""); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("passing with a failed answer: %v", err)
	}
	r = f.must(f.FinishReview(ctx, *r, false, "Almost"))
	if r.Status != "done" || r.Result != "failed" || r.Feedback != "Almost" || r.CompletedAt == nil {
		t.Fatalf("review = %+v", r)
	}
	f.wantState("failed", "in_process", "failed", 1)
	if _, err := f.AnswerQuestion(ctx, r.ID, r.Questions[0].ID, "comply", ""); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("answering a finished review: %v", err)
	}

	f.newCard(2, "done")
	second := f.answerAll(f.must(f.create(f.card, f.dev)), "not_applicable")
	second = f.must(f.FinishReview(ctx, *second, true, ""))
	if second.Result != "passed" || second.Card.Column != "done" {
		t.Fatalf("review = %+v", second)
	}
	f.wantState("passed", "done", "passed", 2)
	if got := f.one(`SELECT string_agg(public_id, ' ' ORDER BY position) FROM cards WHERE project_id = $1 AND column_name = 'done'`, f.project); got != "WEB-2 WEB-1" {
		t.Errorf("Done = %s", got)
	}
	if got := f.one(`SELECT string_agg(concat_ws(' ', action, NULLIF(field, ''), NULLIF(to_value, '')), ', ' ORDER BY id) FROM card_activity WHERE card_id = $1`, f.card); got != "requested review someone, failed review, requested review someone, passed review, moved done" {
		t.Errorf("activity = %s", got)
	}
	if _, err := f.create(f.card, f.dev); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("a review in Done: %v", err)
	}
}

func TestReviewsKeepTheirQuestions(t *testing.T) {
	f := newFixture(t)
	r := f.must(f.create(f.card, f.dev))
	section := f.one(`INSERT INTO review_section_templates (title, position) VALUES ('It extra', 0) RETURNING id::text`)
	t.Cleanup(func() { f.exec(`DELETE FROM review_section_templates WHERE title = 'It extra'`) })
	f.exec(`INSERT INTO review_question_templates (section_id, question, position) VALUES ($1, 'New?', 1), ($1, 'Second?', 2)`, section)
	f.exec(`UPDATE review_question_templates SET deleted_at = now() WHERE section_id = $1 AND position = 2`, section)
	if r = f.must(f.GetReview(ctx, r.ID)); r.QuestionCount != 14 {
		t.Errorf("old review has %d questions", r.QuestionCount)
	}
	if r = f.must(f.create(f.newCard(2, "in_process"), f.dev)); r.QuestionCount != 15 || r.Questions[0].Text != "New?" {
		t.Errorf("new review = %+v", r.Questions)
	}
}

func TestListAndCount(t *testing.T) {
	f := newFixture(t)
	first := f.must(f.create(f.card, f.dev))
	second := f.must(f.create(f.newCard(2, "in_process"), f.dev))
	third := f.must(f.create(f.newCard(3, "in_process"), f.intern))
	if _, err := f.FinishReview(ctx, *f.answerAll(first, "not_comply"), false, ""); err != nil {
		t.Fatal(err)
	}
	ids := func(user string) string {
		list, err := f.ListReviews(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, r := range list {
			out = append(out, r.ID)
		}
		return strings.Join(out, " ")
	}
	if got := ids(f.dev); got != second.ID+" "+first.ID {
		t.Errorf("dev's reviews = %s", got)
	}
	counts, err := f.OpenReviewCounts(ctx, []string{f.dev, f.intern, f.admin})
	if err != nil || counts[f.dev] != 1 || counts[f.intern] != 1 || counts[f.admin] != 0 {
		t.Errorf("counts = %v, %v", counts, err)
	}

	// Reviews of a deleted card are gone.
	f.exec(`UPDATE cards SET deleted_at = now() WHERE id = $1`, third.Card.ID)
	if _, err := f.GetReview(ctx, third.ID); !errors.Is(err, pgx.ErrNoRows) || ids(f.intern) != "" {
		t.Errorf("deleted card: %v", err)
	}
	if counts, _ = f.OpenReviewCounts(ctx, []string{f.intern}); counts[f.intern] != 0 {
		t.Errorf("counts = %v", counts)
	}
}

func TestAReviewerWhoLeftIsReplaced(t *testing.T) {
	f := newFixture(t)
	old := f.must(f.create(f.card, f.dev))
	f.exec(`UPDATE project_members SET deleted_at = now() WHERE project_id = $1 AND user_id = $2`, f.project, f.dev)
	f.wantState("reviewer left", "in_process", "", 0)
	if list, _ := f.ListReviews(ctx, f.dev); len(list) != 0 {
		t.Errorf("still listed: %+v", list)
	}
	f.must(f.create(f.card, f.intern))
	f.wantState("replaced", "in_process", "pending", 1)
	if _, err := f.GetReview(ctx, old.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("old review: %v", err)
	}
}

func TestOnlyOneReviewWinsAtTheSameTime(t *testing.T) {
	f := newFixture(t)
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Go(func() { _, errs[i] = f.create(f.card, f.dev) })
	}
	wg.Wait()
	won := 0
	for _, err := range errs {
		if err == nil {
			won++
		} else if !errors.Is(err, pgx.ErrNoRows) {
			t.Error(err)
		}
	}
	if won != 1 {
		t.Errorf("%d reviews created", won)
	}
}
