# Project Structure Documentation

## Overview

The Affordmed Backend API follows **Clean Architecture** with clear separation of concerns. This document explains the purpose of each folder and how they interact.

## Folder Structure

```
backend/
├── cmd/
│   └── server/           # Server entry point (for future use)
│
├── config/               # Configuration Management
│   └── config.go         # Loads environment variables and validates configuration
│
├── models/               # Data Models
│   └── health.go         # Health status and API info models
│
├── domain/               # Domain Entities (placeholder for future use)
│   # Contains business domain models and entities
│
├── controllers/          # HTTP Request Handlers (Layer 1)
│   ├── health.go         # Health check endpoints
│   ├── auth.go           # Authentication endpoints
│   └── profile.go        # User profile endpoints
│
├── services/             # Business Logic (Layer 2)
│   # Service layer for business logic (future)
│
├── repositories/         # Data Access (Layer 3)
│   # Repository pattern for database access (future)
│
├── middleware/           # HTTP Middleware
│   ├── logger.go         # Request/response logging middleware
│   ├── recovery.go       # Panic recovery middleware
│   └── auth.go           # Bearer token validation middleware
│
├── routes/               # Route Definitions
│   └── routes.go         # All API routes are configured here
│
├── utils/                # Utility Functions
│   ├── response.go       # API response formatting helpers
│   ├── errors.go         # Custom error definitions
│   └── validators.go     # Input validation functions
│
├── auth/                 # Authentication Logic
│   ├── auth.go           # Auth manager for registration & authentication
│   └── models.go         # Authentication request/response models
│
├── logger/               # Logging Package
│   ├── logger.go         # Logging implementation with external service integration
│   └── models.go         # Log entry models
│
├── cache/                # Caching Layer (placeholder)
│   # Caching implementations (future)
│
├── db/                   # Database Utilities (placeholder)
│   # Database connection, migrations (future)
│
├── logs/                 # Application Logs
│   # Generated at runtime - contains app.log
│
├── main.go               # Application Entry Point
├── go.mod                # Go module definition
├── go.sum                # Go module checksums
├── .env                  # Environment variables (not in git)
├── .env.example          # Example environment variables
├── .gitignore            # Git ignore rules
│
├── README.md             # Project documentation
├── API_DOCUMENTATION.md  # Complete API reference
├── DEPLOYMENT.md         # Deployment guide
├── PROJECT_STRUCTURE.md  # This file
│
├── Makefile              # Build automation
├── test-api.sh           # Linux/Mac API test script
├── test-api.bat          # Windows API test script
└── Affordmed-API.postman_collection.json  # Postman collection
```

---

## Architecture Layers

### Layer 1: HTTP/API Layer (Controllers)
- **Files**: `controllers/`
- **Responsibility**: Handle HTTP requests and responses
- **Example**: `HealthCheck()` in `health.go`
- **Calls**: Services and utilities
- **Returns**: JSON responses

### Layer 2: Business Logic (Services)
- **Files**: `services/`
- **Responsibility**: Implement business rules
- **Status**: Placeholder for future expansion
- **Would call**: Repositories
- **Would be called by**: Controllers

### Layer 3: Data Access (Repositories)
- **Files**: `repositories/`
- **Responsibility**: Database operations
- **Status**: Placeholder for future expansion
- **Would call**: Database layer
- **Would be called by**: Services

### Cross-Cutting Concerns
- **Middleware**: Request/response processing, logging, authentication
- **Utils**: Response formatting, error handling, validation
- **Logger**: Centralized logging with external service integration
- **Auth**: Authentication logic independent of HTTP layer

---

## Key Files & Their Purposes

### `main.go`
**Purpose**: Application entry point
- Loads configuration
- Initializes logger
- Creates Gin router
- Sets up graceful shutdown
- Starts HTTP server

### `config/config.go`
**Purpose**: Configuration management
- Loads environment variables
- Validates required fields
- Provides configuration helpers

### `logger/logger.go`
**Purpose**: Logging system
- Logs to external service (async)
- Writes to local file (sync)
- Supports 5 log levels: DEBUG, INFO, WARN, ERROR, FATAL
- Thread-safe with mutex

### `controllers/auth.go`
**Purpose**: Authentication endpoints
- `Register()`: Registration endpoint
- `Authenticate()`: Get access token endpoint
- Handles auth logic delegation

### `middleware/logger.go`
**Purpose**: Request/response logging
- Logs incoming requests
- Logs request completion with timing
- Determines log level based on HTTP status

### `middleware/auth.go`
**Purpose**: Bearer token validation
- `AuthMiddleware()`: Required authentication
- `OptionalAuthMiddleware()`: Optional authentication
- Extracts token from Authorization header

### `routes/routes.go`
**Purpose**: Route configuration
- Defines all API endpoints
- Applies middleware
- Groups related endpoints

### `utils/response.go`
**Purpose**: API response formatting
- Success response helpers
- Error response helpers
- Paginated response helpers
- Consistent JSON structure

### `utils/validators.go`
**Purpose**: Input validation
- Email validation
- Phone number validation
- UUID validation
- Password strength validation
- String length validation

---

## Data Flow Example: Registration Request

```
1. Client sends POST request to /api/v1/auth/register
   ↓
2. HTTP Server (Gin) receives request
   ↓
3. Middleware chain:
   - LoggingMiddleware: Logs incoming request
   - RecoveryMiddleware: Catches panics
   ↓
4. Router matches route → calls controllers.Register()
   ↓
5. Controller (controllers/auth.go):
   - logger.LogInfo() → Logs operation start
   - Creates auth.Manager
   - Calls authManager.Register()
   ↓
6. Auth Manager (auth/auth.go):
   - Creates registration payload
   - Makes HTTP POST to external service
   - Handles response
   - logger.LogInfo/Error() → Logs results
   ↓
7. Controller processes response:
   - utils.SendSuccess() → Formats response
   ↓
8. Response sent to client
   ↓
9. LoggingMiddleware logs response (status, timing)
```

---

## Dependency Injection Pattern

The project uses **explicit dependency injection** (not a DI container):

```go
// Example: Creating auth manager with injected config
authManager := auth.NewManager(cfg)

// Example: Creating logger with injected dependencies
logger := logger.NewLogger(logURL, accessToken, logFilePath)
```

Benefits:
- Simple and clear dependencies
- Easy to test (can inject mocks)
- No magic or reflection
- Suitable for a fresher-level project

---

## Environment Variables

See `.env.example` for all available environment variables:

```env
# Application config
APP_NAME, APP_ENV, APP_PORT, APP_DEBUG

# Credentials (REQUIRED for registration)
EMAIL, NAME, ROLL_NO, GITHUB, ACCESS_CODE

# External services
REGISTER_URL, AUTH_URL, LOG_URL

# After registration
CLIENT_ID, CLIENT_SECRET, ACCESS_TOKEN

# Database
DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME

# Logging
LOG_LEVEL, LOG_FILE_PATH

# Server
SERVER_TIMEOUT, MAX_REQUEST_BODY_SIZE
```

---

## Adding New Features

### Adding a New Endpoint

1. **Create controller in `controllers/`**:
```go
func GetUser(c *gin.Context) {
    logger.LogInfo(logger.CONTROLLER, "Get user called")
    // Implementation
}
```

2. **Add route in `routes/routes.go`**:
```go
protected.GET("/api/v1/users/:id", controllers.GetUser)
```

3. **Add to appropriate middleware group**:
   - No auth: Add to public group
   - Requires auth: Add to protected group

### Adding a New Service

1. **Create file in `services/`**:
```go
type UserService struct {
    // dependencies
}
```

2. **Call from controller**:
```go
userService := services.NewUserService(...)
result := userService.GetUser(id)
```

### Adding Database Layer

1. **Create files in `repositories/`**:
```go
type UserRepository struct {
    db *sql.DB
}
```

2. **Create models in `models/`**:
```go
type User struct {
    ID   string
    Name string
}
```

3. **Use from service**:
```go
user := userRepo.FindByID(id)
```

---

## Testing the Application

### Manual Testing

```bash
# Start server
go run main.go

# In another terminal
curl http://localhost:8080/health
```

### Using Scripts

```bash
# Linux/Mac
bash test-api.sh

# Windows
test-api.bat
```

### Using Postman

Import `Affordmed-API.postman_collection.json` into Postman and test all endpoints.

---

## Performance Considerations

1. **Async Logging**: External log service calls are async (non-blocking)
2. **Connection Pooling**: HTTP client is reused
3. **Request Timeouts**: All requests have timeouts configured
4. **Graceful Shutdown**: Server gracefully closes existing connections

---

## Error Handling Strategy

1. **Logging**: All errors are logged with context
2. **Response Format**: All errors follow a consistent JSON structure
3. **HTTP Status Codes**: Appropriate status codes for different error types
4. **Panic Recovery**: Middleware catches and recovers from panics

---

## Future Enhancements

The project is designed to scale with:

1. **Database Layer**: Add repositories and migrate to DB-backed storage
2. **Service Layer**: Move business logic from controllers to services
3. **Advanced Auth**: JWT tokens, role-based access control
4. **Caching**: Redis integration for performance
5. **Monitoring**: Metrics collection and alerting
6. **Rate Limiting**: API rate limiting
7. **Testing**: Unit and integration tests

---

## Code Quality Standards

✅ **Followed in this project**:
- Consistent naming (PascalCase for types, camelCase for functions)
- Short, focused functions
- Clear error messages
- Comprehensive logging
- Input validation
- No hardcoded secrets
- Environment-based configuration
- Clean folder structure
- Single responsibility principle

---

## Useful Commands

```bash
# Format code
go fmt ./...

# Check for issues
go vet ./...

# Build binary
go build .

# Run application
go run main.go

# Download dependencies
go mod download

# Tidy dependencies
go mod tidy

# View all routes (via logging when server starts)
go run main.go

# Check compilation without building
go build -o /dev/null .
```

---

**Document Version**: 1.0.0  
**Project Version**: 1.0.0  
**Last Updated**: 2024
