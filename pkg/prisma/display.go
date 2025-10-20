package prisma

import "fmt"

// DisplayMigrationComparison displays the comparison results in a formatted way
func DisplayMigrationComparison(comparison MigrationComparison) {
	fmt.Println("\n=== Migration Status ===")

	// Summary
	fmt.Printf("\n📊 Total: %d migrations\n", comparison.Total())
	fmt.Printf("   ✅ Synced: %d\n", len(comparison.Synced))
	fmt.Printf("   ⏳ Pending: %d\n", len(comparison.Pending))
	fmt.Printf("   ⚠️  DB Only: %d\n", len(comparison.DBOnly))
	fmt.Printf("   ↩️  Rolled Back: %d\n", len(comparison.RolledBack))

	// Synced migrations
	if len(comparison.Synced) > 0 {
		fmt.Println("\n✅ Synced (Local + DB Applied):")
		for _, name := range comparison.Synced {
			fmt.Printf("   • %s\n", name)
		}
	}

	// Pending migrations
	if len(comparison.Pending) > 0 {
		fmt.Println("\n⏳ Pending (Local Only - Not Applied):")
		for _, name := range comparison.Pending {
			fmt.Printf("   • %s\n", name)
		}
		fmt.Println("   💡 Run: npx prisma migrate deploy")
	}

	// DB Only migrations
	if len(comparison.DBOnly) > 0 {
		fmt.Println("\n⚠️  DB Only (Not in Local):")
		for _, name := range comparison.DBOnly {
			fmt.Printf("   • %s\n", name)
		}
		fmt.Println("   ⚠️  Warning: These migrations are in DB but not in your local files!")
	}

	// Rolled back migrations
	if len(comparison.RolledBack) > 0 {
		fmt.Println("\n↩️  Rolled Back:")
		for _, name := range comparison.RolledBack {
			fmt.Printf("   • %s\n", name)
		}
	}

	// Overall status
	fmt.Println()
	if comparison.IsInSync() {
		fmt.Println("🎉 Everything is in sync!")
	} else if comparison.HasPending() {
		fmt.Println("⚠️  You have pending migrations to apply.")
	} else if comparison.HasDBOnly() {
		fmt.Println("⚠️  Your local files are out of sync with the database.")
	}
}
