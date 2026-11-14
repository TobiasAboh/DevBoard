package project

import (
	"fmt"
	"path"
	"strings"
)

// DefaultExcludedDirs are directories excluded by default unless
// NoDefaultExclusions is set in ScanOptions. These cover version control
// metadata, dependency caches, and IDE configuration that are rarely useful
// for code analysis.
var DefaultExcludedDirs = []string{
	".git",
	"node_modules",
	"__pycache__",
	".venv",
	"venv",
	".idea",
	".vscode",
	".vs",
	".gradle",
	".next",
	".nuxt",
	".svelte-kit",
	".dart_tool",
	".pub-cache",
}

// ExclusionRules holds normalized exclusion patterns for directories and files.
type ExclusionRules struct {
	Dirs  []string
	Files []string
}

// GetExcluded validates and normalizes the exclusion patterns from ScanOptions.
// Default directory exclusions are prepended unless NoDefaultExclusions is set.
func GetExcluded(options ScanOptions) (ExclusionRules, error) {
	allDirs := make([]string, 0, len(options.ExcludeDirs)+len(DefaultExcludedDirs))
	if !options.NoDefaultExclusions {
		allDirs = append(allDirs, DefaultExcludedDirs...)
	}
	allDirs = append(allDirs, options.ExcludeDirs...)

	rules := ExclusionRules{
		Dirs:  make([]string, 0, len(allDirs)),
		Files: make([]string, 0, len(options.ExcludeFiles)),
	}

	for _, pattern := range allDirs {
		normalized, err := normalizeExclusion(pattern)
		if err != nil {
			return rules, err
		}
		rules.Dirs = append(rules.Dirs, normalized)
	}

	for _, pattern := range options.ExcludeFiles {
		normalized, err := normalizeExclusion(pattern)
		if err != nil {
			return rules, err
		}
		rules.Files = append(rules.Files, normalized)
	}

	return rules, nil
}

func normalizeExclusion(pattern string) (string, error) {
	pattern = strings.TrimSpace(pattern)
	pattern = strings.ReplaceAll(pattern, "\\", "/")

	if pattern == "" || strings.HasPrefix(pattern, "/") {
		return "", fmt.Errorf("invalid exclusion pattern: %q", pattern)
	}

	for _, part := range strings.Split(pattern, "/") {
		if part == ".." {
			return "", fmt.Errorf(
				"parent directory references are not allowed: %q",
				pattern,
			)
		}
	}

	pattern = path.Clean(pattern)

	if _, err := path.Match(pattern, ""); err != nil {
		return "", fmt.Errorf(
			"invalid exclusion pattern %q: %w",
			pattern,
			err,
		)
	}

	return pattern, nil
}

// matchesExclusion checks whether a relative path matches any of the given
// exclusion patterns. Patterns that contain a "/" are matched against the full
// relative path. Patterns without a "/" are matched against the basename only,
// so they apply anywhere in the project tree.
func matchesExclusion(
	patterns []string,
	relativePath string,
) bool {
	for _, pattern := range patterns {
		target := relativePath

		// Patterns without a slash match the basename
		// anywhere in the project.
		if !strings.Contains(pattern, "/") {
			target = path.Base(relativePath)
		}

		matched, err := path.Match(pattern, target)
		if err == nil && matched {
			return true
		}
	}

	return false
}
