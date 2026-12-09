package server

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ha-three-tier-aws/backend/internal/apperror"
	"github.com/ha-three-tier-aws/backend/internal/config"
	"github.com/ha-three-tier-aws/backend/internal/handler"
	"github.com/ha-three-tier-aws/backend/internal/middleware"
)

// NewRouter wires global middleware, health endpoints, and versioned CRUD routes.
func NewRouter(cfg *config.Config, logger *slog.Logger, healthHandler *handler.HealthHandler, itemHandler *handler.ItemHandler) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()
	router.HandleMethodNotAllowed = true

	// Trust proxy headers from edge load balancers when deployed behind Nginx/ALB.
	_ = router.SetTrustedProxies(nil)

	router.Use(
		middleware.RequestContext(cfg.InstanceID),
		middleware.StructuredLogger(logger, cfg.InstanceID),
		middleware.Recovery(logger, cfg.InstanceID),
		middleware.Timeout(cfg.RequestTimeout),
	)

	// Unified 404 / 405 JSON responses.
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, handler.ErrorResponse{
			Error:      apperror.NotFound("route not found"),
			RequestID:  middleware.GetRequestID(c),
			InstanceID: cfg.InstanceID,
		})
	})
	router.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, handler.ErrorResponse{
			Error: &apperror.AppError{
				Code:       "METHOD_NOT_ALLOWED",
				Message:    "HTTP method not allowed on this route",
				StatusCode: http.StatusMethodNotAllowed,
			},
			RequestID:  middleware.GetRequestID(c),
			InstanceID: cfg.InstanceID,
		})
	})

	// Health and readiness probes.
	router.GET("/health", healthHandler.Check)
	router.GET("/health/live", healthHandler.Live)
	router.GET("/health/ready", healthHandler.Check)

	// Application REST API routes.
	v1 := router.Group("/api/v1")
	{
		items := v1.Group("/items")
		{
			items.POST("", itemHandler.Create)
			items.GET("", itemHandler.List)
			items.GET("/:id", itemHandler.GetByID)
			items.PUT("/:id", itemHandler.Update)
			items.DELETE("/:id", itemHandler.Delete)
		}
	}

	return router
}
