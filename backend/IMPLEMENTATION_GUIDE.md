# Implementation Guide

## How This Project is Organized

This guide explains the architecture patterns used in this project and how to extend them.

---

## Architecture Layers

### 1. **Controller Layer** (`controllers/`)
- **Purpose**: Handle HTTP requests/responses
- **Responsibility**: 
  - Parse incoming requests
  - Validate input
  - Call appropriate services
  - Return JSON responses
  - Log request-level events

**Example**:
```go
// controllers/user.go
func GetUser(c *gin.Context) {
    userID := c.Param("id")
    
    // Input validation
    if userID == "" {
        utils.SendBadRequest(c, "User ID required", "")
        return
    }
    
    // Call service
    user, err := userService.GetUserByID(userID)
    if err != nil {
        utils.SendError(c, 400, "USER_NOT_FOUND", "User not found", "")
        return
    }
    
    // Return response
    utils.SendSuccessOK(c, user, "User retrieved")
}
```

### 2. **Service Layer** (`services/`)
- **Purpose**: Business logic implementation
- **Responsibility**:
  - Implement business rules
  - Coordinate between repositories
  - Validate domain logic
  - Log business events

**Example**:
```go
// services/user_service.go
func (us *userService) GetUserByID(userID string) (*models.User, error) {
    // Validate input
    if userID == "" {
        return nil, errors.New("user ID required")
    }
    
    // Call repository
    user, err := us.repo.GetByID(userID)
    if err != nil {
        return nil, err
    }
    
    // Business logic
    logger.LogInfo(logger.SERVICE, "User retrieved")
    return user, nil
}
```

### 3. **Repository Layer** (`repositories/`)
- **Purpose**: Data access abstraction
- **Responsibility**:
  - Interact with data sources (database, cache, API)
  - Handle CRUD operations
  - Manage data persistence
  - Log data-level operations

**Example**:
```go
// repositories/user_repository.go
func (ur *userRepository) GetByID(userID string) (*models.User, error) {
    // Query database
    row := ur.db.QueryRow("SELECT * FROM users WHERE id = ?", userID)
    var user models.User
    err := row.Scan(&user.ID, &user.Name, &user.Email)
    if err != nil {
        logger.LogError(logger.REPOSITORY, err.Error())
        return nil, err
    }
    
    logger.LogInfo(logger.REPOSITORY, "User retrieved from DB")
    return &user, nil
}
```

### 4. **Domain Layer** (`domain/`)
- **Purpose**: Domain-specific logic and models
- **Responsibility**:
  - Define domain rules
  - Represent complex domain concepts
  - Encapsulate business invariants
  - Provide domain-level operations

**Example**:
```go
// domain/user_domain.go
type UserDomain struct {
    User *models.User
}

func (ud *UserDomain) CanAccessResource(resource string) bool {
    // Domain rule: admins can access everything
    if ud.User.Role == "admin" {
        return true
    }
    // Users can only access their own profile
    return resource == "profile" && 
           c.GetString("user_id") == ud.User.ID
}
```

---

## Data Flow: Request to Response

```
HTTP Request
    ↓
[Controller] 
    • Validate input
    • Extract parameters
    ↓
[Service]
    • Apply business logic
    • Call repositories
    ↓
[Repository]
    • Query database/cache
    • Return data
    ↓
[Domain]
    • Apply domain rules
    • Transform data
    ↓
[Controller]
    • Format response
    • Return JSON
    ↓
HTTP Response
```

---

## Adding a New Feature

### Example: Add a "Get All Users" endpoint

#### Step 1: Add Controller

```go
// controllers/user.go
func ListUsers(c *gin.Context) {
    logger.LogInfo(logger.CONTROLLER, "List users endpoint called")
    
    users, err := userService.GetAllUsers()
    if err != nil {
        logger.LogError(logger.CONTROLLER, err.Error())
        utils.SendInternalError(c, "Failed to fetch users")
        return
    }
    
    utils.SendSuccessOK(c, users, "Users retrieved")
}
```

#### Step 2: Add Service Method

```go
// services/user_service.go
func (us *userService) GetAllUsers() ([]*models.User, error) {
    logger.LogInfo(logger.SERVICE, "Fetching all users")
    
    users, err := us.repo.GetAll()
    if err != nil {
        logger.LogError(logger.SERVICE, err.Error())
        return nil, err
    }
    
    logger.LogInfo(logger.SERVICE, fmt.Sprintf("Found %d users", len(users)))
    return users, nil
}
```

#### Step 3: Add Repository Method

```go
// repositories/user_repository.go
func (ur *userRepository) GetAll() ([]*models.User, error) {
    logger.LogDebug(logger.REPOSITORY, "Fetching all users from DB")
    
    rows, err := ur.db.Query("SELECT id, name, email, role FROM users")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    users := make([]*models.User, 0)
    for rows.Next() {
        // Scan and append users
    }
    
    return users, nil
}
```

#### Step 4: Add Route

```go
// routes/routes.go
protected := router.Group("/api/v1")
protected.Use(middleware.AuthMiddleware())
{
    protected.GET("/users", controllers.ListUsers)
}
```

---

## Logging Strategy

### Log at Each Layer

**Controller**: Request received, validation results, response status
```go
logger.LogInfo(logger.CONTROLLER, "GetUser endpoint called")
logger.LogWarn(logger.CONTROLLER, "Invalid user ID provided")
logger.LogInfo(logger.CONTROLLER, "User response sent")
```

**Service**: Business logic flow, decisions made
```go
logger.LogInfo(logger.SERVICE, "Processing user retrieval")
logger.LogDebug(logger.SERVICE, "Applying access rules")
logger.LogInfo(logger.SERVICE, "User access verified")
```

**Repository**: Database operations
```go
logger.LogDebug(logger.REPOSITORY, "Querying users table")
logger.LogError(logger.REPOSITORY, "Database query failed")
logger.LogInfo(logger.REPOSITORY, "User data persisted")
```

**Middleware**: Request/response metadata
```go
logger.LogInfo(logger.MIDDLEWARE, "Incoming GET /api/v1/users from 192.168.1.1")
logger.LogInfo(logger.MIDDLEWARE, "Response [200] completed in 45ms")
```

---

## Error Handling Pattern

### Create Custom Errors

```go
// utils/errors.go
var (
    ErrUserNotFound = NewCustomError(
        "USER_NOT_FOUND",
        "The requested user does not exist",
        404,
    )
    ErrInvalidUserID = NewCustomError(
        "INVALID_USER_ID",
        "User ID must be a valid UUID",
        400,
    )
)
```

### Use Consistently

```go
// In repository
if user == nil {
    logger.LogWarn(logger.REPOSITORY, "User not found")
    return nil, ErrUserNotFound
}

// In service
user, err := us.repo.GetByID(userID)
if err != nil {
    if errors.Is(err, ErrUserNotFound) {
        return nil, fmt.Errorf("user service: %w", err)
    }
    return nil, err
}

// In controller
user, err := userService.GetUserByID(userID)
if err != nil {
    if errors.Is(err, ErrUserNotFound) {
        utils.SendError(c, 404, "USER_NOT_FOUND", "User not found", "")
        return
    }
    utils.SendInternalError(c, "Failed to retrieve user")
    return
}
```

---

## Testing Patterns

### Test Controllers with Mocked Services

```go
func TestGetUser(t *testing.T) {
    // Mock service
    mockService := &MockUserService{
        GetUserByIDFn: func(id string) (*models.User, error) {
            if id == "123" {
                return &models.User{ID: "123", Name: "Test"}, nil
            }
            return nil, ErrUserNotFound
        },
    }
    
    // Create request
    req, _ := http.NewRequest("GET", "/api/v1/users/123", nil)
    w := httptest.NewRecorder()
    
    // Call controller
    GetUser(c) // c wraps w
    
    // Assert response
    assert.Equal(t, 200, w.Code)
}
```

### Test Services with Mocked Repositories

```go
func TestGetUserByID(t *testing.T) {
    mockRepo := &MockUserRepository{
        GetByIDFn: func(id string) (*models.User, error) {
            return &models.User{ID: id}, nil
        },
    }
    
    service := NewUserService(mockRepo)
    user, err := service.GetUserByID("123")
    
    assert.NoError(t, err)
    assert.NotNil(t, user)
}
```

---

## Common Patterns

### Dependency Injection

```go
type UserController struct {
    userService services.UserService
}

func NewUserController(us services.UserService) *UserController {
    return &UserController{userService: us}
}

func (uc *UserController) GetUser(c *gin.Context) {
    user, err := uc.userService.GetUserByID(...)
}
```

### Interface-Based Design

```go
// Define interface in service
type UserService interface {
    GetUserByID(id string) (*models.User, error)
}

// Implement in service package
type userService struct { ... }
func (us *userService) GetUserByID(id string) (*models.User, error) { ... }

// Inject into controller
func GetUser(c *gin.Context, service UserService) {
    user, _ := service.GetUserByID(...)
}
```

### Repository Pattern with Database

```go
type userRepository struct {
    db *sql.DB
}

func (ur *userRepository) GetByID(id string) (*models.User, error) {
    var user models.User
    err := ur.db.QueryRow(
        "SELECT id, name, email FROM users WHERE id = ?",
        id,
    ).Scan(&user.ID, &user.Name, &user.Email)
    
    if err == sql.ErrNoRows {
        return nil, ErrUserNotFound
    }
    return &user, err
}
```

---

## Database Integration Example

### With PostgreSQL

```go
import "database/sql"
import _ "github.com/lib/pq"

func InitDB(connString string) (*sql.DB, error) {
    db, err := sql.Open("postgres", connString)
    if err != nil {
        return nil, err
    }
    
    if err := db.Ping(); err != nil {
        return nil, err
    }
    
    logger.LogInfo(logger.DB, "Database connection established")
    return db, nil
}
```

### Inject into Repository

```go
repo := repositories.NewUserRepository(db)
service := services.NewUserService(repo)
controller := controllers.NewUserController(service)
```

---

## Caching Pattern

```go
type cachedUserRepository struct {
    repo  repositories.UserRepository
    cache cache.Cache
}

func (cur *cachedUserRepository) GetByID(id string) (*models.User, error) {
    // Check cache
    cached, err := cur.cache.Get(fmt.Sprintf("user:%s", id))
    if err == nil {
        return cached.(*models.User), nil
    }
    
    // Query repository
    user, err := cur.repo.GetByID(id)
    if err != nil {
        return nil, err
    }
    
    // Cache result
    cur.cache.Set(fmt.Sprintf("user:%s", id), user, 1*time.Hour)
    return user, nil
}
```

---

## Configuration Per Environment

```go
// config/config.go
type DatabaseConfig struct {
    Host     string
    Port     string
    User     string
    Password string
    Name     string
    MaxConns int
}

func (c *Config) GetDatabaseConfig() *DatabaseConfig {
    if c.IsDevelopment() {
        return &DatabaseConfig{
            Host:     "localhost",
            MaxConns: 5,
        }
    }
    
    return &DatabaseConfig{
        Host:     c.DBHost,
        MaxConns: 25,
    }
}
```

---

## Summary

This architecture provides:

✅ **Separation of Concerns** - Each layer has a single responsibility  
✅ **Testability** - Easy to mock dependencies  
✅ **Reusability** - Services can be used by multiple controllers  
✅ **Maintainability** - Changes are isolated to specific layers  
✅ **Scalability** - Easy to add new features without affecting existing code  

Use this pattern as your foundation and extend it as needed!
