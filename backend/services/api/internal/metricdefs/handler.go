// Package metricdefs serves GET /api/v1/analytics/metrics — the metric
// catalogue route (§6, §10.5).
package metricdefs

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/analytics"
	"workscope/services/api/internal/platform/httpx"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }

// List serves GET /api/v1/analytics/metrics (?domain= filter).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	defs, err := analytics.ListDefinitions(r.Context(), h.pool, r.URL.Query().Get("domain"))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not list metrics")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": defs})
}
