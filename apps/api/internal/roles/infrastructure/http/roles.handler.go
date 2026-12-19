package roles

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	authInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	authHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/http"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/application/interfaces"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto/input"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/mappers"
)

const (
	readPermission   = "roles:read"
	createPermission = "roles:create"
	updatePermission = "roles:update"
	deletePermission = "roles:delete"

	maxJSONBytes = 64 << 10
)

type Handler struct {
	service interfaces.RolesInterface
}

func NewHandler(service interfaces.RolesInterface) *Handler {
	return &Handler{service: service}
}

func Routes(h *Handler, auth authInterfaces.AuthInterface) http.Handler {
	r := chi.NewRouter()
	r.Use(authHandler.RequireAuth(auth))
	r.With(authHandler.RequirePermission(auth, readPermission)).Get("/", h.ListRoles)
	r.With(authHandler.RequirePermission(auth, createPermission)).Post("/", h.CreateRole)
	r.With(authHandler.RequirePermission(auth, readPermission)).Get("/{id}", h.GetRole)
	r.With(authHandler.RequirePermission(auth, updatePermission)).Patch("/{id}", h.UpdateRole)
	r.With(authHandler.RequirePermission(auth, updatePermission)).Put("/{id}/permissions", h.SetRolePermissions)
	r.With(authHandler.RequirePermission(auth, deletePermission)).Delete("/{id}", h.DeleteRole)
	return r
}

func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.service.ListRoles(r.Context(), input.ListRolesRequest{})
	if err != nil {
		writeRolesError(w, err)
		return
	}
	writeJSON(w, mappers.ToListRolesResponse(true, "Roles Listed", roles))
}

func (h *Handler) GetRole(w http.ResponseWriter, r *http.Request) {
	role, err := h.service.GetRole(r.Context(), input.GetRoleRequest{ID: chi.URLParam(r, "id")})
	if err != nil {
		writeRolesError(w, err)
		return
	}
	writeJSON(w, mappers.ToGetRoleResponse(true, "Role Found", *role))
}

func (h *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var req input.CreateRoleRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	role, err := h.service.CreateRole(r.Context(), req)
	if err != nil {
		writeRolesError(w, err)
		return
	}
	writeJSON(w, mappers.ToCreateRoleResponse(true, "Role Created", *role))
}

func (h *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	var req input.UpdateRoleRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ID = chi.URLParam(r, "id")
	role, err := h.service.UpdateRole(r.Context(), req)
	if err != nil {
		writeRolesError(w, err)
		return
	}
	writeJSON(w, mappers.ToUpdateRoleResponse(true, "Role Updated", *role))
}

func (h *Handler) SetRolePermissions(w http.ResponseWriter, r *http.Request) {
	var req input.SetRolePermissionsRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ID = chi.URLParam(r, "id")
	role, err := h.service.SetRolePermissions(r.Context(), req)
	if err != nil {
		writeRolesError(w, err)
		return
	}
	writeJSON(w, mappers.ToSetRolePermissionsResponse(true, "Role Permissions Updated", *role))
}

func (h *Handler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	deleted, err := h.service.DeleteRole(r.Context(), input.DeleteRoleRequest{ID: chi.URLParam(r, "id")})
	if err != nil {
		writeRolesError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteRoleResponse(true, "Role Deleted", *deleted))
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

func writeRolesError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrRoleNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrRoleNameTaken),
		errors.Is(err, service.ErrSystemRole):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, service.ErrInvalidInput):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		fmt.Println("roles error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
