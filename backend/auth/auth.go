package auth

import (
	"affordmed-backend/config"
	"affordmed-backend/logger"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Manager handles authentication operations
type Manager struct {
	config     *config.Config
	httpClient *http.Client
}

// NewManager creates a new auth manager
func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// Register registers the application with the external service
// Returns clientID and clientSecret
func (m *Manager) Register() (*RegistrationResponse, error) {
	logger.LogInfo(logger.AUTH, "Starting registration process")

	payload := RegistrationRequest{
		Email:      m.config.Email,
		Name:       m.config.Name,
		RollNo:     m.config.RollNo,
		GitHub:     m.config.GitHub,
		AccessCode: m.config.AccessCode,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to marshal registration request: %v", err))
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", m.config.RegisterURL, bytes.NewBuffer(jsonData))
	if err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to create registration request: %v", err))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to send registration request: %v", err))
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to read registration response: %v", err))
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		logger.LogError(logger.AUTH, fmt.Sprintf("Registration failed with status %d: %s", resp.StatusCode, string(body)))
		return nil, fmt.Errorf("registration failed: status %d, response: %s", resp.StatusCode, string(body))
	}

	var regResp RegistrationResponse
	if err := json.Unmarshal(body, &regResp); err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to unmarshal registration response: %v", err))
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	logger.LogInfo(logger.AUTH, fmt.Sprintf("Registration successful, received clientID: %s", regResp.ClientID))

	return &regResp, nil
}

// Authenticate authenticates the application and retrieves an access token
func (m *Manager) Authenticate(clientID, clientSecret string) (*AuthResponse, error) {
	logger.LogInfo(logger.AUTH, "Starting authentication process")

	payload := AuthRequest{
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to marshal auth request: %v", err))
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", m.config.AuthURL, bytes.NewBuffer(jsonData))
	if err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to create auth request: %v", err))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to send auth request: %v", err))
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to read auth response: %v", err))
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		logger.LogError(logger.AUTH, fmt.Sprintf("Authentication failed with status %d: %s", resp.StatusCode, string(body)))
		return nil, fmt.Errorf("authentication failed: status %d, response: %s", resp.StatusCode, string(body))
	}

	var authResp AuthResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		logger.LogError(logger.AUTH, fmt.Sprintf("Failed to unmarshal auth response: %v", err))
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	logger.LogInfo(logger.AUTH, "Authentication successful, received access token")

	return &authResp, nil
}

// ValidateToken validates the access token format (basic validation)
func (m *Manager) ValidateToken(token string) bool {
	if token == "" {
		logger.LogWarn(logger.AUTH, "Token validation failed: empty token")
		return false
	}

	logger.LogDebug(logger.AUTH, "Token validation successful")
	return true
}

// ExtractTokenFromHeader extracts token from Authorization header
// Expected format: "Bearer <token>"
func ExtractTokenFromHeader(authHeader string) string {
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		return authHeader[7:]
	}
	return ""
}
