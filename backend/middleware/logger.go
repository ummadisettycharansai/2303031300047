package middleware

import (
	"affordmed-backend/logger"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggingMiddleware logs incoming HTTP requests
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method
		clientIP := c.ClientIP()

		// Log incoming request
		logger.LogInfo(logger.MIDDLEWARE, fmt.Sprintf("Incoming %s request to %s from %s", method, path, clientIP))

		// Process request
		c.Next()

		// Log request completion
		duration := time.Since(startTime).Milliseconds()
		statusCode := c.Writer.Status()
		responseSize := c.Writer.Size()

		// Determine log level based on status code
		var logLevel logger.LogLevel
		switch {
		case statusCode >= 200 && statusCode < 300:
			logLevel = logger.INFO
			logger.Log(logLevel, logger.MIDDLEWARE, fmt.Sprintf("Request completed: %s %s [%d] in %dms (response size: %d bytes)", method, path, statusCode, duration, responseSize))
		case statusCode >= 300 && statusCode < 400:
			logLevel = logger.INFO
			logger.Log(logLevel, logger.MIDDLEWARE, fmt.Sprintf("Request redirected: %s %s [%d] in %dms", method, path, statusCode, duration))
		case statusCode >= 400 && statusCode < 500:
			logLevel = logger.WARN
			logger.Log(logLevel, logger.MIDDLEWARE, fmt.Sprintf("Request failed: %s %s [%d] in %dms", method, path, statusCode, duration))
		case statusCode >= 500:
			logLevel = logger.ERROR
			logger.Log(logLevel, logger.MIDDLEWARE, fmt.Sprintf("Request error: %s %s [%d] in %dms", method, path, statusCode, duration))
		}

		// Check for errors set in context
		if len(c.Errors) > 0 {
			logger.LogError(logger.MIDDLEWARE, fmt.Sprintf("Request errors: %v", c.Errors))
		}
	}
}
