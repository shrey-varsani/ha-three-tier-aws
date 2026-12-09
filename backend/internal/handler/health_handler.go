package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ha-three-tier-aws/backend/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

const healthCheckTimeout = 2 * time.Second

// HealthChecker abstracts DB health inspection for easy testing.
type HealthChecker interface {
	Check(ctx context.Context) (database.PoolStatus, error)
}

type pgHealthChecker struct {
	pool *pgxpool.Pool
}

func (p *pgHealthChecker) Check(ctx context.Context) (database.PoolStatus, error) {
	return database.CheckHealth(ctx, p.pool)
}

// HealthHandler serves liveness and readiness endpoints.
type HealthHandler struct {
	checker    HealthChecker
	instanceID string
	startTime  time.Time
}

// NewHealthHandler constructs a HealthHandler backed by the PostgreSQL pool.
func NewHealthHandler(pool *pgxpool.Pool, instanceID string) *HealthHandler {
	return NewHealthHandlerWithChecker(&pgHealthChecker{pool: pool}, instanceID)
}

// NewHealthHandlerWithChecker constructs a HealthHandler using a custom HealthChecker.
func NewHealthHandlerWithChecker(checker HealthChecker, instanceID string) *HealthHandler {
	return &HealthHandler{
		checker:    checker,
		instanceID: instanceID,
		startTime:  time.Now().UTC(),
	}
}

// Check handles GET /health and GET /health/ready, verifying server and database health.
func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), healthCheckTimeout)
	defer cancel()

	dbStatus, err := h.checker.Check(ctx)

	statusCode := http.StatusOK
	overallStatus := "healthy"
	if err != nil {
		statusCode = http.StatusServiceUnavailable
		overallStatus = "unhealthy"
	}

	c.JSON(statusCode, gin.H{
		"status":         overallStatus,
		"instance_id":    h.instanceID,
		"uptime_seconds": int64(time.Since(h.startTime).Seconds()),
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
		"checks": gin.H{
			"database": dbStatus,
		},
	})
}

// Live handles GET /health/live, confirming the HTTP process is responsive without touching external dependencies.
func (h *HealthHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":         "alive",
		"instance_id":    h.instanceID,
		"uptime_seconds": int64(time.Since(h.startTime).Seconds()),
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	})
}
