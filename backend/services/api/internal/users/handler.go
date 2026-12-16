package users

import (
	"net/http"

	"workscope/services/api/internal/platform/httpx"
)

// Handler exposes admin user endpoints (spec §10.5). Every method is scoped
// to the caller's organisation.
type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u, _ := FromContext(r.Context())
	list, err := h.store.List(r.Context(), u.OrganisationID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not list users")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"users": list})
}
