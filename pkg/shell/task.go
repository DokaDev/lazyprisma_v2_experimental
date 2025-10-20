package shell

import (
	"context"
)

// Task represents a unit of work that can be executed
type Task interface {
	// Name returns a human-readable name for the task
	Name() string

	// Execute runs the task and returns the result
	Execute(ctx context.Context) *Result
}
