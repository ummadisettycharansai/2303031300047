package middleware

import (
	"affordmed-backend/logger"
	"affordmed-backend/utils"
	"fmt"

	"github.com/gin-gonic/gin"
)

// RecoveryMiddleware recovers from panics and logs them
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.LogError(logger.MIDDLEWARE, fmt.Sprintf("Recovered from panic: %v", err))

				// Return error response
				c.JSON(500, utils.ErrorResponse{
					Success: false,
					Error: utils.ErrorDetail{
						Code:    "INTERNAL_SERVER_ERROR",
						Message: "An internal server error occurred",
					},
				})
			}
		}()

		c.Next()
	}
}
