package cards

import (
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto/output"
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
)

// Never nil, so lists are [] in the JSON.
func mapAll[T, D any](items []T, convert func(T) D) []D {
	data := make([]D, len(items))
	for i, item := range items {
		data[i] = convert(item)
	}
	return data
}

func toPersonData(p dtos.PersonDto) output.PersonData {
	return output.PersonData{ID: p.ID, Username: p.Username, Names: p.Names, LastNames: p.LastNames, ProfilePictureUrl: p.ProfilePictureUrl}
}

func toCommitData(c dtos.CommitDto) output.CommitData {
	return output.CommitData{ID: c.ID, Url: c.Url, CreatedBy: toPersonData(c.CreatedBy), CreatedAt: c.CreatedAt}
}

func toCommentData(c dtos.CommentDto) output.CommentData {
	return output.CommentData{ID: c.ID, Body: c.Body, Author: toPersonData(c.Author), CreatedAt: c.CreatedAt, CanDelete: c.CanDelete}
}

func toSubtaskData(s dtos.SubtaskDto) output.SubtaskData {
	return output.SubtaskData{ID: s.ID, Title: s.Title, Done: s.Done}
}

func toDocumentData(d dtos.DocumentDto) output.DocumentData {
	return output.DocumentData{ID: d.ID, Kind: d.Kind, Title: d.Title, Url: d.Url, IsFile: d.StorageKey != "", Size: d.Size}
}

func toActivityData(a dtos.ActivityDto) output.ActivityData {
	return output.ActivityData{Actor: toPersonData(a.Actor), Action: a.Action, Field: a.Field, From: a.From, To: a.To, CreatedAt: a.CreatedAt}
}

func toCardReviewData(r dtos.CardReviewDto) output.CardReviewData {
	return output.CardReviewData{ID: r.ID, State: r.State, Reviewer: toPersonData(r.Reviewer), Feedback: r.Feedback, CreatedAt: r.CreatedAt}
}

func ToCardData(c dtos.CardDto) output.CardData {
	data := output.CardData{
		ID:           c.ID,
		PublicID:     c.PublicID,
		Column:       c.Column,
		Title:        c.Title,
		Category:     c.Category,
		Type:         c.Type,
		Priority:     c.Priority,
		DueDate:      c.DueDate,
		Estimate:     c.Estimate,
		Labels:       append([]string{}, c.Labels...),
		Assignees:    mapAll(c.Assignees, toPersonData),
		CommitCount:  c.CommitCount,
		CommentCount: c.CommentCount,
		SubtaskCount: c.SubtaskCount,
		SubtasksDone: c.SubtasksDone,
		ReviewState:  c.ReviewState,
	}
	if b := c.BlockedBy; b != nil {
		data.BlockedBy = &output.CardRefData{ID: b.ID, PublicID: b.PublicID, Title: b.Title, Column: b.Column}
	}
	return data
}

func ToCardDetailData(c dtos.CardDto) output.CardDetailData {
	return output.CardDetailData{
		CardData:    ToCardData(c),
		Description: c.Description,
		CreatedBy:   toPersonData(c.CreatedBy),
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
		Commits:     mapAll(c.Commits, toCommitData),
		Comments:    mapAll(c.Comments, toCommentData),
		Subtasks:    mapAll(c.Subtasks, toSubtaskData),
		Documents:   mapAll(c.Documents, toDocumentData),
		Activity:    mapAll(c.Activity, toActivityData),
		Reviews:     mapAll(c.Reviews, toCardReviewData),
		CanEdit:     c.CanEdit,
		CanMove:     c.CanMove,
		CanCommit:   c.CanCommit,
		CanComment:  c.CanComment,

		CanRequestReview: c.CanRequestReview,
	}
}

func ToBoardData(b dtos.BoardDto) output.BoardData {
	return output.BoardData{Cards: mapAll(b.Cards, ToCardData), CanEdit: b.CanEdit, CanMove: b.CanMove}
}

func ToListCardsResponse(success bool, msg string, board dtos.BoardDto) output.ListCardsResponse {
	return output.ListCardsResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToBoardData(board)}
}

func ToCreateCardResponse(success bool, msg string, card dtos.CardDto) output.CreateCardResponse {
	return output.CreateCardResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToGetCardResponse(success bool, msg string, card dtos.CardDto) output.GetCardResponse {
	return output.GetCardResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToUpdateCardResponse(success bool, msg string, card dtos.CardDto) output.UpdateCardResponse {
	return output.UpdateCardResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToDeleteCardResponse(success bool, msg string) output.DeleteCardResponse {
	return output.DeleteCardResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg)}
}

func ToMoveCardResponse(success bool, msg string, card dtos.CardDto) output.MoveCardResponse {
	return output.MoveCardResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToAddCommitResponse(success bool, msg string, card dtos.CardDto) output.AddCommitResponse {
	return output.AddCommitResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToDeleteCommitResponse(success bool, msg string, card dtos.CardDto) output.DeleteCommitResponse {
	return output.DeleteCommitResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToAddCommentResponse(success bool, msg string, card dtos.CardDto) output.AddCommentResponse {
	return output.AddCommentResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToDeleteCommentResponse(success bool, msg string, card dtos.CardDto) output.DeleteCommentResponse {
	return output.DeleteCommentResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToAddSubtaskResponse(success bool, msg string, card dtos.CardDto) output.AddSubtaskResponse {
	return output.AddSubtaskResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToUpdateSubtaskResponse(success bool, msg string, card dtos.CardDto) output.UpdateSubtaskResponse {
	return output.UpdateSubtaskResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToDeleteSubtaskResponse(success bool, msg string, card dtos.CardDto) output.DeleteSubtaskResponse {
	return output.DeleteSubtaskResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToAddCardDocumentLinkResponse(success bool, msg string, card dtos.CardDto) output.AddCardDocumentLinkResponse {
	return output.AddCardDocumentLinkResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToUploadCardDocumentResponse(success bool, msg string, card dtos.CardDto) output.UploadCardDocumentResponse {
	return output.UploadCardDocumentResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}

func ToDeleteCardDocumentResponse(success bool, msg string, card dtos.CardDto) output.DeleteCardDocumentResponse {
	return output.DeleteCardDocumentResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToCardDetailData(card)}
}
