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

	"workscope/services/api/internal/auth"
	"workscope/services/api/internal/platform/config"
	"workscope/services/api/internal/platform/db"
	"workscope/services/api/internal/platform/httpx"
	"workscope/services/api/internal/platform/logging"
	"workscope/services/api/internal/users"
	"workscope/services/api/migrations"
)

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

	if len(os.Args) > 1 && os.Args[1] == "seed" {
		return seed(ctx, pool)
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
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           httpx.Chain(httpx.Timeout(cfg.HTTPTimeout)(mux), log),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func registerRoutes(mux *http.ServeMux, cfg config.Config, pool *pgxpool.Pool) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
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

	// Placeholder routes per spec §10.5 — handlers land in Phases 2–5.
	// 501 keeps the OpenAPI surface honest early.
	for _, route := range []string{
		"GET /api/v1/integrations",
		"POST /api/v1/integrations",
		"GET /api/v1/engineering/overview",
		"GET /api/v1/operations/overview",
		"POST /api/v1/intelligence/query",
		"GET /api/v1/admin/audit-logs",
	} {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			httpx.NotImplemented(w)
		})
	}
}
