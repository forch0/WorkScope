// Package integrations implements the /api/v1/integrations surface:
// data source CRUD, CSV upload, manual sync trigger, run history and
// connector health (spec §10.5).
package integrations

import (
	"bytes"
	"context"
	"crypto/cipher"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"workscope/internal/connectors"
	"workscope/internal/connectors/csvsync"
	"workscope/internal/connectors/github"
	"workscope/internal/connectors/gitlab"
	"workscope/internal/connectors/jira"
	"workscope/internal/credentials"
	"workscope/internal/datasources"
	"workscope/services/api/internal/platform/httpx"
	"workscope/services/api/internal/users"
)

type Auditor interface {
	Record(ctx context.Context, orgID, actorID, action, resourceType, resourceID string, metadata map[string]any) error
}

type Handler struct {
	store     *datasources.Store
	aead      cipher.AEAD
	uploadDir string
	audit     Auditor
	log       *slog.Logger
}

func NewHandler(store *datasources.Store, aead cipher.AEAD, uploadDir string, audit Auditor, log *slog.Logger) *Handler {
	return &Handler{store: store, aead: aead, uploadDir: uploadDir, audit: audit, log: log}
}

var providers = map[string]bool{
	"github": true, "gitlab": true, "jira": true, "csv": true,
	// google_calendar is an accepted schema value but has no connector yet (D-024).
}

type createRequest struct {
	Provider            string          `json:"provider"`
	Name                string          `json:"name"`
	Configuration       json.RawMessage `json:"configuration"`
	Credentials         json.RawMessage `json:"credentials"`
	SyncIntervalMinutes *int            `json:"sync_interval_minutes"`
}

// Create registers a data source, encrypting credentials before they touch
// the DB (§12.4) and optionally live-validating the connector config.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "request body must be JSON")
		return
	}
	if !providers[req.Provider] {
		httpx.Error(w, http.StatusBadRequest, "validation_failed",
			"provider must be one of: github, gitlab, jira, csv")
		return
	}
	if req.Name == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "name is required")
		return
	}
	if req.Configuration == nil {
		req.Configuration = json.RawMessage(`{}`)
	}
	interval := 15
	if req.SyncIntervalMinutes != nil {
		if *req.SyncIntervalMinutes < 1 || *req.SyncIntervalMinutes > 24*60 {
			httpx.Error(w, http.StatusBadRequest, "validation_failed",
				"sync_interval_minutes must be between 1 and 1440")
			return
		}
		interval = *req.SyncIntervalMinutes
	}
	// Fail fast on connector-level config errors before persisting.
	if err := h.buildConnector(req.Provider, req.Configuration, req.Credentials); err != nil {
		var badCfg *connectors.ErrInvalidConfig
		if errors.As(err, &badCfg) {
			httpx.Error(w, http.StatusBadRequest, "validation_failed", err.Error())
			return
		}
	}
	credEnc, err := credentials.Encrypt(h.aead, req.Credentials)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not secure credentials")
		return
	}
	u, _ := users.FromContext(r.Context())
	ds, err := h.store.CreateSource(r.Context(), u.OrganisationID, req.Provider, req.Name,
		req.Configuration, credEnc, interval)
	if err != nil {
		httpx.Error(w, http.StatusConflict, "conflict", "a source with this name already exists")
		return
	}
	_ = h.store.EnqueueJob(r.Context(), ds.ID)
	h.auditRecord(r, u, "integration.created", ds.ID, map[string]any{"provider": ds.Provider})
	httpx.JSON(w, http.StatusCreated, ds)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	list, err := h.store.ListSources(r.Context(), u.OrganisationID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not list integrations")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": list})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	ds, err := h.store.GetSource(r.Context(), u.OrganisationID, r.PathValue("id"))
	if errors.Is(err, datasources.ErrSourceNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "integration not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not load integration")
		return
	}
	httpx.JSON(w, http.StatusOK, ds)
}

type updateRequest struct {
	Name                *string         `json:"name"`
	Configuration       json.RawMessage `json:"configuration"`
	Credentials         json.RawMessage `json:"credentials"`
	Status              *string         `json:"status"`
	SyncIntervalMinutes *int            `json:"sync_interval_minutes"`
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var req updateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "request body must be JSON")
		return
	}
	if req.Status != nil && *req.Status != "active" && *req.Status != "disabled" {
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "status must be active or disabled")
		return
	}
	var credEnc []byte
	if len(req.Credentials) > 0 {
		var err error
		credEnc, err = credentials.Encrypt(h.aead, req.Credentials)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not secure credentials")
			return
		}
	}
	u, _ := users.FromContext(r.Context())
	ds, err := h.store.UpdateSource(r.Context(), u.OrganisationID, r.PathValue("id"),
		req.Name, req.Configuration, credEnc, req.Status, req.SyncIntervalMinutes)
	if errors.Is(err, datasources.ErrSourceNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "integration not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not update integration")
		return
	}
	h.auditRecord(r, u, "integration.updated", ds.ID, nil)
	httpx.JSON(w, http.StatusOK, ds)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	err := h.store.DeleteSource(r.Context(), u.OrganisationID, r.PathValue("id"))
	if errors.Is(err, datasources.ErrSourceNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "integration not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not delete integration")
		return
	}
	h.auditRecord(r, u, "integration.deleted", r.PathValue("id"), nil)
	w.WriteHeader(http.StatusNoContent)
}

// TriggerSync enqueues a manual sync job (§10.4: manual trigger support).
func (h *Handler) TriggerSync(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	ds, err := h.store.GetSource(r.Context(), u.OrganisationID, r.PathValue("id"))
	if errors.Is(err, datasources.ErrSourceNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "integration not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not load integration")
		return
	}
	if ds.Status != "active" {
		httpx.Error(w, http.StatusConflict, "conflict", "integration is not active")
		return
	}
	if err := h.store.EnqueueJob(r.Context(), ds.ID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not enqueue sync")
		return
	}
	h.auditRecord(r, u, "integration.sync_triggered", ds.ID, nil)
	httpx.JSON(w, http.StatusAccepted, map[string]string{"status": "queued"})
}

func (h *Handler) SyncRuns(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	ds, err := h.store.GetSource(r.Context(), u.OrganisationID, r.PathValue("id"))
	if errors.Is(err, datasources.ErrSourceNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "integration not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not load integration")
		return
	}
	runs, err := h.store.ListRuns(r.Context(), ds.ID, 50)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not list sync runs")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": runs})
}

// Health performs a live connector health check plus last-run state (§8.4).
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	ds, err := h.store.GetSource(r.Context(), u.OrganisationID, r.PathValue("id"))
	if errors.Is(err, datasources.ErrSourceNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "integration not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not load integration")
		return
	}
	out := map[string]any{
		"status":         ds.Status,
		"last_synced_at": ds.LastSyncedAt,
	}
	if conn, err := h.buildFromSource(ds); err != nil {
		out["reachable"] = false
		out["detail"] = err.Error()
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		if err := conn.HealthCheck(ctx); err != nil {
			out["reachable"] = false
			out["detail"] = err.Error()
		} else {
			out["reachable"] = true
		}
	}
	httpx.JSON(w, http.StatusOK, out)
}

// UploadCSV stores an uploaded file and returns the server-side path to use
// as configuration.path when creating a csv source. The upload directory is
// shared with the ingestion worker via a compose volume.
func (h *Handler) UploadCSV(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "multipart form required")
		return
	}
	profile := r.FormValue("profile")
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "file field is required")
		return
	}
	defer func() { _ = file.Close() }()

	// Validate headers before persisting the file.
	data, err := io.ReadAll(io.LimitReader(file, 64<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_body", "could not read upload")
		return
	}
	cr := csv.NewReader(bytes.NewReader(data))
	headers, err := cr.Read()
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "file is not readable CSV")
		return
	}
	if profile == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "profile field is required")
		return
	}
	if err := csvsync.CheckHeaders(headers, profile); err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_failed", err.Error())
		return
	}

	if err := os.MkdirAll(h.uploadDir, 0o750); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "upload storage unavailable")
		return
	}
	name := newFileID() + ".csv"
	path := filepath.Join(h.uploadDir, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not store upload")
		return
	}
	u, _ := users.FromContext(r.Context())
	h.auditRecord(r, u, "integration.csv_uploaded", "", map[string]any{
		"filename": header.Filename, "profile": profile, "bytes": len(data),
	})
	httpx.JSON(w, http.StatusOK, map[string]string{"path": path, "profile": profile})
}

// buildConnector validates settings/credentials by constructing the real
// connector — catches config errors before a bad source is persisted.
func (h *Handler) buildConnector(provider string, cfgJSON, credsJSON json.RawMessage) error {
	cfg := connectors.Config{Provider: provider, Settings: cfgJSON, Credentials: credsJSON}
	_, err := buildProvider(cfg)
	return err
}

func (h *Handler) buildFromSource(ds datasources.DataSource) (connectors.Connector, error) {
	creds, err := credentials.Decrypt(h.aead, ds.CredentialsEnc)
	if err != nil {
		return nil, err
	}
	cfg := connectors.Config{
		Provider:       ds.Provider,
		DataSourceID:   ds.ID,
		OrganisationID: ds.OrganisationID,
		Settings:       ds.Configuration,
		Credentials:    creds,
	}
	return buildProvider(cfg)
}

func buildProvider(cfg connectors.Config) (connectors.Connector, error) {
	switch cfg.Provider {
	case "csv":
		return csvsync.New(cfg)
	case "github":
		return github.New(cfg, "", nil)
	case "gitlab":
		return gitlab.New(cfg, "", nil)
	case "jira":
		return jira.New(cfg, "", nil)
	default:
		return nil, fmt.Errorf("unsupported provider %q", cfg.Provider)
	}
}

func newFileID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func (h *Handler) auditRecord(r *http.Request, u users.User, action, resourceID string, md map[string]any) {
	if h.audit != nil {
		_ = h.audit.Record(r.Context(), u.OrganisationID, u.ID, action, "data_source", resourceID, md)
	}
}
