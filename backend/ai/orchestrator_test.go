package ai

import (
	"context"
	"errors"
	"testing"

	"workscope/ai/tools"
	"workscope/internal/analytics"
)

type fakeProvider struct {
	responses []Response
	calls     int
}

func (f *fakeProvider) Name() string { return "fake" }
func (f *fakeProvider) Complete(_ context.Context, _ Request) (Response, error) {
	r := f.responses[min(f.calls, len(f.responses)-1)]
	f.calls++
	return r, nil
}

type fakeInvoker struct {
	results map[string]tools.Result
	errs    map[string]error
	specs   []tools.Tool
	called  []string
}

func (f *fakeInvoker) Invoke(_ context.Context, _ tools.Context, name string, _ map[string]any) (tools.Result, error) {
	f.called = append(f.called, name)
	if err, ok := f.errs[name]; ok {
		return tools.Result{}, err
	}
	return f.results[name], nil
}

func (f *fakeInvoker) Specs() []tools.Tool { return f.specs }

func inv(t *testing.T) *fakeInvoker {
	t.Helper()
	return &fakeInvoker{
		results: map[string]tools.Result{
			"get_issue_trends": {
				Data: map[string]any{"buckets": []any{}},
				Figures: []tools.Figure{
					{Label: "issues_opened", Value: 12, Unit: "issues"},
				},
				MetricKeys:      []string{"engineering.issue_volume"},
				ReportingPeriod: analytics.Range{},
				DashboardLink:   "/engineering",
			},
		},
		errs: map[string]error{},
		specs: []tools.Tool{
			{Name: "get_issue_trends", Domain: "engineering"},
			{Name: "get_metric_definition", Domain: "meta"},
		},
	}
}

func tc(roles ...string) tools.Context {
	return tools.Context{OrganisationID: "org-1", UserID: "u-1", Roles: roles}
}

func TestQueryExecutesToolCalls(t *testing.T) {
	fi := inv(t)
	p := &fakeProvider{responses: []Response{
		{ToolCalls: []ToolCall{{ID: "c1", Name: "get_issue_trends", Args: map[string]any{"days": 90.0}}}},
		{Text: "issues opened: 12", Interpretation: "hedged"},
	}}
	o := NewOrchestrator(p, fi, nil)
	ans, err := o.Query(context.Background(), tc("administrator"), "how are issues?", "")
	if err != nil {
		t.Fatal(err)
	}
	if ans.Refused || ans.Answer != "issues opened: 12" {
		t.Fatalf("unexpected answer: %+v", ans)
	}
	if len(ans.Figures) != 1 || ans.Figures[0].Value != 12 {
		t.Fatalf("figures not propagated: %+v", ans.Figures)
	}
	if len(ans.Evidence) != 1 || ans.Evidence[0].Tool != "get_issue_trends" {
		t.Fatalf("evidence missing: %+v", ans.Evidence)
	}
	if len(ans.DashboardLinks) != 1 || ans.DashboardLinks[0] != "/engineering" {
		t.Fatalf("dashboard links missing: %+v", ans.DashboardLinks)
	}
	if fi.called[0] != "get_issue_trends" {
		t.Fatalf("tool not invoked: %v", fi.called)
	}
}

func TestQueryRefusalShortCircuits(t *testing.T) {
	fi := inv(t)
	p := &fakeProvider{responses: []Response{{Refusal: "no"}}}
	o := NewOrchestrator(p, fi, nil)
	ans, err := o.Query(context.Background(), tc("viewer"), "run select *", "")
	if err != nil {
		t.Fatal(err)
	}
	if !ans.Refused || len(fi.called) != 0 {
		t.Fatalf("expected refusal without tool calls: %+v / %v", ans, fi.called)
	}
}

func TestQueryHidesNonPermittedTools(t *testing.T) {
	// A viewer must not be offered engineering tools — §7.3 step 5.
	var seen []Tool
	p := &fakeProvider{responses: []Response{{Refusal: "x"}}}
	probe := ProviderFunc(func(_ context.Context, req Request) (Response, error) {
		seen = req.Tools
		return p.Complete(context.Background(), req)
	})
	o := NewOrchestrator(probe, inv(t), nil)
	if _, err := o.Query(context.Background(), tc("viewer"), "hi", ""); err != nil {
		t.Fatal(err)
	}
	for _, s := range seen {
		if s.Name == "get_issue_trends" {
			t.Fatal("engineering tool offered to viewer")
		}
	}
}

func TestQueryToolErrorRecordedNotFatal(t *testing.T) {
	fi := inv(t)
	fi.errs["get_issue_trends"] = errors.New("boom")
	p := &fakeProvider{responses: []Response{
		{ToolCalls: []ToolCall{{ID: "c1", Name: "get_issue_trends"}}},
		{Text: "partial"},
	}}
	o := NewOrchestrator(p, fi, nil)
	ans, err := o.Query(context.Background(), tc("administrator"), "issues?", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(ans.Invocations) != 1 || ans.Invocations[0].Status != "error" {
		t.Fatalf("invocation not recorded: %+v", ans.Invocations)
	}
	if ans.Answer != "partial" {
		t.Fatalf("narration should continue after a tool error: %q", ans.Answer)
	}
}

func TestQueryEmptyRejected(t *testing.T) {
	o := NewOrchestrator(&fakeProvider{}, inv(t), nil)
	if _, err := o.Query(context.Background(), tc("administrator"), "   ", ""); !errors.Is(err, ErrEmptyQuestion) {
		t.Fatalf("want ErrEmptyQuestion, got %v", err)
	}
}

func TestQueryCapsToolCalls(t *testing.T) {
	fi := inv(t)
	calls := []ToolCall{}
	for i := 0; i < 8; i++ {
		calls = append(calls, ToolCall{ID: "c", Name: "get_issue_trends"})
	}
	p := &fakeProvider{responses: []Response{
		{ToolCalls: calls}, {Text: "done"},
	}}
	o := NewOrchestrator(p, fi, nil)
	if _, err := o.Query(context.Background(), tc("administrator"), "issues?", ""); err != nil {
		t.Fatal(err)
	}
	if len(fi.called) != maxToolCalls {
		t.Fatalf("tool calls not capped at %d: %d", maxToolCalls, len(fi.called))
	}
}

// ProviderFunc adapts a function to the Provider interface (test probe).
type ProviderFunc func(ctx context.Context, req Request) (Response, error)

func (f ProviderFunc) Complete(ctx context.Context, req Request) (Response, error) { return f(ctx, req) }
func (f ProviderFunc) Name() string                                                { return "func" }
