package shell

import (
	"time"
)

// Status represents the execution status of a task
type Status int

const (
	StatusPending Status = iota
	StatusRunning
	StatusSuccess
	StatusFailed
	StatusCancelled
)

// String returns the string representation of the status
func (s Status) String() string {
	switch s {
	case StatusPending:
		return "Pending"
	case StatusRunning:
		return "Running"
	case StatusSuccess:
		return "Success"
	case StatusFailed:
		return "Failed"
	case StatusCancelled:
		return "Cancelled"
	default:
		return "Unknown"
	}
}

// Result represents the result of a task execution
type Result struct {
	Status   Status        // Current status
	Output   string        // Standard output or log messages
	Error    error         // Error if failed
	Data     interface{}   // Generic data returned by the task
	Duration time.Duration // Execution duration
	ExitCode int           // Exit code (for shell commands)
}

// IsRunning returns true if the task is currently running
func (r *Result) IsRunning() bool {
	return r.Status == StatusRunning
}

// IsComplete returns true if the task has completed (success, failed, or cancelled)
func (r *Result) IsComplete() bool {
	return r.Status == StatusSuccess || r.Status == StatusFailed || r.Status == StatusCancelled
}

// IsSuccess returns true if the task completed successfully
func (r *Result) IsSuccess() bool {
	return r.Status == StatusSuccess
}

// IsFailed returns true if the task failed
func (r *Result) IsFailed() bool {
	return r.Status == StatusFailed
}
