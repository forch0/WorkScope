// Package scheduler polls the sync_jobs queue, runs claimed jobs through the
// pipeline with bounded concurrency, and periodically enqueues sources whose
// sync interval has elapsed (spec §10.4: automatic and manual scheduling).
package scheduler

import (
	"context"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"

	"workscope/internal/connectors"
	"workscope/internal/credentials"
	"workscope/internal/datasources"
	"workscope/internal/observability"
	"workscope/services/ingestion/internal/pipeline"
	"workscope/services/ingestion/internal/retry"
)

// ConnectorBuilder turns a data source into a ready Connector; the worker
// supplies this so the scheduler stays provider-agnostic.
type ConnectorBuilder func(src datasources.DataSource, plaintextCreds json.RawMessage) (connectors.Connector, error)

type Scheduler struct {
	pool       *pgxpool.Pool
	store      *datasources.Store
	runner     *pipeline.Runner
	build      ConnectorBuilder
	creds      cipher.AEAD
	log        *slog.Logger
	workerID   string
	pollEvery  time.Duration
	sweepEvery time.Duration
	sem        chan struct{}
}

func New(pool *pgxpool.Pool, store *datasources.Store, runner *pipeline.Runner,
	build ConnectorBuilder, aead cipher.AEAD, log *slog.Logger, workerID string,
	pollEvery, sweepEvery time.Duration, concurrency int) *Scheduler {
	if concurrency < 1 {
		concurrency = 3
	}
	return &Scheduler{
		pool: pool, store: store, runner: runner, build: build, creds: aead,
		log: log, workerID: workerID, pollEvery: pollEvery, sweepEvery: sweepEvery,
		sem: make(chan struct{}, concurrency),
	}
}

// Run blocks until ctx is cancelled.
func (s *Scheduler) Run(ctx context.Context) {
	s.log.Info("scheduler started", "worker", s.workerID)
	poll := time.NewTicker(s.pollEvery)
	sweep := time.NewTicker(s.sweepEvery)
	defer poll.Stop()
	defer sweep.Stop()

	for {
		select {
		case <-ctx.Done():
			s.log.Info("scheduler stopped")
			return
		case <-poll.C:
			s.claimLoop(ctx)
		case <-sweep.C:
			if n, err := s.store.EnqueueDueSources(ctx); err != nil {
				s.log.Error("enqueue due sources", "err", err)
			} else if n > 0 {
				s.log.Info("enqueued due sources", "count", n)
			}
		}
	}
}

// claimLoop drains currently-due jobs until the queue is empty or the
// concurrency bound is reached.
func (s *Scheduler) claimLoop(ctx context.Context) {
	for {
		select {
		case s.sem <- struct{}{}:
		default:
			return // all workers busy
		}
		job, err := s.store.ClaimJob(ctx, s.workerID)
		if err != nil {
			s.log.Error("claim job", "err", err)
			<-s.sem
			return
		}
		if job == nil {
			<-s.sem
			return // nothing pending
		}
		go s.execute(ctx, job)
	}
}

func (s *Scheduler) execute(ctx context.Context, job *datasources.ClaimedJob) {
	defer func() { <-s.sem }()
	ctx, span := otel.Tracer("workscope/ingestion").Start(ctx, "sync.job")
	defer span.End()
	observability.JobsInFlight.Inc()
	defer observability.JobsInFlight.Dec()
	log := s.log.With("job", job.ID, "source", job.DataSourceID, "attempt", job.Attempt)

	src, err := s.store.GetSourceByID(ctx, job.DataSourceID)
	if err != nil {
		log.Error("load source", "err", err)
		_ = s.store.FinishJob(ctx, job.ID, false)
		return
	}
	if src.Status == "disabled" {
		log.Info("source disabled, skipping")
		_ = s.store.FinishJob(ctx, job.ID, true)
		return
	}

	creds, err := credentials.Decrypt(s.creds, src.CredentialsEnc)
	if err != nil {
		log.Error("decrypt credentials", "err", err)
		_ = s.store.MarkError(ctx, src.ID)
		_ = s.store.FinishJob(ctx, job.ID, false)
		return
	}
	conn, err := s.build(src, creds)
	if err != nil {
		log.Error("build connector", "err", err)
		_ = s.store.MarkError(ctx, src.ID)
		_ = s.store.FinishJob(ctx, job.ID, false)
		return
	}

	start := time.Now()
	res := s.runner.Run(ctx, src, conn)
	// §15.2: records processed/failed, sync duration, rate-limit events, retries.
	observability.SyncRecords.WithLabelValues(src.Provider, "processed").Add(float64(res.Processed))
	observability.SyncRecords.WithLabelValues(src.Provider, "failed").Add(float64(res.Failed))
	observability.SyncRunDuration.WithLabelValues(src.Provider, res.Final).Observe(time.Since(start).Seconds())
	span.SetAttributes(
		attribute.String("sync.provider", src.Provider),
		attribute.String("sync.final", res.Final),
		attribute.Int("sync.processed", res.Processed),
		attribute.Int("sync.failed", res.Failed))
	if res.Err != nil {
		span.RecordError(res.Err)
	}
	log.Info("sync finished", "final", res.Final, "processed", res.Processed, "failed", res.Failed,
		"err", errString(res.Err))

	switch res.Final {
	case datasources.RunCompleted, datasources.RunPartiallyCompleted:
		_ = s.store.FinishJob(ctx, job.ID, true)
	case datasources.RunRetrying:
		observability.RateLimitEvents.WithLabelValues(src.Provider).Inc()
		observability.JobRetries.WithLabelValues("rate_limit").Inc()
		hint := retry.Delay(job.Attempt, res.RetryHint)
		log.Info("rate limited, requeuing", "delay", hint)
		_ = s.store.RequeueJob(ctx, job.ID, hint)
	case datasources.RunFailed:
		if retry.Retryable(job.Attempt) && !isConfigError(res.Err) {
			observability.JobRetries.WithLabelValues("backoff").Inc()
			hint := retry.Backoff(job.Attempt)
			log.Info("failed, requeuing", "delay", hint)
			_ = s.store.RequeueJob(ctx, job.ID, hint)
		} else {
			_ = s.store.MarkError(ctx, src.ID)
			_ = s.store.FinishJob(ctx, job.ID, false)
		}
	default:
		_ = s.store.FinishJob(ctx, job.ID, false)
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func isConfigError(err error) bool {
	var bad *connectors.ErrInvalidConfig
	return errors.As(err, &bad)
}
