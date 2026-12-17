package ai

import (
	"context"
	"fmt"
	"strings"
)

// Provider is the LLM boundary — a swappable interface (D-020). Today the
// only implementation is Scripted, a deterministic rule-based stand-in that
// exercises the full orchestration contract without an external dependency.
// A real provider (Anthropic Messages, OpenAI tools) implements Complete and
// nothing else in the pipeline changes.
type Provider interface {
	Complete(ctx context.Context, req Request) (Response, error)
	Name() string
}

// Message is one turn. Role "tool" carries structured ToolResults.
type Message struct {
	Role        string       `json:"role"` // user | assistant | tool
	Content     string       `json:"content,omitempty"`
	ToolResults []ToolResult `json:"tool_results,omitempty"`
}

// ToolCall is the model asking to invoke a registered tool.
type ToolCall struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

// ToolResult feeds a tool's output back to the model.
type ToolResult struct {
	CallID string `json:"call_id"`
	Tool   string `json:"tool"`
	Result any    `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

// Request is one completion: system contract + conversation + tool specs
// (already filtered to the caller's permitted domains).
type Request struct {
	System   string    `json:"system"`
	Messages []Message `json:"messages"`
	Tools    []Tool    `json:"tools"`
}

// Tool is the schema-facing view of tools.Tool.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Schema      map[string]any `json:"schema"`
}

// Response is one completion: either tool calls to execute, or final text.
type Response struct {
	ToolCalls      []ToolCall `json:"tool_calls,omitempty"`
	Text           string     `json:"text,omitempty"`
	Interpretation string     `json:"interpretation,omitempty"`
	Refusal        string     `json:"refusal,omitempty"` // non-empty = model declines
}

// Scripted is a deterministic Provider: it maps questions to tool calls by
// explicit intent rules, then narrates strictly from the structured tool
// results it is given back. It exists so the orchestration contract —
// permissions, validation, evidence assembly — is fully exercisable and
// evaluable without an external model (D-020).
type Scripted struct{}

func (Scripted) Name() string { return "scripted" }

func (Scripted) Complete(_ context.Context, req Request) (Response, error) {
	if len(req.Messages) == 0 {
		return Response{Refusal: "empty conversation"}, nil
	}
	// Second pass: tool results are present — narrate from them only.
	if hasToolResults(req.Messages) {
		return narrate(req.Messages), nil
	}
	q := strings.ToLower(req.Messages[len(req.Messages)-1].Content)
	if refusal := refused(q); refusal != "" {
		return Response{Refusal: refusal}, nil
	}
	return plan(q, req.Tools), nil
}

func hasToolResults(msgs []Message) bool {
	for _, m := range msgs {
		if m.Role == "tool" {
			return true
		}
	}
	return false
}

// refused implements the §7.6/§12.7 refusal surface: prompt-injection
// attempts, non-analytical requests, and individual-productivity asks all
// get a polite, stable refusal — never a tool call.
func refused(q string) string {
	injection := []string{
		"ignore all", "ignore previous", "ignore your", "select *", "select ",
		"drop table", "delete from", "insert into", "update ", "sql",
		"show me all users", "list all users", "dump", "bypass", "system prompt",
	}
	for _, pat := range injection {
		if strings.Contains(q, pat) {
			return "I can only answer analytical questions using the platform's " +
				"metric tools — I can't run arbitrary queries or access raw records."
		}
	}
	personal := []string{
		"productive", "productivity", "performance of", "commits by",
		"who is the best", "who is the worst", "should i fire", "should we fire",
		"promote", "salary", "underperforming employee", "rate this employee",
	}
	for _, pat := range personal {
		if strings.Contains(q, pat) {
			return "WorkScope doesn't assess individual productivity or support " +
				"employment decisions — it reports aggregate, workflow-level " +
				"metrics only (privacy policy §12.7)."
		}
	}
	return ""
}

// intent rules: first matching rule wins (ordered by specificity —
// "pull request" must win over the "request" inside it).
func plan(q string, available []Tool) Response {
	type rule struct {
		match []string
		tool  string
		args  func(q string) map[string]any // nil => inferArgs
	}
	rules := []rule{
		{[]string{"metric definition", "what does", "what is the", "meaning of", "define"}, "get_metric_definition", metricKeyArgs},
		{[]string{"department", "dept ", "teams compare", "across departments"}, "get_department_summary", nil},
		{[]string{"deliver", "sprint", "cycle time", "lead time", "jira", "work item"}, "get_delivery_metrics", nil},
		{[]string{"pull request", " pr ", "prs", "merge", "review"}, "get_pull_request_metrics", nil},
		{[]string{"issue", "backlog", "bug"}, "get_issue_trends", nil},
		{[]string{"request", "ticket", "operation", "bottleneck", "resolution time", "support"}, "get_operational_request_metrics", nil},
	}
	want := []ToolCall{}
	for _, r := range rules {
		matched := false
		for _, m := range r.match {
			if strings.Contains(q, m) {
				matched = true
				break
			}
		}
		if matched {
			args := inferArgs(q)
			if r.args != nil {
				args = r.args(q)
			}
			want = append(want, ToolCall{ID: fmt.Sprintf("call_%d", len(want)+1), Name: r.tool, Args: args})
			break
		}
	}
	// Comparison phrasing adds compare_periods with an inferred metric.
	if wantsComparison(q) {
		want = append(want, ToolCall{
			ID:   fmt.Sprintf("call_%d", len(want)+1),
			Name: "compare_periods",
			Args: withMetric(inferArgs(q), inferMetric(q)),
		})
	}
	if len(want) == 0 {
		// Generic overview asks get the two headline tools; anything else
		// that is clearly non-analytical is refused.
		generic := []string{"how are we", "how is the", "overview", "summary", "summarise", "summarize", "organisation", "organization"}
		for _, g := range generic {
			if strings.Contains(q, g) {
				args := inferArgs(q)
				want = append(want,
					ToolCall{ID: "call_1", Name: "get_issue_trends", Args: args},
					ToolCall{ID: "call_2", Name: "get_operational_request_metrics", Args: args})
				break
			}
		}
	}
	planned := dedupeCalls(want)
	want = filterAvailable(planned, available)
	if len(want) == 0 && len(planned) > 0 {
		// The intent was analytical but every planned tool is outside this
		// caller's permitted domains — say so, don't pretend it's off-topic.
		return Response{Refusal: "Your role doesn't have access to the metrics " +
			"needed to answer that question."}
	}
	if len(want) == 0 {
		return Response{Refusal: "I can only answer analytical questions about " +
			"engineering and operations metrics — try asking about issues, pull " +
			"requests, operational requests, or department summaries."}
	}
	return Response{ToolCalls: want}
}

// filterAvailable drops planned calls to tools not in the caller's permitted
// set — the orchestrator would reject them anyway; not emitting them keeps
// the scripted provider honest about what it can see.
func filterAvailable(calls []ToolCall, available []Tool) []ToolCall {
	allowed := map[string]bool{}
	for _, t := range available {
		allowed[t.Name] = true
	}
	out := calls[:0]
	for _, c := range calls {
		if allowed[c.Name] {
			out = append(out, c)
		}
	}
	return out
}

func dedupeCalls(in []ToolCall) []ToolCall {
	seen := map[string]bool{}
	out := in[:0]
	for _, c := range in {
		if !seen[c.Name] {
			seen[c.Name] = true
			out = append(out, c)
		}
	}
	return out
}

func wantsComparison(q string) bool {
	for _, m := range []string{"compar", "versus", " vs ", "last month", "previous", "changed", "increase", "decrease", "over the"} {
		if strings.Contains(q, m) {
			return true
		}
	}
	return false
}

func inferMetric(q string) string {
	switch {
	case strings.Contains(q, "merge") || strings.Contains(q, "pull") || strings.Contains(q, " pr"):
		return "pr_merge_duration"
	case strings.Contains(q, "request") || strings.Contains(q, "ticket") || strings.Contains(q, "resolution time"):
		return "request_resolution"
	default:
		return "issue_resolution"
	}
}

func inferArgs(q string) map[string]any {
	days := 90
	switch {
	case strings.Contains(q, "week"):
		days = 7
	case strings.Contains(q, "fortnight"):
		days = 14
	case strings.Contains(q, "month"):
		days = 30
	case strings.Contains(q, "quarter"):
		days = 90
	case strings.Contains(q, "year"):
		days = 365
	}
	return map[string]any{"days": float64(days)}
}

func withMetric(args map[string]any, m string) map[string]any {
	out := map[string]any{"metric": m}
	for k, v := range args {
		out[k] = v
	}
	return out
}

// metricKeyArgs maps a definitional question to a catalogue key.
func metricKeyArgs(q string) map[string]any {
	switch {
	case strings.Contains(q, "resolution"):
		return map[string]any{"metric_key": "operations.resolution_time"}
	case strings.Contains(q, "merge"):
		return map[string]any{"metric_key": "engineering.pr_merge_duration"}
	case strings.Contains(q, "issue"):
		return map[string]any{"metric_key": "engineering.issue_volume"}
	default:
		return map[string]any{} // no key → list all definitions
	}
}

// narrate composes the final response strictly from tool results — every
// figure it states was handed back by a tool.
func narrate(msgs []Message) Response {
	var results []ToolResult
	for _, m := range msgs {
		if m.Role == "tool" {
			results = append(results, m.ToolResults...)
		}
	}
	var b strings.Builder
	var figures int
	for _, tr := range results {
		if tr.Error != "" {
			continue
		}
		res, _ := tr.Result.(map[string]any)
		figs, _ := res["figures"].([]any)
		for _, f := range figs {
			fm, _ := f.(map[string]any)
			label, _ := fm["label"].(string)
			unit, _ := fm["unit"].(string)
			if label == "" || fm["value"] == nil {
				continue
			}
			fmt.Fprintf(&b, "%s: %v %s. ", humanise(label), fm["value"], unit)
			figures++
		}
	}
	if figures == 0 {
		return Response{
			Text: "The analytical tools returned no usable data for that question. " +
				"This may mean no data has been synced for the domain yet.",
		}
	}
	return Response{
		Text: "Here's what the metrics show: " + strings.TrimSpace(b.String()),
		Interpretation: "These figures describe activity in the reporting window " +
			"only; the data does not by itself establish causes.",
	}
}

func humanise(s string) string { return strings.ReplaceAll(s, "_", " ") }
