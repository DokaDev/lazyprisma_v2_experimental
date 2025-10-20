package prisma

import (
	"os"
	"os/exec"
)

// Status represents the current state of Prisma in the project
type Status struct {
	CLIAvailable bool
	SchemaExists bool
}

// GetStatus checks the current Prisma status
func GetStatus() Status {
	return Status{
		CLIAvailable: checkPrismaCLI(),
		SchemaExists: checkSchemaExists(),
	}
}

// checkPrismaCLI checks if Prisma CLI is available
func checkPrismaCLI() bool {
	cmd := exec.Command("npx", "prisma", "--version")
	err := cmd.Run()
	return err == nil
}

// checkSchemaExists checks if prisma/schema.prisma exists
func checkSchemaExists() bool {
	_, err := os.Stat("prisma/schema.prisma")
	return err == nil
}
