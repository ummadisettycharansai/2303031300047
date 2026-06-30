package main

import (
	"affordmed-backend/config"
	"affordmed-backend/logger"
	"affordmed-backend/routes"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	version = "1.0.0"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger.Initialize(cfg.LogURL, cfg.AccessToken, cfg.LogFilePath)

	logger.LogInfo(logger.CONFIG, fmt.Sprintf("Starting %s v%s in %s mode", cfg.AppName, version, cfg.AppEnv))

	// Set Gin mode based on environment
	if cfg.IsDevelopment() {
		gin.SetMode(gin.DebugMode)
		logger.LogDebug(logger.CONFIG, "Running in DEBUG mode")
	} else {
		gin.SetMode(gin.ReleaseMode)
		logger.LogInfo(logger.CONFIG, "Running in RELEASE mode")
	}

	// Create Gin router
	router := gin.New()

	// Setup all routes
	routes.SetupRoutes(router)

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      router,
		ReadTimeout:  cfg.ServerTimeout,
		WriteTimeout: cfg.ServerTimeout,
		IdleTimeout:  15 * time.Second,
	}

	// Start server in a goroutine
	serverErrors := make(chan error, 1)
	go func() {
		logger.LogInfo(logger.ROUTE, fmt.Sprintf("Application Started on port %s", cfg.AppPort))
		fmt.Printf("\n===========================================\n")
		fmt.Printf("  %s v%s\n", cfg.AppName, version)
		fmt.Printf("  Environment: %s\n", cfg.AppEnv)
		fmt.Printf("  Server: http://localhost:%s\n", cfg.AppPort)
		fmt.Printf("  Log File: %s\n", cfg.LogFilePath)
		fmt.Printf("===========================================\n\n")
		serverErrors <- srv.ListenAndServe()
	}()

	// Wait for interrupt signal or server error
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-sigChan:
		logger.LogInfo(logger.ROUTE, "Shutdown signal received")
		fmt.Printf("\nShutting down gracefully...\n")
	case err := <-serverErrors:
		if err != http.ErrServerClosed {
			logger.LogFatal(logger.ROUTE, fmt.Sprintf("Server error: %v", err))
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
			os.Exit(1)
		}
	}

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.LogError(logger.ROUTE, fmt.Sprintf("Server shutdown error: %v", err))
		fmt.Fprintf(os.Stderr, "Server shutdown error: %v\n", err)
		os.Exit(1)
	}

	logger.LogInfo(logger.ROUTE, "Server stopped")
	fmt.Printf("Server stopped gracefully\n")
}
