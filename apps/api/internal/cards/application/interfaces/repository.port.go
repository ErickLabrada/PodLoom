package cards

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
)

// Missing or deleted cards and card parts come back as pgx.ErrNoRows, and so
// does everything in a deleted project. Deletes are soft. Every change stores
// its activity (who is in Actor.ID) and returns the card as it is afterwards.
type CardsRepository interface {
	// In board order, without the lists of a single card.
	ListCards(ctx context.Context, projectID string) ([]dtos.CardDto, error)
	GetCard(ctx context.Context, projectID, id string) (*dtos.CardDto, error)
	// The card goes last in Backlog, with the prefix's next number.
	CreateCard(ctx context.Context, projectID, prefix string, fields dtos.CardFieldsDto, by dtos.ActivityDto) (*dtos.CardDto, error)
	UpdateCard(ctx context.Context, projectID, id string, fields dtos.CardFieldsDto, by []dtos.ActivityDto) (*dtos.CardDto, error)
	// An index past the end puts the card last.
	MoveCard(ctx context.Context, projectID, id, column string, index int, by []dtos.ActivityDto) (*dtos.CardDto, error)
	DeleteCard(ctx context.Context, projectID, id string, by dtos.ActivityDto) error
	// Adding a commit the card already has changes nothing.
	AddCommit(ctx context.Context, projectID, id, url string, by dtos.ActivityDto) (*dtos.CardDto, error)
	DeleteCommit(ctx context.Context, projectID, id, commitID string, by dtos.ActivityDto) (*dtos.CardDto, error)
	AddComment(ctx context.Context, projectID, id, userID, body string) (*dtos.CardDto, error)
	DeleteComment(ctx context.Context, projectID, id, commentID string) (*dtos.CardDto, error)
	AddSubtask(ctx context.Context, projectID, id, title string, by dtos.ActivityDto) (*dtos.CardDto, error)
	UpdateSubtask(ctx context.Context, projectID, id string, subtask dtos.SubtaskDto, by []dtos.ActivityDto) (*dtos.CardDto, error)
	DeleteSubtask(ctx context.Context, projectID, id, subtaskID string, by dtos.ActivityDto) (*dtos.CardDto, error)
	AddDocument(ctx context.Context, projectID, id string, document dtos.DocumentDto, by dtos.ActivityDto) (*dtos.CardDto, error)
	DeleteDocument(ctx context.Context, projectID, id, documentID string, by dtos.ActivityDto) (*dtos.CardDto, error)
}
