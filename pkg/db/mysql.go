package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
)

// MySQLProvider implements Provider for MySQL/MariaDB
type MySQLProvider struct {
	db *sql.DB
}

// NewMySQLProvider creates a new MySQL provider
func NewMySQLProvider() *MySQLProvider {
	return &MySQLProvider{}
}

// Connect establishes a connection to MySQL
func (p *MySQLProvider) Connect(ctx context.Context, connectionURL string) error {
	// Convert Prisma URL format to MySQL DSN format
	dsn, err := convertPrismaURLToMySQLDSN(connectionURL)
	if err != nil {
		return fmt.Errorf("failed to convert URL: %w", err)
	}

	p.db, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open connection: %w", err)
	}

	if err := p.db.PingContext(ctx); err != nil {
		p.db.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}

	p.db.SetMaxOpenConns(10)
	p.db.SetMaxIdleConns(5)

	return nil
}

// convertPrismaURLToMySQLDSN converts Prisma URL format to MySQL DSN format
// From: mysql://user:password@localhost:3306/database?param=value
// To:   user:password@tcp(localhost:3306)/database?param=value
func convertPrismaURLToMySQLDSN(connectionURL string) (string, error) {
	// Parse the URL
	parsedURL, err := url.Parse(connectionURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse URL: %w", err)
	}

	// Extract components
	user := parsedURL.User.Username()
	password, _ := parsedURL.User.Password()
	host := parsedURL.Host
	database := strings.TrimPrefix(parsedURL.Path, "/")
	
	// Build DSN
	var dsn string
	if password != "" {
		dsn = fmt.Sprintf("%s:%s@tcp(%s)/%s", user, password, host, database)
	} else {
		dsn = fmt.Sprintf("%s@tcp(%s)/%s", user, host, database)
	}

	// Add query parameters
	query := parsedURL.Query()
	
	// Remove Prisma-specific parameters
	query.Del("schema") // Prisma uses this, but MySQL driver doesn't understand it
	
	// Add required MySQL driver parameters
	query.Set("parseTime", "true") // Required for scanning DATETIME/TIMESTAMP into time.Time
	
	dsn += "?" + query.Encode()

	return dsn, nil
}

// Close closes the database connection
func (p *MySQLProvider) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}

// Ping checks if the connection is alive
func (p *MySQLProvider) Ping(ctx context.Context) error {
	if p.db == nil {
		return fmt.Errorf("database not connected")
	}
	return p.db.PingContext(ctx)
}

// GetMigrations retrieves all migrations from _prisma_migrations table
func (p *MySQLProvider) GetMigrations(ctx context.Context) ([]Migration, error) {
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
		FROM ` + "`_prisma_migrations`" + `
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
func (p *MySQLProvider) GetProviderName() string {
	return "mysql"
}

// SupportsMigrations returns true since MySQL supports Prisma migrations
func (p *MySQLProvider) SupportsMigrations() bool {
	return true
}
