package metrics

// Central Prometheus metrics for issue #479.
//
// Metric families defined here cover HTTP traffic, database queries, Stellar
// operations, and business events. Existing families with different names live
// in backend/metrics/business.go, backend/metrics/errors.go and
// backend/handlers/metrics.go. All families are exported on /metrics.

import (
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTPRequestsInFlight tracks requests currently being served.
	HTTPRequestsInFlight = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "assetforge_http_requests_in_flight",
		Help: "Number of HTTP requests currently being served.",
	})

	// HTTPRequestsTotal counts requests by method, route template and status.
	HTTPRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "assetforge_http_requests_total",
		Help: "Total HTTP requests by method, route and status code.",
	}, []string{"method", "path", "status"})

	// HTTPRequestDuration records request latency in seconds.
	HTTPRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "assetforge_http_request_duration_seconds",
		Help:    "HTTP request duration in seconds by method, route and status code.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path", "status"})

	// DBQueryDuration records database query latency.
	DBQueryDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "assetforge_db_query_duration_seconds",
		Help:    "Database query duration in seconds by operation and table.",
		Buckets: prometheus.DefBuckets,
	}, []string{"operation", "table"})

	// DBQueryErrorsTotal counts database query errors.
	DBQueryErrorsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "assetforge_db_query_errors_total",
		Help: "Total database query errors by operation and table.",
	}, []string{"operation", "table"})

	// StellarOperationsTotal counts Stellar operations by outcome.
	StellarOperationsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stellar_operations_total",
		Help: "Total Stellar operations by operation and status.",
	}, []string{"operation", "status"})

	// StellarOperationDuration records Stellar operation latency.
	StellarOperationDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "stellar_operation_duration_seconds",
		Help:    "Stellar operation duration in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"operation"})

	// StellarOperationErrorsTotal counts Stellar operation errors by class.
	StellarOperationErrorsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "stellar_operation_errors_total",
		Help: "Total Stellar operation errors by operation and error type.",
	}, []string{"operation", "error_type"})

	// BusinessAssetsCreatedTotal counts assets created through the API.
	BusinessAssetsCreatedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "business_assets_created_total",
		Help: "Total assets created through the API.",
	}, []string{"asset_type"})

	// BusinessTransfersExecutedTotal counts transfer operations executed.
	BusinessTransfersExecutedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "business_transfers_executed_total",
		Help: "Total transfer operations executed by status.",
	}, []string{"status"})
)

func normalizeLabel(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// RecordHTTPRequest records one completed HTTP request.
func RecordHTTPRequest(method, path, status string, duration time.Duration) {
	method = normalizeLabel(method, "unknown")
	path = normalizeLabel(path, "unknown")
	status = normalizeLabel(status, "unknown")
	HTTPRequestsTotal.WithLabelValues(method, path, status).Inc()
	HTTPRequestDuration.WithLabelValues(method, path, status).Observe(duration.Seconds())
}

// RecordDBQuery records one database query and whether it failed.
func RecordDBQuery(operation, table string, duration time.Duration, err error) {
	operation = normalizeLabel(operation, "unknown")
	table = normalizeLabel(table, "unknown")
	DBQueryDuration.WithLabelValues(operation, table).Observe(duration.Seconds())
	if err != nil {
		DBQueryErrorsTotal.WithLabelValues(operation, table).Inc()
	}
}

// RecordStellarOperation records one Stellar call and its outcome.
func RecordStellarOperation(operation string, duration time.Duration, err error) {
	operation = normalizeLabel(operation, "unknown")
	StellarOperationDuration.WithLabelValues(operation).Observe(duration.Seconds())
	if err != nil {
		StellarOperationsTotal.WithLabelValues(operation, "error").Inc()
		StellarOperationErrorsTotal.WithLabelValues(operation, classifyStellarError(err)).Inc()
		return
	}
	StellarOperationsTotal.WithLabelValues(operation, "success").Inc()
}

func classifyStellarError(err error) string {
	if err == nil {
		return "none"
	}
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "timeout") || strings.Contains(message, "timed out"):
		return "timeout"
	case strings.Contains(message, "not configured"):
		return "configuration"
	case strings.Contains(message, "invalid"):
		return "invalid_request"
	case strings.Contains(message, "simulation"):
		return "simulation"
	case strings.Contains(message, "submit") || strings.Contains(message, "rejected"):
		return "submission"
	default:
		return "error"
	}
}

// IncAssetCreated increments the business assets-created counter.
func IncAssetCreated(assetType string) {
	BusinessAssetsCreatedTotal.WithLabelValues(normalizeLabel(assetType, "unknown")).Inc()
}

// IncTransferExecuted increments the business transfers-executed counter.
func IncTransferExecuted(status string) {
	BusinessTransfersExecutedTotal.WithLabelValues(normalizeLabel(status, "success")).Inc()
}
