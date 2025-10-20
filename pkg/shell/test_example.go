package shell

// This file contains example usage patterns for the shell package
// You can run these examples to test the functionality

import (
	"context"
	"fmt"
	"time"
)

// ExampleShellTask demonstrates how to use ShellTask
func ExampleShellTask() {
	// Create a shell task to run 'echo hello'
	task := NewShellTask("Echo Hello", "echo", "hello", "world")

	// Execute it directly
	result := task.Execute(context.Background())

	fmt.Printf("Status: %s\n", result.Status)
	fmt.Printf("Output: %s\n", result.Output)
	fmt.Printf("Duration: %s\n", result.Duration)
}

// ExampleFunctionTask demonstrates how to use FunctionTask
func ExampleFunctionTask() {
	// Create a function task that returns data
	task := NewFunctionTask("Get Time", func(ctx context.Context) (interface{}, error) {
		return map[string]string{
			"time": time.Now().Format(time.RFC3339),
		}, nil
	})

	// Execute it
	result := task.Execute(context.Background())

	fmt.Printf("Status: %s\n", result.Status)
	fmt.Printf("Data: %v\n", result.Data)
}

// ExampleExecutor demonstrates async execution with Executor
func ExampleExecutor() {
	// Create executor with max 2 concurrent tasks
	executor := NewExecutor(2)
	defer executor.Shutdown()

	// Subscribe to updates
	updates := executor.Subscribe()
	defer executor.Unsubscribe(updates)

	// Submit multiple tasks
	task1 := NewShellTask("Sleep 1", "sleep", "1")
	task2 := NewShellTask("Echo Test", "echo", "test")
	task3 := NewFunctionTask("Calculate", func(ctx context.Context) (interface{}, error) {
		return 42, nil
	})

	executor.Submit(task1)
	executor.Submit(task2)
	executor.Submit(task3)

	// Listen for updates
	completed := 0
	for update := range updates {
		fmt.Printf("[%d] %s: %s\n", update.ID, update.Task.Name(), update.Result.Status)

		if update.Result.IsComplete() {
			completed++
			if completed == 3 {
				break
			}
		}
	}

	// Check history
	history := executor.GetHistory()
	fmt.Printf("\nTotal tasks executed: %d\n", len(history))
}
