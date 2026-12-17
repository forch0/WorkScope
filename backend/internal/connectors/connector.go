// Package connectors defines the integration contract (spec §10.3) and the
// provider registry. Every connector validates credentials/config, fetches
// records incrementally with cursor-based pagination, and reports health.
package connectors

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Entity types emitted by connectors. The pipeline's normalisation layer
// maps these onto canonical tables.
const (
	EntityRepository         = "repository"
	EntityIssue              = "issue"
	EntityPullRequest        = "pull_request"
	EntityMember             = "member"
	EntityDepartment         = "department"
	EntityTeam               = "team"
	EntityOperationalRequest = "operational_request"
	EntityProject            = "project"   // delivery providers (Jira)
	EntityWorkItem           = "work_item" // Jira issue → canonical work item
	EntityWorkItemTransition = "work_item_transition"
)

// Record is a provider-shaped payload identified by (entity_type, external_id).
// Payloads are stored raw in external_records; normalisation happens after.
type Record struct {
	EntityType string          `json:"entity_type"`
	ExternalID string          `json:"external_id"`
	Payload    json.RawMessage `json:"payload"`
}

type RateLimitInfo struct {
	Remaining int
	ResetAt   time.Time
}

// FetchResult is one page of a sync. HasMore + NextCursor drive resumability.
type FetchResult struct {
	Records    []Record
	NextCursor string
	HasMore    bool
	RateLimit  *RateLimitInfo
}

// Connector is the spec §10.3 interface — deliberately provider-agnostic.
type Connector interface {
	// Validate checks credentials and configuration without fetching data.
	Validate(ctx context.Context) error
	// Fetch returns the next page of records; cursor "" means start.
	Fetch(ctx context.Context, cursor string) (FetchResult, error)
	// HealthCheck verifies reachability + auth; lighter than Validate.
	HealthCheck(ctx context.Context) error
}

// Config carries everything a factory needs to build a connector for one
// data source. Credentials are already decrypted at this point.
type Config struct {
	Provider       string
	DataSourceID   string
	OrganisationID string
	Settings       json.RawMessage // provider-specific configuration
	Credentials    json.RawMessage // decrypted secret material
}

// ErrRateLimited signals a provider rate limit; RetryAfter may be zero
// (fall back to exponential backoff).
type ErrRateLimited struct {
	RetryAfter time.Duration
}

func (e *ErrRateLimited) Error() string {
	return fmt.Sprintf("provider rate limited (retry after %s)", e.RetryAfter)
}

// AsRateLimited unwraps an error chain into *ErrRateLimited if present.
func AsRateLimited(err error) (*ErrRateLimited, bool) {
	var rl *ErrRateLimited
	if errors.As(err, &rl) {
		return rl, true
	}
	return nil, false
}

// ErrInvalidConfig means the data source row is unusable — fail the run,
// do not retry.
type ErrInvalidConfig struct{ Detail string }

func (e *ErrInvalidConfig) Error() string { return "invalid configuration: " + e.Detail }
