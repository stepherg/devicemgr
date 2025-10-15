package observability

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// metricsInstance holds the singleton instance of Metrics
	metricsInstance *Metrics
	// metricsOnce ensures metrics are only initialized once
	metricsOnce sync.Once
)

// Metrics holds all Prometheus metrics for the application
type Metrics struct {
	// HTTP metrics
	HTTPRequestsTotal    *prometheus.CounterVec
	HTTPRequestDuration  *prometheus.HistogramVec
	HTTPRequestsInFlight prometheus.Gauge

	// Backend service metrics
	BackendRequestsTotal   *prometheus.CounterVec
	BackendRequestDuration *prometheus.HistogramVec
	BackendHealthStatus    *prometheus.GaugeVec

	// Cluster metrics
	ClusterInstancesTotal   prometheus.Gauge
	ClusterInstancesHealthy prometheus.Gauge
	ClusterHasQuorum        prometheus.Gauge

	// Command metrics
	CommandsTotal    *prometheus.CounterVec
	CommandsDuration *prometheus.HistogramVec

	// Circuit breaker metrics
	CircuitBreakerState *prometheus.GaugeVec
}

// NewMetrics creates and registers all Prometheus metrics
// Uses singleton pattern to prevent duplicate metric registration
func NewMetrics() *Metrics {
	metricsOnce.Do(func() {
		metricsInstance = &Metrics{
			HTTPRequestsTotal: promauto.NewCounterVec(
				prometheus.CounterOpts{
					Name: "devicemgr_http_requests_total",
					Help: "Total number of HTTP requests",
				},
				[]string{"method", "path", "status"},
			),
			HTTPRequestDuration: promauto.NewHistogramVec(
				prometheus.HistogramOpts{
					Name:    "devicemgr_http_request_duration_seconds",
					Help:    "HTTP request duration in seconds",
					Buckets: prometheus.DefBuckets,
				},
				[]string{"method", "path"},
			),
			HTTPRequestsInFlight: promauto.NewGauge(
				prometheus.GaugeOpts{
					Name: "devicemgr_http_requests_in_flight",
					Help: "Current number of HTTP requests being processed",
				},
			),
			BackendRequestsTotal: promauto.NewCounterVec(
				prometheus.CounterOpts{
					Name: "devicemgr_backend_requests_total",
					Help: "Total number of backend service requests",
				},
				[]string{"service", "method", "status"},
			),
			BackendRequestDuration: promauto.NewHistogramVec(
				prometheus.HistogramOpts{
					Name:    "devicemgr_backend_request_duration_seconds",
					Help:    "Backend request duration in seconds",
					Buckets: prometheus.DefBuckets,
				},
				[]string{"service", "method"},
			),
			BackendHealthStatus: promauto.NewGaugeVec(
				prometheus.GaugeOpts{
					Name: "devicemgr_backend_health_status",
					Help: "Backend service health status (1=healthy, 0=unhealthy)",
				},
				[]string{"service"},
			),
			ClusterInstancesTotal: promauto.NewGauge(
				prometheus.GaugeOpts{
					Name: "devicemgr_cluster_instances_total",
					Help: "Total number of instances in cluster",
				},
			),
			ClusterInstancesHealthy: promauto.NewGauge(
				prometheus.GaugeOpts{
					Name: "devicemgr_cluster_instances_healthy",
					Help: "Number of healthy instances in cluster",
				},
			),
			ClusterHasQuorum: promauto.NewGauge(
				prometheus.GaugeOpts{
					Name: "devicemgr_cluster_has_quorum",
					Help: "Whether cluster has majority quorum (1=yes, 0=no)",
				},
			),
			CommandsTotal: promauto.NewCounterVec(
				prometheus.CounterOpts{
					Name: "devicemgr_commands_total",
					Help: "Total number of device commands",
				},
				[]string{"type", "status"},
			),
			CommandsDuration: promauto.NewHistogramVec(
				prometheus.HistogramOpts{
					Name:    "devicemgr_commands_duration_seconds",
					Help:    "Command execution duration in seconds",
					Buckets: prometheus.DefBuckets,
				},
				[]string{"type"},
			),
			CircuitBreakerState: promauto.NewGaugeVec(
				prometheus.GaugeOpts{
					Name: "devicemgr_circuit_breaker_state",
					Help: "Circuit breaker state (0=closed, 1=open, 2=half-open)",
				},
				[]string{"service"},
			),
		}
	})
	return metricsInstance
}
