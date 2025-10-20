package shell

import (
	"context"
	"fmt"
	"time"
)

// FunctionTask represents a task that executes a Go function
type FunctionTask struct {
	name string
	fn   func(context.Context) (interface{}, error)
}

// NewFunctionTask creates a new function task
// The function should return (data, error) where data will be stored in Result.Data
func NewFunctionTask(name string, fn func(context.Context) (interface{}, error)) *FunctionTask {
	return &FunctionTask{
		name: name,
		fn:   fn,
	}
}

// NewSimpleFunctionTask creates a function task from a simple error-returning function
func NewSimpleFunctionTask(name string, fn func(context.Context) error) *FunctionTask {
	return &FunctionTask{
		name: name,
		fn: func(ctx context.Context) (interface{}, error) {
			return nil, fn(ctx)
		},
	}
}

// Name returns the task name
func (t *FunctionTask) Name() string {
	return t.name
}

// Execute runs the function and returns the result
func (t *FunctionTask) Execute(ctx context.Context) *Result {
	start := time.Now()

	// Execute function
	data, err := t.fn(ctx)
	duration := time.Since(start)

	// Build result
	result := &Result{
		Duration: duration,
		Data:     data,
	}

	if err != nil {
		result.Status = StatusFailed
		result.Error = err
		result.Output = fmt.Sprintf("Error: %v", err)
		result.ExitCode = 1
	} else {
		result.Status = StatusSuccess
		result.ExitCode = 0

		// If data is provided, add a success message
		if data != nil {
			result.Output = "Function executed successfully"
		}
	}

	return result
}
