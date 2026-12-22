package cards

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto/input"
	commonService "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application"
	commonInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
	projectsService "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application"
	projectsDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	projectsInput "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
)

const (
	movePermission    = "cards:move"
	commentPermission = "cards:comment"
	// Add commits to the cards one is assigned to.
	commitPermission = "cards:commit"

	prefixLength         = 3
	maxTitleLength       = 200
	maxDescriptionLength = 10000
	maxCategoryLength    = 40
	maxLabels            = 10
	maxLabelLength       = 30
	maxEstimate          = 10000
	maxCommentLength     = 5000
)

// The first type and priority are the defaults.
var (
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

	columns       = []string{dtos.ColumnBacklog, dtos.ColumnInProcess, dtos.ColumnDone, dtos.ColumnQA, dtos.ColumnApproved}
	types         = []string{"task", "feature", "bug"}
	priorities    = []string{"medium", "low", "high", "urgent"}
	documentKinds = []string{dtos.KindArchitecture, dtos.KindPrototype}
)

type Service struct {
	repository interfaces.CardsRepository
	projects   interfaces.ProjectReader
	access     interfaces.AccessChecker
	storage    commonInterfaces.StorageRepository
}

func NewService(repository interfaces.CardsRepository, projects interfaces.ProjectReader, access interfaces.AccessChecker, storage commonInterfaces.StorageRepository) interfaces.CardsInterface {
	return &Service{repository: repository, projects: projects, access: access, storage: storage}
}

func (s *Service) ListCards(ctx context.Context, req input.ListCardsRequest) (*dtos.BoardDto, error) {
	a, err := s.actor(ctx, req.ProjectID, req.ActorID)
	if err != nil {
		return nil, err
	}
	cards, err := s.repository.ListCards(ctx, a.project.ID)
	if err != nil {
		return nil, err
	}
	for i := range cards {
		a.present(&cards[i])
	}
	return &dtos.BoardDto{Cards: cards, CanEdit: a.edit, CanMove: a.move}, nil
}

func (s *Service) GetCard(ctx context.Context, req input.GetCardRequest) (*dtos.CardDto, error) {
	card, _, err := s.card(ctx, req.ProjectID, req.ID, req.ActorID)
	return card, err
}

func (s *Service) CreateCard(ctx context.Context, req input.CreateCardRequest) (*dtos.CardDto, error) {
	a, err := s.actor(ctx, req.ProjectID, req.ActorID)
	if err != nil {
		return nil, err
	}
	if !a.edit {
		return nil, ErrForbidden
	}
	if req.Type == "" {
		req.Type = types[0]
	}
	if req.Priority == "" {
		req.Priority = priorities[0]
	}
	fields, err := a.checkFields(dtos.CardFieldsDto{
		Title: req.Title, Description: req.Description, Category: req.Category, Type: req.Type, Priority: req.Priority,
		DueDate: req.DueDate, Estimate: req.Estimate, Labels: req.Labels, AssigneeIDs: req.AssigneeIDs, BlockedByID: req.BlockedByID,
	})
	if err != nil {
		return nil, err
	}
	if _, err := s.checkBlocker(ctx, a.project.ID, "", fields.BlockedByID); err != nil {
		return nil, err
	}
	card, err := s.repository.CreateCard(ctx, a.project.ID, publicPrefix(fields.Category), fields, a.did("created", "", "", ""))
	return a.presented(card, err, ErrProjectNotFound)
}

func (s *Service) UpdateCard(ctx context.Context, req input.UpdateCardRequest) (*dtos.CardDto, error) {
	card, a, err := s.editable(ctx, req.ProjectID, req.ID, req.ActorID)
	if err != nil {
		return nil, err
	}

	before := card.CardFieldsDto
	before.AssigneeIDs = []string{}
	for _, p := range card.Assignees {
		before.AssigneeIDs = append(before.AssigneeIDs, p.ID)
	}
	blocker := ""
	before.BlockedByID = ""
	if card.BlockedBy != nil {
		before.BlockedByID, blocker = card.BlockedBy.ID, card.BlockedBy.PublicID
	}

	after := before
	set(&after.Title, req.Title)
	set(&after.Description, req.Description)
	set(&after.Category, req.Category)
	set(&after.Type, req.Type)
	set(&after.Priority, req.Priority)
	set(&after.DueDate, req.DueDate)
	set(&after.Estimate, req.Estimate)
	set(&after.Labels, req.Labels)
	set(&after.AssigneeIDs, req.AssigneeIDs)
	set(&after.BlockedByID, req.BlockedByID)
	if after, err = a.checkFields(after); err != nil {
		return nil, err
	}
	newBlocker := blocker
	if after.BlockedByID != before.BlockedByID {
		if newBlocker, err = s.checkBlocker(ctx, a.project.ID, card.ID, after.BlockedByID); err != nil {
			return nil, err
		}
	}

	var changes []dtos.ActivityDto
	record := func(field, from, to string) {
		if from != to {
			changes = append(changes, a.did("updated", field, from, to))
		}
	}
	record("title", before.Title, after.Title)
	if before.Description != after.Description {
		changes = append(changes, a.did("updated", "description", "", ""))
	}
	record("category", before.Category, after.Category)
	record("type", before.Type, after.Type)
	record("priority", before.Priority, after.Priority)
	record("due date", before.DueDate, after.DueDate)
	record("estimate", formatEstimate(before.Estimate), formatEstimate(after.Estimate))
	record("labels", strings.Join(before.Labels, ", "), strings.Join(after.Labels, ", "))
	record("assignees", a.usernames(before.AssigneeIDs), a.usernames(after.AssigneeIDs))
	record("blocked by", blocker, newBlocker)
	if len(changes) == 0 {
		return card, nil
	}
	card, err = s.repository.UpdateCard(ctx, a.project.ID, card.ID, after, changes)
	return a.presented(card, err, ErrCardNotFound)
}

func (s *Service) DeleteCard(ctx context.Context, req input.DeleteCardRequest) error {
	card, a, err := s.editable(ctx, req.ProjectID, req.ID, req.ActorID)
	if err != nil {
		return err
	}
	return mapNoRows(s.repository.DeleteCard(ctx, a.project.ID, card.ID, a.did("removed", "", "", "")), ErrCardNotFound)
}

func (s *Service) MoveCard(ctx context.Context, req input.MoveCardRequest) (*dtos.CardDto, error) {
	card, a, err := s.card(ctx, req.ProjectID, req.ID, req.ActorID)
	if err != nil {
		return nil, err
	}
	if !card.CanMove {
		return nil, ErrForbidden
	}
	if !slices.Contains(columns, req.Column) {
		return nil, fmt.Errorf("%w: unknown column", ErrInvalidInput)
	}
	var changes []dtos.ActivityDto
	if req.Column != card.Column {
		if pastInProcess(req.Column) && card.CommitCount == 0 {
			return nil, ErrCommitRequired
		}
		// Passing the review moves the card to Done (see the reviews module).
		if pastInProcess(req.Column) && !pastInProcess(card.Column) {
			return nil, ErrReviewRequired
		}
		changes = append(changes, a.did("moved", "", card.Column, req.Column))
	}
	card, err = s.repository.MoveCard(ctx, a.project.ID, card.ID, req.Column, max(req.Index, 0), changes)
	return a.presented(card, err, ErrCardNotFound)
}

func (s *Service) AddCommit(ctx context.Context, req input.AddCommitRequest) (*dtos.CardDto, error) {
	card, a, err := s.committable(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	_, link, err := commonService.ParseLink(req.Url)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	card, err = s.repository.AddCommit(ctx, a.project.ID, card.ID, link, a.did("added", "commit", "", link))
	return a.presented(card, err, ErrCardNotFound)
}

func (s *Service) DeleteCommit(ctx context.Context, req input.DeleteCommitRequest) (*dtos.CardDto, error) {
	card, a, err := s.committable(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	commit := find(card.Commits, func(c dtos.CommitDto) bool { return c.ID == req.ID })
	if commit == nil {
		return nil, ErrCardPartNotFound
	}
	if len(card.Commits) == 1 && (pastInProcess(card.Column) || card.InReview()) {
		return nil, ErrCommitRequired
	}
	card, err = s.repository.DeleteCommit(ctx, a.project.ID, card.ID, commit.ID, a.did("removed", "commit", commit.Url, ""))
	return a.presented(card, err, ErrCardPartNotFound)
}

func (s *Service) AddComment(ctx context.Context, req input.AddCommentRequest) (*dtos.CardDto, error) {
	card, a, err := s.card(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	if !card.CanComment {
		return nil, ErrForbidden
	}
	body, err := checkText("comment", req.Body, maxCommentLength)
	if err != nil {
		return nil, err
	}
	card, err = s.repository.AddComment(ctx, a.project.ID, card.ID, a.id, body)
	return a.presented(card, err, ErrCardNotFound)
}

func (s *Service) DeleteComment(ctx context.Context, req input.DeleteCommentRequest) (*dtos.CardDto, error) {
	card, a, err := s.card(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	comment := find(card.Comments, func(c dtos.CommentDto) bool { return c.ID == req.ID })
	if comment == nil {
		return nil, ErrCardPartNotFound
	}
	if !comment.CanDelete {
		return nil, ErrForbidden
	}
	card, err = s.repository.DeleteComment(ctx, a.project.ID, card.ID, comment.ID)
	return a.presented(card, err, ErrCardPartNotFound)
}

func (s *Service) AddSubtask(ctx context.Context, req input.AddSubtaskRequest) (*dtos.CardDto, error) {
	card, a, err := s.editable(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	title, err := checkText("subtask", req.Title, maxTitleLength)
	if err != nil {
		return nil, err
	}
	card, err = s.repository.AddSubtask(ctx, a.project.ID, card.ID, title, a.did("added", "subtask", "", title))
	return a.presented(card, err, ErrCardNotFound)
}

func (s *Service) UpdateSubtask(ctx context.Context, req input.UpdateSubtaskRequest) (*dtos.CardDto, error) {
	card, a, err := s.editable(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	subtask := find(card.Subtasks, func(t dtos.SubtaskDto) bool { return t.ID == req.ID })
	if subtask == nil {
		return nil, ErrCardPartNotFound
	}
	next := *subtask
	set(&next.Title, req.Title)
	set(&next.Done, req.Done)
	if next.Title, err = checkText("subtask", next.Title, maxTitleLength); err != nil {
		return nil, err
	}

	var changes []dtos.ActivityDto
	if next.Title != subtask.Title {
		changes = append(changes, a.did("updated", "subtask", subtask.Title, next.Title))
	}
	if next.Done != subtask.Done {
		action := "reopened"
		if next.Done {
			action = "completed"
		}
		changes = append(changes, a.did(action, "subtask", "", next.Title))
	}
	if len(changes) == 0 {
		return card, nil
	}
	card, err = s.repository.UpdateSubtask(ctx, a.project.ID, card.ID, next, changes)
	return a.presented(card, err, ErrCardPartNotFound)
}

func (s *Service) DeleteSubtask(ctx context.Context, req input.DeleteSubtaskRequest) (*dtos.CardDto, error) {
	card, a, err := s.editable(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	subtask := find(card.Subtasks, func(t dtos.SubtaskDto) bool { return t.ID == req.ID })
	if subtask == nil {
		return nil, ErrCardPartNotFound
	}
	card, err = s.repository.DeleteSubtask(ctx, a.project.ID, card.ID, subtask.ID, a.did("removed", "subtask", subtask.Title, ""))
	return a.presented(card, err, ErrCardPartNotFound)
}

func (s *Service) AddCardDocumentLink(ctx context.Context, req input.AddCardDocumentLinkRequest) (*dtos.CardDto, error) {
	card, a, err := s.editable(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	if err := checkKind(req.Kind); err != nil {
		return nil, err
	}
	title, link, err := commonService.ParseDocumentLink(req.Title, req.Url)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	card, err = s.repository.AddDocument(ctx, a.project.ID, card.ID, dtos.DocumentDto{Kind: req.Kind, Title: title, Url: link}, a.did("added", req.Kind, "", title))
	return a.presented(card, err, ErrCardNotFound)
}

func (s *Service) UploadCardDocument(ctx context.Context, req input.UploadCardDocumentRequest) (*dtos.CardDto, error) {
	card, a, err := s.editable(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	if err := checkKind(req.Kind); err != nil {
		return nil, err
	}
	stored, err := commonService.StoreDocument(ctx, s.storage, "projects/"+a.project.ID+"/cards/"+card.ID, req.FileName, req.File, req.Size)
	if err != nil {
		return nil, err
	}
	document := dtos.DocumentDto{Kind: req.Kind, Title: stored.FileName, StorageKey: stored.StorageKey, FileName: stored.FileName, ContentType: stored.ContentType, Size: stored.Size}
	card, err = s.repository.AddDocument(ctx, a.project.ID, card.ID, document, a.did("added", req.Kind, "", stored.FileName))
	if err != nil {
		commonService.DiscardDocument(ctx, s.storage, stored.StorageKey)
	}
	return a.presented(card, err, ErrCardNotFound)
}

func (s *Service) GetCardDocumentFile(ctx context.Context, req input.GetCardDocumentFileRequest) (*commonDtos.FileDto, error) {
	card, _, err := s.card(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	d := find(card.Documents, func(d dtos.DocumentDto) bool { return d.ID == req.ID && d.StorageKey != "" })
	if d == nil {
		return nil, ErrCardPartNotFound
	}
	body, err := s.storage.Get(ctx, d.StorageKey)
	if errors.Is(err, commonInterfaces.ErrObjectNotFound) {
		return nil, ErrCardPartNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("reading document: %w", err)
	}
	return &commonDtos.FileDto{Body: body, Name: d.FileName, ContentType: d.ContentType, Size: d.Size}, nil
}

func (s *Service) DeleteCardDocument(ctx context.Context, req input.DeleteCardDocumentRequest) (*dtos.CardDto, error) {
	card, a, err := s.editable(ctx, req.ProjectID, req.CardID, req.ActorID)
	if err != nil {
		return nil, err
	}
	d := find(card.Documents, func(d dtos.DocumentDto) bool { return d.ID == req.ID })
	if d == nil {
		return nil, ErrCardPartNotFound
	}
	card, err = s.repository.DeleteDocument(ctx, a.project.ID, card.ID, d.ID, a.did("removed", d.Kind, d.Title, ""))
	return a.presented(card, err, ErrCardPartNotFound)
}

// Whoever is asking, and what they may do in this project.
type actor struct {
	id      string
	project *projectsDtos.ProjectDto
	edit    bool
	move    bool
	comment bool
	commit  bool
}

func (s *Service) actor(ctx context.Context, projectID, actorID string) (actor, error) {
	project, err := s.projects.GetProject(ctx, projectsInput.GetProjectRequest{ID: projectID, ActorID: actorID})
	if errors.Is(err, projectsService.ErrProjectNotFound) {
		return actor{}, ErrProjectNotFound
	}
	if err != nil {
		return actor{}, err
	}
	a := actor{id: actorID, project: project, edit: project.CanEdit}
	for permission, allowed := range map[string]*bool{movePermission: &a.move, commentPermission: &a.comment, commitPermission: &a.commit} {
		if *allowed, err = s.access.HasPermissions(ctx, actorID, permission); err != nil {
			return actor{}, err
		}
	}
	a.move = a.move || a.edit
	a.comment = a.comment || a.edit
	return a, nil
}

func (s *Service) card(ctx context.Context, projectID, id, actorID string) (*dtos.CardDto, actor, error) {
	a, err := s.actor(ctx, projectID, actorID)
	if err != nil {
		return nil, a, err
	}
	if !uuidPattern.MatchString(id) {
		return nil, a, ErrCardNotFound
	}
	card, err := s.repository.GetCard(ctx, a.project.ID, id)
	card, err = a.presented(card, err, ErrCardNotFound)
	return card, a, err
}

func (s *Service) editable(ctx context.Context, projectID, id, actorID string) (*dtos.CardDto, actor, error) {
	card, a, err := s.card(ctx, projectID, id, actorID)
	if err == nil && !card.CanEdit {
		return nil, a, ErrForbidden
	}
	return card, a, err
}

func (s *Service) committable(ctx context.Context, projectID, id, actorID string) (*dtos.CardDto, actor, error) {
	card, a, err := s.card(ctx, projectID, id, actorID)
	if err == nil && !card.CanCommit {
		return nil, a, ErrForbidden
	}
	return card, a, err
}

func (a actor) did(action, field, from, to string) dtos.ActivityDto {
	return dtos.ActivityDto{Actor: dtos.PersonDto{ID: a.id}, Action: action, Field: field, From: from, To: to}
}

func (a actor) present(c *dtos.CardDto) {
	c.CanEdit, c.CanMove, c.CanComment = a.edit, a.move, a.comment
	c.CanCommit = a.edit || (a.commit && c.AssignedTo(a.id))
	c.CanRequestReview = c.CanCommit && c.Column == dtos.ColumnInProcess && c.CommitCount > 0 && !c.InReview()
	presentPerson(&c.CreatedBy)
	for i := range c.Assignees {
		presentPerson(&c.Assignees[i])
	}
	for i := range c.Commits {
		presentPerson(&c.Commits[i].CreatedBy)
	}
	for i := range c.Comments {
		presentPerson(&c.Comments[i].Author)
		c.Comments[i].CanDelete = a.edit || (a.comment && c.Comments[i].Author.ID == a.id)
	}
	for i := range c.Activity {
		presentPerson(&c.Activity[i].Actor)
	}
	for i := range c.Reviews {
		presentPerson(&c.Reviews[i].Reviewer)
	}
	for i, d := range c.Documents {
		if d.StorageKey != "" {
			c.Documents[i].Url = "/projects/" + a.project.ID + "/cards/" + c.ID + "/documents/" + d.ID + "/file"
		}
	}
}

func (a actor) presented(card *dtos.CardDto, err, missing error) (*dtos.CardDto, error) {
	if err != nil {
		return nil, mapNoRows(err, missing)
	}
	a.present(card)
	return card, nil
}

func (a actor) username(id string) (string, bool) {
	if a.project.Manager.ID == id {
		return a.project.Manager.Username, true
	}
	for _, p := range a.project.Members {
		if p.ID == id {
			return p.Username, true
		}
	}
	return "", false
}

func (a actor) usernames(ids []string) string {
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i], _ = a.username(id)
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

func (a actor) checkFields(f dtos.CardFieldsDto) (dtos.CardFieldsDto, error) {
	invalid := func(format string, args ...any) (dtos.CardFieldsDto, error) {
		return dtos.CardFieldsDto{}, fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, args...))
	}
	var err error
	if f.Title, err = checkText("title", f.Title, maxTitleLength); err != nil {
		return f, err
	}
	if f.Category, err = checkText("category", f.Category, maxCategoryLength); err != nil {
		return f, err
	}
	if publicPrefix(f.Category) == "" {
		return invalid("category needs at least one letter or number")
	}
	f.Description = strings.TrimSpace(f.Description)
	if utf8.RuneCountInString(f.Description) > maxDescriptionLength {
		return invalid("description must be at most %d characters", maxDescriptionLength)
	}
	if !slices.Contains(types, f.Type) {
		return invalid("type must be feature, bug or task")
	}
	if !slices.Contains(priorities, f.Priority) {
		return invalid("priority must be low, medium, high or urgent")
	}
	if f.DueDate != "" {
		if _, err := time.Parse(time.DateOnly, f.DueDate); err != nil {
			return invalid("due date must be a real date like 2027-01-31")
		}
	}
	// Written this way to refuse NaN too.
	if !(f.Estimate >= 0 && f.Estimate <= maxEstimate) {
		return invalid("estimate must be between 0 and %d hours", maxEstimate)
	}

	labels := []string{}
	for _, label := range f.Labels {
		label = strings.TrimSpace(label)
		if utf8.RuneCountInString(label) > maxLabelLength {
			return invalid("labels must be at most %d characters", maxLabelLength)
		}
		if label != "" && !slices.ContainsFunc(labels, func(l string) bool { return strings.EqualFold(l, label) }) {
			labels = append(labels, label)
		}
	}
	if len(labels) > maxLabels {
		return invalid("a card can have at most %d labels", maxLabels)
	}
	f.Labels = labels

	assignees := []string{}
	for _, id := range f.AssigneeIDs {
		if _, ok := a.username(id); !ok {
			return dtos.CardFieldsDto{}, ErrNotInProject
		}
		if !slices.Contains(assignees, id) {
			assignees = append(assignees, id)
		}
	}
	f.AssigneeIDs = assignees
	return f, nil
}

// Returns the blocker's public ID. Cards that wait for each other, directly or
// through others, could never be finished.
func (s *Service) checkBlocker(ctx context.Context, projectID, cardID, blockerID string) (string, error) {
	if blockerID == "" {
		return "", nil
	}
	cards, err := s.repository.ListCards(ctx, projectID)
	if err != nil {
		return "", err
	}
	byID := map[string]dtos.CardDto{}
	for _, c := range cards {
		byID[c.ID] = c
	}
	blocker, ok := byID[blockerID]
	if !ok {
		return "", fmt.Errorf("%w: the blocking card isn't on this board", ErrInvalidInput)
	}
	seen := map[string]bool{}
	for id := blockerID; !seen[id]; {
		if id == cardID {
			return "", fmt.Errorf("%w: these cards would block each other", ErrInvalidInput)
		}
		seen[id] = true
		if next := byID[id].BlockedBy; next != nil {
			id = next.ID
		}
	}
	return blocker.PublicID, nil
}

func pastInProcess(column string) bool {
	return slices.Index(columns, column) > slices.Index(columns, dtos.ColumnInProcess)
}

func publicPrefix(category string) string {
	prefix := []rune{}
	for _, r := range strings.ToUpper(category) {
		if (unicode.IsLetter(r) || unicode.IsDigit(r)) && len(prefix) < prefixLength {
			prefix = append(prefix, r)
		}
	}
	return string(prefix)
}

func formatEstimate(hours float64) string {
	if hours == 0 {
		return ""
	}
	return strconv.FormatFloat(hours, 'f', -1, 64) + " h"
}

func checkText(name, text string, limit int) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", fmt.Errorf("%w: %s is required", ErrInvalidInput, name)
	}
	if utf8.RuneCountInString(text) > limit {
		return "", fmt.Errorf("%w: %s must be at most %d characters", ErrInvalidInput, name, limit)
	}
	return text, nil
}

func checkKind(kind string) error {
	if !slices.Contains(documentKinds, kind) {
		return fmt.Errorf("%w: kind must be architecture or prototype", ErrInvalidInput)
	}
	return nil
}

func presentPerson(p *dtos.PersonDto) {
	p.ProfilePictureUrl = commonMappers.ToAvatarUrl(p.ID, p.ProfilePictureKey)
}

func mapNoRows(err, missing error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return missing
	}
	return err
}

func set[T any](field *T, value *T) {
	if value != nil {
		*field = *value
	}
}

func find[T any](items []T, match func(T) bool) *T {
	for i := range items {
		if match(items[i]) {
			return &items[i]
		}
	}
	return nil
}
