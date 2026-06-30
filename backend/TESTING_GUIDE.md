# Testing Guide

## Unit Testing

### Testing a Service

```go
package services

import (
	"testing"
	"affordmed-backend/models"
)

// Mock repository for testing
type MockUserRepository struct {
	GetByIDFn func(userID string) (*models.User, error)
}

func (m *MockUserRepository) GetByID(userID string) (*models.User, error) {
	return m.GetByIDFn(userID)
}

// Test service
func TestGetUserByID(t *testing.T) {
	mockRepo := &MockUserRepository{
		GetByIDFn: func(userID string) (*models.User, error) {
			if userID == "123" {
				return &models.User{
					ID:    "123",
					Name:  "John Doe",
					Email: "john@example.com",
					Role:  "user",
				}, nil
			}
			return nil, errors.New("user not found")
		},
	}

	service := &userService{} // In production, inject the repo
	user, err := mockRepo.GetByID("123")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if user.ID != "123" {
		t.Errorf("Expected user ID 123, got %s", user.ID)
	}
}
```

### Testing a Repository

```go
package repositories

import "testing"

func TestUserRepositoryGetByID(t *testing.T) {
	repo := NewUserRepository()

	// Create test user
	testUser := &models.User{
		ID:    "test-123",
		Name:  "Test User",
		Email: "test@example.com",
		Role:  "user",
	}

	// Save user
	err := repo.Save(testUser)
	if err != nil {
		t.Fatalf("Failed to save user: %v", err)
	}

	// Retrieve user
	retrieved, err := repo.GetByID("test-123")
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}

	if retrieved.Name != testUser.Name {
		t.Errorf("Expected name %s, got %s", testUser.Name, retrieved.Name)
	}
}
```

## Integration Testing

### Testing API Endpoints

```go
package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterEndpoint(t *testing.T) {
	// Create test request
	payload := map[string]string{
		"email":       "test@example.com",
		"name":        "Test User",
		"roll_no":     "123456",
		"github":      "testuser",
		"access_code": "ABC123",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(
		"POST",
		"/api/v1/auth/register",
		bytes.NewBuffer(body),
	)
	req.Header.Set("Content-Type", "application/json")

	// Record response
	w := httptest.NewRecorder()

	// Call handler (would normally go through router)
	// handler(w, req)

	// Verify response
	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if !resp["success"].(bool) {
		t.Error("Expected success=true in response")
	}
}
```

## Manual Testing

### Using cURL

```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "2303031300047@paruluniversity.ac.in",
    "name": "Ummadisetty Charan Sai",
    "roll_no": "2303031300047",
    "github": "ummadisettycharansai",
    "access_code": "cJqaEB"
  }'

# Authenticate
curl -X POST http://localhost:8080/api/v1/auth/authenticate \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "YOUR_CLIENT_ID",
    "client_secret": "YOUR_CLIENT_SECRET"
  }'

# Get profile (with token)
curl http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Health check
curl http://localhost:8080/health
```

### Using Postman

1. Import `Affordmed-API.postman_collection.json`
2. Set variables:
   - `base_url`: http://localhost:8080
   - `client_id`: (obtained from registration)
   - `client_secret`: (obtained from registration)
   - `access_token`: (obtained from authentication)
3. Run requests in sequence

## Automated Testing

### Test Script (bash)

```bash
#!/bin/bash

BASE_URL="http://localhost:8080"

echo "Testing Affordmed Backend..."

# Test 1: Health check
echo "1. Testing health endpoint..."
curl -s $BASE_URL/health | jq .

# Test 2: Register
echo "2. Testing registration..."
REGISTER_RESPONSE=$(curl -s -X POST $BASE_URL/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "name": "Test User",
    "roll_no": "123456",
    "github": "testuser",
    "access_code": "ABC123"
  }')

echo $REGISTER_RESPONSE | jq .

CLIENT_ID=$(echo $REGISTER_RESPONSE | jq -r '.data.client_id')
CLIENT_SECRET=$(echo $REGISTER_RESPONSE | jq -r '.data.client_secret')

echo "Client ID: $CLIENT_ID"
echo "Client Secret: $CLIENT_SECRET"

# Test 3: Authenticate
echo "3. Testing authentication..."
AUTH_RESPONSE=$(curl -s -X POST $BASE_URL/api/v1/auth/authenticate \
  -H "Content-Type: application/json" \
  -d "{
    \"client_id\": \"$CLIENT_ID\",
    \"client_secret\": \"$CLIENT_SECRET\"
  }")

echo $AUTH_RESPONSE | jq .

ACCESS_TOKEN=$(echo $AUTH_RESPONSE | jq -r '.data.access_token')
echo "Access Token: $ACCESS_TOKEN"

# Test 4: Get profile
echo "4. Testing protected endpoint..."
curl -s $BASE_URL/api/v1/profile \
  -H "Authorization: Bearer $ACCESS_TOKEN" | jq .

# Test 5: Get status
echo "5. Testing status endpoint..."
curl -s $BASE_URL/api/v1/status \
  -H "Authorization: Bearer $ACCESS_TOKEN" | jq .

echo "All tests completed!"
```

## Load Testing

### Using Apache Bench

```bash
# Test health endpoint with 1000 requests
ab -n 1000 -c 10 http://localhost:8080/health

# Results show:
# - Requests per second
# - Time per request
# - Failed requests
```

### Using wrk

```bash
# Install: brew install wrk

# Test with 100 concurrent connections for 30 seconds
wrk -t 4 -c 100 -d 30s http://localhost:8080/health

# Results show throughput and latency
```

## Debugging

### Enable Debug Logging

Set `APP_ENV=development` in `.env`:

```
APP_ENV=development
LOG_LEVEL=debug
```

This will:
- Print all debug logs
- Show detailed error messages
- Display request/response details

### Check Logs

```bash
# View application logs
tail -f logs/app.log

# Search for errors
grep "ERROR" logs/app.log

# Search for specific user
grep "user_123" logs/app.log
```

### Use Postman Console

In Postman:
1. Open Console (bottom-left)
2. See request/response details
3. View cookies and headers

## Common Test Scenarios

### Test 1: Happy Path
1. Health check ✓
2. Register ✓
3. Authenticate ✓
4. Get profile ✓
5. Get status ✓

### Test 2: Error Handling
1. Register with invalid email (expect 400)
2. Authenticate with wrong credentials (expect 401)
3. Access protected endpoint without token (expect 401)
4. Invalid JSON (expect 400)

### Test 3: Performance
1. Run 100 health checks (should complete in <1 second)
2. Run 50 concurrent registrations (check for race conditions)
3. Run 100 profile requests with different tokens

### Test 4: Edge Cases
1. Empty request body
2. Missing required fields
3. Very long strings (> 1000 chars)
4. SQL injection attempts (if using database)
5. XSS attempts in request data

## Continuous Integration

### GitHub Actions Example

```yaml
name: Test

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - uses: actions/setup-go@v2
        with:
          go-version: 1.24
      - run: go fmt ./...
      - run: go vet ./...
      - run: go test ./...
      - run: go build -o app .
```

## Best Practices

✅ **Unit test each layer** (controller, service, repository)  
✅ **Mock external dependencies** (database, APIs)  
✅ **Test error cases** (not just happy paths)  
✅ **Test edge cases** (empty values, very large inputs)  
✅ **Use table-driven tests** (multiple test cases in one test)  
✅ **Keep tests isolated** (no dependencies between tests)  
✅ **Automate tests** (run in CI/CD pipeline)  
✅ **Monitor coverage** (aim for >80% code coverage)  

## Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with detailed coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run specific test
go test -run TestGetUserByID ./services

# Run with verbose output
go test -v ./...
```

## Troubleshooting

### Tests fail locally but pass in CI
- Check Go version (must be 1.24+)
- Check environment variables (.env.example)
- Check database connection (if using DB)

### Tests are slow
- Mock external services
- Reduce test data size
- Run tests in parallel: `go test -race ./...`

### Intermittent failures
- Check for race conditions (use `-race` flag)
- Check for timing issues (use mocks instead of sleeps)
- Check for shared state between tests

## Next Steps

1. Write unit tests for each new feature
2. Set up continuous integration
3. Monitor test coverage
4. Add integration tests for critical paths
5. Automate load testing
