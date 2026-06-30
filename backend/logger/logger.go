package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogLevel represents the severity level of a log
type LogLevel string

const (
	DEBUG LogLevel = "debug"
	INFO  LogLevel = "info"
	WARN  LogLevel = "warn"
	ERROR LogLevel = "error"
	FATAL LogLevel = "fatal"
)

// Package represents allowed log packages
type Package string

const (
	CACHE      Package = "cache"
	CONTROLLER Package = "controller"
	CRON_JOB   Package = "cron_job"
	DB         Package = "db"
	DOMAIN     Package = "domain"
	HANDLER    Package = "handler"
	REPOSITORY Package = "repository"
	ROUTE      Package = "route"
	SERVICE    Package = "service"
	AUTH       Package = "auth"
	CONFIG     Package = "config"
	MIDDLEWARE Package = "middleware"
	UTILS      Package = "utils"
)

// Stack represents the stack (backend/frontend)
const STACK = "backend"

// Logger manages application logging
type Logger struct {
	logURL      string
	accessToken string
	logFile     string
	mu          sync.Mutex
	httpClient  *http.Client
}

// NewLogger creates a new logger instance
func NewLogger(logURL, accessToken, logFilePath string) *Logger {
	// Ensure log directory exists
	logDir := filepath.Dir(logFilePath)
	if logDir != "" && logDir != "." {
		os.MkdirAll(logDir, 0755)
	}

	return &Logger{
		logURL:      logURL,
		accessToken: accessToken,
		logFile:     logFilePath,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Log sends a log entry to the external logging service
// It also writes to a local file for backup
func (l *Logger) Log(level LogLevel, pkg Package, message string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Create log entry
	logEntry := &LogEntry{
		Stack:     STACK,
		Level:     string(level),
		Package:   string(pkg),
		Message:   message,
		Timestamp: time.Now().UTC(),
	}

	// Send to external service (async to avoid blocking)
	go l.sendToExternalService(logEntry)

	// Write to local file
	l.writeToFile(logEntry)
}

// LogDebug logs a debug message
func (l *Logger) LogDebug(pkg Package, message string) {
	l.Log(DEBUG, pkg, message)
}

// LogInfo logs an info message
func (l *Logger) LogInfo(pkg Package, message string) {
	l.Log(INFO, pkg, message)
}

// LogWarn logs a warning message
func (l *Logger) LogWarn(pkg Package, message string) {
	l.Log(WARN, pkg, message)
}

// LogError logs an error message
func (l *Logger) LogError(pkg Package, message string) {
	l.Log(ERROR, pkg, message)
}

// LogFatal logs a fatal message
func (l *Logger) LogFatal(pkg Package, message string) {
	l.Log(FATAL, pkg, message)
}

// sendToExternalService sends the log to the external logging service
func (l *Logger) sendToExternalService(entry *LogEntry) {
	if l.logURL == "" || l.accessToken == "" {
		return // Skip if not configured
	}

	payload := map[string]interface{}{
		"stack":   entry.Stack,
		"level":   entry.Level,
		"package": entry.Package,
		"message": entry.Message,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		l.writeToFileError(fmt.Sprintf("Failed to marshal log: %v", err))
		return
	}

	req, err := http.NewRequest("POST", l.logURL, bytes.NewBuffer(jsonData))
	if err != nil {
		l.writeToFileError(fmt.Sprintf("Failed to create request: %v", err))
		return
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", l.accessToken))

	// Send request
	resp, err := l.httpClient.Do(req)
	if err != nil {
		l.writeToFileError(fmt.Sprintf("Failed to send log to external service: %v", err))
		return
	}
	defer resp.Body.Close()

	// Read response (usually not used, but good practice)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		l.writeToFileError(fmt.Sprintf("External logging service returned %d: %s", resp.StatusCode, string(body)))
	}
}

// writeToFile writes the log entry to a local file
func (l *Logger) writeToFile(entry *LogEntry) {
	file, err := os.OpenFile(l.logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return // Silently fail - don't want logging to crash the app
	}
	defer file.Close()

	logLine := fmt.Sprintf("[%s] [%s] [%s] %s\n",
		entry.Timestamp.Format(time.RFC3339),
		entry.Level,
		entry.Package,
		entry.Message,
	)

	file.WriteString(logLine)
}

// writeToFileError writes an error message to the log file
func (l *Logger) writeToFileError(message string) {
	file, err := os.OpenFile(l.logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer file.Close()

	logLine := fmt.Sprintf("[%s] [%s] [%s] %s\n",
		time.Now().UTC().Format(time.RFC3339),
		ERROR,
		"logger",
		message,
	)

	file.WriteString(logLine)
}

// Global logger instance
var globalLogger *Logger

// Initialize sets the global logger instance
func Initialize(logURL, accessToken, logFilePath string) {
	globalLogger = NewLogger(logURL, accessToken, logFilePath)
}

// GetLogger returns the global logger instance
func GetLogger() *Logger {
	if globalLogger == nil {
		globalLogger = NewLogger("", "", "./logs/app.log")
	}
	return globalLogger
}

// Convenience functions for global logger
func Log(level LogLevel, pkg Package, message string) {
	GetLogger().Log(level, pkg, message)
}

func LogDebug(pkg Package, message string) {
	GetLogger().LogDebug(pkg, message)
}

func LogInfo(pkg Package, message string) {
	GetLogger().LogInfo(pkg, message)
}

func LogWarn(pkg Package, message string) {
	GetLogger().LogWarn(pkg, message)
}

func LogError(pkg Package, message string) {
	GetLogger().LogError(pkg, message)
}

func LogFatal(pkg Package, message string) {
	GetLogger().LogFatal(pkg, message)
}
