// Package csvsync implements the CSV file connector (spec §10.5: CSV import
// path for workforce structure and synthetic support request datasets).
package csvsync

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"workscope/internal/connectors"
)

const pageSize = 500

type settings struct {
	Path    string `json:"path"`    // server-side file path (uploaded via API)
	Profile string `json:"profile"` // members | operational_requests
}

// requiredColumns defines the profiles. Extra columns are ignored.
var requiredColumns = map[string][]string{
	"members":              {"email", "name", "department", "team"},
	"operational_requests": {"request_id", "category", "status", "created_at"},
}

// dateFormats tried in order for timestamp columns.
var dateFormats = []string{
	time.RFC3339, "2006-01-02 15:04:05", "2006-01-02",
}

type Connector struct {
	path    string
	profile string
	records []connectors.Record // parsed lazily on first Fetch
	parsed  bool
}

func New(cfg connectors.Config) (*Connector, error) {
	var s settings
	if err := json.Unmarshal(cfg.Settings, &s); err != nil {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings JSON: " + err.Error()}
	}
	if s.Path == "" {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings.path is required"}
	}
	if _, ok := requiredColumns[s.Profile]; !ok {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings.profile must be one of: members, operational_requests"}
	}
	return &Connector{path: s.Path, profile: s.Profile}, nil
}

func Factory(cfg connectors.Config) (connectors.Connector, error) { return New(cfg) }

func (c *Connector) Validate(ctx context.Context) error {
	f, err := os.Open(c.path)
	if err != nil {
		return fmt.Errorf("csv: cannot open %s: %w", c.path, err)
	}
	defer func() { _ = f.Close() }()
	r := csv.NewReader(f)
	headers, err := r.Read()
	if err != nil {
		return fmt.Errorf("csv: cannot read header row: %w", err)
	}
	return checkHeaders(headers, c.profile)
}

// CheckHeaders is exported so the upload endpoint can validate a file
// before it becomes a data source.
func CheckHeaders(headers []string, profile string) error { return checkHeaders(headers, profile) }

func checkHeaders(headers []string, profile string) error {
	present := make(map[string]bool, len(headers))
	for _, h := range headers {
		present[h] = true
	}
	for _, need := range requiredColumns[profile] {
		if !present[need] {
			return &connectors.ErrInvalidConfig{
				Detail: fmt.Sprintf("csv: missing required column %q for profile %q", need, profile),
			}
		}
	}
	return nil
}

func (c *Connector) HealthCheck(ctx context.Context) error {
	if _, err := os.Stat(c.path); err != nil {
		return fmt.Errorf("csv: %w", err)
	}
	return nil
}

func (c *Connector) Fetch(ctx context.Context, rawCursor string) (connectors.FetchResult, error) {
	if !c.parsed {
		recs, err := c.parse()
		if err != nil {
			return connectors.FetchResult{}, err
		}
		c.records = recs
		c.parsed = true
	}
	offset, _ := strconv.Atoi(rawCursor)
	if offset >= len(c.records) {
		return connectors.FetchResult{HasMore: false}, nil
	}
	end := offset + pageSize
	if end > len(c.records) {
		end = len(c.records)
	}
	return connectors.FetchResult{
		Records:    c.records[offset:end],
		NextCursor: strconv.Itoa(end),
		HasMore:    end < len(c.records),
	}, nil
}

func (c *Connector) parse() ([]connectors.Record, error) {
	f, err := os.Open(c.path)
	if err != nil {
		return nil, fmt.Errorf("csv: cannot open %s: %w", c.path, err)
	}
	defer func() { _ = f.Close() }()

	r := csv.NewReader(f)
	headers, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("csv: cannot read header row: %w", err)
	}
	if err := checkHeaders(headers, c.profile); err != nil {
		return nil, err
	}
	col := make(map[string]int, len(headers))
	for i, h := range headers {
		col[h] = i
	}

	var recs []connectors.Record
	line := 1 // header consumed
	for {
		row, err := r.Read()
		line++
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("csv: malformed row at line %d: %w", line, err)
		}
		rec, err := c.rowToRecord(row, col, line)
		if err != nil {
			return nil, err // row-level errors also surface via the payload linter in tests
		}
		recs = append(recs, rec)
	}
	return recs, nil
}

func (c *Connector) rowToRecord(row []string, col map[string]int, line int) (connectors.Record, error) {
	get := func(name string) string {
		i, ok := col[name]
		if !ok || i >= len(row) {
			return ""
		}
		return row[i]
	}
	mustTime := func(name string) (string, error) {
		v := get(name)
		if v == "" {
			return "", nil
		}
		for _, f := range dateFormats {
			if t, err := time.Parse(f, v); err == nil {
				return t.UTC().Format(time.RFC3339), nil
			}
		}
		return "", fmt.Errorf("csv: line %d: column %q has unparseable timestamp %q", line, name, v)
	}

	switch c.profile {
	case "members":
		email := get("email")
		if email == "" {
			return connectors.Record{}, fmt.Errorf("csv: line %d: empty email", line)
		}
		payload, _ := json.Marshal(map[string]string{
			"email": email, "name": get("name"),
			"department": get("department"), "team": get("team"),
			"role": get("role"), "employee_id": get("employee_id"),
			"github": get("github"), // optional: verified identity mapping (§5.2)
		})
		return connectors.Record{EntityType: connectors.EntityMember, ExternalID: email, Payload: payload}, nil

	case "operational_requests":
		id := get("request_id")
		if id == "" {
			return connectors.Record{}, fmt.Errorf("csv: line %d: empty request_id", line)
		}
		created, err := mustTime("created_at")
		if err != nil {
			return connectors.Record{}, err
		}
		resolved, err := mustTime("resolved_at")
		if err != nil {
			return connectors.Record{}, err
		}
		payload, _ := json.Marshal(map[string]string{
			"request_id": id, "category": get("category"),
			"status": get("status"), "priority": get("priority"),
			"department": get("department"),
			"created_at": created, "resolved_at": resolved,
		})
		return connectors.Record{EntityType: connectors.EntityOperationalRequest, ExternalID: id, Payload: payload}, nil
	}
	return connectors.Record{}, &connectors.ErrInvalidConfig{Detail: "unknown profile " + c.profile}
}
