package permissions

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	authInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	authHandler "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/infrastructure/http"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/application/interfaces"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto/input"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/mappers"
)

const readPermission = "permissions:read"

type Handler struct {
	service interfaces.PermissionsInterface
}

func NewHandler(service interfaces.PermissionsInterface) *Handler {
	return &Handler{service: service}
}

// There is no route to create, change or delete a permission.
func Routes(h *Handler, auth authInterfaces.AuthInterface) http.Handler {
	r := chi.NewRouter()
	r.Use(authHandler.RequireAuth(auth))
	r.With(authHandler.RequirePermission(auth, readPermission)).Get("/", h.ListPermissions)
	return r
}

func (h *Handler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	permissions, err := h.service.ListPermissions(r.Context(), input.ListPermissionsRequest{})
	if err != nil {
		fmt.Println("permissions error:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(mappers.ToListPermissionsResponse(true, "Permissions Listed", permissions))
}
