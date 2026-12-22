package cards

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	authInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	authHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/http"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/application/interfaces"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/dto/input"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/cards/domain/mappers"
	commonHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure/http"
)

const (
	// Cards live under their project; {id} is the project's.
	Prefix = "/projects/{id}/cards"

	readPermission = "projects:read"
	maxJSONBytes   = 256 << 10
)

type Handler struct {
	service interfaces.CardsInterface
}

func NewHandler(service interfaces.CardsInterface) *Handler {
	return &Handler{service: service}
}

// The service decides what the caller may do with each card.
func Routes(h *Handler, auth authInterfaces.AuthInterface) http.Handler {
	r := chi.NewRouter()
	r.Use(authHandler.RequireAuth(auth))
	r.Use(authHandler.RequirePermission(auth, readPermission))

	r.Get("/", h.ListCards)
	r.Post("/", h.CreateCard)
	r.Get("/{cardId}", h.GetCard)
	r.Patch("/{cardId}", h.UpdateCard)
	r.Delete("/{cardId}", h.DeleteCard)
	r.Put("/{cardId}/position", h.MoveCard)
	r.Post("/{cardId}/commits", h.AddCommit)
	r.Delete("/{cardId}/commits/{commitId}", h.DeleteCommit)
	r.Post("/{cardId}/comments", h.AddComment)
	r.Delete("/{cardId}/comments/{commentId}", h.DeleteComment)
	r.Post("/{cardId}/subtasks", h.AddSubtask)
	r.Patch("/{cardId}/subtasks/{subtaskId}", h.UpdateSubtask)
	r.Delete("/{cardId}/subtasks/{subtaskId}", h.DeleteSubtask)
	r.Post("/{cardId}/documents", h.AddCardDocumentLink)
	r.Post("/{cardId}/documents/file", h.UploadCardDocument)
	r.Get("/{cardId}/documents/{documentId}/file", h.GetCardDocumentFile)
	r.Delete("/{cardId}/documents/{documentId}", h.DeleteCardDocument)
	return r
}

func (h *Handler) ListCards(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	board, err := h.service.ListCards(r.Context(), input.ListCardsRequest{ProjectID: chi.URLParam(r, "id"), ActorID: claims.UserID})
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToListCardsResponse(true, "Cards Listed", *board))
}

func (h *Handler) CreateCard(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.CreateCardRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ProjectID, req.ActorID = chi.URLParam(r, "id"), claims.UserID

	card, err := h.service.CreateCard(r.Context(), req)
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToCreateCardResponse(true, "Card Created", *card))
}

func (h *Handler) GetCard(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	card, err := h.service.GetCard(r.Context(), input.GetCardRequest{ProjectID: chi.URLParam(r, "id"), ActorID: claims.UserID, ID: chi.URLParam(r, "cardId")})
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToGetCardResponse(true, "Card Found", *card))
}

func (h *Handler) UpdateCard(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.UpdateCardRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ProjectID, req.ActorID, req.ID = chi.URLParam(r, "id"), claims.UserID, chi.URLParam(r, "cardId")

	card, err := h.service.UpdateCard(r.Context(), req)
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToUpdateCardResponse(true, "Card Updated", *card))
}

func (h *Handler) DeleteCard(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	err := h.service.DeleteCard(r.Context(), input.DeleteCardRequest{ProjectID: chi.URLParam(r, "id"), ActorID: claims.UserID, ID: chi.URLParam(r, "cardId")})
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteCardResponse(true, "Card Deleted"))
}

func (h *Handler) MoveCard(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.MoveCardRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ProjectID, req.ActorID, req.ID = chi.URLParam(r, "id"), claims.UserID, chi.URLParam(r, "cardId")

	card, err := h.service.MoveCard(r.Context(), req)
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToMoveCardResponse(true, "Card Moved", *card))
}

func (h *Handler) AddCommit(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.AddCommitRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ProjectID, req.ActorID, req.CardID = chi.URLParam(r, "id"), claims.UserID, chi.URLParam(r, "cardId")

	card, err := h.service.AddCommit(r.Context(), req)
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToAddCommitResponse(true, "Commit Added", *card))
}

func (h *Handler) DeleteCommit(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	card, err := h.service.DeleteCommit(r.Context(), input.DeleteCommitRequest{ProjectID: chi.URLParam(r, "id"), ActorID: claims.UserID, CardID: chi.URLParam(r, "cardId"), ID: chi.URLParam(r, "commitId")})
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteCommitResponse(true, "Commit Removed", *card))
}

func (h *Handler) AddComment(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.AddCommentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ProjectID, req.ActorID, req.CardID = chi.URLParam(r, "id"), claims.UserID, chi.URLParam(r, "cardId")

	card, err := h.service.AddComment(r.Context(), req)
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToAddCommentResponse(true, "Comment Added", *card))
}

func (h *Handler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	card, err := h.service.DeleteComment(r.Context(), input.DeleteCommentRequest{ProjectID: chi.URLParam(r, "id"), ActorID: claims.UserID, CardID: chi.URLParam(r, "cardId"), ID: chi.URLParam(r, "commentId")})
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteCommentResponse(true, "Comment Deleted", *card))
}

func (h *Handler) AddSubtask(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.AddSubtaskRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ProjectID, req.ActorID, req.CardID = chi.URLParam(r, "id"), claims.UserID, chi.URLParam(r, "cardId")

	card, err := h.service.AddSubtask(r.Context(), req)
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToAddSubtaskResponse(true, "Subtask Added", *card))
}

func (h *Handler) UpdateSubtask(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.UpdateSubtaskRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ProjectID, req.ActorID, req.CardID, req.ID = chi.URLParam(r, "id"), claims.UserID, chi.URLParam(r, "cardId"), chi.URLParam(r, "subtaskId")

	card, err := h.service.UpdateSubtask(r.Context(), req)
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToUpdateSubtaskResponse(true, "Subtask Updated", *card))
}

func (h *Handler) DeleteSubtask(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	card, err := h.service.DeleteSubtask(r.Context(), input.DeleteSubtaskRequest{ProjectID: chi.URLParam(r, "id"), ActorID: claims.UserID, CardID: chi.URLParam(r, "cardId"), ID: chi.URLParam(r, "subtaskId")})
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteSubtaskResponse(true, "Subtask Removed", *card))
}

func (h *Handler) AddCardDocumentLink(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.AddCardDocumentLinkRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ProjectID, req.ActorID, req.CardID = chi.URLParam(r, "id"), claims.UserID, chi.URLParam(r, "cardId")

	card, err := h.service.AddCardDocumentLink(r.Context(), req)
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToAddCardDocumentLinkResponse(true, "Document Added", *card))
}

func (h *Handler) DeleteCardDocument(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	card, err := h.service.DeleteCardDocument(r.Context(), input.DeleteCardDocumentRequest{ProjectID: chi.URLParam(r, "id"), ActorID: claims.UserID, CardID: chi.URLParam(r, "cardId"), ID: chi.URLParam(r, "documentId")})
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteCardDocumentResponse(true, "Document Removed", *card))
}

func (h *Handler) UploadCardDocument(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	file, header, done, err := commonHandler.ReadDocument(w, r)
	if err != nil {
		writeCardsError(w, err)
		return
	}
	defer done()

	card, err := h.service.UploadCardDocument(r.Context(), input.UploadCardDocumentRequest{
		ProjectID: chi.URLParam(r, "id"),
		ActorID:   claims.UserID,
		CardID:    chi.URLParam(r, "cardId"),
		Kind:      r.FormValue("kind"),
		FileName:  header.Filename,
		File:      file,
		Size:      header.Size,
	})
	if err != nil {
		writeCardsError(w, err)
		return
	}
	writeJSON(w, mappers.ToUploadCardDocumentResponse(true, "Document Added", *card))
}

func (h *Handler) GetCardDocumentFile(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	file, err := h.service.GetCardDocumentFile(r.Context(), input.GetCardDocumentFileRequest{ProjectID: chi.URLParam(r, "id"), ActorID: claims.UserID, CardID: chi.URLParam(r, "cardId"), ID: chi.URLParam(r, "documentId")})
	if err != nil {
		writeCardsError(w, err)
		return
	}
	commonHandler.AllowSlowTransfer(w)
	commonHandler.WriteFile(w, file)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBytes)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, res any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(res)
}

func writeCardsError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrProjectNotFound),
		errors.Is(err, service.ErrCardNotFound),
		errors.Is(err, service.ErrCardPartNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrForbidden):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, service.ErrInvalidInput),
		errors.Is(err, commonHandler.ErrExpectedFile):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, service.ErrCommitRequired),
		errors.Is(err, service.ErrReviewRequired):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, service.ErrFileTooLarge):
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
	case errors.Is(err, service.ErrUnsupportedFile):
		http.Error(w, err.Error(), http.StatusUnsupportedMediaType)
	default:
		fmt.Println("cards error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
