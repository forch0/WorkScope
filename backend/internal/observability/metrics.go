// Package observability holds the platform's telemetry surface (spec §15):
// Prometheus metrics for the API and ingestion worker, an HTTP middleware
// that records request volume/latency/status, and a collector exposing
// pgx pool utilisation. All metrics carry a workscope_ prefix.
package observability

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var (
	// HTTPRequests counts API requests by route pattern, method, status class.
	HTTPRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "workscope", Subsystem: "http", Name: "requests_total",
		Help: "HTTP requests by route, method and status class.",
	}, []string{"route", "method", "status"})

	// HTTPDuration observes API request latency by route.
	HTTPDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "workscope", Subsystem: "http", Name: "request_duration_seconds",
		Help:    "HTTP request latency by route.",
		Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2, 3, 5, 10},
	}, []string{"route", "method"})

	// SyncRecords counts staged records by provider and outcome.
	SyncRecords = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "workscope", Subsystem: "ingestion", Name: "records_total",
		Help: "Records processed by sync runs by provider and result.",
	}, []string{"provider", "result"})

	// SyncRunDuration observes whole-run duration by provider and final state.
	SyncRunDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "workscope", Subsystem: "ingestion", Name: "sync_run_duration_seconds",
		Help:    "Sync run wall-clock duration by provider and final status.",
		Buckets: []float64{0.1, 0.5, 1, 5, 15, 60, 300, 900},
	}, []string{"provider", "final"})

	// RateLimitEvents counts provider rate-limit responses.
	RateLimitEvents = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "workscope", Subsystem: "ingestion", Name: "rate_limit_events_total",
		Help: "Provider rate-limit responses by provider.",
	}, []string{"provider"})

	// JobRetries counts job requeues (backoff or rate-limit driven).
	JobRetries = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "workscope", Subsystem: "ingestion", Name: "job_retries_total",
		Help: "Sync job requeues by reason.",
	}, []string{"reason"})

	// JobsInFlight tracks concurrently executing sync jobs.
	JobsInFlight = prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: "workscope", Subsystem: "ingestion", Name: "jobs_in_flight",
		Help: "Sync jobs currently executing.",
	})

	// IntelligenceQueries counts AI analyst queries by refused flag.
	IntelligenceQueries = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "workscope", Subsystem: "intelligence", Name: "queries_total",
		Help: "AI analyst queries by refusal flag.",
	}, []string{"refused"})

	// IntelligenceQueryDuration observes end-to-end answer latency.
	IntelligenceQueryDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
		Namespace: "workscope", Subsystem: "intelligence", Name: "query_duration_seconds",
		Help:    "AI analyst end-to-end query latency.",
		Buckets: []float64{0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10, 30},
	})

	// IntelligenceToolDuration observes per-tool execution latency.
	IntelligenceToolDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "workscope", Subsystem: "intelligence", Name: "tool_duration_seconds",
		Help:    "AI tool execution latency by tool name.",
		Buckets: []float64{0.005, 0.01, 0.05, 0.1, 0.25, 0.5, 1, 5},
	}, []string{"tool"})

	// IntelligenceToolFailures counts tool failures by tool and class.
	IntelligenceToolFailures = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "workscope", Subsystem: "intelligence", Name: "tool_failures_total",
		Help: "AI tool failures by tool name and error class.",
	}, []string{"tool", "class"})
)

// Register attaches all platform metrics plus a pgx pool collector to reg.
// Idempotent: a second registration (e.g. a second test server in the same
// process) reuses the already-registered collectors.
func Register(reg prometheus.Registerer, pool *pgxpool.Pool) {
	collectors := []prometheus.Collector{
		HTTPRequests, HTTPDuration, SyncRecords, SyncRunDuration,
		RateLimitEvents, JobRetries, JobsInFlight,
		IntelligenceQueries, IntelligenceQueryDuration,
		IntelligenceToolDuration, IntelligenceToolFailures,
	}
	if pool != nil {
		collectors = append(collectors, &poolCollector{pool: pool})
	}
	for _, c := range collectors {
		if err := reg.Register(c); err != nil {
			var are prometheus.AlreadyRegisteredError
			if !errors.As(err, &are) {
				panic(err)
			}
		}
	}
}

// MetricsHandler serves the Prometheus exposition endpoint.
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

// InstrumentedMux wraps a ServeMux with per-route request metrics and an
// OTel span per request. It must call mux.ServeHTTP itself — ServeMux sets
// r.Pattern on the request object it receives, and middleware that wraps
// the request via WithContext would leave us reading a stale Pattern.
// The span is renamed once the matched route is known.
func InstrumentedMux(mux *http.ServeMux) http.Handler {
	return HTTPHandler("api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		mux.ServeHTTP(sw, r)
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}
		HTTPRequests.WithLabelValues(route, r.Method, strconv.Itoa(sw.status)).Inc()
		HTTPDuration.WithLabelValues(route, r.Method).Observe(time.Since(start).Seconds())
		if span := trace.SpanFromContext(r.Context()); span.IsRecording() {
			span.SetName(route)
			span.SetAttributes(attribute.String("http.route", route))
		}
	}))
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// poolCollector exposes pgxpool.Stat() gauges each scrape.
type poolCollector struct {
	pool *pgxpool.Pool
}

func (c *poolCollector) Describe(ch chan<- *prometheus.Desc) {
	for _, d := range poolDescs() {
		ch <- d
	}
}

func (c *poolCollector) Collect(ch chan<- prometheus.Metric) {
	s := c.pool.Stat()
	gauges := map[string]float64{
		"acquired_connections": float64(s.AcquiredConns()),
		"idle_connections":     float64(s.IdleConns()),
		"total_connections":    float64(s.TotalConns()),
		"max_connections":      float64(s.MaxConns()),
		"acquire_count":        float64(s.AcquireCount()),
		"empty_acquire_count":  float64(s.EmptyAcquireCount()),
		"constructing_conns":   float64(s.ConstructingConns()),
		"cancelled_acquires":   float64(s.CanceledAcquireCount()),
	}
	for name, v := range gauges {
		ch <- prometheus.MustNewConstMetric(
			prometheus.NewDesc("workscope_db_pool_"+name,
				"pgx connection pool statistic "+name, nil, nil),
			prometheus.GaugeValue, v)
	}
}

func poolDescs() []*prometheus.Desc {
	names := []string{
		"acquired_connections", "idle_connections", "total_connections",
		"max_connections", "acquire_count", "empty_acquire_count",
		"constructing_conns", "cancelled_acquires",
	}
	descs := make([]*prometheus.Desc, 0, len(names))
	for _, n := range names {
		descs = append(descs, prometheus.NewDesc("workscope_db_pool_"+n,
			"pgx connection pool statistic "+n, nil, nil))
	}
	return descs
}
