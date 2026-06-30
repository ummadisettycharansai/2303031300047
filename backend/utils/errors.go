package utils

import "fmt"

// CustomError represents a custom application error
type CustomError struct {
	Code    string
	Message string
	Details string
	Status  int
}

// Error implements the error interface
func (e *CustomError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// NewCustomError creates a new custom error
func NewCustomError(code, message string, status int) *CustomError {
	return &CustomError{
		Code:    code,
		Message: message,
		Status:  status,
	}
}

// NewCustomErrorWithDetails creates a new custom error with details
func NewCustomErrorWithDetails(code, message, details string, status int) *CustomError {
	return &CustomError{
		Code:    code,
		Message: message,
		Details: details,
		Status:  status,
	}
}

// IsCustomError checks if an error is a CustomError
func IsCustomError(err error) (*CustomError, bool) {
	ce, ok := err.(*CustomError)
	return ce, ok
}

// Common errors
var (
	ErrInvalidInput     = NewCustomError("INVALID_INPUT", "Invalid input provided", 400)
	ErrUnauthorized     = NewCustomError("UNAUTHORIZED", "Unauthorized access", 401)
	ErrForbidden        = NewCustomError("FORBIDDEN", "Forbidden", 403)
	ErrNotFound         = NewCustomError("NOT_FOUND", "Resource not found", 404)
	ErrConflict         = NewCustomError("CONFLICT", "Resource conflict", 409)
	ErrValidationFailed = NewCustomError("VALIDATION_FAILED", "Validation failed", 422)
	ErrInternalServer   = NewCustomError("INTERNAL_SERVER_ERROR", "Internal server error", 500)
)
