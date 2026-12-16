// Package admin serves administrator-only operational surfaces:
// the data-quality report and the identity-resolution review queue
// (spec §5.2 — uncertain matches must be reviewed, not auto-merged).
package admin

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/services/api/internal/platform/httpx"
	"workscope/services/api/internal/users"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }

// --- data quality ------------------------------------------------------------

type dqRow struct {
	ID           int64      `json:"id"`
	DataSourceID *string    `json:"data_source_id"`
	SourceName   *string    `json:"source_name"`
	EntityType   *string    `json:"entity_type"`
	ExternalID   *string    `json:"external_id"`
	IssueType    string     `json:"issue_type"`
	Detail       string     `json:"detail"`
	DetectedAt   time.Time  `json:"detected_at"`
	ResolvedAt   *time.Time `json:"resolved_at"`
}

// DataQuality serves GET /api/v1/admin/data-quality
// (?issue_type=&unresolved=&page=&page_size=).
func (h *Handler) DataQuality(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	q := r.URL.Query()

	where := `q.organisation_id = $1`
	args := []any{u.OrganisationID}
	if v := q.Get("issue_type"); v != "" {
		args = append(args, v)
		where += ` AND q.issue_type = $` + itoa(len(args))
	}
	if q.Get("unresolved") == "true" {
		where += ` AND q.resolved_at IS NULL`
	}
	page, size := pageParams(r)

	var total int64
	if err := h.pool.QueryRow(r.Context(),
		`SELECT count(*) FROM data_quality_issues q WHERE `+where, args...).Scan(&total); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	listArgs := append(args, size, (page-1)*size)
	rows, err := h.pool.Query(r.Context(), `
		SELECT q.id, q.data_source_id, ds.name, q.entity_type, q.external_id,
		       q.issue_type, q.detail, q.detected_at, q.resolved_at
		FROM data_quality_issues q LEFT JOIN data_sources ds ON ds.id = q.data_source_id
		WHERE `+where+` ORDER BY q.detected_at DESC
		LIMIT $`+itoa(len(args)+1)+` OFFSET $`+itoa(len(args)+2), listArgs...)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dqRow, error) {
		var it dqRow
		err := row.Scan(&it.ID, &it.DataSourceID, &it.SourceName, &it.EntityType,
			&it.ExternalID, &it.IssueType, &it.Detail, &it.DetectedAt, &it.ResolvedAt)
		return it, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data": items,
		"meta": map[string]any{"page": page, "page_size": size, "total": total},
	})
}

// ResolveDQ marks a finding resolved: POST /admin/data-quality/{id}/resolve.
func (h *Handler) ResolveDQ(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	tag, err := h.pool.Exec(r.Context(), `
		UPDATE data_quality_issues SET resolved_at = now()
		WHERE organisation_id = $1 AND id = $2 AND resolved_at IS NULL`,
		u.OrganisationID, r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "update failed")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "finding not found or already resolved")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- identity review queue ---------------------------------------------------

type identityRow struct {
	ID             string    `json:"id"`
	MemberID       *string   `json:"member_id"`
	MemberName     *string   `json:"member_name"`
	Provider       string    `json:"provider"`
	ExternalID     string    `json:"external_id"`
	Confidence     float64   `json:"confidence"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

// IdentityCandidates serves GET /api/v1/admin/identity-candidates
// (?status=suggested|unmapped|verified|rejected — defaults to needing review).
func (h *Handler) IdentityCandidates(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	status := r.URL.Query().Get("status")
	where := `i.organisation_id = $1`
	args := []any{u.OrganisationID}
	if status != "" {
		args = append(args, status)
		where += ` AND i.status = $2`
	} else {
		where += ` AND i.status IN ('unmapped','suggested')` // review queue view
	}
	page, size := pageParams(r)

	var total int64
	if err := h.pool.QueryRow(r.Context(),
		`SELECT count(*) FROM member_identities i WHERE `+where, args...).Scan(&total); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	listArgs := append(args, size, (page-1)*size)
	rows, err := h.pool.Query(r.Context(), `
		SELECT i.id, i.member_id, m.display_name, i.provider, i.external_id,
		       i.confidence, i.status, i.created_at
		FROM member_identities i LEFT JOIN members m ON m.id = i.member_id
		WHERE `+where+` ORDER BY i.status DESC, i.confidence DESC, i.created_at DESC
		LIMIT $`+itoa(len(args)+1)+` OFFSET $`+itoa(len(args)+2), listArgs...)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (identityRow, error) {
		var it identityRow
		err := row.Scan(&it.ID, &it.MemberID, &it.MemberName, &it.Provider,
			&it.ExternalID, &it.Confidence, &it.Status, &it.CreatedAt)
		return it, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data": items,
		"meta": map[string]any{"page": page, "page_size": size, "total": total},
	})
}

type resolveIdentityReq struct {
	Action   string  `json:"action"` // approve | reject
	MemberID *string `json:"member_id"`
}

// ResolveIdentity handles POST /api/v1/admin/identity-candidates/{id}.
// approve attaches the identity to member_id (required unless a suggested
// candidate already points at one) and marks it verified; reject marks it
// rejected so syncs stop suggesting it.
func (h *Handler) ResolveIdentity(w http.ResponseWriter, r *http.Request) {
	var req resolveIdentityReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "request body must be JSON")
		return
	}
	if req.Action != "approve" && req.Action != "reject" {
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "action must be approve or reject")
		return
	}
	u, _ := users.FromContext(r.Context())
	id := r.PathValue("id")

	if req.Action == "reject" {
		tag, err := h.pool.Exec(r.Context(), `
			UPDATE member_identities SET status = 'rejected', updated_at = now()
			WHERE organisation_id = $1 AND id = $2 AND status IN ('unmapped','suggested')`,
			u.OrganisationID, id)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "update failed")
			return
		}
		if tag.RowsAffected() == 0 {
			httpx.Error(w, http.StatusNotFound, "not_found", "identity not found or already decided")
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// approve: resolve member_id from request or existing suggestion.
	memberID := req.MemberID
	if memberID == nil {
		var existing *string
		err := h.pool.QueryRow(r.Context(),
			`SELECT member_id FROM member_identities WHERE organisation_id = $1 AND id = $2`,
			u.OrganisationID, id).Scan(&existing)
		if err != nil || existing == nil {
			httpx.Error(w, http.StatusBadRequest, "validation_failed",
				"member_id is required — no suggested member on this identity")
			return
		}
		memberID = existing
	}
	var memberOrg string
	err := h.pool.QueryRow(r.Context(),
		`SELECT organisation_id FROM members WHERE id = $1`, *memberID).Scan(&memberOrg)
	if err != nil || memberOrg != u.OrganisationID {
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "member_id not in organisation")
		return
	}
	tag, err := h.pool.Exec(r.Context(), `
		UPDATE member_identities
		SET status = 'verified', member_id = $3, confidence = 1.0, updated_at = now()
		WHERE organisation_id = $1 AND id = $2 AND status IN ('unmapped','suggested')`,
		u.OrganisationID, id, *memberID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "update failed")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "identity not found or already decided")
		return
	}
	// close the matching unmapped_identity finding if one exists
	var extID string
	if err := h.pool.QueryRow(r.Context(),
		`SELECT external_id FROM member_identities WHERE id = $1`, id).Scan(&extID); err == nil {
		_, _ = h.pool.Exec(r.Context(), `
			UPDATE data_quality_issues SET resolved_at = now()
			WHERE organisation_id = $1 AND entity_type = 'identity'
			  AND external_id = $2 AND issue_type = 'unmapped_identity'
			  AND resolved_at IS NULL`, u.OrganisationID, extID)
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- audit log ---------------------------------------------------------------

type auditRow struct {
	ID           int64           `json:"id"`
	ActorEmail   *string         `json:"actor_email"`
	Action       string          `json:"action"`
	ResourceType *string         `json:"resource_type"`
	ResourceID   *string         `json:"resource_id"`
	Metadata     json.RawMessage `json:"metadata"`
	CreatedAt    time.Time       `json:"created_at"`
}

// AuditLogs serves GET /api/v1/admin/audit-logs (?action=&page=&page_size=).
func (h *Handler) AuditLogs(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	q := r.URL.Query()
	where := `a.organisation_id = $1`
	args := []any{u.OrganisationID}
	if v := q.Get("action"); v != "" {
		args = append(args, v)
		where += ` AND a.action = $` + itoa(len(args))
	}
	if v := q.Get("actor"); v != "" {
		args = append(args, v)
		where += ` AND EXISTS (SELECT 1 FROM users ua WHERE ua.id = a.actor_id AND ua.email = $` + itoa(len(args)) + `)`
	}
	page, size := pageParams(r)

	var total int64
	if err := h.pool.QueryRow(r.Context(),
		`SELECT count(*) FROM audit_logs a WHERE `+where, args...).Scan(&total); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	listArgs := append(args, size, (page-1)*size)
	rows, err := h.pool.Query(r.Context(), `
		SELECT a.id, u2.email, a.action, a.resource_type, a.resource_id,
		       a.metadata, a.created_at
		FROM audit_logs a LEFT JOIN users u2 ON u2.id = a.actor_id
		WHERE `+where+` ORDER BY a.id DESC
		LIMIT $`+itoa(len(args)+1)+` OFFSET $`+itoa(len(args)+2), listArgs...)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (auditRow, error) {
		var it auditRow
		err := row.Scan(&it.ID, &it.ActorEmail, &it.Action, &it.ResourceType,
			&it.ResourceID, &it.Metadata, &it.CreatedAt)
		return it, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data": items,
		"meta": map[string]any{"page": page, "page_size": size, "total": total},
	})
}

// --- org structure -----------------------------------------------------------

type orgDepartment struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Teams  []orgTeam  `json:"teams"`
	Member int64      `json:"member_count"`
}

type orgTeam struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Organisation serves GET /api/v1/admin/organisation — departments with
// their teams and member counts (admin view of the org structure).
func (h *Handler) Organisation(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	ctx := r.Context()

	rows, err := h.pool.Query(ctx, `
		SELECT d.id, d.name,
			(SELECT count(*) FROM members m
			   JOIN teams t ON t.id = m.team_id
			 WHERE t.department_id = d.id)
		FROM departments d
		WHERE d.organisation_id = $1 ORDER BY d.name`, u.OrganisationID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	depts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (orgDepartment, error) {
		var d orgDepartment
		err := row.Scan(&d.ID, &d.Name, &d.Member)
		d.Teams = []orgTeam{}
		return d, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}

	idx := make(map[string]int, len(depts))
	for i := range depts {
		idx[depts[i].ID] = i
	}
	rows, err = h.pool.Query(ctx, `
		SELECT id, department_id, name FROM teams
		WHERE organisation_id = $1 AND department_id IS NOT NULL
		ORDER BY name`, u.OrganisationID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var t orgTeam
		var deptID string
		if err := rows.Scan(&t.ID, &deptID, &t.Name); err != nil {
			break
		}
		if i, ok := idx[deptID]; ok {
			depts[i].Teams = append(depts[i].Teams, t)
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": depts})
}

// --- helpers -----------------------------------------------------------------

func pageParams(r *http.Request) (page, size int) {
	page, size = 1, 50
	if v, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && v > 0 {
		page = v
	}
	if v, err := strconv.Atoi(r.URL.Query().Get("page_size")); err == nil && v > 0 && v <= 200 {
		size = v
	}
	return
}

func itoa(n int) string { return strconv.Itoa(n) }
