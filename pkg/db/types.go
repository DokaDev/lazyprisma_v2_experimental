package db

import (
	"database/sql"
	"time"
)

// Migration represents a single migration from _prisma_migrations table
type Migration struct {
	ID                 string
	Checksum           string
	FinishedAt         sql.NullTime
	MigrationName      string
	Logs               sql.NullString
	RolledBackAt       sql.NullTime
	StartedAt          time.Time
	AppliedStepsCount  int
}

// IsApplied returns true if the migration has finished successfully
func (m *Migration) IsApplied() bool {
	return m.FinishedAt.Valid && !m.RolledBackAt.Valid
}

// IsRolledBack returns true if the migration was rolled back
func (m *Migration) IsRolledBack() bool {
	return m.RolledBackAt.Valid
}

// IsPending returns true if the migration is still running
func (m *Migration) IsPending() bool {
	return !m.FinishedAt.Valid && !m.RolledBackAt.Valid
}

// SchemaConfig represents parsed schema.prisma configuration
type SchemaConfig struct {
	Provider    string // "postgresql", "mysql", "sqlite", "sqlserver"
	DatabaseURL string // Connection string from env or direct
}
