package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application.
type Config struct {
	Port string
}

// LoadConfig loads environment variables from a .env file.
func LoadConfig() (*Config, error) {
	godotenv.Load() // Ignores error if .env file doesn't exist

	return &Config{
		Port: getEnv("PORT", "3000"),
	}, nil
}

// Helper to get an environment variable with a default value.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
