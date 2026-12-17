// Package tools implements the spec §7.4 analytical tool interface: a
// deny-by-default registry of typed functions over the analytics services.
// The AI layer can only call registered tools, each of which validates its
// arguments, enforces the caller's permitted domains, and bounds its output.
// No tool executes arbitrary SQL — they call the Phase-3 services.
package tools

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/analytics"
	"workscope/internal/delivery"
	"workscope/internal/engineering"
	"workscope/internal/operations"
)

// Context is the verified caller identity — permissions are enforced here,
// never trusted to the model (§12.6).
type Context struct {
	OrganisationID string
	UserID         string
	Roles          []string
}

// Figure is one numeric claim, structured so every number in an answer is
// traceable to a tool result rather than model phrasing (§7.5).
type Figure struct {
	Label string `json:"label"`
	Value any    `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

// Result is what a tool returns: bounded data plus the metadata §7.4 requires
// (metric definitions, reporting period) and figures for the answer layer.
type Result struct {
	Data            any             `json:"data"`
	Figures         []Figure        `json:"figures"`
	MetricKeys      []string        `json:"metric_keys"`
	ReportingPeriod analytics.Range `json:"reporting_period"`
	DashboardLink   string          `json:"dashboard_link,omitempty"`
}

// Tool is one registered analytical function.
type Tool struct {
	Name        string
	Domain      string // engineering | operations | delivery | meta
	Description string
	// Schema is a JSON-Schema description of the arguments, surfaced to the
	// provider for tool-calling and used to validate incoming args.
	Schema map[string]any
	call   func(ctx context.Context, tc Context, args map[string]any) (Result, error)
}

var (
	ErrUnknownTool  = errors.New("tool is not registered")
	ErrDomainDenied = errors.New("domain not permitted for caller roles")
	ErrBadArgs      = errors.New("invalid tool arguments")
	ErrUnavailable  = errors.New("domain unavailable")
)

// Registry is deny-by-default: only registered tools are callable.
type Registry struct {
	eng   *engineering.Service
	ops   *operations.Service
	del   *delivery.Service
	pool  *pgxpool.Pool
	tools map[string]Tool
}

// Domains enumerates the analytical domains a role may query via tools.
// Deliberately stricter than the HTTP analytics routes (D-021): viewer gets
// operations but not engineering.
var roleDomains = map[string][]string{
	"administrator":       {"engineering", "operations", "delivery", "meta"},
	"executive":           {"engineering", "operations", "delivery", "meta"},
	"engineering_analyst": {"engineering", "meta"},
	"operations_analyst":  {"operations", "meta"},
	"department_manager":  {"operations", "meta"},
	"viewer":              {"operations", "meta"},
}

// PermittedDomains resolves the union of domains for the caller's roles.
func PermittedDomains(roles []string) map[string]bool {
	out := map[string]bool{}
	for _, r := range roles {
		for _, d := range roleDomains[r] {
			out[d] = true
		}
	}
	return out
}

func NewRegistry(pool *pgxpool.Pool) *Registry {
	r := &Registry{
		eng:   engineering.New(pool),
		ops:   operations.New(pool),
		del:   delivery.New(pool),
		pool:  pool,
		tools: map[string]Tool{},
	}
	r.registerBuiltins()
	return r
}

// Get returns the tool by name — deny-by-default (§12.6).
func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// Specs returns all registered tools with schemas, for the provider's
// tool-calling interface (§7.4).
func (r *Registry) Specs() []Tool {
	names := make([]string, 0, len(r.tools))
	for n := range r.tools {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]Tool, 0, len(names))
	for _, n := range names {
		out = append(out, r.tools[n])
	}
	return out
}

// Invoke validates args, checks domain permission, then runs the tool.
func (r *Registry) Invoke(ctx context.Context, tc Context, name string, args map[string]any) (Result, error) {
	t, ok := r.tools[name]
	if !ok {
		return Result{}, fmt.Errorf("%w: %s", ErrUnknownTool, name)
	}
	if !PermittedDomains(tc.Roles)[t.Domain] {
		return Result{}, fmt.Errorf("%w: %s", ErrDomainDenied, t.Domain)
	}
	if err := validateArgs(t, args); err != nil {
		return Result{}, err
	}
	return t.call(ctx, tc, args)
}

func (r *Registry) add(t Tool) { r.tools[t.Name] = t }

// validateArgs enforces the argument allowlist (§12.6): every supplied key
// must be declared in the tool schema, and each arg type-checks.
func validateArgs(t Tool, args map[string]any) error {
	props, _ := t.Schema["properties"].(map[string]any)
	for k, v := range args {
		spec, ok := props[k]
		if !ok {
			return fmt.Errorf("%w: %s is not an allowed argument", ErrBadArgs, k)
		}
		if err := checkType(k, v, spec); err != nil {
			return err
		}
	}
	return nil
}

func checkType(name string, v any, spec any) error {
	s, _ := spec.(map[string]any)
	switch s["type"] {
	case "integer":
		f, ok := v.(float64)
		if !ok {
			return fmt.Errorf("%w: %s must be an integer", ErrBadArgs, name)
		}
		if min, ok := s["minimum"].(float64); ok && f < min {
			return fmt.Errorf("%w: %s below minimum %v", ErrBadArgs, name, min)
		}
		if max, ok := s["maximum"].(float64); ok && f > max {
			return fmt.Errorf("%w: %s above maximum %v", ErrBadArgs, name, max)
		}
	case "string":
		str, ok := v.(string)
		if !ok || len(str) > 120 {
			return fmt.Errorf("%w: %s must be a string <= 120 chars", ErrBadArgs, name)
		}
		if enum, ok := s["enum"].([]any); ok {
			found := false
			for _, e := range enum {
				if e == str {
					found = true
				}
			}
			if !found {
				return fmt.Errorf("%w: %s must be one of %v", ErrBadArgs, name, enum)
			}
		}
	default:
		return fmt.Errorf("%w: %s has unsupported type", ErrBadArgs, name)
	}
	return nil
}

// paramsFromArgs builds bounded analytics.Params from validated args.
// `days` (1–366) is the compact period form the provider emits; defaults 90.
func paramsFromArgs(args map[string]any) (analytics.Params, error) {
	p := analytics.Params{Page: 1, PageSize: 50, Granularity: analytics.Week}
	days := 90
	if v, ok := args["days"].(float64); ok {
		days = int(v)
	}
	if days < 1 || days > 366 {
		return p, ErrBadArgs
	}
	now := time.Now().UTC()
	p.Range = analytics.Range{From: now.AddDate(0, 0, -days), To: now}
	if v, ok := args["granularity"].(string); ok && v != "" {
		g := analytics.Granularity(v)
		if !g.Valid() {
			return p, ErrBadArgs
		}
		p.Granularity = g
	}
	return p, nil
}

// rangeArgsSchema is the shared arg shape every domain tool accepts.
func rangeArgsSchema(extra map[string]any) map[string]any {
	props := map[string]any{
		"days":        map[string]any{"type": "integer", "minimum": 1.0, "maximum": 366.0, "description": "How many days back the reporting period covers (default 90)"},
		"granularity": map[string]any{"type": "string", "enum": []any{"day", "week", "month"}, "description": "Bucket size for trend-style results"},
	}
	for k, v := range extra {
		props[k] = v
	}
	return map[string]any{"type": "object", "properties": props, "additionalProperties": false}
}
