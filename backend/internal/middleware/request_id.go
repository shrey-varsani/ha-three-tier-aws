package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	HeaderRequestID  = "X-Request-ID"
	HeaderInstanceID = "X-Instance-ID"
	ContextRequestID = "request_id"
	ContextInstance  = "instance_id"
)

// RequestContext propagates or generates X-Request-ID and stamps X-Instance-ID on every response.
func RequestContext(instanceID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := strings.TrimSpace(c.GetHeader(HeaderRequestID))
		if reqID == "" {
			reqID = uuid.NewString()
		}

		c.Set(ContextRequestID, reqID)
		c.Set(ContextInstance, instanceID)
		c.Header(HeaderRequestID, reqID)
		c.Header(HeaderInstanceID, instanceID)

		c.Next()
	}
}

// GetRequestID retrieves the correlation ID stored in the Gin context.
func GetRequestID(c *gin.Context) string {
	if val, ok := c.Get(ContextRequestID); ok {
		if id, ok := val.(string); ok {
			return id
		}
	}
	return ""
}
