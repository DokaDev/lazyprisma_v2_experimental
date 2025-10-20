package db

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

// SQLiteProvider implements Provider for SQLite
type SQLiteProvider struct {
	db *sql.DB
}

// NewSQLiteProvider creates a new SQLite provider
func NewSQLiteProvider() *SQLiteProvider {
	return &SQLiteProvider{}
}

// Connect establishes a connection to SQLite
func (p *SQLiteProvider) Connect(ctx context.Context, url string) error {
	// SQLite URL format: file:./dev.db
	// Remove "file:" prefix if present
	dbPath := url
	if len(url) > 5 && url[:5] == "file:" {
		dbPath = url[5:]
	}

	var err error
	p.db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open connection: %w", err)
	}

	if err := p.db.PingContext(ctx); err != nil {
		p.db.Close()
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// SQLite works better with a single connection
	p.db.SetMaxOpenConns(1)

	return nil
}

// Close closes the database connection
func (p *SQLiteProvider) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}

// Ping checks if the connection is alive
func (p *SQLiteProvider) Ping(ctx context.Context) error {
	if p.db == nil {
		return fmt.Errorf("database not connected")
	}
	return p.db.PingContext(ctx)
}

// GetMigrations retrieves all migrations from _prisma_migrations table
func (p *SQLiteProvider) GetMigrations(ctx context.Context) ([]Migration, error) {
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
		FROM _prisma_migrations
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
func (p *SQLiteProvider) GetProviderName() string {
	return "sqlite"
}

// SupportsMigrations returns true since SQLite supports Prisma migrations
func (p *SQLiteProvider) SupportsMigrations() bool {
	return true
}
