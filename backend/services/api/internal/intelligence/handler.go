// Package intelligence serves the AI analyst routes (spec §10.5):
// POST /intelligence/query plus conversation history endpoints.
package intelligence

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"workscope/ai"
	"workscope/ai/tools"
	"workscope/services/api/internal/auth"
	"workscope/services/api/internal/platform/httpx"
	"workscope/services/api/internal/users"
)

type Handler struct {
	orch          *ai.Orchestrator
	store         *ai.Store
	auditor       *auth.PGAuditor
	retentionDays int
	log           *slog.Logger
}

func NewHandler(o *ai.Orchestrator, s *ai.Store, auditor *auth.PGAuditor, retentionDays int, log *slog.Logger) *Handler {
	return &Handler{orch: o, store: s, auditor: auditor, retentionDays: retentionDays, log: log}
}

type queryRequest struct {
	Question       string `json:"question"`
	ConversationID string `json:"conversation_id,omitempty"`
}

// Query serves POST /api/v1/intelligence/query.
func (h *Handler) Query(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	var req queryRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_failed", "invalid request body")
		return
	}
	tc := tools.Context{OrganisationID: u.OrganisationID, UserID: u.ID, Roles: u.Roles}

	// Retention is applied at write time — expired threads disappear even
	// without a background sweeper.
	if n, err := h.store.ApplyRetention(r.Context(), h.retentionDays); err == nil && n > 0 {
		h.log.Info("intelligence retention sweep", "conversations_deleted", n)
	}

	convID := req.ConversationID
	if convID != "" && !h.store.ConversationBelongs(r.Context(), u.OrganisationID, u.ID, convID) {
		httpx.Error(w, http.StatusNotFound, "not_found", "conversation not found")
		return
	}
	if convID == "" {
		var err error
		if convID, err = h.store.CreateConversation(r.Context(), u.OrganisationID, u.ID, req.Question); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not create conversation")
			return
		}
	}

	ans, err := h.orch.Query(r.Context(), tc, req.Question, convID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ai.ErrEmptyQuestion) {
			status = http.StatusBadRequest
		}
		httpx.Error(w, status, "query_failed", "could not answer question")
		return
	}
	ans.ConversationID = convID

	// Persist both turns (jsonb keeps the structured answer verbatim).
	_ = h.store.AddMessage(r.Context(), convID, "user", map[string]any{"text": req.Question})
	_ = h.store.AddMessage(r.Context(), convID, "assistant", ans)

	// §15.3: log tool names/duration/failure — never the prompt content.
	toolNames := make([]string, 0, len(ans.Invocations))
	for _, inv := range ans.Invocations {
		toolNames = append(toolNames, inv.Tool+":"+inv.Status)
	}
	_ = h.auditor.Record(r.Context(), u.OrganisationID, u.ID,
		"intelligence.query", "conversation", convID, map[string]any{
			"tools": toolNames, "refused": ans.Refused,
		})
	h.log.Info("intelligence query", "conversation", convID,
		"tools", toolNames, "refused", ans.Refused)

	httpx.JSON(w, http.StatusOK, map[string]any{"data": ans})
}

// Conversations serves GET /api/v1/intelligence/conversations.
func (h *Handler) Conversations(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	convs, err := h.store.ListConversations(r.Context(), u.OrganisationID, u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "could not list conversations")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": convs})
}

// Conversation serves GET /api/v1/intelligence/conversations/{id}.
func (h *Handler) Conversation(w http.ResponseWriter, r *http.Request) {
	u, _ := users.FromContext(r.Context())
	conv, msgs, err := h.store.GetConversation(r.Context(), u.OrganisationID, u.ID, r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "conversation not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"conversation": conv, "messages": msgs,
	}})
}
