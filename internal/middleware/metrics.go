package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Metrics middleware tracks request metrics.
// TODO: Integrate with Prometheus in T016
func Metrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Get request metadata
		method := c.Request.Method
		path := c.FullPath() // Template path, not actual path
		statusCode := c.Writer.Status()
		tenantID := GetTenantID(c)

		// Placeholder: In T016, we'll record these metrics to Prometheus
		// For now, just store in context for potential logging
		c.Set("metrics.duration", duration)
		c.Set("metrics.status_code", statusCode)

		// Log metrics (placeholder)
		_ = method
		_ = path
		_ = statusCode
		_ = tenantID
		_ = duration

		// TODO: Implement actual Prometheus metrics in T016:
		// - requestsTotal.WithLabelValues(method, path, strconv.Itoa(statusCode), tenantID).Inc()
		// - requestDuration.WithLabelValues(method, path, tenantID).Observe(duration.Seconds())
	}
}

// GetMetricDuration retrieves the request duration from context.
func GetMetricDuration(c *gin.Context) time.Duration {
	if duration, exists := c.Get("metrics.duration"); exists {
		if d, ok := duration.(time.Duration); ok {
			return d
		}
	}
	return 0
}

// GetMetricStatusCode retrieves the status code from context.
func GetMetricStatusCode(c *gin.Context) int {
	if statusCode, exists := c.Get("metrics.status_code"); exists {
		if code, ok := statusCode.(int); ok {
			return code
		}
	}
	return 0
}

// FormatStatusClass returns the status code class (2xx, 3xx, 4xx, 5xx).
func FormatStatusClass(statusCode int) string {
	class := statusCode / 100
	return strconv.Itoa(class) + "xx"
}

