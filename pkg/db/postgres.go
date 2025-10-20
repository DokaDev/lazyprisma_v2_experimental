package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// PostgresProvider implements Provider for PostgreSQL
type PostgresProvider struct {
	db *sql.DB
}

// NewPostgresProvider creates a new PostgreSQL provider
func NewPostgresProvider() *PostgresProvider {
	return &PostgresProvider{}
}

// Connect establishes a connection to PostgreSQL
func (p *PostgresProvider) Connect(ctx context.Context, connectionURL string) error {
	// Clean Prisma-specific URL parameters for PostgreSQL driver
	cleanedURL := cleanPrismaURL(connectionURL)

	var err error
	p.db, err = sql.Open("postgres", cleanedURL)
	if err != nil {
		return fmt.Errorf("failed to open connection: %w", err)
	}

	// Verify connection
	if err := p.db.PingContext(ctx); err != nil {
		p.db.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	p.db.SetMaxOpenConns(10)
	p.db.SetMaxIdleConns(5)

	return nil
}

// cleanPrismaURL removes Prisma-specific parameters and adds defaults for PostgreSQL driver
func cleanPrismaURL(connectionURL string) string {
	parsedURL, err := url.Parse(connectionURL)
	if err != nil {
		return connectionURL // Return original if parse fails
	}

	query := parsedURL.Query()

	// Remove Prisma-specific parameters
	query.Del("schema") // Prisma uses this, but PostgreSQL driver doesn't understand it

	// Add sslmode=disable if not specified (for local development)
	if !query.Has("sslmode") {
		query.Set("sslmode", "disable")
	}

	parsedURL.RawQuery = query.Encode()
	return parsedURL.String()
}

// cleanPrismaURLSimple is a simpler version without url.Parse for edge cases
func cleanPrismaURLSimple(connectionURL string) string {
	// Remove schema= parameter
	result := connectionURL
	if strings.Contains(result, "schema=") {
		parts := strings.Split(result, "&")
		var cleaned []string
		for _, part := range parts {
			if !strings.HasPrefix(part, "schema=") && !strings.Contains(part, "?schema=") {
				cleaned = append(cleaned, part)
			} else if strings.Contains(part, "?schema=") {
				// Handle ?schema=value case - keep the ? but remove schema=value
				cleaned = append(cleaned, strings.Split(part, "?")[0])
			}
		}
		result = strings.Join(cleaned, "&")
	}

	// Add sslmode if not present
	if !strings.Contains(result, "sslmode=") {
		separator := "?"
		if strings.Contains(result, "?") {
			separator = "&"
		}
		result += separator + "sslmode=disable"
	}

	return result
}

// Close closes the database connection
func (p *PostgresProvider) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}

// Ping checks if the connection is alive
func (p *PostgresProvider) Ping(ctx context.Context) error {
	if p.db == nil {
		return fmt.Errorf("database not connected")
	}
	return p.db.PingContext(ctx)
}

// GetMigrations retrieves all migrations from _prisma_migrations table
func (p *PostgresProvider) GetMigrations(ctx context.Context) ([]Migration, error) {
	if p.db == nil {
		return nil, fmt.Errorf("database not connected")
	}

	query := `
		SELECT
			id,
			checksum,
			finished_at,
			migration_name,
			logs,
			rolled_back_at,
			started_at,
			applied_steps_count
		FROM "_prisma_migrations"
		ORDER BY started_at DESC
	`

	rows, err := p.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query migrations: %w", err)
	}
	defer rows.Close()

	var migrations []Migration
	for rows.Next() {
		var m Migration
		err := rows.Scan(
			&m.ID,
			&m.Checksum,
			&m.FinishedAt,
			&m.MigrationName,
			&m.Logs,
			&m.RolledBackAt,
			&m.StartedAt,
			&m.AppliedStepsCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan migration: %w", err)
		}
		migrations = append(migrations, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating migrations: %w", err)
	}

	return migrations, nil
}

// GetProviderName returns the provider name
func (p *PostgresProvider) GetProviderName() string {
	return "postgresql"
}

// SupportsMigrations returns true since PostgreSQL supports Prisma migrations
func (p *PostgresProvider) SupportsMigrations() bool {
	return true
}
