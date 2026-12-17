package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"workscope/ai"
	"workscope/ai/tools"
	"workscope/internal/credentials"
	"workscope/internal/datasources"
	"workscope/internal/db"
	"workscope/internal/observability"
	"workscope/services/api/internal/admin"
	"workscope/services/api/internal/auth"
	"workscope/services/api/internal/delivery"
	"workscope/services/api/internal/engineering"
	"workscope/services/api/internal/integrations"
	"workscope/services/api/internal/intelligence"
	"workscope/services/api/internal/metricdefs"
	"workscope/services/api/internal/operations"
	"workscope/services/api/internal/platform/config"
	"workscope/services/api/internal/platform/httpx"
	"workscope/services/api/internal/platform/logging"
	"workscope/services/api/internal/users"
	"workscope/services/api/migrations"
)

// version is stamped at build time: -ldflags "-X main.version=$(git rev-parse HEAD)"
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg.LogLevel, cfg.Production())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg.Version = version
	if err := db.Migrate(cfg.DatabaseURL, migrations.FS); err != nil {
		return err
	}
	log.Info("migrations applied")

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	log.Info("database connected")

	observability.Register(prometheus.DefaultRegisterer, pool)
	shutdownTracing, err := observability.InitTracing(ctx, "workscope-api", cfg.OTLPEndpoint)
	if err != nil {
		return fmt.Errorf("init tracing: %w", err)
	}
	defer func() { _ = shutdownTracing(context.Background()) }()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "seed":
			return seed(ctx, pool)
		case "rekey":
			return rekey(ctx, pool, cfg.CredentialKey)
		}
	}

	srv := newServer(cfg, log, pool)
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	log.Info("api listening", "port", cfg.Port, "env", cfg.Env)

	select {
	case <-ctx.Done():
	case err := <-errCh:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownGracePeriod)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func newServer(cfg config.Config, log *slog.Logger, pool *pgxpool.Pool) *http.Server {
	mux := http.NewServeMux()
	registerRoutes(mux, cfg, pool)
	return &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Port),
		Handler: httpx.Chain(
			httpx.Timeout(cfg.HTTPTimeout)(observability.InstrumentedMux(mux)), log),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func registerRoutes(mux *http.ServeMux, cfg config.Config, pool *pgxpool.Pool) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok", "version": cfg.Version})
	})
	mux.Handle("GET /metrics", observability.MetricsHandler())
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.Error(w, http.StatusServiceUnavailable, "not_ready", "database unreachable")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	userStore := users.NewStore(pool)
	authService := auth.NewService(
		userStore,
		auth.NewSessionStore(pool),
		auth.NewAuditor(pool),
		cfg.SessionTTL,
	)
	authHandler := auth.NewHandler(authService)
	requireAuth := auth.RequireAuth(authService)

	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login(cfg.SessionTTL))
	mux.Handle("POST /api/v1/auth/logout", requireAuth(http.HandlerFunc(authHandler.Logout)))
	mux.Handle("GET /api/v1/auth/me", requireAuth(http.HandlerFunc(authHandler.Me)))

	usersHandler := users.NewHandler(userStore)
	mux.Handle("GET /api/v1/admin/users",
		requireAuth(auth.RequireRole("administrator")(http.HandlerFunc(usersHandler.List))))

	aead, err := credentials.New(cfg.CredentialKey)
	if err != nil {
		panic("invalid CREDENTIAL_ENCRYPTION_KEY: " + err.Error())
	}
	requireAdmin := auth.RequireRole("administrator")
	ih := integrations.NewHandler(datasources.NewStore(pool), aead, cfg.UploadDir,
		auth.NewAuditor(pool), logging.New(cfg.LogLevel, cfg.Production()))

	mux.Handle("POST /api/v1/integrations", requireAuth(requireAdmin(http.HandlerFunc(ih.Create))))
	mux.Handle("GET /api/v1/integrations", requireAuth(http.HandlerFunc(ih.List)))
	mux.Handle("GET /api/v1/integrations/{id}", requireAuth(http.HandlerFunc(ih.Get)))
	mux.Handle("PATCH /api/v1/integrations/{id}", requireAuth(requireAdmin(http.HandlerFunc(ih.Update))))
	mux.Handle("DELETE /api/v1/integrations/{id}", requireAuth(requireAdmin(http.HandlerFunc(ih.Delete))))
	mux.Handle("POST /api/v1/integrations/{id}/sync", requireAuth(requireAdmin(http.HandlerFunc(ih.TriggerSync))))
	mux.Handle("GET /api/v1/integrations/{id}/sync-runs", requireAuth(http.HandlerFunc(ih.SyncRuns)))
	mux.Handle("GET /api/v1/integrations/{id}/health", requireAuth(http.HandlerFunc(ih.Health)))
	mux.Handle("POST /api/v1/integrations/uploads", requireAuth(requireAdmin(http.HandlerFunc(ih.UploadCSV))))

	// Analytics (§6): aggregate-only surfaces, role-scoped per domain.
	eng := engineering.NewHandler(pool)
	engRole := auth.RequireAnyRole("administrator", "executive", "engineering_analyst", "viewer")
	mux.Handle("GET /api/v1/engineering/overview", requireAuth(engRole(http.HandlerFunc(eng.Overview))))
	mux.Handle("GET /api/v1/engineering/issues", requireAuth(engRole(http.HandlerFunc(eng.Issues))))
	mux.Handle("GET /api/v1/engineering/issue-trends", requireAuth(engRole(http.HandlerFunc(eng.IssueTrends))))
	mux.Handle("GET /api/v1/engineering/pull-requests", requireAuth(engRole(http.HandlerFunc(eng.PullRequests))))
	mux.Handle("GET /api/v1/engineering/review-metrics", requireAuth(engRole(http.HandlerFunc(eng.ReviewMetrics))))

	ops := operations.NewHandler(pool)
	opsRole := auth.RequireAnyRole("administrator", "executive", "operations_analyst", "department_manager", "viewer")
	mux.Handle("GET /api/v1/operations/overview", requireAuth(opsRole(http.HandlerFunc(ops.Overview))))
	mux.Handle("GET /api/v1/operations/requests", requireAuth(opsRole(http.HandlerFunc(ops.Requests))))
	mux.Handle("GET /api/v1/operations/resolution-times", requireAuth(opsRole(http.HandlerFunc(ops.ResolutionTimes))))
	mux.Handle("GET /api/v1/operations/trends", requireAuth(opsRole(http.HandlerFunc(ops.Trends))))

	defs := metricdefs.NewHandler(pool)
	mux.Handle("GET /api/v1/analytics/metrics", requireAuth(http.HandlerFunc(defs.List)))

	adminH := admin.NewHandler(pool)
	mux.Handle("GET /api/v1/admin/data-quality", requireAuth(requireAdmin(http.HandlerFunc(adminH.DataQuality))))
	mux.Handle("POST /api/v1/admin/data-quality/{id}/resolve", requireAuth(requireAdmin(http.HandlerFunc(adminH.ResolveDQ))))
	mux.Handle("GET /api/v1/admin/identity-candidates", requireAuth(requireAdmin(http.HandlerFunc(adminH.IdentityCandidates))))
	mux.Handle("POST /api/v1/admin/identity-candidates/{id}", requireAuth(requireAdmin(http.HandlerFunc(adminH.ResolveIdentity))))
	mux.Handle("GET /api/v1/admin/audit-logs", requireAuth(requireAdmin(http.HandlerFunc(adminH.AuditLogs))))
	mux.Handle("GET /api/v1/admin/organisation", requireAuth(requireAdmin(http.HandlerFunc(adminH.Organisation))))

	// Intelligence (§7): AI analyst — any authenticated user; tool-level
	// permissions are enforced inside the registry (§12.6).
	aiStore := ai.NewStore(pool)
	orch := ai.NewOrchestrator(ai.Scripted{}, tools.NewRegistry(pool), aiStore)
	ih2 := intelligence.NewHandler(orch, aiStore, auth.NewAuditor(pool),
		cfg.IntelligenceRetentionDays, logging.New(cfg.LogLevel, cfg.Production()))
	mux.Handle("POST /api/v1/intelligence/query", requireAuth(http.HandlerFunc(ih2.Query)))
	mux.Handle("GET /api/v1/intelligence/conversations", requireAuth(http.HandlerFunc(ih2.Conversations)))
	mux.Handle("GET /api/v1/intelligence/conversations/{id}", requireAuth(http.HandlerFunc(ih2.Conversation)))

	// Delivery analytics (§6.2): work items from delivery providers (Jira).
	del := delivery.NewHandler(pool)
	delRole := auth.RequireAnyRole("administrator", "executive", "engineering_analyst",
		"operations_analyst", "department_manager", "viewer")
	mux.Handle("GET /api/v1/delivery/overview", requireAuth(delRole(http.HandlerFunc(del.Overview))))
	mux.Handle("GET /api/v1/delivery/work-items", requireAuth(delRole(http.HandlerFunc(del.WorkItems))))
	mux.Handle("GET /api/v1/delivery/cycle-time", requireAuth(delRole(http.HandlerFunc(del.CycleTime))))
	mux.Handle("GET /api/v1/delivery/lead-time", requireAuth(delRole(http.HandlerFunc(del.LeadTime))))
	mux.Handle("GET /api/v1/delivery/work-in-progress", requireAuth(delRole(http.HandlerFunc(del.WorkInProgress))))
}
