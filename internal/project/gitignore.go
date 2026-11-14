package project

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	gitignore "github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

// ReadGitIgnore reads a .gitignore file from the given directory and returns
// parsed patterns scoped to the specified domain (path components from the
// project root to the directory containing the .gitignore file).
// A nil domain means the root .gitignore. Returns nil, nil if no .gitignore
// file exists in the directory.
func ReadGitIgnore(directory string, domain []string) ([]gitignore.Pattern, error) {
	ignorePath := filepath.Join(directory, ".gitignore")

	file, err := os.Open(ignorePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to open %s: %w", ignorePath, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	var patterns []gitignore.Pattern

	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")

		// Skip blank lines and comments.
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		patterns = append(
			patterns,
			gitignore.ParsePattern(line, domain),
		)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", ignorePath, err)
	}

	return patterns, nil
}
