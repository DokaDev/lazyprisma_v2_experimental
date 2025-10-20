package db

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	// Regex patterns for parsing schema.prisma
	providerRegex = regexp.MustCompile(`provider\s*=\s*"([^"]+)"`)
	urlRegex      = regexp.MustCompile(`url\s*=\s*(.+)`)
	envRegex      = regexp.MustCompile(`env\("([^"]+)"\)`)
)

// NewProviderFromSchema creates a Provider by parsing schema.prisma
func NewProviderFromSchema(schemaPath string) (Provider, error) {
	config, err := ParseSchema(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse schema: %w", err)
	}

	return NewProvider(config)
}

// NewProvider creates a Provider based on the schema configuration
func NewProvider(config *SchemaConfig) (Provider, error) {
	switch config.Provider {
	case "postgresql", "postgres":
		return NewPostgresProvider(), nil
	case "mysql":
		// fmt.Printf("Creating MySQL provider...\n")
		return NewMySQLProvider(), nil
	case "sqlite":
		return NewSQLiteProvider(), nil
	case "sqlserver":
		return NewSQLServerProvider(), nil
	case "mongodb":
		// fmt.Printf("Creating MongoDB provider/...\n")
		return NewMongoDBProvider(), nil
	default:
		return nil, fmt.Errorf("unsupported database provider: %s", config.Provider)
	}
}

// ParseSchema parses schema.prisma and extracts provider and database URL
func ParseSchema(schemaPath string) (*SchemaConfig, error) {
	// fmt.Println("Parsing schema.prisma...")
	file, err := os.Open(schemaPath)
	if err != nil {
		// fmt.Println("❌ Failed to open schema.prisma")
		return nil, err
	}
	defer file.Close()
	// fmt.Println("Opened schema.prisma")

	var config SchemaConfig
	var inDatasource bool

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Check if entering datasource block
		if strings.HasPrefix(line, "datasource ") {
			inDatasource = true
			continue
		}

		// Check if leaving datasource block
		if inDatasource && line == "}" {
			inDatasource = false
			continue
		}

		// Parse provider
		if inDatasource {
			if matches := providerRegex.FindStringSubmatch(line); len(matches) > 1 {
				config.Provider = matches[1]
			}

			// Parse url
			if matches := urlRegex.FindStringSubmatch(line); len(matches) > 1 {
				urlValue := strings.TrimSpace(matches[1])
				// fmt.Printf("Found URL line: %s\n", urlValue)

				// Check if it's an env() reference
				if envMatches := envRegex.FindStringSubmatch(urlValue); len(envMatches) > 1 {
					envVar := envMatches[1]
					config.DatabaseURL = os.Getenv(envVar)
					if config.DatabaseURL == "" {
						return nil, fmt.Errorf("environment variable %s is not set", envVar)
					}
					// fmt.Printf("Resolved %s to %s\n", envVar, config.DatabaseURL)
				} else {
					// Direct URL (remove quotes if present)
					config.DatabaseURL = strings.Trim(urlValue, `"`)
					// fmt.Printf("Found direct URL: %s\n", config.DatabaseURL)
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Validate required fields
	if config.Provider == "" {
		return nil, fmt.Errorf("provider not found in schema")
	}
	if config.DatabaseURL == "" {
		return nil, fmt.Errorf("database URL not found or environment variable not set")
	}

	return &config, nil
}

// ConnectFromSchema is a convenience function that creates and connects a Provider
func ConnectFromSchema(ctx context.Context, schemaPath string) (Provider, error) {
	config, err := ParseSchema(schemaPath)
	// fmt.Printf("Parsed schema: %+v\n", config)

	if err != nil {
		return nil, err
	}

	// fmt.Print("Creating provider...")
	provider, err := NewProvider(config)
	if err != nil {
		return nil, err
	}
	// fmt.Println("Creating provider... Done")

	if err := provider.Connect(ctx, config.DatabaseURL); err != nil {
		// fmt.Println("❌ Failed to connect to database")
		return nil, fmt.Errorf("failed to connect: %w", err)
	}
	// fmt.Println("✅ Connected to database")

	return provider, nil
}

// MaskDatabaseURL masks the password in the database URL for security
// Example: postgresql://user:password@host:5432/db -> postgresql://user:****@host:5432/db
func MaskDatabaseURL(url string) string {
	if url == "" {
		return ""
	}

	// Find password section (between : and @)
	// Format: protocol://user:password@host:port/db
	atIndex := strings.Index(url, "@")
	if atIndex == -1 {
		// No @ found, no password to mask
		return url
	}

	// Find the colon before @
	colonIndex := strings.LastIndex(url[:atIndex], ":")
	if colonIndex == -1 {
		// No colon found before @, unusual format
		return url
	}

	// Check if this is the protocol colon (://)
	if colonIndex > 0 && colonIndex+2 < len(url) && url[colonIndex:colonIndex+3] == "://" {
		// This is protocol colon, find next colon
		nextColon := strings.Index(url[colonIndex+3:], ":")
		if nextColon == -1 {
			return url
		}
		colonIndex = colonIndex + 3 + nextColon
	}

	// Mask the password
	return url[:colonIndex+1] + "****" + url[atIndex:]
}
