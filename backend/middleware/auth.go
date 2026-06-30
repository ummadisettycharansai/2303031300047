package middleware

import (
	"affordmed-backend/auth"
	"affordmed-backend/logger"
	"affordmed-backend/utils"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates the Bearer token from the Authorization header
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			logger.LogWarn(logger.MIDDLEWARE, "Missing Authorization header")
			c.JSON(401, utils.ErrorResponse{
				Success: false,
				Error: utils.ErrorDetail{
					Code:    "UNAUTHORIZED",
					Message: "Missing authorization header",
				},
			})
			c.Abort()
			return
		}

		token := auth.ExtractTokenFromHeader(authHeader)
		if token == "" {
			logger.LogWarn(logger.MIDDLEWARE, "Invalid Authorization header format")
			c.JSON(401, utils.ErrorResponse{
				Success: false,
				Error: utils.ErrorDetail{
					Code:    "UNAUTHORIZED",
					Message: "Invalid authorization header format",
				},
			})
			c.Abort()
			return
		}

		// Store token in context for later use
		c.Set("token", token)

		logger.LogDebug(logger.MIDDLEWARE, "Authentication successful")
		c.Next()
	}
}

// OptionalAuthMiddleware tries to extract token but doesn't fail if not present
func OptionalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader != "" {
			token := auth.ExtractTokenFromHeader(authHeader)
			if token != "" {
				c.Set("token", token)
				logger.LogDebug(logger.MIDDLEWARE, "Optional authentication token extracted")
			}
		}

		c.Next()
	}
}
