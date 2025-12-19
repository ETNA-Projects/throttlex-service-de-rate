// Package middleware provides HTTP middleware for the Gin framework.
package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// StructuredLogger returns a Gin middleware that logs all HTTP requests in JSON format.
// Log level is determined by response status: Error (5xx), Warn (4xx), Info (others).
func StructuredLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		// TenantID is set by the Evaluate handler for tracing
		tenantID := c.GetString("tenantId")
		if tenantID == "" {
			tenantID = c.Query("tenantId")
		}

		// Log level based on HTTP status code
		logEvent := log.Info()
		if status >= 500 {
			logEvent = log.Error()
		} else if status >= 400 {
			logEvent = log.Warn()
		}

		logEvent.
			Str("method", method).
			Str("path", path).
			Str("query", query).
			Int("status", status).
			Dur("latency", latency).
			Str("latency_human", formatDuration(latency)).
			Str("tenantId", tenantID).
			Str("client_ip", c.ClientIP()).
			Int("body_size", c.Writer.Size()).
			Msg("http_request")
	}
}

// formatDuration converts a duration to a human-readable string (µs, ms, or s).
func formatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%dµs", d.Microseconds())
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}
