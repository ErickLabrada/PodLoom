package users

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	authInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	authHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/http"
	commonHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/common/infrastructure/http"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/users/application"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/users/application/interfaces"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto/input"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/mappers"
)

const (
	readPermission   = "users:read"
	createPermission = "users:create"
	deletePermission = "users:delete"
	// Changing a user's roles and personal permissions.
	updatePermission = "users:update"

	maxJSONBytes = 64 << 10
	// Room for the multipart headers around the file.
	maxAvatarBodyBytes = service.MaxAvatarBytes + 64<<10
)

type Handler struct {
	service interfaces.UsersInterface
}

func NewHandler(service interfaces.UsersInterface) *Handler {
	return &Handler{service: service}
}

// Every route needs a valid access token; managing other users also needs
// the matching users:* permission. An account on a temporary password can
// only read its profile and change the password.
func Routes(h *Handler, auth authInterfaces.AuthInterface) http.Handler {
	r := chi.NewRouter()

	r.With(authHandler.RequireAuthAllowingPasswordChange(auth)).Get("/me", h.GetMe)
	r.With(authHandler.RequireAuthAllowingPasswordChange(auth)).Put("/me/password", h.ChangePassword)

	r.Group(func(r chi.Router) {
		r.Use(authHandler.RequireAuth(auth))
		r.Patch("/me", h.UpdateMe)
		r.Put("/me/avatar", h.UploadAvatar)
		r.Delete("/me/avatar", h.DeleteAvatar)
		r.Get("/{id}/avatar", h.GetAvatar)
		r.With(authHandler.RequirePermission(auth, readPermission)).Get("/", h.ListUsers)
		r.With(authHandler.RequirePermission(auth, createPermission)).Post("/", h.CreateUser)
		r.With(authHandler.RequirePermission(auth, readPermission)).Get("/{id}", h.GetUser)
		r.With(authHandler.RequirePermission(auth, deletePermission)).Delete("/{id}", h.DeleteUser)
		r.With(authHandler.RequirePermission(auth, updatePermission)).Put("/{id}/roles", h.SetUserRoles)
		r.With(authHandler.RequirePermission(auth, updatePermission)).Get("/{id}/permissions", h.ListUserPermissions)
		r.With(authHandler.RequirePermission(auth, updatePermission)).Post("/{id}/permissions", h.GrantUserPermission)
		r.With(authHandler.RequirePermission(auth, updatePermission)).Delete("/{id}/permissions/{permissionId}", h.RevokeUserPermission)
	})
	return r
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	var req input.ListUsersRequest
	var err error
	if req.Limit, err = queryInt(r, "limit"); err != nil {
		http.Error(w, "limit must be a whole number", http.StatusBadRequest)
		return
	}
	if req.Offset, err = queryInt(r, "offset"); err != nil {
		http.Error(w, "offset must be a whole number", http.StatusBadRequest)
		return
	}

	page, err := h.service.ListUsers(r.Context(), req)
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToListUsersResponse(true, "Users Listed", *page))
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.GetUser(r.Context(), input.GetUserRequest{ID: chi.URLParam(r, "id")})
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToGetUserResponse(true, "User Found", *user))
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req input.CreateUserRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	created, err := h.service.CreateUser(r.Context(), req)
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToCreateUserResponse(true, "User Created", *created))
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	err := h.service.DeleteUser(r.Context(), input.DeleteUserRequest{ID: chi.URLParam(r, "id"), ActorID: claims.UserID})
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteUserResponse(true, "User Deleted"))
}

func (h *Handler) SetUserRoles(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.SetUserRolesRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ID, req.ActorID = chi.URLParam(r, "id"), claims.UserID

	user, err := h.service.SetUserRoles(r.Context(), req)
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToSetUserRolesResponse(true, "User Roles Updated", *user))
}

func (h *Handler) ListUserPermissions(w http.ResponseWriter, r *http.Request) {
	grants, err := h.service.ListUserPermissions(r.Context(), input.ListUserPermissionsRequest{ID: chi.URLParam(r, "id")})
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToListUserPermissionsResponse(true, "User Permissions Listed", grants))
}

func (h *Handler) GrantUserPermission(w http.ResponseWriter, r *http.Request) {
	var req input.GrantUserPermissionRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ID = chi.URLParam(r, "id")

	grants, err := h.service.GrantUserPermission(r.Context(), req)
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToGrantUserPermissionResponse(true, "Permission Granted", grants))
}

func (h *Handler) RevokeUserPermission(w http.ResponseWriter, r *http.Request) {
	grants, err := h.service.RevokeUserPermission(r.Context(), input.RevokeUserPermissionRequest{
		ID:           chi.URLParam(r, "id"),
		PermissionID: chi.URLParam(r, "permissionId"),
	})
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToRevokeUserPermissionResponse(true, "Permission Revoked", grants))
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.service.GetMe(r.Context(), input.GetMeRequest{UserID: claims.UserID})
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToGetMeResponse(true, "User Found", *user))
}

func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.UpdateMeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.UserID = claims.UserID

	user, err := h.service.UpdateMe(r.Context(), req)
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToUpdateMeResponse(true, "Profile Updated", *user))
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req input.ChangePasswordRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.UserID = claims.UserID

	if err := h.service.ChangePassword(r.Context(), req); err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToChangePasswordResponse(true, "Password Changed"))
}

func (h *Handler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAvatarBodyBytes)
	if err := r.ParseMultipartForm(maxAvatarBodyBytes); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeUsersError(w, service.ErrFileTooLarge)
			return
		}
		http.Error(w, "expected a multipart form with a file field", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "expected a multipart form with a file field", http.StatusBadRequest)
		return
	}
	defer file.Close()

	user, err := h.service.UploadAvatar(r.Context(), input.UploadAvatarRequest{UserID: claims.UserID, File: file, Size: header.Size})
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToUploadAvatarResponse(true, "Profile Picture Updated", *user))
}

func (h *Handler) GetAvatar(w http.ResponseWriter, r *http.Request) {
	file, err := h.service.GetAvatar(r.Context(), input.GetAvatarRequest{ID: chi.URLParam(r, "id")})
	if err != nil {
		writeUsersError(w, err)
		return
	}
	commonHandler.WriteFile(w, file)
}

func (h *Handler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {
	claims, ok := authHandler.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.service.DeleteAvatar(r.Context(), input.DeleteAvatarRequest{UserID: claims.UserID})
	if err != nil {
		writeUsersError(w, err)
		return
	}
	writeJSON(w, mappers.ToDeleteAvatarResponse(true, "Profile Picture Removed", *user))
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBytes)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return false
	}
	return true
}

func queryInt(r *http.Request, name string) (int, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return 0, nil
	}
	return strconv.Atoi(value)
}

func writeJSON(w http.ResponseWriter, res any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(res)
}

func writeUsersError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrUserNotFound),
		errors.Is(err, service.ErrAvatarNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrEmailTaken),
		errors.Is(err, service.ErrUsernameTaken),
		errors.Is(err, service.ErrCannotDeleteSelf),
		errors.Is(err, service.ErrManagesProjects),
		errors.Is(err, service.ErrCannotRemoveOwnAdmin):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, service.ErrInvalidInput),
		errors.Is(err, service.ErrWrongPassword):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, service.ErrFileTooLarge):
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
	case errors.Is(err, service.ErrUnsupportedImage):
		http.Error(w, err.Error(), http.StatusUnsupportedMediaType)
	default:
		fmt.Println("users error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
