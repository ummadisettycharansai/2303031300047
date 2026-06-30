package logger

import "time"

// LogEntry represents a single log entry
type LogEntry struct {
	Stack     string    `json:"stack"`
	Level     string    `json:"level"`
	Package   string    `json:"package"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp,omitempty"`
}
