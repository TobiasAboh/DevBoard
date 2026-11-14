package project

import (
	"testing"
)

func TestGetExcluded_ValidPatterns(t *testing.T) {
	options := ScanOptions{
		NoDefaultExclusions: true,
		ExcludeFiles:        []string{".env", "*.log"},
		ExcludeDirs:         []string{"node_modules", "backend/generated"},
	}

	rules, err := GetExcluded(options)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(rules.Files) != 2 {
		t.Errorf("expected 2 file rules, got %d", len(rules.Files))
	}
	if len(rules.Dirs) != 2 {
		t.Errorf("expected 2 dir rules, got %d", len(rules.Dirs))
	}
}

func TestGetExcluded_DefaultExclusions(t *testing.T) {
	// With defaults enabled, the dir rules should include DefaultExcludedDirs
	// plus any user-specified patterns.
	options := ScanOptions{
		ExcludeDirs: []string{"custom"},
	}

	rules, err := GetExcluded(options)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedDirs := len(DefaultExcludedDirs) + 1
	if len(rules.Dirs) != expectedDirs {
		t.Errorf("expected %d dir rules (defaults + 1 custom), got %d",
			expectedDirs, len(rules.Dirs))
	}

	// Verify that .git is in the rules (it's a default).
	found := false
	for _, d := range rules.Dirs {
		if d == ".git" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected .git in default dir exclusions")
	}
}

func TestGetExcluded_NoDefaultExclusions(t *testing.T) {
	options := ScanOptions{
		NoDefaultExclusions: true,
		ExcludeDirs:         []string{"custom"},
	}

	rules, err := GetExcluded(options)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(rules.Dirs) != 1 {
		t.Errorf("expected 1 dir rule with defaults disabled, got %d", len(rules.Dirs))
	}
}

func TestGetExcluded_InvalidPatterns(t *testing.T) {
	tests := []struct {
		name    string
		options ScanOptions
	}{
		{
			name: "absolute path in dirs",
			options: ScanOptions{
				NoDefaultExclusions: true,
				ExcludeDirs:         []string{"/absolute/path"},
			},
		},
		{
			name: "parent traversal in dirs",
			options: ScanOptions{
				NoDefaultExclusions: true,
				ExcludeDirs:         []string{"../escape"},
			},
		},
		{
			name: "empty pattern in files",
			options: ScanOptions{
				NoDefaultExclusions: true,
				ExcludeFiles:        []string{""},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := GetExcluded(tc.options)
			if err == nil {
				t.Error("expected error for invalid pattern")
			}
		})
	}
}

func TestMatchesExclusion_BasenameFallback(t *testing.T) {
	// A pattern without "/" should match the basename anywhere in the tree.
	if !matchesExclusion([]string{".env"}, "some/deep/.env") {
		t.Error("expected .env to match by basename at any depth")
	}
	if !matchesExclusion([]string{".env"}, ".env") {
		t.Error("expected .env to match at root level")
	}
}

func TestMatchesExclusion_RelativePath(t *testing.T) {
	// A pattern with "/" should match the full relative path only.
	if !matchesExclusion([]string{"backend/generated"}, "backend/generated") {
		t.Error("expected backend/generated to match")
	}
	if matchesExclusion([]string{"backend/generated"}, "frontend/generated") {
		t.Error("frontend/generated should NOT match backend/generated pattern")
	}
}

func TestMatchesExclusion_WildcardPattern(t *testing.T) {
	if !matchesExclusion([]string{"*.log"}, "debug.log") {
		t.Error("expected *.log to match debug.log")
	}
	if !matchesExclusion([]string{"*.log"}, "deep/dir/error.log") {
		t.Error("expected *.log to match deep/dir/error.log by basename")
	}
	if matchesExclusion([]string{"*.log"}, "main.go") {
		t.Error("expected *.log to NOT match main.go")
	}
}
