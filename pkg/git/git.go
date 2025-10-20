package git

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// GetRepositoryName returns the name of the current git repository
// Returns empty string if not in a git repository or error occurred
func GetRepositoryName() string {
	// Try to get remote URL
	cmd := exec.Command("git", "config", "--get", "remote.origin.url")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	url := strings.TrimSpace(string(output))
	if url == "" {
		return ""
	}

	// Parse repository name from URL
	// Examples:
	// https://github.com/user/repo.git -> repo
	// git@github.com:user/repo.git -> repo
	// /path/to/repo.git -> repo

	// Remove .git suffix if present
	url = strings.TrimSuffix(url, ".git")

	// Extract last part after / or :
	parts := strings.FieldsFunc(url, func(r rune) bool {
		return r == '/' || r == ':'
	})

	if len(parts) > 0 {
		return parts[len(parts)-1]
	}

	return ""
}

// Commit represents a single git commit
type Commit struct {
	Hash      string
	Author    string
	Date      time.Time
	Message   string
	ShortHash string // First 7 characters of hash
}

// GetFileHistory returns the git history for a specific file
// Returns empty slice if not in a git repository, file doesn't exist, or error occurred
func GetFileHistory(filePath string) []Commit {
	return GetFileHistoryWithLimit(filePath, 0)
}

// GetFileHistoryWithLimit returns the git history for a specific file with a limit
// If limit is 0, returns all commits
func GetFileHistoryWithLimit(filePath string, limit int) []Commit {
	args := []string{
		"log",
		"--follow",                    // Follow file renames
		"--format=%H|%an|%at|%s",      // Custom format: hash|author|timestamp|subject
		"--",
		filePath,
	}

	if limit > 0 {
		args = append([]string{"log", "-n", string(rune(limit))}, args[1:]...)
	}

	cmd := exec.Command("git", args...)
	output, err := cmd.Output()
	if err != nil {
		return []Commit{}
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	commits := make([]Commit, 0, len(lines))

	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 4)
		if len(parts) != 4 {
			continue
		}

		hash := parts[0]
		author := parts[1]
		timestampStr := parts[2]
		message := parts[3]

		// Parse timestamp
		var timestamp int64
		if _, err := fmt.Sscanf(timestampStr, "%d", &timestamp); err != nil {
			continue
		}

		commit := Commit{
			Hash:      hash,
			Author:    author,
			Date:      time.Unix(timestamp, 0),
			Message:   message,
			ShortHash: hash[:7],
		}

		commits = append(commits, commit)
	}

	return commits
}

// GetSchemaHistory returns the git history for prisma/schema.prisma
func GetSchemaHistory() []Commit {
	return GetFileHistory("prisma/schema.prisma")
}

// GetSchemaHistoryWithLimit returns limited git history for prisma/schema.prisma
func GetSchemaHistoryWithLimit(limit int) []Commit {
	return GetFileHistoryWithLimit("prisma/schema.prisma", limit)
}

// IsGitRepository checks if the current directory is in a git repository
func IsGitRepository() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

// GetCurrentBranch returns the name of the current git branch
func GetCurrentBranch() string {
	cmd := exec.Command("git", "branch", "--show-current")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}
