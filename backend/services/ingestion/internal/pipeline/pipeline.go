// Package pipeline executes a sync run through the spec §10.4 lifecycle:
// SCHEDULED → RUNNING → FETCHING → VALIDATING → NORMALISING → PERSISTING
// → COMPLETED | FAILED | PARTIALLY_COMPLETED.
//
// Idempotency: records land in external_records keyed by
// (data_source_id, entity_type, external_id) with a content hash; unchanged
// payloads don't count as processed, and every normalisation step is an
// upsert on the provider's external id.
package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/connectors"
	"workscope/internal/datasources"
)

// Result describes how a run ended so the scheduler can decide retry vs done.
type Result struct {
	Final     string // COMPLETED | FAILED | PARTIALLY_COMPLETED | RETRYING
	Processed int
	Failed    int
	Err       error
	RetryHint time.Duration // from ErrRateLimited, else 0
}

// Runner owns one pipeline execution. Store handles state transitions.
type Runner struct {
	pool  *pgxpool.Pool
	store *datasources.Store
	log   *slog.Logger
}

func NewRunner(pool *pgxpool.Pool, store *datasources.Store, log *slog.Logger) *Runner {
	return &Runner{pool: pool, store: store, log: log}
}

// Run executes a full sync for one data source with the given connector.
// It is safe to call concurrently for different sources.
func (r *Runner) Run(ctx context.Context, src datasources.DataSource, conn connectors.Connector) Result {
	runID, err := r.store.CreateRun(ctx, src.ID, cursorOf(src.LastSyncedAt))
	if err != nil {
		return Result{Final: datasources.RunFailed, Err: fmt.Errorf("create run: %w", err)}
	}
	res := Result{}
	fail := func(stage string, err error) Result {
		msg := err.Error()
		_ = r.store.FinishRun(ctx, runID, datasources.RunFailed, res.Processed, res.Failed, nil, &msg)
		res.Final, res.Err = datasources.RunFailed, err
		return res
	}

	// FETCHING → VALIDATING: pull pages and stage them.
	for _, st := range []string{datasources.RunFetching, datasources.RunValidating} {
		if err := r.store.TransitionRun(ctx, runID, st); err != nil {
			return fail("transition", err)
		}
	}

	cursor := ""
	norm := newNormaliser(r.pool, src.OrganisationID, src.ID, runID)
	pages := 0
	for {
		select {
		case <-ctx.Done():
			_ = r.store.FinishRun(ctx, runID, datasources.RunCancelled, res.Processed, res.Failed, &cursor, nil)
			return Result{Final: datasources.RunCancelled, Err: ctx.Err(), Processed: res.Processed, Failed: res.Failed}
		default:
		}
		fr, err := conn.Fetch(ctx, cursor)
		if err != nil {
			if rl, ok := connectors.AsRateLimited(err); ok {
				msg := err.Error()
				_ = r.store.FinishRun(ctx, runID, datasources.RunRetrying, res.Processed, res.Failed, &cursor, &msg)
				return Result{Final: datasources.RunRetrying, Err: err, RetryHint: rl.RetryAfter, Processed: res.Processed, Failed: res.Failed}
			}
			var badCfg *connectors.ErrInvalidConfig
			if errors.As(err, &badCfg) {
				return fail("config", err)
			}
			return fail("fetch", err)
		}
		pages++
		for _, rec := range fr.Records {
			if rec.ExternalID == "" || rec.EntityType == "" {
				res.Failed++
				r.recordDQ(ctx, src, rec, "missing_field", "empty entity_type or external_id")
				continue
			}
			changed, err := r.store.UpsertExternalRecord(ctx, src.OrganisationID, src.ID, datasources.ExternalRecord{
				EntityType:  rec.EntityType,
				ExternalID:  rec.ExternalID,
				Payload:     rec.Payload,
				ContentHash: contentHash(rec.Payload),
			})
			if err != nil {
				return fail("stage", err)
			}
			if changed {
				if err := r.normalise(ctx, norm, rec); err != nil {
					r.log.Warn("normalise failed", "entity", rec.EntityType, "external_id", rec.ExternalID, "err", err)
					res.Failed++
					r.recordDQ(ctx, src, rec, "normalise_error", err.Error())
					continue
				}
				res.Processed++
			}
		}
		if !fr.HasMore {
			break
		}
		cursor = fr.NextCursor
		if pages > 5000 {
			return fail("fetch", fmt.Errorf("pagination safety limit exceeded"))
		}
	}

	for _, st := range []string{datasources.RunNormalising, datasources.RunPersisting} {
		if err := r.store.TransitionRun(ctx, runID, st); err != nil {
			return fail("transition", err)
		}
	}

	final := datasources.RunCompleted
	var errSummary *string
	if res.Failed > 0 {
		final = datasources.RunPartiallyCompleted
		msg := fmt.Sprintf("%d record(s) failed validation or normalisation", res.Failed)
		errSummary = &msg
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_ = r.store.FinishRun(ctx, runID, final, res.Processed, res.Failed, &now, errSummary)
	_ = r.store.MarkSynced(ctx, src.ID, time.Now().UTC())
	res.Final = final
	return res
}

// normalise routes one staged record to the canonical upsert. Repositories
// must be processed before issues/PRs in the same run — connector stage
// order guarantees this.
func (r *Runner) normalise(ctx context.Context, n *normaliser, rec connectors.Record) error {
	payload := []byte(rec.Payload)
	switch rec.EntityType {
	case connectors.EntityRepository:
		return n.upsertRepository(ctx, rec.ExternalID, payload)
	case connectors.EntityIssue:
		return n.upsertIssue(ctx, rec.ExternalID, payload)
	case connectors.EntityPullRequest:
		return n.upsertPullRequest(ctx, rec.ExternalID, payload)
	case connectors.EntityMember:
		return n.upsertMember(ctx, rec.ExternalID, payload)
	case connectors.EntityOperationalRequest:
		return n.upsertOperationalRequest(ctx, rec.ExternalID, payload)
	case connectors.EntityProject:
		return n.upsertProject(ctx, rec.ExternalID, payload)
	case connectors.EntityWorkItem:
		return n.upsertWorkItem(ctx, rec.ExternalID, payload)
	default:
		return nil // unknown entity types are staged but not projected
	}
}

// recordDQ writes a data-quality finding (§5.2 — admin-visible via
// /api/v1/admin/data-quality). Insert is dedup-guarded so repeated syncs of a
// bad record don't spam the report.
func (r *Runner) recordDQ(ctx context.Context, src datasources.DataSource, rec connectors.Record, issueType, detail string) {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO data_quality_issues (organisation_id, data_source_id, entity_type, external_id, issue_type, detail)
		SELECT $1, $2, $3, $4, $5, $6
		WHERE NOT EXISTS (
			SELECT 1 FROM data_quality_issues
			WHERE organisation_id = $1 AND data_source_id = $2
			  AND entity_type = $3 AND external_id = $4
			  AND issue_type = $5 AND resolved_at IS NULL)`,
		src.OrganisationID, src.ID, rec.EntityType, rec.ExternalID, issueType, detail)
	if err != nil {
		r.log.Warn("data-quality insert failed", "err", err)
	}
}

func contentHash(payload json.RawMessage) string {
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func cursorOf(lastSynced *time.Time) *string {
	if lastSynced == nil {
		return nil
	}
	s := lastSynced.UTC().Format(time.RFC3339)
	return &s
}
