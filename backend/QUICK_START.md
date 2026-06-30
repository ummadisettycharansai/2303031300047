# Quick Start Guide - Affordmed Backend API

## 60-Second Setup

```bash
# 1. Navigate to project
cd backend

# 2. Download dependencies (first time only)
go mod download

# 3. Create .env file
cp .env.example .env

# 4. Run the application
go run main.go
```

The server will be running at: **http://localhost:8080**

---

## Test Your Setup

In a new terminal:

```bash
# Test health endpoint
curl http://localhost:8080/health

# Expected response:
# {
#   "success": true,
#   "data": {
#     "status": "healthy",
#     "timestamp": "2024-01-01T12:00:00Z",
#     "uptime": "...",
#     "version": "1.0.0"
#   },
#   "message": "Application is healthy"
# }
```

✅ **If you see this response, the backend is running correctly!**

---

## Common Tasks

### Build Executable

```bash
go build -o affordmed-backend.exe .
./affordmed-backend.exe
```

### Format Code

```bash
go fmt ./...
```

### Run Tests

```bash
go test -v ./...
```

### Check for Issues

```bash
go vet ./...
```

### View Logs

```bash
# Real-time logs
tail -f logs/app.log

# Windows
Get-Content logs/app.log -Wait
```

---

## API Quick Reference

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/health` | No | Health status |
| POST | `/api/v1/auth/register` | No | Register app |
| POST | `/api/v1/auth/authenticate` | No | Get token |
| GET | `/api/v1/profile` | Yes | User profile |
| GET | `/api/v1/status` | Yes | Service status |

---

## Authentication Flow

```bash
# 1. Register (get credentials)
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "2303031300047@paruluniversity.ac.in",
    "name": "Ummadisetty Charan Sai",
    "roll_no": "2303031300047",
    "github": "ummadisettycharansai",
    "access_code": "cJqaEB"
  }'

# Response: {"success":true,"data":{"client_id":"...","client_secret":"..."}}

# 2. Authenticate (get token)
curl -X POST http://localhost:8080/api/v1/auth/authenticate \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "YOUR_CLIENT_ID",
    "client_secret": "YOUR_CLIENT_SECRET"
  }'

# Response: {"success":true,"data":{"access_token":"..."}}

# 3. Use token for protected endpoints
curl http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

---

## Useful Shortcuts

### Using Make

```bash
make build    # Build binary
make run      # Run application
make fmt      # Format code
make tidy     # Tidy dependencies
make all      # Format + Tidy + Build
make clean    # Remove build artifacts
```

### Using Scripts

```bash
# Linux/Mac - full API test
bash test-api.sh

# Windows - basic API test
test-api.bat
```

---

## Troubleshooting

### Issue: "Port 8080 already in use"
```bash
# Use different port
APP_PORT=8081 go run main.go
```

### Issue: "Cannot load .env"
```bash
# Make sure .env exists in project root
ls -la .env

# Copy from example if missing
cp .env.example .env
```

### Issue: "Failed to load configuration"
```bash
# Verify required variables are set
cat .env | grep EMAIL
cat .env | grep ACCESS_CODE
```

### Issue: "External service unavailable"
- Application continues working
- Check logs: `logs/app.log`
- The local logging still works

---

## Documentation

- **Project Overview**: See [README.md](README.md)
- **API Details**: See [API_DOCUMENTATION.md](API_DOCUMENTATION.md)
- **Deployment Guide**: See [DEPLOYMENT.md](DEPLOYMENT.md)
- **Project Structure**: See [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md)
- **Git Setup**: See [GIT_SETUP.md](GIT_SETUP.md)
- **Pre-Submission**: See [SUBMISSION_CHECKLIST.md](SUBMISSION_CHECKLIST.md)

---

## Project Info

- **Language**: Go 1.24+
- **Framework**: Gin Web Framework
- **Version**: 1.0.0
- **Author**: Ummadisetty Charan Sai
- **Roll No**: 2303031300047

---

**Happy coding! 🚀**
