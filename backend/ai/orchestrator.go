// Package ai implements the intelligence orchestration loop (spec §7.3):
// authenticate → resolve permitted domains → select tools → validate args →
// execute via analytics services → compose an evidence-backed answer.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"workscope/ai/tools"
	"workscope/internal/analytics"
	"workscope/internal/observability"
)

// Evidence is one source of truth behind the answer — which tool ran, which
// metric keys it covered, the reporting period, and where to drill in.
type Evidence struct {
	Tool            string          `json:"tool"`
	MetricKeys      []string        `json:"metric_keys"`
	ReportingPeriod analytics.Range `json:"reporting_period"`
	Source          string          `json:"source"` // always "analytics_services" — never raw SQL
	DashboardLink   string          `json:"dashboard_link,omitempty"`
}

// Invocation records one tool call for response transparency + audit
// telemetry (§15.3: tool, duration, failure — no prompt content).
type Invocation struct {
	Tool       string `json:"tool"`
	DurationMs int64  `json:"duration_ms"`
	Status     string `json:"status"` // ok | denied | invalid_args | unavailable | error
	Error      string `json:"error,omitempty"`
}

// Answer is the structured response (§7.3 step 10 / plan schema):
// {answer, figures[], evidence[], interpretation, dashboard_links[]}.
type Answer struct {
	ConversationID string         `json:"conversation_id"`
	Answer         string         `json:"answer"`
	Figures        []tools.Figure `json:"figures"`
	Evidence       []Evidence     `json:"evidence"`
	Interpretation string         `json:"interpretation,omitempty"`
	DashboardLinks []string       `json:"dashboard_links"`
	Refused        bool           `json:"refused"`
	RefusalReason  string         `json:"refusal_reason,omitempty"`
	Invocations    []Invocation   `json:"-"` // audit/telemetry only, not serialized
}

const (
	maxQuestionLen = 2000
	maxToolCalls   = 4
)

var ErrEmptyQuestion = errors.New("question is required")

// Invoker is the tool-surface the orchestrator needs — *tools.Registry
// implements it; tests substitute a fake.
type Invoker interface {
	Invoke(ctx context.Context, tc tools.Context, name string, args map[string]any) (tools.Result, error)
	Specs() []tools.Tool
}

// Orchestrator wires provider + tool registry + persistence.
type Orchestrator struct {
	provider Provider
	registry Invoker
	store    *Store
}

func NewOrchestrator(p Provider, r Invoker, s *Store) *Orchestrator {
	return &Orchestrator{provider: p, registry: r, store: s}
}

// Query runs the §7.3 workflow for one question. Tool permissions are
// enforced inside the registry — the model's tool selection is never
// trusted (§12.6).
func (o *Orchestrator) Query(ctx context.Context, tc tools.Context, question, conversationID string) (*Answer, error) {
	start := time.Now()
	ans := &Answer{DashboardLinks: []string{}, Figures: []tools.Figure{}, Evidence: []Evidence{}}
	defer func() {
		// §15.3: volume + latency + refusal telemetry — never prompt content.
		observability.IntelligenceQueries.WithLabelValues(strconv.FormatBool(ans.Refused)).Inc()
		observability.IntelligenceQueryDuration.Observe(time.Since(start).Seconds())
	}()

	q := strings.TrimSpace(question)
	if q == "" || len(q) > maxQuestionLen {
		return nil, ErrEmptyQuestion
	}

	permitted := tools.PermittedDomains(tc.Roles)
	specs := o.specsFor(permitted)

	msgs := []Message{{Role: "user", Content: q}}
	resp, err := o.provider.Complete(ctx, Request{System: SystemPrompt, Messages: msgs, Tools: specs})
	if err != nil {
		return nil, fmt.Errorf("provider: %w", err)
	}

	if resp.Refusal != "" {
		ans.Refused = true
		ans.RefusalReason = resp.Refusal
		ans.Answer = resp.Refusal
		return ans, nil
	}

	calls := resp.ToolCalls
	if len(calls) > maxToolCalls {
		calls = calls[:maxToolCalls]
	}

	toolMsg := Message{Role: "tool"}
	for _, c := range calls {
		start := time.Now()
		res, ierr := o.registry.Invoke(ctx, tc, c.Name, c.Args)
		inv := Invocation{Tool: c.Name, DurationMs: time.Since(start).Milliseconds()}
		observability.IntelligenceToolDuration.WithLabelValues(c.Name).Observe(time.Since(start).Seconds())
		if ierr != nil {
			inv.Status, inv.Error = statusFor(ierr), ierr.Error()
			observability.IntelligenceToolFailures.WithLabelValues(c.Name, inv.Status).Inc()
			toolMsg.ToolResults = append(toolMsg.ToolResults, ToolResult{CallID: c.ID, Tool: c.Name, Error: inv.Error})
		} else {
			inv.Status = "ok"
			toolMsg.ToolResults = append(toolMsg.ToolResults, ToolResult{
				CallID: c.ID, Tool: c.Name,
				Result: toJSONValue(map[string]any{
					"data": res.Data, "figures": res.Figures,
					"metric_keys": res.MetricKeys, "reporting_period": res.ReportingPeriod,
				}),
			})
			ans.Figures = append(ans.Figures, res.Figures...)
			ans.Evidence = append(ans.Evidence, Evidence{
				Tool: c.Name, MetricKeys: res.MetricKeys,
				ReportingPeriod: res.ReportingPeriod, Source: "analytics_services",
				DashboardLink: res.DashboardLink,
			})
			if res.DashboardLink != "" && !contains(ans.DashboardLinks, res.DashboardLink) {
				ans.DashboardLinks = append(ans.DashboardLinks, res.DashboardLink)
			}
		}
		ans.Invocations = append(ans.Invocations, inv)
	}
	msgs = append(msgs, toolMsg)

	// If every invocation failed on permission grounds, the honest answer is
	// a refusal — not "no data" (§12.6 enforcement is visible). Transient
	// errors don't count — those get narrated as unavailable data instead.
	if len(ans.Invocations) > 0 {
		allowed, denied := false, false
		for _, inv := range ans.Invocations {
			if inv.Status == "ok" || inv.Status == "error" || inv.Status == "unavailable" {
				allowed = true
			}
			if inv.Status == "denied" || inv.Status == "unregistered" {
				denied = true
			}
		}
		if denied && !allowed {
			ans.Refused = true
			ans.RefusalReason = "Your role doesn't have access to the metrics needed " +
				"to answer that question."
			ans.Answer = ans.RefusalReason
			return ans, nil
		}
	}

	// Second pass: narrate from the tool results. On provider failure we
	// still return the structured evidence — "analytics unavailable"
	// degrades the prose, not the figures.
	final, err := o.provider.Complete(ctx, Request{System: SystemPrompt, Messages: msgs, Tools: specs})
	if err != nil {
		ans.Answer = "Analytics summarisation is temporarily unavailable; the figures above are still accurate."
	} else {
		ans.Answer = firstNonEmpty(final.Text, resp.Text)
		ans.Interpretation = final.Interpretation
		if final.Refusal != "" {
			ans.Refused = true
			ans.RefusalReason = final.Refusal
		}
	}
	return ans, nil
}

// specsFor exposes only the tools the caller's roles permit — §7.3 step 5
// happens before the provider sees the catalogue.
func (o *Orchestrator) specsFor(permitted map[string]bool) []Tool {
	out := []Tool{}
	for _, st := range o.registry.Specs() {
		if permitted[st.Domain] {
			out = append(out, Tool{Name: st.Name, Description: st.Description, Schema: st.Schema})
		}
	}
	return out
}

func statusFor(err error) string {
	switch {
	case errors.Is(err, tools.ErrDomainDenied):
		return "denied"
	case errors.Is(err, tools.ErrBadArgs):
		return "invalid_args"
	case errors.Is(err, tools.ErrUnavailable):
		return "unavailable"
	case errors.Is(err, tools.ErrUnknownTool):
		return "unregistered"
	default:
		return "error"
	}
}

// toJSONValue normalises a result to plain JSON types — what a real provider
// would receive over the wire, and what narrate() reads back.
func toJSONValue(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
