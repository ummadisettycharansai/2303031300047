package controllers

import (
	"affordmed-backend/domain"
	"affordmed-backend/logger"
	"affordmed-backend/models"
	"affordmed-backend/repositories"
	"affordmed-backend/services"
	"affordmed-backend/utils"
	"fmt"

	"github.com/gin-gonic/gin"
)

// UserController demonstrates the complete pattern
type UserController struct {
	userService    services.UserService
	userRepository repositories.UserRepository
}

// NewUserController creates a new user controller
func NewUserController(
	userService services.UserService,
	userRepository repositories.UserRepository,
) *UserController {
	return &UserController{
		userService:    userService,
		userRepository: userRepository,
	}
}

// GetUserProfile retrieves the authenticated user's profile
// Demonstrates: Controller -> Service -> Repository -> Domain
func (uc *UserController) GetUserProfile(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "GetUserProfile endpoint called")

	// Extract user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		logger.LogWarn(logger.CONTROLLER, "No user_id in context")
		utils.SendUnauthorized(c, "User not authenticated")
		return
	}

	userIDStr := userID.(string)

	// Validate input
	if userIDStr == "" {
		logger.LogWarn(logger.CONTROLLER, "Empty user ID provided")
		utils.SendBadRequest(c, "Invalid user ID", "")
		return
	}

	// Call service layer (business logic)
	user, err := uc.userService.GetUserByID(userIDStr)
	if err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Failed to fetch user: %v", err))
		utils.SendError(c, 404, "USER_NOT_FOUND", "User not found", "")
		return
	}

	// Apply domain logic
	userDomain := &domain.UserDomain{User: user}
	userInfo := userDomain.GetUserInfo()

	logger.LogInfo(logger.CONTROLLER, fmt.Sprintf("User profile retrieved for: %s", userIDStr))
	utils.SendSuccessOK(c, userInfo, "Profile retrieved successfully")
}

// GetAllUsers retrieves all users
// Only accessible by admin users (demonstrates domain-level authorization)
func (uc *UserController) GetAllUsers(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "GetAllUsers endpoint called")

	// Get user from context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.SendUnauthorized(c, "Authentication required")
		return
	}

	userIDStr := userID.(string)

	// Get current user
	currentUser, err := uc.userService.GetUserByID(userIDStr)
	if err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Failed to verify user: %v", err))
		utils.SendInternalError(c, "Failed to verify user")
		return
	}

	// Check authorization using domain logic
	userDomain := &domain.UserDomain{User: currentUser}
	if !userDomain.HasPermission("read:users") {
		logger.LogWarn(logger.CONTROLLER, fmt.Sprintf("Unauthorized access attempt by: %s", userIDStr))
		utils.SendForbidden(c, "Insufficient permissions")
		return
	}

	// Get all users from repository
	users, err := uc.userRepository.GetAll()
	if err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Failed to fetch users: %v", err))
		utils.SendInternalError(c, "Failed to fetch users")
		return
	}

	logger.LogInfo(logger.CONTROLLER, fmt.Sprintf("Retrieved %d users", len(users)))
	utils.SendSuccessOK(c, users, "Users retrieved successfully")
}

// UpdateProfile updates the user's profile
func (uc *UserController) UpdateProfile(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "UpdateProfile endpoint called")

	userID, exists := c.Get("user_id")
	if !exists {
		utils.SendUnauthorized(c, "Authentication required")
		return
	}

	userIDStr := userID.(string)

	// Parse request body
	var req struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.LogWarn(logger.CONTROLLER, fmt.Sprintf("Invalid request body: %v", err))
		utils.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	// Validate input
	if req.Name == "" || req.Email == "" {
		logger.LogWarn(logger.CONTROLLER, "Missing required fields")
		utils.SendBadRequest(c, "Name and email are required", "")
		return
	}

	// Prepare updates
	updates := map[string]interface{}{
		"name":  req.Name,
		"email": req.Email,
	}

	// Call service to update
	updatedUser, err := uc.userService.UpdateUserProfile(userIDStr, updates)
	if err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Failed to update profile: %v", err))
		utils.SendError(c, 400, "UPDATE_FAILED", "Failed to update profile", "")
		return
	}

	// Save to repository
	if err := uc.userRepository.Update(updatedUser); err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Failed to save updated profile: %v", err))
		utils.SendInternalError(c, "Failed to save changes")
		return
	}

	logger.LogInfo(logger.CONTROLLER, fmt.Sprintf("Profile updated for user: %s", userIDStr))
	utils.SendSuccessOK(c, updatedUser, "Profile updated successfully")
}

// CreateUser creates a new user
// Demonstrates: Validation -> Service -> Repository
func (uc *UserController) CreateUser(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "CreateUser endpoint called")

	var req struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
		Role  string `json:"role" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.LogWarn(logger.CONTROLLER, fmt.Sprintf("Invalid request: %v", err))
		utils.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	// Validate
	if req.Name == "" || req.Email == "" {
		logger.LogWarn(logger.CONTROLLER, "Missing required fields in user creation")
		utils.SendBadRequest(c, "Name, email, and role are required", "")
		return
	}

	// Create user model
	newUser := &models.User{
		ID:    fmt.Sprintf("user_%d", len([]interface{}{})), // In production: use UUID
		Name:  req.Name,
		Email: req.Email,
		Role:  req.Role,
	}

	// Save to repository
	if err := uc.userRepository.Save(newUser); err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Failed to create user: %v", err))
		utils.SendError(c, 400, "CREATE_FAILED", "Failed to create user", "")
		return
	}

	logger.LogInfo(logger.CONTROLLER, fmt.Sprintf("User created: %s", newUser.ID))
	utils.SendSuccessCreated(c, newUser, "User created successfully")
}

// DeleteUser deletes a user
func (uc *UserController) DeleteUser(c *gin.Context) {
	logger.LogInfo(logger.CONTROLLER, "DeleteUser endpoint called")

	userID := c.Param("id")
	if userID == "" {
		logger.LogWarn(logger.CONTROLLER, "No user ID provided for deletion")
		utils.SendBadRequest(c, "User ID is required", "")
		return
	}

	// Check if user exists
	exists, err := uc.userService.ValidateUserExists(userID)
	if err != nil || !exists {
		logger.LogWarn(logger.CONTROLLER, fmt.Sprintf("User not found: %s", userID))
		utils.SendError(c, 404, "USER_NOT_FOUND", "User not found", "")
		return
	}

	// Delete from repository
	if err := uc.userRepository.Delete(userID); err != nil {
		logger.LogError(logger.CONTROLLER, fmt.Sprintf("Failed to delete user: %v", err))
		utils.SendInternalError(c, "Failed to delete user")
		return
	}

	logger.LogInfo(logger.CONTROLLER, fmt.Sprintf("User deleted: %s", userID))
	c.JSON(200, gin.H{
		"success": true,
		"message": "User deleted successfully",
	})
}
