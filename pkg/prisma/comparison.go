package prisma

import "lazyprisma/pkg/db"

// MigrationComparison holds the result of comparing local and DB migrations
type MigrationComparison struct {
	Synced     []string // Migrations in both local and DB (applied)
	Pending    []string // Migrations in local only (not in DB)
	DBOnly     []string // Migrations in DB only (not in local, not rolled back)
	RolledBack []string // Migrations that were rolled back
}

// CompareMigrations compares local migrations with DB migrations
// Returns a comparison result with categorized migrations
func CompareMigrations(local []LocalMigration, dbMigs []db.Migration) MigrationComparison {
	var comparison MigrationComparison

	// Create maps for quick lookup
	localMap := make(map[string]bool)
	for _, m := range local {
		// Local migration name format: "20251011123219_initial"
		migrationName := m.Timestamp + "_" + m.Name
		localMap[migrationName] = true
	}

	dbMap := make(map[string]db.Migration)
	for _, m := range dbMigs {
		dbMap[m.MigrationName] = m
	}

	// Check each local migration
	for _, localMig := range local {
		migrationName := localMig.Timestamp + "_" + localMig.Name

		if dbMig, exists := dbMap[migrationName]; exists {
			// Migration exists in both
			if dbMig.IsRolledBack() {
				comparison.RolledBack = append(comparison.RolledBack, migrationName)
			} else if dbMig.IsApplied() {
				comparison.Synced = append(comparison.Synced, migrationName)
			}
		} else {
			// Migration only in local (pending)
			comparison.Pending = append(comparison.Pending, migrationName)
		}
	}

	// Check for DB-only migrations (not rolled back)
	for _, dbMig := range dbMigs {
		if !localMap[dbMig.MigrationName] && !dbMig.IsRolledBack() {
			comparison.DBOnly = append(comparison.DBOnly, dbMig.MigrationName)
		}
	}

	return comparison
}

// IsInSync returns true if local and DB migrations are fully synchronized
func (c *MigrationComparison) IsInSync() bool {
	return len(c.Pending) == 0 && len(c.DBOnly) == 0 && len(c.RolledBack) == 0
}

// HasPending returns true if there are pending migrations
func (c *MigrationComparison) HasPending() bool {
	return len(c.Pending) > 0
}

// HasDBOnly returns true if there are DB-only migrations
func (c *MigrationComparison) HasDBOnly() bool {
	return len(c.DBOnly) > 0
}

// HasRolledBack returns true if there are rolled back migrations
func (c *MigrationComparison) HasRolledBack() bool {
	return len(c.RolledBack) > 0
}

// Total returns the total number of migrations
func (c *MigrationComparison) Total() int {
	return len(c.Synced) + len(c.Pending) + len(c.DBOnly) + len(c.RolledBack)
}
