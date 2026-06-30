package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorDetail contains error information
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// SuccessResponse represents a successful API response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message,omitempty"`
}

// ErrorResponse represents an error API response
type ErrorResponse struct {
	Success bool        `json:"success"`
	Error   ErrorDetail `json:"error"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Page    int         `json:"page"`
	Limit   int         `json:"limit"`
	Total   int         `json:"total"`
	Pages   int         `json:"pages"`
}

// SendSuccess sends a successful response
func SendSuccess(c *gin.Context, statusCode int, data interface{}, message string) {
	c.JSON(statusCode, SuccessResponse{
		Success: true,
		Data:    data,
		Message: message,
	})
}

// SendSuccessOK sends a 200 OK response
func SendSuccessOK(c *gin.Context, data interface{}, message string) {
	SendSuccess(c, http.StatusOK, data, message)
}

// SendSuccessCreated sends a 201 Created response
func SendSuccessCreated(c *gin.Context, data interface{}, message string) {
	SendSuccess(c, http.StatusCreated, data, message)
}

// SendError sends an error response
func SendError(c *gin.Context, statusCode int, code, message, details string) {
	c.JSON(statusCode, ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// SendBadRequest sends a 400 Bad Request response
func SendBadRequest(c *gin.Context, message, details string) {
	SendError(c, http.StatusBadRequest, "BAD_REQUEST", message, details)
}

// SendUnauthorized sends a 401 Unauthorized response
func SendUnauthorized(c *gin.Context, message string) {
	SendError(c, http.StatusUnauthorized, "UNAUTHORIZED", message, "")
}

// SendForbidden sends a 403 Forbidden response
func SendForbidden(c *gin.Context, message string) {
	SendError(c, http.StatusForbidden, "FORBIDDEN", message, "")
}

// SendNotFound sends a 404 Not Found response
func SendNotFound(c *gin.Context, message string) {
	SendError(c, http.StatusNotFound, "NOT_FOUND", message, "")
}

// SendConflict sends a 409 Conflict response
func SendConflict(c *gin.Context, message, details string) {
	SendError(c, http.StatusConflict, "CONFLICT", message, details)
}

// SendValidationError sends a 422 Unprocessable Entity response
func SendValidationError(c *gin.Context, message, details string) {
	SendError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", message, details)
}

// SendInternalError sends a 500 Internal Server Error response
func SendInternalError(c *gin.Context, message string) {
	SendError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", message, "")
}

// SendPaginated sends a paginated response
func SendPaginated(c *gin.Context, data interface{}, page, limit, total int) {
	pages := (total + limit - 1) / limit
	c.JSON(http.StatusOK, PaginatedResponse{
		Success: true,
		Data:    data,
		Page:    page,
		Limit:   limit,
		Total:   total,
		Pages:   pages,
	})
}
