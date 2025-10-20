package env

// Example usage patterns for the env package

/*

// Load .env file (fails if file doesn't exist)
if err := env.Load(); err != nil {
    log.Fatal("Failed to load .env:", err)
}

// Load .env file (ignore if file doesn't exist)
env.LoadOrIgnore()

// Get with default value
port := env.Get("PORT", "3000")
dbURL := env.Get("DATABASE_URL", "postgresql://localhost/mydb")

// Must get (panics if not set)
apiKey := env.MustGet("API_KEY")

// Get integer with default
maxConnections := env.GetInt("MAX_CONNECTIONS", 10)
timeout := env.GetInt("TIMEOUT", 30)

// Get boolean with default
debug := env.GetBool("DEBUG", false)
enableSSL := env.GetBool("ENABLE_SSL", true)

// Must get with type conversion
requiredPort := env.MustGetInt("REQUIRED_PORT")
requiredDebug := env.MustGetBool("REQUIRED_DEBUG")

// Check if variable exists
if env.Has("OPTIONAL_FEATURE") {
    // Feature is configured
}

// Set for testing
env.Set("TEST_VAR", "test_value")
env.Unset("TEST_VAR")

// Get all environment variables
allVars := env.GetAll()
for key, value := range allVars {
    fmt.Printf("%s=%s\n", key, value)
}

*/
