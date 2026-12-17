package tools

import (
	"context"
	"errors"
	"testing"
)

func TestPermittedDomainsMatrix(t *testing.T) {
	cases := []struct {
		role  string
		want  []string
		deny  []string
	}{
		{"administrator", []string{"engineering", "operations", "delivery", "meta"}, nil},
		{"engineering_analyst", []string{"engineering", "meta"}, []string{"operations"}},
		{"operations_analyst", []string{"operations", "meta"}, []string{"engineering"}},
		{"department_manager", []string{"operations", "meta"}, []string{"engineering"}},
		{"viewer", []string{"operations", "meta"}, []string{"engineering", "delivery"}},
	}
	for _, c := range cases {
		got := PermittedDomains([]string{c.role})
		for _, d := range c.want {
			if !got[d] {
				t.Fatalf("%s should permit %s", c.role, d)
			}
		}
		for _, d := range c.deny {
			if got[d] {
				t.Fatalf("%s must not permit %s", c.role, d)
			}
		}
	}
	// Unknown role → nothing.
	if d := PermittedDomains([]string{"ghost"}); len(d) != 0 {
		t.Fatalf("unknown role got domains: %v", d)
	}
	// Union across roles.
	if d := PermittedDomains([]string{"engineering_analyst", "operations_analyst"}); !d["engineering"] || !d["operations"] {
		t.Fatal("role union not applied")
	}
}

// A registry with a nil pool still exercises deny-by-default + arg validation
// + domain gating — those paths run before any SQL.
func TestInvokeDenyByDefault(t *testing.T) {
	r := NewRegistry(nil)
	tc := Context{OrganisationID: "o", Roles: []string{"administrator"}}
	if _, err := r.Invoke(context.Background(), tc, "drop_everything", nil); !errors.Is(err, ErrUnknownTool) {
		t.Fatalf("unregistered tool must fail deny-by-default, got %v", err)
	}
}

func TestInvokeDomainDenied(t *testing.T) {
	r := NewRegistry(nil)
	tc := Context{OrganisationID: "o", Roles: []string{"viewer"}}
	if _, err := r.Invoke(context.Background(), tc, "get_issue_trends", nil); !errors.Is(err, ErrDomainDenied) {
		t.Fatalf("viewer must not reach engineering tool, got %v", err)
	}
}

func TestInvokeArgValidation(t *testing.T) {
	r := NewRegistry(nil)
	tc := Context{OrganisationID: "o", Roles: []string{"administrator"}}
	for _, args := range []map[string]any{
		{"bogus_arg": 1.0},                                  // not in allowlist
		{"days": 5000.0},                                    // above maximum
		{"days": "ninety"},                                  // wrong type
		{"granularity": "fortnightly"},                      // outside enum
	} {
		if _, err := r.Invoke(context.Background(), tc, "get_issue_trends", args); !errors.Is(err, ErrBadArgs) {
			t.Fatalf("args %v should fail validation, got %v", args, err)
		}
	}
}

func TestGetDeliveryMetricsUnavailable(t *testing.T) {
	r := NewRegistry(nil)
	tc := Context{OrganisationID: "o", Roles: []string{"administrator"}}
	if _, err := r.Invoke(context.Background(), tc, "get_delivery_metrics", nil); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("delivery must report domain_unavailable, got %v", err)
	}
}

func TestParamsFromArgs(t *testing.T) {
	p, err := paramsFromArgs(map[string]any{"days": 30.0, "granularity": "month"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Granularity != "month" {
		t.Fatalf("granularity not applied: %v", p.Granularity)
	}
	if span := p.ToExclusive().Sub(p.Range.From).Hours() / 24; span < 30 || span > 31 {
		t.Fatalf("30-day window wrong: %v days", span)
	}
	if _, err := paramsFromArgs(map[string]any{"days": 0.0}); !errors.Is(err, ErrBadArgs) {
		t.Fatal("days=0 must fail")
	}
}
