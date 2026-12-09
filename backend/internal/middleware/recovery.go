package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/ha-three-tier-aws/backend/internal/apperror"
)

// Recovery catches unexpected panics, logs the stack trace, and returns a structured JSON 500 response.
func Recovery(logger *slog.Logger, instanceID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered",
					slog.String("instance_id", instanceID),
					slog.String("request_id", GetRequestID(c)),
					slog.Any("panic", rec),
					slog.String("stack", string(debug.Stack())),
				)

				if !c.Writer.Written() {
					c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
						"error": gin.H{
							"code":    apperror.CodeInternal,
							"message": "an unexpected internal error occurred",
						},
						"request_id":  GetRequestID(c),
						"instance_id": instanceID,
					})
				} else {
					c.Abort()
				}
			}
		}()

		c.Next()
	}
}
