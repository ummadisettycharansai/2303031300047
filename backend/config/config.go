package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	// App
	AppName  string
	AppEnv   string
	AppPort  string
	AppDebug bool

	// Credentials
	Email      string
	Name       string
	RollNo     string
	GitHub     string
	AccessCode string

	// External Services
	RegisterURL string
	AuthURL     string
	LogURL      string

	// Auth
	ClientID     string
	ClientSecret string
	AccessToken  string

	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// Logger
	LogLevel      string
	LogFilePath   string
	ServerTimeout time.Duration
	MaxBodySize   int64
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load(".env")

	cfg := &Config{
		// App
		AppName:  getEnv("APP_NAME", "affordmed-backend"),
		AppEnv:   getEnv("APP_ENV", "development"),
		AppPort:  getEnv("APP_PORT", "8080"),
		AppDebug: getEnvBool("APP_DEBUG", true),

		// Credentials
		Email:      getEnv("EMAIL", ""),
		Name:       getEnv("NAME", ""),
		RollNo:     getEnv("ROLL_NO", ""),
		GitHub:     getEnv("GITHUB", ""),
		AccessCode: getEnv("ACCESS_CODE", ""),

		// External Services
		RegisterURL: getEnv("REGISTER_URL", "http://4.224.186.213/evaluation-service/register"),
		AuthURL:     getEnv("AUTH_URL", "http://4.224.186.213/evaluation-service/auth"),
		LogURL:      getEnv("LOG_URL", "http://4.224.186.213/evaluation-service/logs"),

		// Auth
		ClientID:     getEnv("CLIENT_ID", ""),
		ClientSecret: getEnv("CLIENT_SECRET", ""),
		AccessToken:  getEnv("ACCESS_TOKEN", ""),

		// Database
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "affordmed"),

		// Logger
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		LogFilePath: getEnv("LOG_FILE_PATH", "./logs/app.log"),
	}

	// Parse server timeout
	timeoutStr := getEnv("SERVER_TIMEOUT", "30s")
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		timeout = 30 * time.Second
	}
	cfg.ServerTimeout = timeout

	// Parse max body size (in MB)
	maxBodySizeMB := getEnvInt("MAX_REQUEST_BODY_SIZE", 10)
	cfg.MaxBodySize = int64(maxBodySizeMB) * 1024 * 1024

	// Validate required fields
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate validates required configuration
func (c *Config) Validate() error {
	if c.Email == "" {
		return fmt.Errorf("EMAIL environment variable is required")
	}
	if c.AccessCode == "" {
		return fmt.Errorf("ACCESS_CODE environment variable is required")
	}
	return nil
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	b, _ := strconv.ParseBool(val)
	return b
}

func getEnvInt(key string, defaultValue int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	i, _ := strconv.Atoi(val)
	return i
}

// IsProduction checks if app is in production mode
func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}

// IsDevelopment checks if app is in development mode
func (c *Config) IsDevelopment() bool {
	return c.AppEnv == "development"
}
