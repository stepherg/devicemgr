package handlers

import (
	"log/slog"

	"github.com/stepherg/devicemgr/internal/observability"
)

// Shared test fixtures to avoid duplicate registration panics

var (
	testLogger  *slog.Logger
	testMetrics *observability.Metrics
)

func init() {
	// Initialize logger
	observability.InitLogger("info")
	testLogger = observability.Logger

	// Initialize metrics (only once for all tests in package)
	testMetrics = observability.NewMetrics()
}
