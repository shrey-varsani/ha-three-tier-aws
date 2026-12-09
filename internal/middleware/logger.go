package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// StructuredLogger emits JSON access logs with request_id and instance_id for multi-instance observability.
func StructuredLogger(logger *slog.Logger, instanceID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		if rawQuery := c.Request.URL.RawQuery; rawQuery != "" {
			path = path + "?" + rawQuery
		}

		c.Next()

		latencyMS := time.Since(start).Milliseconds()
		status := c.Writer.Status()

		attrs := []any{
			slog.String("instance_id", instanceID),
			slog.String("request_id", GetRequestID(c)),
			slog.String("method", c.Request.Method),
			slog.String("path", path),
			slog.Int("status", status),
			slog.Int64("latency_ms", latencyMS),
			slog.String("client_ip", c.ClientIP()),
			slog.Int("bytes_out", c.Writer.Size()),
		}

		if len(c.Errors) > 0 {
			attrs = append(attrs, slog.String("gin_errors", c.Errors.String()))
		}

		switch {
		case status >= http.StatusInternalServerError:
			logger.Error("http request completed with server error", attrs...)
		case status >= http.StatusBadRequest:
			logger.Warn("http request completed with client error", attrs...)
		default:
			logger.Info("http request completed", attrs...)
		}
	}
}
