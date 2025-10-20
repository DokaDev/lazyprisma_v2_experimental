package db

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb" // SQL Server driver
)

// SQLServerProvider implements Provider for SQL Server
type SQLServerProvider struct {
	db *sql.DB
}

// NewSQLServerProvider creates a new SQL Server provider
func NewSQLServerProvider() *SQLServerProvider {
	return &SQLServerProvider{}
}

// Connect establishes a connection to SQL Server
func (p *SQLServerProvider) Connect(ctx context.Context, url string) error {
	var err error
	p.db, err = sql.Open("sqlserver", url)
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

// Close closes the database connection
func (p *SQLServerProvider) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}

// Ping checks if the connection is alive
func (p *SQLServerProvider) Ping(ctx context.Context) error {
	if p.db == nil {
		return fmt.Errorf("database not connected")
	}
	return p.db.PingContext(ctx)
}

// GetMigrations retrieves all migrations from _prisma_migrations table
func (p *SQLServerProvider) GetMigrations(ctx context.Context) ([]Migration, error) {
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
		FROM [_prisma_migrations]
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
func (p *SQLServerProvider) GetProviderName() string {
	return "sqlserver"
}

// SupportsMigrations returns true since SQL Server supports Prisma migrations
func (p *SQLServerProvider) SupportsMigrations() bool {
	return true
}
