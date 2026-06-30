package controllers

import (
	"affordmed-backend/logger"
	"affordmed-backend/models"
	"affordmed-backend/utils"
	"time"

	"github.com/gin-gonic/gin"
)

// startTime tracks application start time
var startTime = time.Now()

// HealthCheck handles GET /health
func HealthCheck(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "Health check endpoint called")

	uptime := time.Since(startTime).String()

	health := models.HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Uptime:    uptime,
		Version:   "1.0.0",
	}

	utils.SendSuccessOK(c, health, "Application is healthy")
}

// HealthCheckLive handles GET /health/live (liveness probe)
func HealthCheckLive(c *gin.Context) {
	logger.LogDebug(logger.CONTROLLER, "Liveness probe called")

	health := models.HealthStatus{
		Status:    "alive",
		Timestamp: time.Now().UTC(),
	}

	utils.SendSuccessOK(c, health, "Application is alive")
}

// HealthCheckReady handles GET /health/ready (readiness probe)
func HealthCheckReady(c *gin.Context) {
	logger.LogDebug(logger.CONTROLLER, "Readiness probe called")

	health := models.HealthStatus{
		Status:    "ready",
		Timestamp: time.Now().UTC(),
	}

	utils.SendSuccessOK(c, health, "Application is ready")
}

// GetVersion handles GET /api/info/version
func GetVersion(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "Get version endpoint called")

	info := models.AppInfo{
		Name:    "Affordmed Backend API",
		Version: "1.0.0",
		Status:  "active",
	}

	utils.SendSuccessOK(c, info, "Version information retrieved")
}

// GetStatus handles GET /api/v1/status
func GetStatus(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "Get status endpoint called")

	token, _ := c.Get("token")
	status := gin.H{
		"status":    "online",
		"timestamp": time.Now().UTC(),
		"uptime":    time.Since(startTime).String(),
		"has_token": token != nil,
		"message":   "Backend service is operational",
	}

	utils.SendSuccessOK(c, status, "Status retrieved successfully")
}
