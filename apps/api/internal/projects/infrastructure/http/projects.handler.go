package projects

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	authInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	authHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/http"
	commonHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure/http"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/application/interfaces"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/input"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/mappers"
)

const (
	readPermission   = "projects:read"
	createPermission = "projects:create"

	maxJSONBytes = 256 << 10
)

type Handler struct {
	service interfaces.ProjectsInterface
}

func NewHandler(service interfaces.ProjectsInterface) *Handler {
	return &Handler{service: service}
}

// The service decides what the caller may do with each project.
func Routes(h *Handler, auth authInterfaces.AuthInterface) http.Handler {
	r := chi.NewRouter()
	r.Use(authHandler.RequireAuth(auth))
	r.Use(authHandler.RequirePermission(auth, readPermission))

	r.Get("/", h.ListProjects)
	r.With(authHandler.RequirePermission(auth, createPermission)).Post("/", h.CreateProject)
	r.Get("/people", h.ListPeople)
	r.Get("/{id}", h.GetProject)
	r.Patch("/{id}", h.UpdateProject)
	r.Delete("/{id}", h.DeleteProject)
	r.Put("/{id}/members", h.SetProjectMembers)
	r.Put("/{id}/manager", h.SetProjectManager)
	r.Post("/{id}/documents", h.AddDocumentLink)
	r.Post("/{id}/documents/file", h.UploadDocument)
	r.Delete("/{id}/documents/{documentId}", h.DeleteDocument)
	r.Get("/{id}/documents/{documentId}/file", h.GetDocumentFile)
	return r
}

func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	projects, err := h.service.ListProjects(r.Context(), input.ListProjectsRequest{ActorID: claims.UserID})
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToListProjectsResponse(true, "Projects Listed", projects))
}

func (h *Handler) ListPeople(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	people, err := h.service.ListPeople(r.Context(), input.ListPeopleRequest{ActorID: claims.UserID})
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToListPeopleResponse(true, "People Listed", people))
}

func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	project, err := h.service.GetProject(r.Context(), input.GetProjectRequest{ID: chi.URLParam(r, "id"), ActorID: claims.UserID})
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToGetProjectResponse(true, "Project Found", *project))
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.CreateProjectRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ActorID = claims.UserID

	project, err := h.service.CreateProject(r.Context(), req)
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToCreateProjectResponse(true, "Project Created", *project))
}

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.UpdateProjectRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ID, req.ActorID = chi.URLParam(r, "id"), claims.UserID

	project, err := h.service.UpdateProject(r.Context(), req)
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToUpdateProjectResponse(true, "Project Updated", *project))
}

func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	err := h.service.DeleteProject(r.Context(), input.DeleteProjectRequest{ID: chi.URLParam(r, "id"), ActorID: claims.UserID})
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteProjectResponse(true, "Project Deleted"))
}

func (h *Handler) SetProjectMembers(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.SetProjectMembersRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ID, req.ActorID = chi.URLParam(r, "id"), claims.UserID

	project, err := h.service.SetProjectMembers(r.Context(), req)
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToSetProjectMembersResponse(true, "Project Members Updated", *project))
}

func (h *Handler) SetProjectManager(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.SetProjectManagerRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ID, req.ActorID = chi.URLParam(r, "id"), claims.UserID

	project, err := h.service.SetProjectManager(r.Context(), req)
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToSetProjectManagerResponse(true, "Project Manager Updated", *project))
}

func (h *Handler) AddDocumentLink(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.AddDocumentLinkRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ProjectID, req.ActorID = chi.URLParam(r, "id"), claims.UserID

	project, err := h.service.AddDocumentLink(r.Context(), req)
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToAddDocumentLinkResponse(true, "Document Added", *project))
}

func (h *Handler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	file, header, done, err := commonHandler.ReadDocument(w, r)
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	defer done()

	project, err := h.service.UploadDocument(r.Context(), input.UploadDocumentRequest{
		ProjectID: chi.URLParam(r, "id"),
		ActorID:   claims.UserID,
		FileName:  header.Filename,
		File:      file,
		Size:      header.Size,
	})
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToUploadDocumentResponse(true, "Document Added", *project))
}

func (h *Handler) GetDocumentFile(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	file, err := h.service.GetDocumentFile(r.Context(), input.GetDocumentFileRequest{ProjectID: chi.URLParam(r, "id"), ID: chi.URLParam(r, "documentId"), ActorID: claims.UserID})
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	commonHandler.AllowSlowTransfer(w)
	commonHandler.WriteFile(w, file)
}

func (h *Handler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	project, err := h.service.DeleteDocument(r.Context(), input.DeleteDocumentRequest{ProjectID: chi.URLParam(r, "id"), ID: chi.URLParam(r, "documentId"), ActorID: claims.UserID})
	if err != nil {
		writeProjectsError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteDocumentResponse(true, "Document Removed", *project))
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

func writeProjectsError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrProjectNotFound),
		errors.Is(err, service.ErrDocumentNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrForbidden):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, service.ErrInvalidInput),
		errors.Is(err, commonHandler.ErrExpectedFile):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, service.ErrFileTooLarge):
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
	case errors.Is(err, service.ErrUnsupportedFile):
		http.Error(w, err.Error(), http.StatusUnsupportedMediaType)
	default:
		fmt.Println("projects error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
