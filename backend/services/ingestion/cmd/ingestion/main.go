// WorkScope ingestion worker — claims sync jobs, runs connectors through the
// pipeline, retries on backoff/rate limits, and schedules interval syncs.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"workscope/internal/connectors"
	"workscope/internal/connectors/csvsync"
	"workscope/internal/connectors/github"
	"workscope/internal/connectors/gitlab"
	"workscope/internal/connectors/jira"
	"workscope/internal/credentials"
	"workscope/internal/datasources"
	"workscope/internal/db"
	"workscope/internal/observability"
	"workscope/services/ingestion/internal/pipeline"
	"workscope/services/ingestion/internal/scheduler"
)

// version is stamped at build time: -ldflags "-X main.version=$(git rev-parse HEAD)"
var version = "dev"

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
	// test/dev hooks; "" = real APIs
	githubBaseURL := os.Getenv("GITHUB_BASE_URL")
	gitlabBaseURL := os.Getenv("GITLAB_BASE_URL")
	jiraBaseURL := os.Getenv("JIRA_BASE_URL")

	pool, err := db.Connect(context.Background(), dsn)
	if err != nil {
		log.Error("connect db", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	observability.Register(prometheus.DefaultRegisterer, pool)
	shutdownTracing, err := observability.InitTracing(
		context.Background(), "workscope-ingestion", os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	if err != nil {
		log.Error("init tracing", "err", err)
		os.Exit(1)
	}
	defer func() { _ = shutdownTracing(context.Background()) }()

	go serveMetrics(log, os.Getenv("WORKER_METRICS_ADDR"))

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
		// Remote API providers take the incremental anchor directly.
		switch src.Provider {
		case "github":
			return github.New(cfg, githubBaseURL, src.LastSyncedAt)
		case "gitlab":
			return gitlab.New(cfg, gitlabBaseURL, src.LastSyncedAt)
		case "jira":
			return jira.New(cfg, jiraBaseURL, src.LastSyncedAt)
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

// serveMetrics exposes /metrics + /healthz for Prometheus scraping and
// container health checks (spec §15.2). Default addr :8090.
func serveMetrics(log *slog.Logger, addr string) {
	if addr == "" {
		addr = ":8090"
	}
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", observability.MetricsHandler())
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","version":"` + version + `"}`))
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Info("metrics listening", "addr", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("metrics server", "err", err)
	}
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
