package controllers

import (
	"affordmed-backend/logger"
	"affordmed-backend/utils"

	"github.com/gin-gonic/gin"
)

// GetProfile handles GET /api/v1/profile
func GetProfile(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "Get profile endpoint called")

	token, _ := c.Get("token")

	profile := gin.H{
		"id":            "user_123",
		"name":          "User",
		"email":         "user@example.com",
		"authenticated": token != nil,
	}

	utils.SendSuccessOK(c, profile, "Profile retrieved successfully")
}
