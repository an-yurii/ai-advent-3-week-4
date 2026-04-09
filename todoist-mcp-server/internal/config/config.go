package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the application configuration
type Config struct {
	TodoistToken   string
	LogLevel       string
	LogFormat      string
	MaxRetries     int
	RequestTimeout time.Duration
	ServerMode     string
	HTTPPort       int
	HTTPHost       string
}

// Load loads configuration from environment variables
func Load() *Config {
	return &Config{
		TodoistToken:   getEnv("TODOIST_API_TOKEN", ""),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		LogFormat:      getEnv("LOG_FORMAT", "json"),
		MaxRetries:     getEnvAsInt("MAX_RETRIES", 3),
		RequestTimeout: getEnvAsDuration("REQUEST_TIMEOUT", 30*time.Second),
		ServerMode:     getEnv("SERVER_MODE", "stdio"),
		HTTPPort:       getEnvAsInt("HTTP_PORT", 8080),
		HTTPHost:       getEnv("HTTP_HOST", "0.0.0.0"),
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets an environment variable as an integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsDuration gets an environment variable as a duration or returns a default value
func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
