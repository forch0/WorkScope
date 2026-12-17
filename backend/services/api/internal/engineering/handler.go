// Package engineering serves the engineering analytics routes (spec §6.1,
// §10.5) — thin HTTP adapters over the shared engineering service.
package engineering

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/analytics"
	shared "workscope/internal/engineering"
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

// Overview serves GET /api/v1/engineering/overview.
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

// Issues serves GET /api/v1/engineering/issues — paginated, filterable by
// state/category/repo.
func (h *Handler) Issues(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	q := r.URL.Query()
	items, meta, err := h.svc.Issues(r.Context(), u.OrganisationID, p, shared.IssueFilters{
		State: q.Get("state"), Category: q.Get("category"), Repo: q.Get("repo"),
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
}

// IssueTrends serves GET /api/v1/engineering/issue-trends.
func (h *Handler) IssueTrends(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	items, meta, err := h.svc.IssueTrend(r.Context(), u.OrganisationID, p)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "trend query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
}

// PullRequests serves GET /api/v1/engineering/pull-requests.
func (h *Handler) PullRequests(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	q := r.URL.Query()
	items, meta, err := h.svc.PullRequests(r.Context(), u.OrganisationID, p, shared.PRFilters{
		State: q.Get("state"), Repo: q.Get("repo"),
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
}

// ReviewMetrics serves GET /api/v1/engineering/review-metrics.
func (h *Handler) ReviewMetrics(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	stats, meta, err := h.svc.ReviewMetrics(r.Context(), u.OrganisationID, p)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": stats, "meta": meta})
}
