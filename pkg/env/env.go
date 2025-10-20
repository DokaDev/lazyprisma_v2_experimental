package env

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Load loads environment variables from .env file
// Existing environment variables take precedence over .env file
func Load() error {
	return godotenv.Load()
}

// LoadOrIgnore loads .env file but ignores error if file doesn't exist
func LoadOrIgnore() {
	_ = godotenv.Load()
}

// Get retrieves an environment variable or returns the default value
func Get(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// MustGet retrieves an environment variable or panics if not set
func MustGet(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("environment variable %s is required but not set", key))
	}
	return value
}

// GetInt retrieves an environment variable as int or returns default
func GetInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}

// MustGetInt retrieves an environment variable as int or panics
func MustGetInt(key string) int {
	value := MustGet(key)
	intValue, err := strconv.Atoi(value)
	if err != nil {
		panic(fmt.Sprintf("environment variable %s must be a valid integer, got: %s", key, value))
	}
	return intValue
}

// GetBool retrieves an environment variable as bool or returns default
// Accepts: "true", "1", "yes", "on" (case insensitive) as true
func GetBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		// Try common boolean strings
		switch value {
		case "yes", "YES", "Yes", "on", "ON", "On":
			return true
		case "no", "NO", "No", "off", "OFF", "Off":
			return false
		default:
			return defaultValue
		}
	}
	return boolValue
}

// MustGetBool retrieves an environment variable as bool or panics
func MustGetBool(key string) bool {
	value := MustGet(key)
	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		// Try common boolean strings
		switch value {
		case "yes", "YES", "Yes", "on", "ON", "On":
			return true
		case "no", "NO", "No", "off", "OFF", "Off":
			return false
		default:
			panic(fmt.Sprintf("environment variable %s must be a valid boolean, got: %s", key, value))
		}
	}
	return boolValue
}

// Set sets an environment variable (useful for testing)
func Set(key, value string) error {
	return os.Setenv(key, value)
}

// Unset removes an environment variable (useful for testing)
func Unset(key string) error {
	return os.Unsetenv(key)
}

// Has checks if an environment variable is set (even if empty)
func Has(key string) bool {
	_, exists := os.LookupEnv(key)
	return exists
}

// GetAll returns all environment variables as a map
func GetAll() map[string]string {
	result := make(map[string]string)
	for _, env := range os.Environ() {
		// Split on first '=' only
		for i := 0; i < len(env); i++ {
			if env[i] == '=' {
				key := env[:i]
				value := env[i+1:]
				result[key] = value
				break
			}
		}
	}
	return result
}
