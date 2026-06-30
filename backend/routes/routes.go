package routes

import (
	"affordmed-backend/controllers"
	"affordmed-backend/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all application routes
func SetupRoutes(router *gin.Engine) {
	// Apply global middleware
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.LoggingMiddleware())

	// Health check routes (no auth required)
	health := router.Group("/health")
	{
		health.GET("", controllers.HealthCheck)
		health.GET("/live", controllers.HealthCheckLive)
		health.GET("/ready", controllers.HealthCheckReady)
	}

	// API info routes
	apiInfo := router.Group("/api/info")
	{
		apiInfo.GET("/version", controllers.GetVersion)
	}

	// Authentication routes (no protected endpoints here for registration/auth)
	authRoutes := router.Group("/api/v1/auth")
	{
		authRoutes.POST("/register", controllers.Register)
		authRoutes.POST("/authenticate", controllers.Authenticate)
	}

	// Protected routes (require authentication)
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware())
	{
		// User endpoints can be added here
		protected.GET("/profile", controllers.GetProfile)

		// Status endpoints
		protected.GET("/status", controllers.GetStatus)
	}

	// Setup graceful shutdown timeout
	_ = 30 * time.Second
}
