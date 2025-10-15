package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/stepherg/devicemgr/internal/api"
	"github.com/stepherg/devicemgr/internal/backend/argus"
	"github.com/stepherg/devicemgr/internal/backend/talaria"
	"github.com/stepherg/devicemgr/internal/backend/tr1d1um"
	"github.com/stepherg/devicemgr/internal/backend/xconfadmin"
	"github.com/stepherg/devicemgr/internal/cluster"
	"github.com/stepherg/devicemgr/internal/device"
	"github.com/stepherg/devicemgr/internal/observability"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Parse command line flags
	var (
		apiPort         = flag.String("api-port", getEnv("API_PORT", "8090"), "API server port")
		metricsPort     = flag.String("metrics-port", getEnv("METRICS_PORT", "9090"), "Metrics server port")
		redisAddr       = flag.String("redis-addr", getEnv("REDIS_ADDR", "redis:6379"), "Redis address")
		logLevel        = flag.String("log-level", getEnv("LOG_LEVEL", "info"), "Log level (debug, info, warn, error)")
		apiKeysFile     = flag.String("api-keys", getEnv("API_KEYS_FILE", ""), "Path to API keys file")
		shutdownTimeout = flag.Duration("shutdown-timeout", 30*time.Second, "Graceful shutdown timeout")
	)
	flag.Parse()

	// Initialize logger
	observability.InitLogger(*logLevel)
	logger := observability.Logger

	logger.Info("starting devicemgr",
		"api_port", *apiPort,
		"metrics_port", *metricsPort,
		"redis_addr", *redisAddr,
		"log_level", *logLevel,
	)

	// Initialize metrics
	metrics := observability.NewMetrics()

	// Initialize cluster state manager
	stateManager, err := cluster.NewStateManager(*redisAddr, metrics, logger)
	if err != nil {
		logger.Error("failed to initialize cluster state manager", "error", err)
		os.Exit(1)
	}
	defer stateManager.Close()

	// Initialize cluster coordinator
	coordinator := cluster.NewCoordinator(stateManager, metrics, logger)

	// Initialize health monitor
	hostName, _ := os.Hostname()
	healthMonitor := cluster.NewHealthMonitor(hostName, stateManager, logger)

	// Start health monitoring
	ctx := context.Background()
	if err := healthMonitor.Start(ctx); err != nil {
		logger.Error("failed to start health monitor", "error", err)
		os.Exit(1)
	}
	defer healthMonitor.Stop(ctx)

	// Start cluster monitoring in background
	go coordinator.MonitorCluster(ctx, 10*time.Second)

	// Load API keys
	var apiKeys map[string]string
	if *apiKeysFile != "" {
		apiKeys, err = loadAPIKeys(*apiKeysFile)
		if err != nil {
			logger.Error("failed to load API keys", "error", err, "file", *apiKeysFile)
			os.Exit(1)
		}
		logger.Info("loaded API keys", "count", len(apiKeys))
	} else {
		logger.Warn("no API keys file specified, authentication disabled")
		apiKeys = make(map[string]string)
	}

	// Initialize Talaria client
	talariaURL := getEnv("TALARIA_URL", "http://talaria:6200")
	talariaHealthURL := getEnv("TALARIA_HEALTH_URL", "http://talaria:6201")
	if talariaURL == "" {
		logger.Warn("TALARIA_URL not set, device endpoints will fail")
	}

	// Get backend auth token for Talaria
	backendAuthToken := getEnv("BACKEND_AUTH_TOKEN", "dXNlcjpwYXNz")

	talariaOpts := []talaria.ClientOption{}
	if talariaHealthURL != "" {
		talariaOpts = append(talariaOpts, talaria.WithHealthURL(talariaHealthURL))
		logger.Info("using custom Talaria health URL", "health_url", talariaHealthURL)
	}

	talariaClient, err := talaria.NewClient(talariaURL, backendAuthToken, logger, metrics, talariaOpts...)
	if err != nil {
		logger.Error("failed to initialize Talaria client", "error", err)
		os.Exit(1)
	}
	logger.Info("initialized Talaria client", "url", talariaURL)

	// Initialize TR1D1UM client
	tr1d1umURL := getEnv("TR1D1UM_URL", "http://tr1d1um:6100")
	tr1d1umHealthURL := getEnv("TR1D1UM_HEALTH_URL", "http://tr1d1um:6102")
	if tr1d1umURL == "" {
		logger.Warn("TR1D1UM_URL not set, device enrichment will be disabled")
	}

	var tr1d1umClient *tr1d1um.Client
	if tr1d1umURL != "" {
		tr1d1umOpts := []tr1d1um.ClientOption{}
		if tr1d1umHealthURL != "" {
			tr1d1umOpts = append(tr1d1umOpts, tr1d1um.WithHealthURL(tr1d1umHealthURL))
			logger.Info("using custom TR1D1UM health URL", "health_url", tr1d1umHealthURL)
		}

		tr1d1umClient, err = tr1d1um.NewClient(tr1d1umURL, backendAuthToken, logger, metrics, tr1d1umOpts...)
		if err != nil {
			logger.Error("failed to initialize TR1D1UM client", "error", err)
			os.Exit(1)
		}
		logger.Info("initialized TR1D1UM client", "url", tr1d1umURL)
	}

	// Initialize XConfAdmin client
	xconfURL := getEnv("XCONFADMIN_URL", "http://xconfadmin:9001")
	if xconfURL == "" {
		logger.Warn("XCONFADMIN_URL not set, config endpoints will fail")
	}

	xconfClient, err := xconfadmin.NewClient(xconfURL, logger, metrics)
	if err != nil {
		logger.Error("failed to initialize XConfAdmin client", "error", err)
		os.Exit(1)
	}
	logger.Info("initialized XConfAdmin client", "url", xconfURL)

	// Initialize Argus client for webhooks
	argusURL := getEnv("ARGUS_URL", "http://argus:6600")
	argusHealthURL := getEnv("ARGUS_HEALTH_URL", "http://argus:6602")
	var argusClient *argus.Client
	logger.Info("checking Argus configuration", "argusURL", argusURL, "argusHealthURL", argusHealthURL)
	if argusURL != "" {
		clientOpts := []argus.ClientOption{}
		if argusHealthURL != "" {
			clientOpts = append(clientOpts, argus.WithHealthURL(argusHealthURL))
		}
		argusClient = argus.NewClient(argusURL, logger, clientOpts...)
		logger.Info("initialized Argus client",
			"url", argusURL,
			"health_url", argusHealthURL,
			"client_is_nil", argusClient == nil)
	} else {
		logger.Warn("ARGUS_URL not set, using in-memory webhook storage (non-persistent)")
	}

	// Create device registry for discovery
	deviceRegistry := device.NewRegistry(stateManager.RedisClient(), logger)
	logger.Info("initialized device registry")

	// Create router
	router := api.NewRouter(metrics, talariaClient, tr1d1umClient, xconfClient, argusClient, deviceRegistry)
	router.RegisterRoutes()

	// Create API server
	apiServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", *apiPort),
		Handler:      router.Handler(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Create metrics server
	metricsServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", *metricsPort),
		Handler: promhttp.Handler(),
	}

	// Start API server
	go func() {
		logger.Info("starting API server", "addr", apiServer.Addr)
		if err := apiServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("API server error", "error", err)
			os.Exit(1)
		}
	}()

	// Start metrics server
	go func() {
		logger.Info("starting metrics server", "addr", metricsServer.Addr)
		if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("metrics server error", "error", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("shutting down gracefully", "timeout", *shutdownTimeout)

	// Create shutdown context
	shutdownCtx, cancel := context.WithTimeout(context.Background(), *shutdownTimeout)
	defer cancel()

	// Shutdown API server
	if err := apiServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("API server shutdown error", "error", err)
	}

	// Shutdown metrics server
	if err := metricsServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("metrics server shutdown error", "error", err)
	}

	logger.Info("shutdown complete")
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// loadAPIKeys loads API keys from file
func loadAPIKeys(filePath string) (map[string]string, error) {
	// TODO: Implement API key loading from file
	// For now, return empty map
	log.Printf("API key loading not yet implemented, file: %s", filePath)
	return make(map[string]string), nil
}
