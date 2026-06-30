package auth

// RegistrationRequest represents the registration API request
type RegistrationRequest struct {
	Email      string `json:"email"`
	Name       string `json:"name"`
	RollNo     string `json:"roll_no"`
	GitHub     string `json:"github"`
	AccessCode string `json:"access_code"`
}

// RegistrationResponse represents the registration API response
type RegistrationResponse struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Message      string `json:"message,omitempty"`
}

// AuthRequest represents the authentication API request
type AuthRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// AuthResponse represents the authentication API response
type AuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type,omitempty"`
	ExpiresIn   int    `json:"expires_in,omitempty"`
	Message     string `json:"message,omitempty"`
}

// TokenClaims represents JWT token claims (if using JWT)
type TokenClaims struct {
	ClientID  string `json:"client_id"`
	Email     string `json:"email"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}
