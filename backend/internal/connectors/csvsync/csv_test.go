package csvsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"workscope/internal/connectors"
)

func writeCSV(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func cfg(path, profile string) connectors.Config {
	s, _ := json.Marshal(map[string]string{"path": path, "profile": profile})
	return connectors.Config{Provider: "csv", Settings: s}
}

const membersCSV = `email,name,department,team,role
ana@acme.test,Ana,Engineering,Platform,engineer
ben@acme.test,Ben,Engineering,Web,manager
cora@acme.test,Cora,Operations,Support,analyst
`

func TestMembersProfile(t *testing.T) {
	c, err := New(cfg(writeCSV(t, "m.csv", membersCSV), "members"))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(context.Background()); err != nil {
		t.Fatal(err)
	}
	fr, err := c.Fetch(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(fr.Records) != 3 || fr.HasMore {
		t.Fatalf("records=%d hasMore=%v", len(fr.Records), fr.HasMore)
	}
	if fr.Records[0].EntityType != connectors.EntityMember ||
		fr.Records[0].ExternalID != "ana@acme.test" {
		t.Fatalf("bad first record: %+v", fr.Records[0])
	}
	var p map[string]string
	if err := json.Unmarshal(fr.Records[0].Payload, &p); err != nil {
		t.Fatal(err)
	}
	if p["department"] != "Engineering" || p["team"] != "Platform" {
		t.Fatalf("payload: %v", p)
	}
}

func TestOperationalRequestsProfile(t *testing.T) {
	csvData := `request_id,category,status,priority,department,created_at,resolved_at
REQ-1,access,open,high,IT,2025-01-10T09:00:00Z,
REQ-2,hardware,resolved,low,IT,2025-01-09,2025-01-11T17:00:00Z
`
	c, err := New(cfg(writeCSV(t, "ops.csv", csvData), "operational_requests"))
	if err != nil {
		t.Fatal(err)
	}
	fr, err := c.Fetch(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(fr.Records) != 2 {
		t.Fatalf("records=%d", len(fr.Records))
	}
	var p map[string]string
	if err := json.Unmarshal(fr.Records[1].Payload, &p); err != nil {
		t.Fatal(err)
	}
	// date-only format normalised to RFC3339 UTC
	if !strings.HasPrefix(p["created_at"], "2025-01-09T00:00:00") {
		t.Fatalf("created_at not normalised: %q", p["created_at"])
	}
}

func TestMissingRequiredColumn(t *testing.T) {
	bad := `email,name
a@x.test,A
`
	_, err := New(cfg(writeCSV(t, "bad.csv", bad), "members"))
	if err != nil {
		t.Fatal(err) // constructor ok; header check happens in Validate
	}
	path := writeCSV(t, "bad2.csv", bad)
	c, err := New(cfg(path, "members"))
	if err != nil {
		t.Fatal(err)
	}
	err = c.Validate(context.Background())
	var badCfg *connectors.ErrInvalidConfig
	if !errors.As(err, &badCfg) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestUnknownProfileRejected(t *testing.T) {
	_, err := New(cfg("/tmp/x.csv", "invoices"))
	var badCfg *connectors.ErrInvalidConfig
	if !errors.As(err, &badCfg) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestFetchPaging(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("email,name,department,team\n")
	for i := 0; i < 1200; i++ {
		fmt.Fprintf(&sb, "u%d@t.test,U,Eng,T\n", i)
	}
	c, err := New(cfg(writeCSV(t, "big.csv", sb.String()), "members"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	total := 0
	cursor := ""
	for pages := 0; pages < 10; pages++ {
		fr, err := c.Fetch(ctx, cursor)
		if err != nil {
			t.Fatal(err)
		}
		total += len(fr.Records)
		cursor = fr.NextCursor
		if !fr.HasMore {
			break
		}
	}
	if total != 1200 {
		t.Fatalf("total=%d, want 1200", total)
	}
}
