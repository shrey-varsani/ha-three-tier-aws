package router

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ha-three-tier-aws/internal/apperror"
	"github.com/ha-three-tier-aws/internal/config"
	"github.com/ha-three-tier-aws/internal/handler"
	"github.com/ha-three-tier-aws/internal/middleware"
)

// New wires global middleware, health probes, and versioned API routes.
func New(cfg *config.Config, logger *slog.Logger, healthHandler *handler.HealthHandler, itemHandler *handler.ItemHandler) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	r := gin.New()
	r.HandleMethodNotAllowed = true
	_ = r.SetTrustedProxies(nil)

	r.Use(
		middleware.RequestContext(cfg.InstanceID),
		middleware.CORS(cfg.CORSAllowedOrigins),
		middleware.StructuredLogger(logger, cfg.InstanceID),
		middleware.Recovery(logger, cfg.InstanceID),
		middleware.Timeout(cfg.RequestTimeout),
	)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, handler.ErrorResponse{
			Error:      apperror.NotFound("route not found"),
			RequestID:  middleware.GetRequestID(c),
			InstanceID: cfg.InstanceID,
		})
	})
	r.NoMethod(func(c *gin.Context) {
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
	r.GET("/health", healthHandler.Ready)
	r.GET("/health/live", healthHandler.Live)
	r.GET("/health/ready", healthHandler.Ready)

	// Application REST API routes.
	v1 := r.Group("/api/v1")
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

	return r
}
