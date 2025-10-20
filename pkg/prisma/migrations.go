package prisma

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"lazyprisma/pkg/utils"
)

// LocalMigration represents a local migration folder
type LocalMigration struct {
	Path          string // Full path: "prisma/migrations/20251011123219_initial"
	Name          string // Name without timestamp: "initial"
	Timestamp     string // Raw timestamp: "20251011123219"
	FormattedTime string // Formatted time: "2025-01-11 12:32:19"
	Checksum	  string // Checksum from migration file
}

// GetLocalMigrations scans prisma/migrations directory and returns all local migrations
func GetLocalMigrations() []LocalMigration {
	return GetLocalMigrationsFromPath("prisma/migrations")
}

// GetLocalMigrationsFromPath scans a specific directory for migrations
func GetLocalMigrationsFromPath(migrationsPath string) []LocalMigration {
	migrations := []LocalMigration{}

	// Check if migrations directory exists
	entries, err := os.ReadDir(migrationsPath)
	if err != nil {
		return migrations
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()

		// Skip special directories
		if name == "." || name == ".." || name == "_migrationLock" {
			continue
		}

		// Parse migration folder name
		// Expected format: YYYYMMDDHHMMSS_name
		// Example: 20251011123219_initial
		migration := parseMigrationName(filepath.Join(migrationsPath, name), name)
		if migration != nil {
			migrations = append(migrations, *migration)
		}
	}

	// Sort by timestamp (newest first)
	// sort.Slice(migrations, func(i, j int) bool {
	// 	return migrations[i].Timestamp > migrations[j].Timestamp
	// })
	// older first
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Timestamp < migrations[j].Timestamp
	})

	return migrations
}

// parseMigrationName parses a migration folder name and extracts information
func parseMigrationName(fullPath, folderName string) *LocalMigration {
	// Expected formats:
	// - Standard: YYYYMMDDHHMMSS_name (14 digits)
	// - Special: 0_init, 1_baseline, etc. (short numeric prefix)

	// Find the first underscore
	underscoreIndex := strings.Index(folderName, "_")
	if underscoreIndex == -1 {
		// No underscore, invalid format
		return nil
	}

	timestamp := folderName[:underscoreIndex]
	name := folderName[underscoreIndex+1:]

	// Validate timestamp is numeric
	for _, c := range timestamp {
		if c < '0' || c > '9' {
			return nil
		}
	}

	// Parse timestamp into formatted time
	var formattedTime string
	if len(timestamp) == 14 {
		// Standard format: YYYYMMDDHHMMSS
		formattedTime = formatTimestamp(timestamp)
	} else {
		// Special format: 0, 1, etc.
		formattedTime = "Special migration"
	}

	// Calculate checksum of migration.sql file
	migrationChecksum := utils.CalculateMigrationChecksumOrEmpty(fullPath)

	return &LocalMigration{
		Path:          fullPath,
		Name:          name,
		Timestamp:     timestamp,
		FormattedTime: formattedTime,
		Checksum:      migrationChecksum,
	}
}

// formatTimestamp converts timestamp string to formatted time
// Input: "20251011123219"
// Output: "2025-01-11 12:32:19"
func formatTimestamp(timestamp string) string {
	if len(timestamp) != 14 {
		return timestamp
	}

	// Parse: YYYYMMDDHHMMSS
	year := timestamp[0:4]
	month := timestamp[4:6]
	day := timestamp[6:8]
	hour := timestamp[8:10]
	minute := timestamp[10:12]
	second := timestamp[12:14]

	// Try to parse as time.Time for validation
	layout := "20060102150405"
	t, err := time.Parse(layout, timestamp)
	if err != nil {
		// If parsing fails, return formatted string anyway
		return year + "-" + month + "-" + day + " " + hour + ":" + minute + ":" + second
	}

	// Return formatted time
	return t.Format("2006-01-02 15:04:05")
}

// GetMigrationCount returns the total number of local migrations
func GetMigrationCount() int {
	return len(GetLocalMigrations())
}

// GetLatestMigration returns the most recent local migration
func GetLatestMigration() *LocalMigration {
	migrations := GetLocalMigrations()
	if len(migrations) == 0 {
		return nil
	}
	return &migrations[0]
}
