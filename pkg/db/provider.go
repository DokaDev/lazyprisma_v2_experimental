package db

import (
	"context"
)

// Provider defines the interface for database operations
type Provider interface {
	// Connect establishes a connection to the database
	Connect(ctx context.Context, url string) error

	// Close closes the database connection
	Close() error

	// Ping checks if the database connection is alive
	Ping(ctx context.Context) error

	// GetMigrations retrieves all migrations from _prisma_migrations table
	// For providers that don't support migrations (e.g., MongoDB), this should return an empty slice
	GetMigrations(ctx context.Context) ([]Migration, error)

	// GetProviderName returns the provider name (e.g., "postgresql", "mysql", "mongodb")
	GetProviderName() string

	// SupportsMigrations returns true if this provider supports Prisma migrations
	// MongoDB returns false (only supports prisma db push)
	// SQL databases (PostgreSQL, MySQL, SQLite, SQL Server) return true
	SupportsMigrations() bool
}
