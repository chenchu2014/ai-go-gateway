package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger provides structured logging for each request.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get request ID
		requestID := GetRequestID(c)

		// Get client IP
		clientIP := c.ClientIP()

		// Get status code
		statusCode := c.Writer.Status()

		// Get method
		method := c.Request.Method

		// Get errors if any
		errorMessage := c.Errors.ByType(gin.ErrorTypePrivate).String()

		// Build query string
		if raw != "" {
			path = path + "?" + raw
		}

		// Structured log format
		// TODO: Replace with proper structured logger (e.g., zap, zerolog) in production
		fmt.Printf("[GIN] %s | %3d | %13v | %15s | %-7s %s | %s | %s\n",
			time.Now().Format("2006/01/02 - 15:04:05"),
			statusCode,
			latency,
			clientIP,
			method,
			path,
			requestID,
			errorMessage,
		)
	}
}

