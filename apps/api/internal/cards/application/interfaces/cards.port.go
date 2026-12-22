package cards

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto/input"
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type CardsInterface interface {
	ListCards(ctx context.Context, req input.ListCardsRequest) (*dtos.BoardDto, error)
	CreateCard(ctx context.Context, req input.CreateCardRequest) (*dtos.CardDto, error)
	GetCard(ctx context.Context, req input.GetCardRequest) (*dtos.CardDto, error)
	UpdateCard(ctx context.Context, req input.UpdateCardRequest) (*dtos.CardDto, error)
	DeleteCard(ctx context.Context, req input.DeleteCardRequest) error
	MoveCard(ctx context.Context, req input.MoveCardRequest) (*dtos.CardDto, error)
	AddCommit(ctx context.Context, req input.AddCommitRequest) (*dtos.CardDto, error)
	DeleteCommit(ctx context.Context, req input.DeleteCommitRequest) (*dtos.CardDto, error)
	AddComment(ctx context.Context, req input.AddCommentRequest) (*dtos.CardDto, error)
	DeleteComment(ctx context.Context, req input.DeleteCommentRequest) (*dtos.CardDto, error)
	AddSubtask(ctx context.Context, req input.AddSubtaskRequest) (*dtos.CardDto, error)
	UpdateSubtask(ctx context.Context, req input.UpdateSubtaskRequest) (*dtos.CardDto, error)
	DeleteSubtask(ctx context.Context, req input.DeleteSubtaskRequest) (*dtos.CardDto, error)
	AddCardDocumentLink(ctx context.Context, req input.AddCardDocumentLinkRequest) (*dtos.CardDto, error)
	UploadCardDocument(ctx context.Context, req input.UploadCardDocumentRequest) (*dtos.CardDto, error)
	GetCardDocumentFile(ctx context.Context, req input.GetCardDocumentFileRequest) (*commonDtos.FileDto, error)
	DeleteCardDocument(ctx context.Context, req input.DeleteCardDocumentRequest) (*dtos.CardDto, error)
}
