// WorkScope ingestion worker — stub for Phase 1. The scheduler, connector
// registry, and pipeline land in Phase 2; this binary already deploys and
// shuts down cleanly so the container/service shape is real from day one.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info("ingestion worker started (idle — scheduler arrives in Phase 2)")

	tick := time.NewTicker(60 * time.Second)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info("ingestion worker stopped")
			return
		case <-tick.C:
			log.Debug("heartbeat")
		}
	}
}
