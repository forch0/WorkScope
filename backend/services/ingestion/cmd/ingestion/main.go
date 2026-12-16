// WorkScope ingestion worker — claims sync jobs, runs connectors through the
// pipeline, retries on backoff/rate limits, and schedules interval syncs.
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"workscope/internal/credentials"
	"workscope/internal/datasources"
	"workscope/internal/db"
	"workscope/internal/connectors"
	"workscope/internal/connectors/csvsync"
	"workscope/internal/connectors/github"
	"workscope/services/ingestion/internal/pipeline"
	"workscope/services/ingestion/internal/scheduler"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	aead, err := credentials.New(os.Getenv("CREDENTIAL_ENCRYPTION_KEY"))
	if err != nil {
		log.Error("credential key", "err", err)
		os.Exit(1)
	}
	githubBaseURL := os.Getenv("GITHUB_BASE_URL") // test/dev hook; "" = real API

	pool, err := db.Connect(context.Background(), dsn)
	if err != nil {
		log.Error("connect db", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	store := datasources.NewStore(pool)
	runner := pipeline.NewRunner(pool, store, log)

	registry := connectors.NewRegistry()
	registry.Register("csv", csvsync.Factory)

	build := func(src datasources.DataSource, creds json.RawMessage) (connectors.Connector, error) {
		cfg := connectors.Config{
			Provider:       src.Provider,
			DataSourceID:   src.ID,
			OrganisationID: src.OrganisationID,
			Settings:       src.Configuration,
			Credentials:    creds,
		}
		if src.Provider == "github" {
			// pass the incremental anchor directly
			return github.New(cfg, githubBaseURL, src.LastSyncedAt)
		}
		return registry.Build(cfg)
	}

	workerID, _ := os.Hostname()
	sched := scheduler.New(pool, store, runner, build, aead, log, workerID,
		durationEnv("WORKER_POLL_MS", 2000),
		durationEnv("WORKER_SWEEP_MS", 60000),
		intEnv("WORKER_CONCURRENCY", 3))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sched.Run(ctx)
}

func intEnv(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
		return v
	}
	return def
}

func durationEnv(key string, defMS int) time.Duration {
	return time.Duration(intEnv(key, defMS)) * time.Millisecond
}
