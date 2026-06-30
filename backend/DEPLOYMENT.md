# Deployment Guide - Affordmed Backend API

## Table of Contents
- [Quick Start](#quick-start)
- [Local Development](#local-development)
- [Production Build](#production-build)
- [Docker Deployment](#docker-deployment)
- [Troubleshooting](#troubleshooting)

---

## Quick Start

### Prerequisites
- Go 1.24 or higher
- Git
- curl (for testing)

### Setup (2 minutes)

```bash
# 1. Navigate to project
cd backend

# 2. Copy environment file
cp .env.example .env

# 3. Update .env with your credentials (optional for dev)
# Important: EMAIL and ACCESS_CODE are required

# 4. Download dependencies
go mod tidy

# 5. Run the application
go run main.go
```

The server will start on `http://localhost:8080`

### Test the Application

**Health Check:**
```bash
curl http://localhost:8080/health
```

**Full test suite (Linux/Mac):**
```bash
bash test-api.sh
```

**Full test suite (Windows):**
```bash
test-api.bat
```

---

## Local Development

### Directory Navigation

```bash
# Go to backend directory
cd backend
```

### Development Commands

```bash
# Format code
go fmt ./...

# Check code quality
go vet ./...

# Run application with hot reload (install air first)
go install github.com/cosmtrek/air@latest
air

# Build executable
go build -o affordmed-backend.exe .

# Run tests
go test -v ./...

# See all available commands
make help
```

### Use Makefile (Recommended)

```bash
# Build
make build

# Run
make run

# Format & Tidy
make fmt
make tidy

# All checks
make all

# Clean
make clean
```

### Environment Setup

Create `.env` file in the project root:

```env
# Application
APP_NAME=affordmed-backend
APP_ENV=development
APP_PORT=8080

# Credentials (REQUIRED)
EMAIL=2303031300047@paruluniversity.ac.in
ACCESS_CODE=cJqaEB

# External Services
REGISTER_URL=http://4.224.186.213/evaluation-service/register
AUTH_URL=http://4.224.186.213/evaluation-service/auth
LOG_URL=http://4.224.186.213/evaluation-service/logs

# Logger
LOG_LEVEL=info
LOG_FILE_PATH=./logs/app.log

# Server
SERVER_TIMEOUT=30s
```

---

## Production Build

### Build for Linux Server

```bash
# Build for Linux
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o affordmed-backend .

# Build for Windows
go build -ldflags="-w -s" -o affordmed-backend.exe .

# Build for macOS
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-w -s" -o affordmed-backend .
```

### Run in Production

```bash
# Create logs directory
mkdir -p logs

# Set production environment
export APP_ENV=production

# Run the binary
./affordmed-backend
```

### Configure with Systemd (Linux)

Create `/etc/systemd/system/affordmed.service`:

```ini
[Unit]
Description=Affordmed Backend API
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/affordmed
ExecStart=/opt/affordmed/affordmed-backend
Restart=always
RestartSec=10
StandardOutput=append:/var/log/affordmed/app.log
StandardError=append:/var/log/affordmed/error.log

[Install]
WantedBy=multi-user.target
```

Then enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable affordmed
sudo systemctl start affordmed
sudo systemctl status affordmed
```

### Nginx Reverse Proxy Configuration

```nginx
upstream affordmed_backend {
    server localhost:8080;
}

server {
    listen 80;
    server_name api.affordmed.com;

    client_max_body_size 10M;

    location / {
        proxy_pass http://affordmed_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 30s;
        proxy_connect_timeout 30s;
    }

    # Health check endpoint (no logging)
    location /health {
        proxy_pass http://affordmed_backend;
        access_log off;
    }
}
```

---

## Docker Deployment

### Create Dockerfile

```dockerfile
# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o affordmed-backend .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/affordmed-backend .

# Create logs directory
RUN mkdir -p logs

# Copy .env (or use at runtime)
COPY .env.example .env

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run application
CMD ["./affordmed-backend"]
```

### Create docker-compose.yml

```yaml
version: '3.8'

services:
  affordmed-backend:
    build: .
    ports:
      - "8080:8080"
    environment:
      APP_ENV: production
      APP_PORT: 8080
      EMAIL: 2303031300047@paruluniversity.ac.in
      ACCESS_CODE: cJqaEB
      LOG_LEVEL: info
    volumes:
      - ./logs:/app/logs
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 10s
```

### Build and Run with Docker

```bash
# Build image
docker build -t affordmed-backend:latest .

# Run container
docker run -p 8080:8080 \
  -e EMAIL=2303031300047@paruluniversity.ac.in \
  -e ACCESS_CODE=cJqaEB \
  -e LOG_LEVEL=info \
  affordmed-backend:latest

# Or use docker-compose
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down
```

---

## Monitoring

### Check Application Status

```bash
# Basic health check
curl http://localhost:8080/health

# Liveness probe
curl http://localhost:8080/health/live

# Readiness probe
curl http://localhost:8080/health/ready
```

### View Logs

```bash
# Real-time logs (Linux)
tail -f logs/app.log

# Windows
Get-Content logs/app.log -Wait

# Docker
docker logs -f <container_id>
```

### Monitor Performance

```bash
# Check port usage
lsof -i :8080  # Linux/Mac

# Windows
netstat -ano | findstr :8080
```

---

## Troubleshooting

### Port Already in Use

```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>

# Or use different port
APP_PORT=8081 go run main.go
```

### Cannot Load .env File

```bash
# Ensure .env exists in project root
ls -la .env

# Check .env is readable
cat .env
```

### Logging Service Unavailable

- The application will continue running
- Logs are still written to local file
- Check `./logs/app.log` for details

### Registration/Authentication Fails

- Verify external service is accessible
- Check EMAIL and ACCESS_CODE in .env
- Review `./logs/app.log` for error details

### Dependency Issues

```bash
# Update dependencies
go get -u ./...

# Verify dependencies
go mod verify

# Clean cache
go clean -modcache
```

---

## Performance Tuning

### Increase Connection Pool

Edit `main.go`:
```go
srv := &http.Server{
    MaxHeaderBytes: 1 << 20,  // 1MB
}
```

### Adjust Timeouts

Update `.env`:
```env
SERVER_TIMEOUT=60s
```

### Monitor Resource Usage

```bash
# Linux
top -p $(pgrep affordmed-backend)

# macOS
ps aux | grep affordmed-backend
```

---

## Security Checklist

- [ ] Never commit `.env` to Git
- [ ] Use strong access tokens
- [ ] Enable HTTPS/TLS in production
- [ ] Use firewall rules
- [ ] Regular dependency updates: `go get -u ./...`
- [ ] Monitor logs for suspicious activity
- [ ] Implement rate limiting (future)
- [ ] Add API key rotation (future)

---

## Backup & Recovery

### Backup Logs

```bash
# Backup logs before rotation
cp logs/app.log logs/app.$(date +%Y%m%d_%H%M%S).log

# Archive old logs
tar -czf logs/archive.tar.gz logs/app.*.log
```

### Database Backup (Future)

```bash
# PostgreSQL backup (when added)
pg_dump affordmed > backup.sql
```

---

## Support & Contact

For issues:
1. Check `./logs/app.log`
2. Review [README.md](README.md)
3. Review [API_DOCUMENTATION.md](API_DOCUMENTATION.md)
4. Contact development team

---

**Version**: 1.0.0  
**Last Updated**: 2024
