package reviews

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	authInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	authHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/http"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/application/interfaces"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto/input"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/mappers"
)

const (
	readPermission = "projects:read"
	maxJSONBytes   = 64 << 10
)

type Handler struct {
	service interfaces.ReviewsInterface
}

func NewHandler(service interfaces.ReviewsInterface) *Handler {
	return &Handler{service: service}
}

// The service decides who sees and answers each review.
func Routes(h *Handler, auth authInterfaces.AuthInterface) http.Handler {
	r := chi.NewRouter()
	r.Use(authHandler.RequireAuth(auth))
	r.Use(authHandler.RequirePermission(auth, readPermission))

	r.Get("/", h.ListReviews)
	r.Post("/", h.RequestReview)
	r.Get("/{id}", h.GetReview)
	r.Put("/{id}/questions/{questionId}", h.AnswerQuestion)
	r.Post("/{id}/finish", h.FinishReview)
	return r
}

func (h *Handler) ListReviews(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	reviews, err := h.service.ListReviews(r.Context(), input.ListReviewsRequest{ActorID: claims.UserID})
	if err != nil {
		writeReviewsError(w, err)
		return
	}
	writeJSON(w, mappers.ToListReviewsResponse(true, "Reviews Listed", reviews))
}

func (h *Handler) RequestReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.RequestReviewRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ActorID = claims.UserID

	review, err := h.service.RequestReview(r.Context(), req)
	if err != nil {
		writeReviewsError(w, err)
		return
	}
	writeJSON(w, mappers.ToRequestReviewResponse(true, "Review Requested", *review))
}

func (h *Handler) GetReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	review, err := h.service.GetReview(r.Context(), input.GetReviewRequest{ActorID: claims.UserID, ID: chi.URLParam(r, "id")})
	if err != nil {
		writeReviewsError(w, err)
		return
	}
	writeJSON(w, mappers.ToGetReviewResponse(true, "Review Found", *review))
}

func (h *Handler) AnswerQuestion(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.AnswerQuestionRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ActorID, req.ReviewID, req.ID = claims.UserID, chi.URLParam(r, "id"), chi.URLParam(r, "questionId")

	review, err := h.service.AnswerQuestion(r.Context(), req)
	if err != nil {
		writeReviewsError(w, err)
		return
	}
	writeJSON(w, mappers.ToAnswerQuestionResponse(true, "Answer Saved", *review))
}

func (h *Handler) FinishReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.FinishReviewRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ActorID, req.ID = claims.UserID, chi.URLParam(r, "id")

	review, err := h.service.FinishReview(r.Context(), req)
	if err != nil {
		writeReviewsError(w, err)
		return
	}
	writeJSON(w, mappers.ToFinishReviewResponse(true, "Review Finished", *review))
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

func writeReviewsError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrReviewNotFound),
		errors.Is(err, service.ErrQuestionNotFound),
		errors.Is(err, service.ErrCardNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrForbidden):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, service.ErrInvalidInput):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, service.ErrNotInProcess),
		errors.Is(err, service.ErrCommitRequired),
		errors.Is(err, service.ErrReviewOpen),
		errors.Is(err, service.ErrReviewDone),
		errors.Is(err, service.ErrUnanswered),
		errors.Is(err, service.ErrNoReviewer):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		fmt.Println("reviews error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
