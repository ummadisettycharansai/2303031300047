package utils

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// ValidatorResult contains validation results
type ValidatorResult struct {
	IsValid bool
	Error   string
}

// IsEmailValid validates email format
func IsEmailValid(email string) ValidatorResult {
	if email == "" {
		return ValidatorResult{IsValid: false, Error: "Email is required"}
	}

	// Simple regex for email validation
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !re.MatchString(email) {
		return ValidatorResult{IsValid: false, Error: "Email format is invalid"}
	}

	return ValidatorResult{IsValid: true}
}

// IsPhoneValid validates phone number format (basic)
func IsPhoneValid(phone string) ValidatorResult {
	if phone == "" {
		return ValidatorResult{IsValid: false, Error: "Phone number is required"}
	}

	// Remove common phone number separators
	cleaned := strings.NewReplacer("-", "", " ", "", "(", "", ")", "", "+", "").Replace(phone)

	// Check if it contains only digits
	if !containsOnlyDigits(cleaned) {
		return ValidatorResult{IsValid: false, Error: "Phone number must contain only digits"}
	}

	// Check length (10-15 digits is common)
	if len(cleaned) < 10 || len(cleaned) > 15 {
		return ValidatorResult{IsValid: false, Error: "Phone number must be between 10 and 15 digits"}
	}

	return ValidatorResult{IsValid: true}
}

// IsUUIDValid validates UUID format
func IsUUIDValid(uuid string) ValidatorResult {
	if uuid == "" {
		return ValidatorResult{IsValid: false, Error: "UUID is required"}
	}

	re := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	if !re.MatchString(uuid) {
		return ValidatorResult{IsValid: false, Error: "Invalid UUID format"}
	}

	return ValidatorResult{IsValid: true}
}

// IsStringLengthValid validates string length
func IsStringLengthValid(str string, minLength, maxLength int) ValidatorResult {
	if len(str) < minLength {
		return ValidatorResult{IsValid: false, Error: fmt.Sprintf("String must be at least %d characters long", minLength)}
	}

	if len(str) > maxLength {
		return ValidatorResult{IsValid: false, Error: fmt.Sprintf("String must be at most %d characters long", maxLength)}
	}

	return ValidatorResult{IsValid: true}
}

// IsStringNotEmpty validates that string is not empty
func IsStringNotEmpty(str string) ValidatorResult {
	if strings.TrimSpace(str) == "" {
		return ValidatorResult{IsValid: false, Error: "String cannot be empty"}
	}

	return ValidatorResult{IsValid: true}
}

// IsIntValid validates integer value
func IsIntValid(value int, minValue, maxValue int) ValidatorResult {
	if value < minValue || value > maxValue {
		return ValidatorResult{IsValid: false, Error: fmt.Sprintf("Value must be between %d and %d", minValue, maxValue)}
	}

	return ValidatorResult{IsValid: true}
}

// containsOnlyDigits checks if string contains only digits
func containsOnlyDigits(str string) bool {
	for _, r := range str {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// IsPasswordStrong validates password strength
func IsPasswordStrong(password string) ValidatorResult {
	if len(password) < 8 {
		return ValidatorResult{IsValid: false, Error: "Password must be at least 8 characters long"}
	}

	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false

	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:',.<>?/", r):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return ValidatorResult{IsValid: false, Error: "Password must contain at least one uppercase letter"}
	}

	if !hasLower {
		return ValidatorResult{IsValid: false, Error: "Password must contain at least one lowercase letter"}
	}

	if !hasDigit {
		return ValidatorResult{IsValid: false, Error: "Password must contain at least one digit"}
	}

	if !hasSpecial {
		return ValidatorResult{IsValid: false, Error: "Password must contain at least one special character"}
	}

	return ValidatorResult{IsValid: true}
}
