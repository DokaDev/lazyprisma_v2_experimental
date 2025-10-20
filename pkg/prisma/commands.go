package prisma

import (
	"lazyprisma/pkg/shell"
)

// NewInitCommand creates a task to initialize Prisma
func NewInitCommand() shell.Task {
	return shell.NewShellTask("prisma init", "npx", "prisma", "init")
}

// NewGenerateCommand creates a task to generate Prisma Client
func NewGenerateCommand() shell.Task {
	return shell.NewShellTask("prisma generate", "npx", "prisma", "generate")
}

// NewFormatCommand creates a task to format the Prisma schema
func NewFormatCommand() shell.Task {
	return shell.NewShellTask("prisma format", "npx", "prisma", "format")
}

// NewStudioCommand creates a task to open Prisma Studio
func NewStudioCommand() shell.Task {
	return shell.NewShellTask("prisma studio", "npx", "prisma", "studio")
}

// NewValidateCommand creates a task to validate the Prisma schema
func NewValidateCommand() shell.Task {
	return shell.NewShellTask("prisma validate", "npx", "prisma", "validate")
}

// NewVersionCommand creates a task to check Prisma version
func NewVersionCommand() shell.Task {
	return shell.NewShellTask("prisma version", "npx", "prisma", "--version")
}

// NewDBPushCommand creates a task to push schema changes to database
func NewDBPushCommand() shell.Task {
	return shell.NewShellTask("prisma db push", "npx", "prisma", "db", "push")
}

// NewDBPullCommand creates a task to pull schema from database
func NewDBPullCommand() shell.Task {
	return shell.NewShellTask("prisma db pull", "npx", "prisma", "db", "pull")
}

// NewDBSeedCommand creates a task to run seed script
func NewDBSeedCommand() shell.Task {
	return shell.NewShellTask("prisma db seed", "npx", "prisma", "db", "seed")
}

// NewMigrateDevCommand creates a task to create and apply a new migration
func NewMigrateDevCommand(name string) shell.Task {
	return shell.NewShellTask("prisma migrate dev", "npx", "prisma", "migrate", "dev", "--name", name)
}

// NewMigrateDeployCommand creates a task to apply pending migrations
func NewMigrateDeployCommand() shell.Task {
	return shell.NewShellTask("prisma migrate deploy", "npx", "prisma", "migrate", "deploy")
}

// NewMigrateStatusCommand creates a task to check migration status
func NewMigrateStatusCommand() shell.Task {
	return shell.NewShellTask("prisma migrate status", "npx", "prisma", "migrate", "status")
}

// NewMigrateResetCommand creates a task to reset the database
func NewMigrateResetCommand() shell.Task {
	return shell.NewShellTask("prisma migrate reset", "npx", "prisma", "migrate", "reset", "--force")
}