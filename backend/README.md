# Affordmed Backend API

A production-grade Go backend application for the Affordmed Campus Hiring Backend Assessment.

## Project Information

- **Name**: Affordmed Backend API
- **Version**: 1.0.0
- **Language**: Go 1.24+
- **Framework**: Gin Web Framework
- **Architecture**: Clean Architecture with Repository Pattern
- **Author**: Ummadisetty Charan Sai
- **Roll No**: 2303031300047
- **GitHub**: ummadisettycharansai

## Features

✅ Clean Architecture with Dependency Injection  
✅ Centralized Logging with External Service Integration  
✅ Bearer Token Authentication  
✅ Error Handling & Validation  
✅ Request/Response Middleware  
✅ Recovery Middleware for Panic Handling  
✅ Graceful Shutdown  
✅ Environment-based Configuration  
✅ Structured Logging (Info, Debug, Warn, Error, Fatal)  

## Project Structure

```
backend/
├── cmd/
│   └── server/           # Server entry point (if needed)
├── config/               # Configuration management
│   └── config.go         # Config loader and validator
├── controllers/          # HTTP request handlers
│   ├── health.go         # Health check endpoints
│   ├── auth.go           # Authentication endpoints
│   └── profile.go        # User profile endpoints
├── services/             # Business logic layer
├── repositories/         # Data access layer
├── middleware/           # HTTP middleware
│   ├── logger.go         # Request/response logging
│   ├── recovery.go       # Panic recovery
│   └── auth.go           # Bearer token validation
├── routes/               # Route definitions
│   └── routes.go         # All API routes
├── models/               # Domain models
│   └── health.go         # Health and status models
├── utils/                # Utility functions
│   ├── response.go       # API response formatters
│   ├── errors.go         # Error handling
│   └── validators.go     # Input validation
├── auth/                 # Authentication logic
│   ├── auth.go           # Auth manager
│   └── models.go         # Auth data models
├── logger/               # Logging package
│   ├── logger.go         # Logger implementation
│   └── models.go         # Log entry models
├── domain/               # Domain entities (optional)
├── cache/                # Caching layer (optional)
├── db/                   # Database utilities
├── logs/                 # Application logs
├── main.go               # Application entry point
├── go.mod                # Go module definition
├── .env                  # Environment variables
├── .env.example          # Example environment variables
├── .gitignore            # Git ignore rules
└── README.md             # Project documentation
```

## Installation

### Prerequisites

- Go 1.24 or higher
- Git

### Setup Steps

1. **Clone or navigate to the project directory**

   ```bash
   cd backend
   ```

2. **Create .env file** (copy from .env.example)

   ```bash
   cp .env.example .env
   ```

3. **Update .env with your credentials**

   - EMAIL: Your email
   - ACCESS_CODE: Your access code
   - Other configuration as needed

4. **Download dependencies**

   ```bash
   go mod download
   go mod tidy
   ```

5. **Create logs directory**

   ```bash
   mkdir -p logs
   ```

## Configuration

All configuration is managed through environment variables in `.env` file.

### Key Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_NAME` | Application name | `affordmed-backend` |
| `APP_ENV` | Environment (development/production) | `development` |
| `APP_PORT` | Server port | `8080` |
| `APP_DEBUG` | Debug mode | `true` |
| `EMAIL` | User email (REQUIRED) | - |
| `ACCESS_CODE` | Registration access code (REQUIRED) | - |
| `LOG_LEVEL` | Log level (debug/info/warn/error/fatal) | `info` |
| `LOG_FILE_PATH` | Log file path | `./logs/app.log` |

## Running the Application

### Development Mode

```bash
go run main.go
```

The server will start on `http://localhost:8080`

### Production Build

```bash
go build -o affordmed-backend .
./affordmed-backend
```

## API Endpoints

### Health Check (No Auth Required)

- `GET /health` - Health status
- `GET /health/live` - Liveness probe
- `GET /health/ready` - Readiness probe

### Info (No Auth Required)

- `GET /api/info/version` - API version

### Authentication (No Auth Required)

- `POST /api/v1/auth/register` - Register application
- `POST /api/v1/auth/authenticate` - Get access token

### Protected Endpoints (Requires Bearer Token)

- `GET /api/v1/profile` - Get user profile
- `GET /api/v1/status` - Get service status

## Authentication

### Registration Flow

1. Call `POST /api/v1/auth/register` to register
2. Save the `client_id` and `client_secret`
3. Use these credentials for authentication

### Getting Access Token

```bash
curl -X POST http://localhost:8080/api/v1/auth/authenticate \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "your_client_id",
    "client_secret": "your_client_secret"
  }'
```

### Using Access Token

```bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer your_access_token"
```

## Logging

The application uses structured logging with multiple severity levels:

- **DEBUG**: Detailed information for debugging
- **INFO**: General informational messages
- **WARN**: Warning messages for potential issues
- **ERROR**: Error messages
- **FATAL**: Fatal errors

Logs are:
1. Sent to external logging service (if configured)
2. Written to local file (`./logs/app.log`)

### Log Packages

- `cache` - Cache operations
- `controller` - HTTP handlers
- `db` - Database operations
- `domain` - Domain logic
- `handler` - Request handlers
- `repository` - Data access
- `route` - Route definitions
- `service` - Business logic
- `auth` - Authentication
- `config` - Configuration
- `middleware` - HTTP middleware
- `utils` - Utilities

## Error Handling

All errors return structured JSON responses:

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Error message",
    "details": "Additional details (optional)"
  }
}
```

## Input Validation

The application validates:
- Required fields
- Email format
- Phone number format
- UUID format
- String length
- Password strength
- Empty values

## Development Guidelines

### Code Standards

- ✅ Use dependency injection
- ✅ Follow repository pattern
- ✅ Separate concerns (controller → service → repository)
- ✅ Use environment variables for configuration
- ✅ Implement proper error handling
- ✅ Always validate input
- ✅ Use structured logging
- ✅ Add proper HTTP status codes
- ✅ Implement graceful shutdown
- ✅ Use context timeouts

### Folder Purposes

| Folder | Purpose |
|--------|---------|
| `config/` | Configuration loading and management |
| `controllers/` | HTTP request handlers |
| `services/` | Business logic implementation |
| `repositories/` | Data access layer |
| `middleware/` | HTTP middleware |
| `routes/` | API route definitions |
| `models/` | Domain entities and models |
| `utils/` | Common utilities and helpers |
| `auth/` | Authentication logic |
| `logger/` | Logging implementation |
| `domain/` | Domain-driven design entities |
| `cache/` | Caching layer |
| `db/` | Database utilities |
| `logs/` | Application log files |

## Git Workflow

### Commit Messages

Use clear, descriptive commit messages:

```
Initial project setup
Added logging middleware
Implemented authentication
Completed Question 1
Completed Question 2
Added tests
Final cleanup
```

## Troubleshooting

### Cannot load config

- Ensure `.env` file exists in the project root
- Check that EMAIL and ACCESS_CODE are set
- Verify environment variable format

### Logging not working

- Check `LOG_URL` is accessible
- Verify `ACCESS_TOKEN` is set (after authentication)
- Ensure `./logs/` directory exists and is writable

### Port already in use

- Change `APP_PORT` in `.env` file
- Or kill the process using the port

## Performance Considerations

- Connection pooling for database (when added)
- Request timeout: 30 seconds
- Graceful shutdown with 15-second timeout
- Panic recovery middleware
- Structured logging with async external service calls

## Security Practices

- ✅ Never hardcode secrets
- ✅ Store secrets in `.env` (not in .gitignore checked files)
- ✅ Use Bearer token authentication
- ✅ Validate all input
- ✅ Proper error messages (no sensitive data leaks)
- ✅ Timeout on all requests
- ✅ Graceful error handling

## Testing

Add tests using Go's built-in testing framework:

```bash
go test ./...
```

## Building for Production

```bash
# Build
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o affordmed-backend .

# Run
./affordmed-backend
```

## License

This project is created for Affordmed Campus Hiring Assessment.

## Support

For issues or questions, contact the development team.

---

**Last Updated**: 2024  
**Version**: 1.0.0
