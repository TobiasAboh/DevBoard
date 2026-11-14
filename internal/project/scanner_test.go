package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

// createFile creates a file at dir/relPath with the given content, creating
// intermediate directories as needed.
func createFile(t *testing.T, dir, relPath, content string) {
	t.Helper()
	fullPath := filepath.Join(dir, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("failed to create directories for %s: %v", relPath, err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", relPath, err)
	}
}

// fileExists reports whether relPath appears in info.Files.
func fileExists(info ProjectInfo, relPath string) bool {
	for _, f := range info.Files {
		if f.Path == relPath {
			return true
		}
	}
	return false
}

// getFile returns the ProjectFile for relPath, or nil if not found.
func getFile(info ProjectInfo, relPath string) *ProjectFile {
	for i := range info.Files {
		if info.Files[i].Path == relPath {
			return &info.Files[i]
		}
	}
	return nil
}

// dirExists reports whether relPath appears in info.Directories.
func dirExists(info ProjectInfo, relPath string) bool {
	for _, d := range info.Directories {
		if d == relPath {
			return true
		}
	}
	return false
}

// skippedPathExists reports whether relPath appears in info.SkippedPaths.
func skippedPathExists(info ProjectInfo, relPath string) bool {
	for _, sp := range info.SkippedPaths {
		if sp.Path == relPath {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Standard test project layout used by several tests
// ---------------------------------------------------------------------------
//
//	test-project/
//	├── .gitignore          (*.log, !important.log, node_modules/)
//	├── README.md
//	├── debug.log
//	├── important.log
//	├── .env
//	├── frontend/
//	│   ├── .gitignore      (generated/)
//	│   ├── generated/
//	│   │   └── api.ts
//	│   └── src/
//	│       └── App.tsx
//	└── backend/
//	    ├── main.go
//	    └── generated/
//	        └── api.go

func setupTestProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	// Root .gitignore
	createFile(t, root, ".gitignore", "*.log\n!important.log\nnode_modules/\n")

	// Root-level files
	createFile(t, root, "README.md", "# Test Project")
	createFile(t, root, "debug.log", "debug output")
	createFile(t, root, "important.log", "important output")
	createFile(t, root, ".env", "SECRET=abc")

	// frontend/
	createFile(t, root, "frontend/.gitignore", "generated/\n")
	createFile(t, root, "frontend/generated/api.ts", "export const api = {};")
	createFile(t, root, "frontend/src/App.tsx", "function App() {}")

	// backend/
	createFile(t, root, "backend/main.go", "package main")
	createFile(t, root, "backend/generated/api.go", "package generated")

	return root
}

// ---------------------------------------------------------------------------
// Scanner tests
// ---------------------------------------------------------------------------

// TestScanProject_RelativePaths verifies that all file paths are stored
// relative to the project root and use forward slashes.
func TestScanProject_RelativePaths(t *testing.T) {
	root := setupTestProject(t)

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	for _, f := range info.Files {
		if filepath.IsAbs(f.Path) {
			t.Errorf("file path should be relative, got %s", f.Path)
		}
		if strings.Contains(f.Path, "\\") {
			t.Errorf("file path should use forward slashes, got %s", f.Path)
		}
	}

	// Spot-check expected relative paths.
	expected := []string{
		"README.md",
		"frontend/src/App.tsx",
		"backend/main.go",
	}
	for _, ep := range expected {
		if !fileExists(info, ep) {
			t.Errorf("expected file %q in scan results", ep)
		}
	}
}

// TestScanProject_MaxFileSize verifies that files larger than the configured
// maximum are still recorded but are not hashed.
func TestScanProject_MaxFileSize(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "small.txt", "hello")

	// Create a file larger than the threshold.
	largePath := filepath.Join(root, "large.bin")
	if err := os.WriteFile(largePath, make([]byte, 2048), 0o644); err != nil {
		t.Fatalf("failed to create large file: %v", err)
	}

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		MaxFileSize:         1024,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// Small file: should be hashed normally.
	small := getFile(info, "small.txt")
	if small == nil {
		t.Fatal("small.txt not found in scan results")
	}
	if small.HashSkipped {
		t.Error("small.txt should not have HashSkipped set")
	}
	if small.ContentHash == "" {
		t.Error("small.txt should have a ContentHash")
	}

	// Large file: recorded but not hashed.
	large := getFile(info, "large.bin")
	if large == nil {
		t.Fatal("large.bin not found in scan results")
	}
	if !large.HashSkipped {
		t.Error("large.bin should have HashSkipped set")
	}
	if large.ContentHash != "" {
		t.Error("large.bin should have an empty ContentHash")
	}
}

// TestScanProject_RelativeExclusions verifies that path-based exclusion rules
// exclude only the specified paths and do not accidentally exclude unrelated
// directories or files with the same name elsewhere.
func TestScanProject_RelativeExclusions(t *testing.T) {
	root := setupTestProject(t)

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		ExcludeDirs:         []string{"backend/generated"},
		ExcludeFiles:        []string{".env"},
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// backend/generated should be excluded entirely.
	if dirExists(info, "backend/generated") {
		t.Error("backend/generated directory should be excluded")
	}
	if fileExists(info, "backend/generated/api.go") {
		t.Error("backend/generated/api.go should be excluded")
	}

	// backend/main.go should still be present.
	if !fileExists(info, "backend/main.go") {
		t.Error("backend/main.go should be included")
	}

	// .env should be excluded (basename pattern matches anywhere).
	if fileExists(info, ".env") {
		t.Error(".env should be excluded")
	}

	// frontend/generated should NOT be excluded — only backend/generated was
	// listed in the exclusion rules.
	if !dirExists(info, "frontend/generated") {
		t.Error("frontend/generated should NOT be excluded by backend/generated rule")
	}
	if !fileExists(info, "frontend/generated/api.ts") {
		t.Error("frontend/generated/api.ts should NOT be excluded by backend/generated rule")
	}
}

// TestScanProject_RootGitignore verifies that the root .gitignore patterns
// are applied correctly, including wildcard matching and negation.
func TestScanProject_RootGitignore(t *testing.T) {
	root := setupTestProject(t)

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		RespectGitIgnore:    true,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// debug.log should be excluded by the *.log rule.
	if fileExists(info, "debug.log") {
		t.Error("debug.log should be excluded by *.log gitignore rule")
	}

	// important.log should be included by the !important.log negation.
	if !fileExists(info, "important.log") {
		t.Error("important.log should be included by negation rule")
	}

	// README.md should remain.
	if !fileExists(info, "README.md") {
		t.Error("README.md should be included")
	}
}

// TestScanProject_NestedGitignore verifies that a .gitignore inside a
// subdirectory only affects paths within that subtree and does not interfere
// with identically named directories elsewhere.
func TestScanProject_NestedGitignore(t *testing.T) {
	root := setupTestProject(t)

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		RespectGitIgnore:    true,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// frontend/generated/api.ts should be excluded by frontend/.gitignore.
	if fileExists(info, "frontend/generated/api.ts") {
		t.Error("frontend/generated/api.ts should be excluded by nested .gitignore")
	}

	// backend/generated/api.go should NOT be excluded — the nested rule is
	// scoped to the frontend/ subtree.
	if !fileExists(info, "backend/generated/api.go") {
		t.Error("backend/generated/api.go should NOT be excluded by frontend's .gitignore")
	}

	// frontend/src/App.tsx should remain.
	if !fileExists(info, "frontend/src/App.tsx") {
		t.Error("frontend/src/App.tsx should be included")
	}
}

// TestScanProject_GitignoreNegation focuses specifically on the negation
// pattern (!pattern) to confirm that excluded files can be re-included.
func TestScanProject_GitignoreNegation(t *testing.T) {
	root := t.TempDir()

	// Exclude all .log files, then re-include important.log.
	createFile(t, root, ".gitignore", "*.log\n!important.log\n")
	createFile(t, root, "debug.log", "debug")
	createFile(t, root, "error.log", "error")
	createFile(t, root, "important.log", "important")
	createFile(t, root, "readme.txt", "hello")

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		RespectGitIgnore:    true,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	if fileExists(info, "debug.log") {
		t.Error("debug.log should be excluded")
	}
	if fileExists(info, "error.log") {
		t.Error("error.log should be excluded")
	}
	if !fileExists(info, "important.log") {
		t.Error("important.log should be included by negation")
	}
	if !fileExists(info, "readme.txt") {
		t.Error("readme.txt should be included")
	}
}

// TestScanProject_MissingGitignore verifies that scanning succeeds without
// error when RespectGitIgnore is enabled but no .gitignore file exists.
func TestScanProject_MissingGitignore(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "main.go", "package main")
	createFile(t, root, "README.md", "# Hello")

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		RespectGitIgnore:    true,
	})
	if err != nil {
		t.Fatalf("ScanProject should succeed without .gitignore: %v", err)
	}

	if !fileExists(info, "main.go") {
		t.Error("main.go should be included")
	}
	if !fileExists(info, "README.md") {
		t.Error("README.md should be included")
	}
}

// TestScanProject_GitignoreDisabled verifies that .gitignore files are
// completely ignored when RespectGitIgnore is false.
func TestScanProject_GitignoreDisabled(t *testing.T) {
	root := setupTestProject(t)

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		RespectGitIgnore:    false,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// debug.log should be present because gitignore is off.
	if !fileExists(info, "debug.log") {
		t.Error("debug.log should be included when gitignore is disabled")
	}

	// frontend/generated/api.ts should be present.
	if !fileExists(info, "frontend/generated/api.ts") {
		t.Error("frontend/generated/api.ts should be included when gitignore is disabled")
	}
}

// TestScanProject_CombinedExclusionsAndGitignore verifies that user-defined
// exclusion rules and .gitignore patterns work together correctly.
func TestScanProject_CombinedExclusionsAndGitignore(t *testing.T) {
	root := setupTestProject(t)

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		RespectGitIgnore:    true,
		ExcludeDirs:         []string{"backend/generated"},
		ExcludeFiles:        []string{".env"},
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// User exclusion: backend/generated excluded.
	if fileExists(info, "backend/generated/api.go") {
		t.Error("backend/generated/api.go should be excluded by user rule")
	}

	// User exclusion: .env excluded.
	if fileExists(info, ".env") {
		t.Error(".env should be excluded by user rule")
	}

	// Gitignore: debug.log excluded.
	if fileExists(info, "debug.log") {
		t.Error("debug.log should be excluded by gitignore")
	}

	// Gitignore negation: important.log included.
	if !fileExists(info, "important.log") {
		t.Error("important.log should be included by gitignore negation")
	}

	// Nested gitignore: frontend/generated excluded.
	if fileExists(info, "frontend/generated/api.ts") {
		t.Error("frontend/generated/api.ts should be excluded by nested gitignore")
	}

	// These should survive all rules.
	if !fileExists(info, "README.md") {
		t.Error("README.md should be included")
	}
	if !fileExists(info, "backend/main.go") {
		t.Error("backend/main.go should be included")
	}
	if !fileExists(info, "frontend/src/App.tsx") {
		t.Error("frontend/src/App.tsx should be included")
	}
}

// ---------------------------------------------------------------------------
// Default exclusion tests
// ---------------------------------------------------------------------------

// TestScanProject_DefaultExclusions verifies that directories in
// DefaultExcludedDirs are excluded automatically.
func TestScanProject_DefaultExclusions(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "main.go", "package main")
	createFile(t, root, ".git/HEAD", "ref: refs/heads/main")
	createFile(t, root, ".git/config", "[core]")
	createFile(t, root, "node_modules/leftpad/index.js", "module.exports = {}")
	createFile(t, root, "__pycache__/app.cpython-312.pyc", "bytecode")
	createFile(t, root, ".vscode/settings.json", "{}")
	createFile(t, root, "src/app.py", "print('hello')")

	info, err := ScanProject("test", root, ScanOptions{})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// All default-excluded directories should be absent.
	if dirExists(info, ".git") {
		t.Error(".git should be excluded by default")
	}
	if dirExists(info, "node_modules") {
		t.Error("node_modules should be excluded by default")
	}
	if dirExists(info, "__pycache__") {
		t.Error("__pycache__ should be excluded by default")
	}
	if dirExists(info, ".vscode") {
		t.Error(".vscode should be excluded by default")
	}

	// Files inside default-excluded directories should be absent.
	if fileExists(info, ".git/HEAD") {
		t.Error("files inside .git should be excluded")
	}
	if fileExists(info, "node_modules/leftpad/index.js") {
		t.Error("files inside node_modules should be excluded")
	}

	// Non-excluded files should remain.
	if !fileExists(info, "main.go") {
		t.Error("main.go should be included")
	}
	if !fileExists(info, "src/app.py") {
		t.Error("src/app.py should be included")
	}
}

// TestScanProject_NoDefaultExclusions verifies that setting
// NoDefaultExclusions includes directories that would normally be excluded.
func TestScanProject_NoDefaultExclusions(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "main.go", "package main")
	createFile(t, root, ".git/HEAD", "ref: refs/heads/main")
	createFile(t, root, "node_modules/leftpad/index.js", "module.exports = {}")

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// With defaults disabled, everything should be present.
	if !dirExists(info, ".git") {
		t.Error(".git should be included with NoDefaultExclusions")
	}
	if !dirExists(info, "node_modules") {
		t.Error("node_modules should be included with NoDefaultExclusions")
	}
	if !fileExists(info, ".git/HEAD") {
		t.Error(".git/HEAD should be included with NoDefaultExclusions")
	}
	if !fileExists(info, "node_modules/leftpad/index.js") {
		t.Error("node_modules/leftpad/index.js should be included with NoDefaultExclusions")
	}
}

// ---------------------------------------------------------------------------
// Symlink tests
// ---------------------------------------------------------------------------

// TestScanProject_SymlinkSkipped verifies that symlinks are skipped and
// recorded in SkippedPaths when FollowSymlinks is disabled (the default).
func TestScanProject_SymlinkSkipped(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "real.txt", "real content")

	// Try to create a symlink. Skip the test if the OS does not support it.
	linkPath := filepath.Join(root, "link.txt")
	targetPath := filepath.Join(root, "real.txt")
	if err := os.Symlink(targetPath, linkPath); err != nil {
		t.Skipf("symlinks not supported on this system: %v", err)
	}

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// The real file should be included.
	if !fileExists(info, "real.txt") {
		t.Error("real.txt should be included")
	}

	// The symlink should NOT appear in files.
	if fileExists(info, "link.txt") {
		t.Error("link.txt should be skipped when FollowSymlinks is false")
	}

	// The symlink should be recorded in SkippedPaths.
	if !skippedPathExists(info, "link.txt") {
		t.Error("link.txt should appear in SkippedPaths")
	}
}

// TestScanProject_SymlinkFollowed verifies that file symlinks are resolved
// and included when FollowSymlinks is enabled.
func TestScanProject_SymlinkFollowed(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "real.txt", "real content")

	linkPath := filepath.Join(root, "link.txt")
	targetPath := filepath.Join(root, "real.txt")
	if err := os.Symlink(targetPath, linkPath); err != nil {
		t.Skipf("symlinks not supported on this system: %v", err)
	}

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		FollowSymlinks:      true,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// Both the real file and the symlink should be included.
	if !fileExists(info, "real.txt") {
		t.Error("real.txt should be included")
	}
	if !fileExists(info, "link.txt") {
		t.Error("link.txt should be included when FollowSymlinks is true")
	}

	// They should produce the same content hash.
	real := getFile(info, "real.txt")
	link := getFile(info, "link.txt")
	if real != nil && link != nil && real.ContentHash != link.ContentHash {
		t.Errorf("real.txt and link.txt should have the same hash, got %q vs %q",
			real.ContentHash, link.ContentHash)
	}
}

// TestScanProject_DirSymlinkNeverFollowed verifies that directory symlinks
// are always skipped, even with FollowSymlinks enabled, to prevent cycles.
func TestScanProject_DirSymlinkNeverFollowed(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "subdir/file.txt", "content")

	linkPath := filepath.Join(root, "link-to-subdir")
	targetPath := filepath.Join(root, "subdir")
	if err := os.Symlink(targetPath, linkPath); err != nil {
		t.Skipf("symlinks not supported on this system: %v", err)
	}

	info, err := ScanProject("test", root, ScanOptions{
		NoDefaultExclusions: true,
		FollowSymlinks:      true,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// The real directory and its file should be traversed.
	if !fileExists(info, "subdir/file.txt") {
		t.Error("subdir/file.txt should be included")
	}

	// The symlinked directory should NOT be listed as a directory.
	if dirExists(info, "link-to-subdir") {
		t.Error("link-to-subdir should not be traversed as a directory")
	}

	// It should be recorded as skipped.
	if !skippedPathExists(info, "link-to-subdir") {
		t.Error("link-to-subdir should appear in SkippedPaths")
	}
}
