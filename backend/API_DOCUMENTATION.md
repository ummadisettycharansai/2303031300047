# Affordmed Backend API - Documentation

## Base URL

```
http://localhost:8080
```

## Response Format

All responses follow a consistent JSON format.

### Success Response

```json
{
  "success": true,
  "data": {},
  "message": "Operation successful"
}
```

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Error message",
    "details": "Additional details"
  }
}
```

## Endpoints

---

## Health & Status Endpoints

### 1. Health Check

**Endpoint**: `GET /health`

**Authentication**: Not required

**Description**: Get current health status of the application

**Response**: 200 OK

```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "timestamp": "2024-01-01T12:00:00Z",
    "uptime": "2h30m45s",
    "version": "1.0.0"
  },
  "message": "Application is healthy"
}
```

---

### 2. Liveness Probe

**Endpoint**: `GET /health/live`

**Authentication**: Not required

**Description**: Check if application is alive (for orchestration tools)

**Response**: 200 OK

```json
{
  "success": true,
  "data": {
    "status": "alive",
    "timestamp": "2024-01-01T12:00:00Z"
  },
  "message": "Application is alive"
}
```

---

### 3. Readiness Probe

**Endpoint**: `GET /health/ready`

**Authentication**: Not required

**Description**: Check if application is ready to accept requests

**Response**: 200 OK

```json
{
  "success": true,
  "data": {
    "status": "ready",
    "timestamp": "2024-01-01T12:00:00Z"
  },
  "message": "Application is ready"
}
```

---

### 4. Get Version

**Endpoint**: `GET /api/info/version`

**Authentication**: Not required

**Description**: Get API version information

**Response**: 200 OK

```json
{
  "success": true,
  "data": {
    "name": "Affordmed Backend API",
    "version": "1.0.0",
    "status": "active"
  },
  "message": "Version information retrieved"
}
```

---

## Authentication Endpoints

### 5. Register Application

**Endpoint**: `POST /api/v1/auth/register`

**Authentication**: Not required

**Description**: Register the application with the evaluation service

**Request Body**:
```json
{
  "email": "2303031300047@paruluniversity.ac.in",
  "name": "Ummadisetty Charan Sai",
  "roll_no": "2303031300047",
  "github": "ummadisettycharansai",
  "access_code": "cJqaEB"
}
```

**Response**: 201 Created

```json
{
  "success": true,
  "data": {
    "client_id": "YOUR_CLIENT_ID",
    "client_secret": "YOUR_CLIENT_SECRET",
    "message": "Registration successful"
  },
  "message": "Registration successful"
}
```

**Error Response**: 400 Bad Request

```json
{
  "success": false,
  "error": {
    "code": "REGISTRATION_FAILED",
    "message": "Registration failed",
    "details": "Error details from service"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "2303031300047@paruluniversity.ac.in",
    "name": "Ummadisetty Charan Sai",
    "roll_no": "2303031300047",
    "github": "ummadisettycharansai",
    "access_code": "cJqaEB"
  }'
```

---

### 6. Authenticate (Get Access Token)

**Endpoint**: `POST /api/v1/auth/authenticate`

**Authentication**: Not required

**Description**: Authenticate application and get access token

**Request Body**:
```json
{
  "client_id": "YOUR_CLIENT_ID",
  "client_secret": "YOUR_CLIENT_SECRET"
}
```

**Response**: 200 OK

```json
{
  "success": true,
  "data": {
    "access_token": "YOUR_ACCESS_TOKEN",
    "token_type": "Bearer",
    "expires_in": 3600,
    "message": "Authentication successful"
  },
  "message": "Authentication successful"
}
```

**Error Response**: 401 Unauthorized

```json
{
  "success": false,
  "error": {
    "code": "AUTHENTICATION_FAILED",
    "message": "Authentication failed",
    "details": "Invalid credentials"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:8080/api/v1/auth/authenticate \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "YOUR_CLIENT_ID",
    "client_secret": "YOUR_CLIENT_SECRET"
  }'
```

---

## Protected Endpoints

All protected endpoints require Bearer token in Authorization header:

```
Authorization: Bearer YOUR_ACCESS_TOKEN
```

---

### 7. Get Profile

**Endpoint**: `GET /api/v1/profile`

**Authentication**: Required (Bearer token)

**Description**: Get current user profile

**Headers**:
```
Authorization: Bearer YOUR_ACCESS_TOKEN
```

**Response**: 200 OK

```json
{
  "success": true,
  "data": {
    "id": "user_123",
    "name": "User",
    "email": "user@example.com",
    "authenticated": true
  },
  "message": "Profile retrieved successfully"
}
```

**Error Response**: 401 Unauthorized

```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Missing authorization header"
  }
}
```

**cURL Example**:
```bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

---

### 8. Get Status

**Endpoint**: `GET /api/v1/status`

**Authentication**: Required (Bearer token)

**Description**: Get backend service status

**Headers**:
```
Authorization: Bearer YOUR_ACCESS_TOKEN
```

**Response**: 200 OK

```json
{
  "success": true,
  "data": {
    "status": "online",
    "timestamp": "2024-01-01T12:00:00Z",
    "uptime": "2h30m45s",
    "has_token": true,
    "message": "Backend service is operational"
  },
  "message": "Status retrieved successfully"
}
```

**cURL Example**:
```bash
curl -X GET http://localhost:8080/api/v1/status \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

---

## HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | OK - Request successful |
| 201 | Created - Resource created successfully |
| 400 | Bad Request - Invalid request format or parameters |
| 401 | Unauthorized - Missing or invalid authentication |
| 403 | Forbidden - Authenticated but not authorized |
| 404 | Not Found - Resource not found |
| 409 | Conflict - Resource conflict |
| 422 | Unprocessable Entity - Validation failed |
| 500 | Internal Server Error - Server error occurred |

---

## Error Codes

| Code | Description |
|------|-------------|
| `INVALID_INPUT` | Invalid input provided |
| `UNAUTHORIZED` | Unauthorized access - missing or invalid token |
| `FORBIDDEN` | Forbidden - access denied |
| `NOT_FOUND` | Resource not found |
| `CONFLICT` | Resource conflict |
| `VALIDATION_FAILED` | Input validation failed |
| `INTERNAL_SERVER_ERROR` | Internal server error |
| `REGISTRATION_FAILED` | Registration failed |
| `AUTHENTICATION_FAILED` | Authentication failed |
| `BAD_REQUEST` | Bad request format |

---

## Request/Response Examples

### Complete Registration & Authentication Flow

```bash
# Step 1: Register Application
REGISTER_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "2303031300047@paruluniversity.ac.in",
    "name": "Ummadisetty Charan Sai",
    "roll_no": "2303031300047",
    "github": "ummadisettycharansai",
    "access_code": "cJqaEB"
  }')

echo "Registration Response: $REGISTER_RESPONSE"

# Extract client_id and client_secret
CLIENT_ID=$(echo $REGISTER_RESPONSE | grep -o '"client_id":"[^"]*' | cut -d'"' -f4)
CLIENT_SECRET=$(echo $REGISTER_RESPONSE | grep -o '"client_secret":"[^"]*' | cut -d'"' -f4)

echo "CLIENT_ID: $CLIENT_ID"
echo "CLIENT_SECRET: $CLIENT_SECRET"

# Step 2: Authenticate
AUTH_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/authenticate \
  -H "Content-Type: application/json" \
  -d "{
    \"client_id\": \"$CLIENT_ID\",
    \"client_secret\": \"$CLIENT_SECRET\"
  }")

echo "Authentication Response: $AUTH_RESPONSE"

# Extract access token
ACCESS_TOKEN=$(echo $AUTH_RESPONSE | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)

echo "ACCESS_TOKEN: $ACCESS_TOKEN"

# Step 3: Use the token
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer $ACCESS_TOKEN"
```

---

## Logging

All requests are automatically logged with the following information:

- Request method and path
- Client IP address
- Response status code
- Response time (in milliseconds)
- Response size
- Any errors encountered

Log levels:
- **INFO**: Successful requests
- **WARN**: Client errors (4xx)
- **ERROR**: Server errors (5xx)

---

## Rate Limiting

Currently, no rate limiting is implemented. This can be added in future versions.

---

## Versioning

The API uses URL-based versioning:
- Current version: `/api/v1/`

---

## Contact & Support

For issues or questions regarding the API, please contact the development team.

---

**API Version**: 1.0.0  
**Last Updated**: 2024  
**Documentation Status**: Complete
