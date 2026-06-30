package repositories

import (
	"affordmed-backend/logger"
	"affordmed-backend/models"
	"fmt"
	"sync"
)

// UserRepository defines methods for user data access
type UserRepository interface {
	GetByID(userID string) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	Save(user *models.User) error
	Update(user *models.User) error
	Delete(userID string) error
	GetAll() ([]*models.User, error)
}

// userRepository implements UserRepository
type userRepository struct {
	mu    sync.RWMutex
	store map[string]*models.User // In-memory store for demo
}

// NewUserRepository creates a new user repository instance
func NewUserRepository() UserRepository {
	logger.LogInfo(logger.REPOSITORY, "Initializing UserRepository")
	return &userRepository{
		store: make(map[string]*models.User),
	}
}

// GetByID retrieves a user by ID
func (ur *userRepository) GetByID(userID string) (*models.User, error) {
	logger.LogDebug(logger.REPOSITORY, fmt.Sprintf("Fetching user by ID: %s", userID))

	ur.mu.RLock()
	defer ur.mu.RUnlock()

	user, exists := ur.store[userID]
	if !exists {
		logger.LogWarn(logger.REPOSITORY, fmt.Sprintf("User not found: %s", userID))
		return nil, fmt.Errorf("user not found")
	}

	logger.LogDebug(logger.REPOSITORY, fmt.Sprintf("User found: %s", userID))
	return user, nil
}

// GetByEmail retrieves a user by email
func (ur *userRepository) GetByEmail(email string) (*models.User, error) {
	logger.LogDebug(logger.REPOSITORY, fmt.Sprintf("Fetching user by email: %s", email))

	ur.mu.RLock()
	defer ur.mu.RUnlock()

	for _, user := range ur.store {
		if user.Email == email {
			logger.LogDebug(logger.REPOSITORY, fmt.Sprintf("User found with email: %s", email))
			return user, nil
		}
	}

	logger.LogWarn(logger.REPOSITORY, fmt.Sprintf("User not found with email: %s", email))
	return nil, fmt.Errorf("user not found")
}

// Save stores a new user
func (ur *userRepository) Save(user *models.User) error {
	logger.LogInfo(logger.REPOSITORY, fmt.Sprintf("Saving new user: %s", user.ID))

	if user == nil || user.ID == "" {
		logger.LogError(logger.REPOSITORY, "Attempt to save invalid user")
		return fmt.Errorf("invalid user data")
	}

	ur.mu.Lock()
	defer ur.mu.Unlock()

	if _, exists := ur.store[user.ID]; exists {
		logger.LogWarn(logger.REPOSITORY, fmt.Sprintf("User already exists: %s", user.ID))
		return fmt.Errorf("user already exists")
	}

	ur.store[user.ID] = user
	logger.LogInfo(logger.REPOSITORY, fmt.Sprintf("User saved successfully: %s", user.ID))
	return nil
}

// Update modifies an existing user
func (ur *userRepository) Update(user *models.User) error {
	logger.LogInfo(logger.REPOSITORY, fmt.Sprintf("Updating user: %s", user.ID))

	if user == nil || user.ID == "" {
		logger.LogError(logger.REPOSITORY, "Attempt to update invalid user")
		return fmt.Errorf("invalid user data")
	}

	ur.mu.Lock()
	defer ur.mu.Unlock()

	if _, exists := ur.store[user.ID]; !exists {
		logger.LogWarn(logger.REPOSITORY, fmt.Sprintf("User not found for update: %s", user.ID))
		return fmt.Errorf("user not found")
	}

	ur.store[user.ID] = user
	logger.LogInfo(logger.REPOSITORY, fmt.Sprintf("User updated successfully: %s", user.ID))
	return nil
}

// Delete removes a user
func (ur *userRepository) Delete(userID string) error {
	logger.LogInfo(logger.REPOSITORY, fmt.Sprintf("Deleting user: %s", userID))

	ur.mu.Lock()
	defer ur.mu.Unlock()

	if _, exists := ur.store[userID]; !exists {
		logger.LogWarn(logger.REPOSITORY, fmt.Sprintf("User not found for deletion: %s", userID))
		return fmt.Errorf("user not found")
	}

	delete(ur.store, userID)
	logger.LogInfo(logger.REPOSITORY, fmt.Sprintf("User deleted successfully: %s", userID))
	return nil
}

// GetAll retrieves all users
func (ur *userRepository) GetAll() ([]*models.User, error) {
	logger.LogDebug(logger.REPOSITORY, "Fetching all users")

	ur.mu.RLock()
	defer ur.mu.RUnlock()

	users := make([]*models.User, 0, len(ur.store))
	for _, user := range ur.store {
		users = append(users, user)
	}

	logger.LogInfo(logger.REPOSITORY, fmt.Sprintf("Retrieved %d users", len(users)))
	return users, nil
}
