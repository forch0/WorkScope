package analytics

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/services/api/internal/platform/httpx"
)

// MetricDefinition is a catalogue row (§6: metric definitions must be
// versioned, documented, and citable — dashboards and AI tools reference it).
type MetricDefinition struct {
	Key        string          `json:"key"`
	Domain     string          `json:"domain"`
	Name       string          `json:"name"`
	Unit       string          `json:"unit"`
	Definition string          `json:"definition"`
	Filters    json.RawMessage `json:"filters"`
	Version    int             `json:"version"`
}

type DefinitionsHandler struct {
	pool *pgxpool.Pool
}

func NewDefinitionsHandler(pool *pgxpool.Pool) *DefinitionsHandler {
	return &DefinitionsHandler{pool: pool}
}

// List serves GET /api/v1/analytics/metrics (?domain= filter).
func (h *DefinitionsHandler) List(w http.ResponseWriter, r *http.Request) {
	domain := r.URL.Query().Get("domain")
	query := `SELECT key, domain, name, unit, definition, filters, version
	          FROM metric_definitions`
	args := []any{}
	if domain != "" {
		query += ` WHERE domain = $1`
		args = append(args, domain)
	}
	query += ` ORDER BY domain, key`

	rows, err := h.pool.Query(r.Context(), query, args...)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not list metrics")
		return
	}
	defs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (MetricDefinition, error) {
		var d MetricDefinition
		err := row.Scan(&d.Key, &d.Domain, &d.Name, &d.Unit, &d.Definition, &d.Filters, &d.Version)
		return d, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not list metrics")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": defs})
}

// Meta is the response envelope header every analytical endpoint returns —
// carries reporting period + freshness for §5.2 lineage/verifiability.
type Meta struct {
	Range       Range            `json:"range"`
	Granularity Granularity      `json:"granularity,omitempty"`
	GeneratedAt time.Time        `json:"generated_at"`
	Metrics     []string         `json:"metric_keys,omitempty"`
	Page        *PageMeta        `json:"page,omitempty"`
	Previous    *Range           `json:"previous_range,omitempty"`
	Freshness   *Freshness       `json:"freshness,omitempty"`
}

type PageMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

// Freshness reports when underlying sources last synced (§8.4).
type Freshness struct {
	LastSyncedAt *time.Time `json:"last_synced_at"`
}

// SourceFreshness returns the newest last_synced_at among an org's sources
// of a provider kind (nil-safe).
func SourceFreshness(ctx context.Context, pool *pgxpool.Pool, orgID string, providers ...string) *Freshness {
	var ts *time.Time
	err := pool.QueryRow(ctx, `
		SELECT max(last_synced_at) FROM data_sources
		WHERE organisation_id = $1 AND provider = ANY($2)`,
		orgID, providers).Scan(&ts)
	if err != nil {
		return &Freshness{}
	}
	return &Freshness{LastSyncedAt: ts}
}

func NewMeta(p Params, metricKeys []string) Meta {
	m := Meta{
		Range: p.Range, Granularity: p.Granularity,
		GeneratedAt: time.Now().UTC(), Metrics: metricKeys,
	}
	if p.Compare {
		prev := p.PreviousRange()
		m.Previous = &prev
	}
	return m
}
