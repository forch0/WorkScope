// Package telemetry is the observability seam. Phase 6 wires OpenTelemetry
// tracing/metrics here; until then Init is a deliberate no-op so call sites
// don't change later.
package telemetry

import "context"

// Init configures tracing/metrics for the service. Returns a shutdown func.
func Init(ctx context.Context, serviceName, endpoint string) (func(context.Context) error, error) {
	return func(context.Context) error { return nil }, nil
}
