package shell

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

// ShellTask represents a task that executes an external shell command
type ShellTask struct {
	name    string
	command string
	args    []string
}

// NewShellTask creates a new shell task
func NewShellTask(name string, command string, args ...string) *ShellTask {
	return &ShellTask{
		name:    name,
		command: command,
		args:    args,
	}
}

// Name returns the task name
func (t *ShellTask) Name() string {
	return t.name
}

// Execute runs the shell command and returns the result
func (t *ShellTask) Execute(ctx context.Context) *Result {
	start := time.Now()

	// Create command with context
	cmd := exec.CommandContext(ctx, t.command, t.args...)

	// Capture output
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Execute command
	err := cmd.Run()
	duration := time.Since(start)

	// Build result
	result := &Result{
		Duration: duration,
		ExitCode: 0,
	}

	// Combine stdout and stderr
	output := stdout.String()
	if stderr.Len() > 0 {
		if len(output) > 0 {
			output += "\n"
		}
		output += stderr.String()
	}
	result.Output = strings.TrimSpace(output)

	// Determine status and exit code
	if err != nil {
		result.Status = StatusFailed
		result.Error = err

		// Extract exit code if available
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = -1
		}
	} else {
		result.Status = StatusSuccess
		result.ExitCode = 0
	}

	return result
}

// CommandString returns the full command string for display
func (t *ShellTask) CommandString() string {
	if len(t.args) == 0 {
		return t.command
	}
	return t.command + " " + strings.Join(t.args, " ")
}
