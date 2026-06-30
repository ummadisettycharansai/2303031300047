package domain

import "affordmed-backend/models"

// UserDomain contains domain-level user operations
type UserDomain struct {
	User *models.User
}

// GetUserInfo returns user information
func (ud *UserDomain) GetUserInfo() map[string]interface{} {
	return map[string]interface{}{
		"id":    ud.User.ID,
		"name":  ud.User.Name,
		"email": ud.User.Email,
		"role":  ud.User.Role,
	}
}

// CanAccessResource checks if user can access a resource
func (ud *UserDomain) CanAccessResource(resourceType string) bool {
	// Simple role-based check
	switch ud.User.Role {
	case "admin":
		return true
	case "user":
		return resourceType == "profile" || resourceType == "public"
	default:
		return resourceType == "public"
	}
}

// HasPermission checks if user has a specific permission
func (ud *UserDomain) HasPermission(permission string) bool {
	// Example permission checking logic
	if ud.User.Role == "admin" {
		return true
	}

	permissions := map[string][]string{
		"user":  {"read:profile", "write:profile"},
		"guest": {"read:public"},
	}

	allowed, exists := permissions[ud.User.Role]
	if !exists {
		return false
	}

	for _, p := range allowed {
		if p == permission {
			return true
		}
	}

	return false
}
