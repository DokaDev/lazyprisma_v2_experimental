package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// CalculateMigrationChecksum calculates the SHA256 checksum of a migration file
// It reads the migration.sql file in the migration directory and returns its hash
func CalculateMigrationChecksum(migrationPath string) (string, error) {
	// migration.sql is the standard file name used by Prisma
	sqlFilePath := filepath.Join(migrationPath, "migration.sql")

	// Check if migration.sql exists
	if _, err := os.Stat(sqlFilePath); os.IsNotExist(err) {
		return "", fmt.Errorf("migration.sql not found in %s", migrationPath)
	}

	// Read the file contents
	content, err := os.ReadFile(sqlFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to read migration file: %w", err)
	}

	// Calculate SHA256 hash
	hash := sha256.Sum256(content)

	// Convert to hex string
	return hex.EncodeToString(hash[:]), nil
}

// CalculateMigrationChecksumOrEmpty calculates the checksum, returns empty string on error
// This is a convenience function for cases where missing checksums are acceptable
func CalculateMigrationChecksumOrEmpty(migrationPath string) string {
	checksum, err := CalculateMigrationChecksum(migrationPath)
	if err != nil {
		return ""
	}
	return checksum
}

// VerifyMigrationChecksum verifies if a migration's checksum matches the expected value
func VerifyMigrationChecksum(migrationPath string, expectedChecksum string) (bool, error) {
	actualChecksum, err := CalculateMigrationChecksum(migrationPath)
	if err != nil {
		return false, err
	}
	return actualChecksum == expectedChecksum, nil
}
