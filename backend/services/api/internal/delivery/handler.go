// Package delivery serves the delivery analytics routes (spec §6.2, §10.5) —
// thin HTTP adapters over the shared delivery service.
package delivery

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/analytics"
	shared "workscope/internal/delivery"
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

func respond(w http.ResponseWriter, data any, meta analytics.Meta, err error) {
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": data, "meta": meta})
}

// Overview serves GET /api/v1/delivery/overview.
func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	data, meta, err := h.svc.Overview(r.Context(), u.OrganisationID, p)
	respond(w, data, meta, err)
}

// WorkItems serves GET /api/v1/delivery/work-items.
func (h *Handler) WorkItems(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	q := r.URL.Query()
	items, meta, err := h.svc.WorkItems(r.Context(), u.OrganisationID, p, shared.WorkItemFilters{
		Status: q.Get("status"), Project: q.Get("project"),
		ItemType: q.Get("item_type"), BlockedOnly: q.Get("blocked") == "true",
	})
	respond(w, items, meta, err)
}

// CycleTime serves GET /api/v1/delivery/cycle-time.
func (h *Handler) CycleTime(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	data, meta, err := h.svc.CycleTime(r.Context(), u.OrganisationID, p)
	respond(w, data, meta, err)
}

// LeadTime serves GET /api/v1/delivery/lead-time.
func (h *Handler) LeadTime(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	data, meta, err := h.svc.LeadTime(r.Context(), u.OrganisationID, p)
	respond(w, data, meta, err)
}

// WorkInProgress serves GET /api/v1/delivery/work-in-progress.
func (h *Handler) WorkInProgress(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	data, meta, err := h.svc.WorkInProgress(r.Context(), u.OrganisationID, p)
	respond(w, data, meta, err)
}
