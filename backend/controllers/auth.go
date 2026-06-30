package controllers

import (
	"affordmed-backend/auth"
	"affordmed-backend/config"
	"affordmed-backend/logger"
	"affordmed-backend/utils"
	"fmt"

	"github.com/gin-gonic/gin"
)

// Register handles POST /api/v1/auth/register
func Register(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "Register endpoint called")

	cfg, err := config.LoadConfig()
	if err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Failed to load config: %v", err))
		utils.SendInternalError(c, "Failed to load configuration")
		return
	}

	authManager := auth.NewManager(cfg)

	// Attempt registration
	regResp, err := authManager.Register()
	if err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Registration failed: %v", err))
		utils.SendError(c, 400, "REGISTRATION_FAILED", "Registration failed", err.Error())
		return
	}

	logger.LogInfo(logger.CONTROLLER, fmt.Sprintf("Registration successful, clientID: %s", regResp.ClientID))

	response := gin.H{
		"client_id":     regResp.ClientID,
		"client_secret": regResp.ClientSecret,
		"message":       regResp.Message,
	}

	utils.SendSuccessCreated(c, response, "Registration successful")
}

// Authenticate handles POST /api/v1/auth/authenticate
func Authenticate(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "Authenticate endpoint called")

	var req struct {
		ClientID     string `json:"client_id" binding:"required"`
		ClientSecret string `json:"client_secret" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.LogWarn(logger.CONTROLLER, fmt.Sprintf("Invalid authentication request: %v", err))
		utils.SendBadRequest(c, "Invalid request body", err.Error())
		return
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Failed to load config: %v", err))
		utils.SendInternalError(c, "Failed to load configuration")
		return
	}

	authManager := auth.NewManager(cfg)

	// Attempt authentication
	authResp, err := authManager.Authenticate(req.ClientID, req.ClientSecret)
	if err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Authentication failed: %v", err))
		utils.SendError(c, 401, "AUTHENTICATION_FAILED", "Authentication failed", err.Error())
		return
	}

	logger.LogInfo(logger.CONTROLLER, "Authentication successful")

	response := gin.H{
		"access_token": authResp.AccessToken,
		"token_type":   "Bearer",
		"expires_in":   authResp.ExpiresIn,
		"message":      authResp.Message,
	}

	utils.SendSuccessOK(c, response, "Authentication successful")
}
