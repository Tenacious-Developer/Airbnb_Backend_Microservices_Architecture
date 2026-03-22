package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Load reads the .env file and injects the variables into the system environment variables.
// It should be called at the very beginning of the application lifecycle.
func Load() {
	err := godotenv.Load()
	if err != nil {
		// Log the error if the .env file is not found or cannot be loaded.
		// We don't crash here because in production, environments variables 
		// might be set natively via Docker/Kubernetes rather than a .env file.
		fmt.Println("Error loading .env file (It may not exist, relying on system envs)")
	}
}

// GetString retrieves a string environment variable. If not found, it returns the provided fallback.
func GetString(key string, fallback string) string {
	value, ok := os.LookupEnv(key)

	if !ok {
		return fallback // Return default if missing
	}

	return value
}

// GetInt retrieves an integer environment variable. If missing or invalid, it returns the fallback.
func GetInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)

	if !ok {
		return fallback
	}

	// Attempt to convert string to integer
	intValue, err := strconv.Atoi(value)

	if err != nil {
		fmt.Printf("Error converting %s to int: %v\n", key, err)
		return fallback
	}

	return intValue
}

// GetBool retrieves a boolean environment variable. If missing or invalid, it returns the fallback.
func GetBool(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)

	if !ok {
		return fallback
	}

	// Convert string to boolean (e.g., "true", "1", "false", "0")
	boolValue, err := strconv.ParseBool(value)

	if err != nil {
		fmt.Printf("Error converting %s to bool: %v\n", key, err)
		return fallback
	}

	return boolValue
}