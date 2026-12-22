package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/parkerwinner/kor-AssetForge/metrics"
)

// PrometheusMetrics records request count, latency and in-flight gauge for
// every HTTP request. Scrapes of /metrics are excluded so monitoring traffic
// does not inflate application metrics.
func PrometheusMetrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}

		path := c.FullPath()
		if path == "" {
			path = "unknown"
		}

		start := time.Now()
		metrics.HTTPRequestsInFlight.Inc()
		c.Next()
		metrics.HTTPRequestsInFlight.Dec()

		metrics.RecordHTTPRequest(
			c.Request.Method,
			path,
			strconv.Itoa(c.Writer.Status()),
			time.Since(start),
		)
	}
}
