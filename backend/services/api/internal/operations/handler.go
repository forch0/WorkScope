// Package operations serves the internal-operations analytics routes
// (spec §6.3, §10.5) — thin HTTP adapters over the shared operations service.
package operations

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/analytics"
	shared "workscope/internal/operations"
	"workscope/services/api/internal/platform/httpx"
	"workscope/services/api/internal/users"
)

type Handler struct {
	svc *shared.Service
}

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{svc: shared.New(pool)} }

func parseOr400(w http.ResponseWriter, r *http.Request) (analytics.Params, bool) {
	p, err := analytics.ParseParams(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_failed",
			"invalid from/to/granularity/page/page_size parameters")
		return p, false
	}
	return p, true
}

// Overview serves GET /api/v1/operations/overview.
func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	data, meta, err := h.svc.Overview(r.Context(), u.OrganisationID, p)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "overview query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": data, "meta": meta})
}

// Requests serves GET /api/v1/operations/requests — paginated, filterable.
func (h *Handler) Requests(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	q := r.URL.Query()
	items, meta, err := h.svc.Requests(r.Context(), u.OrganisationID, p, shared.RequestFilters{
		Status: q.Get("status"), Category: q.Get("category"), Department: q.Get("department"),
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
}

// ResolutionTimes serves GET /api/v1/operations/resolution-times.
func (h *Handler) ResolutionTimes(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	data, meta, err := h.svc.ResolutionTimes(r.Context(), u.OrganisationID, p)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": data, "meta": meta})
}

// Trends serves GET /api/v1/operations/trends.
func (h *Handler) Trends(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	items, meta, err := h.svc.Trends(r.Context(), u.OrganisationID, p)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "trend query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
}
