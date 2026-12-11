package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractFilePathsFromText(t *testing.T) {
	text := "Create a new test file `apps/api/internal/auth/jwt_test.go`. Also check 'apps/web/src/index.tsx' and config.json."
	paths := ExtractFilePathsFromText(text)

	expected := map[string]bool{
		filepath.Clean("apps/api/internal/auth/jwt_test.go"): true,
		filepath.Clean("apps/web/src/index.tsx"):            true,
		filepath.Clean("config.json"):                       true,
	}

	for _, p := range paths {
		delete(expected, p)
	}

	if len(expected) > 0 {
		t.Errorf("failed to extract expected paths: %v from %v", expected, paths)
	}
}

func TestResolveWorkDir_GoMonorepo(t *testing.T) {
	tempRoot := t.TempDir()

	// Setup monorepo structure:
	// tempRoot/
	//   package.json (root)
	//   apps/
	//     api/
	//       go.mod
	//       internal/auth/jwt_test.go
	//     web/
	//       package.json
	apiDir := filepath.Join(tempRoot, "apps", "api")
	authDir := filepath.Join(apiDir, "internal", "auth")
	webDir := filepath.Join(tempRoot, "apps", "web")

	_ = os.MkdirAll(authDir, 0755)
	_ = os.MkdirAll(webDir, 0755)

	_ = os.WriteFile(filepath.Join(tempRoot, "package.json"), []byte("{}"), 0644)
	_ = os.WriteFile(filepath.Join(apiDir, "go.mod"), []byte("module test/api\n\ngo 1.22"), 0644)
	_ = os.WriteFile(filepath.Join(authDir, "jwt_test.go"), []byte("package auth"), 0644)
	_ = os.WriteFile(filepath.Join(webDir, "package.json"), []byte(`{"name":"web"}`), 0644)

	// Case 1: Command is "go build ./..." with context file in apps/api/internal/auth/jwt_test.go
	relFile := filepath.Join("apps", "api", "internal", "auth", "jwt_test.go")
	workDir := ResolveWorkDirForCommand(tempRoot, "go build ./...", []string{relFile})
	if workDir != apiDir {
		t.Errorf("expected workDir %q, got %q", apiDir, workDir)
	}

	// Case 2: Command is "go build ./..." with NO context files, but only 1 go.mod in project
	workDirNoCtx := ResolveWorkDirForCommand(tempRoot, "go build ./...", nil)
	if workDirNoCtx != apiDir {
		t.Errorf("expected auto-detected workDir %q, got %q", apiDir, workDirNoCtx)
	}

	// Case 3: Command is "go test ./..." with hint in description
	workDirHint := ResolveWorkDirForCommand(tempRoot, "go test ./...", nil, "Fix issue in apps/api/internal/auth/jwt_test.go")
	if workDirHint != apiDir {
		t.Errorf("expected hint-detected workDir %q, got %q", apiDir, workDirHint)
	}

	// Case 4: Command is "npm test" targeting web
	relWeb := filepath.Join("apps", "web", "index.tsx")
	webWorkDir := ResolveWorkDirForCommand(tempRoot, "npm test", []string{relWeb})
	if webWorkDir != webDir {
		t.Errorf("expected web workDir %q, got %q", webDir, webWorkDir)
	}
}

func TestResolveWorkDir_RootGo(t *testing.T) {
	tempRoot := t.TempDir()

	_ = os.WriteFile(filepath.Join(tempRoot, "go.mod"), []byte("module myroot\n\ngo 1.22"), 0644)

	workDir := ResolveWorkDirForCommand(tempRoot, "go build ./...", nil)
	if workDir != tempRoot {
		t.Errorf("expected root workDir %q, got %q", tempRoot, workDir)
	}
}

func TestInferTaskBuildCommands(t *testing.T) {
	projectRoot := t.TempDir()

	// Monorepo with Go and TypeScript
	languages := []string{"Go", "TypeScript", "JavaScript"}

	// Task 1: Go backend task
	goCmds := InferTaskBuildCommands(projectRoot, languages, "Add unit tests for TokenService", "Create a new test file apps/api/internal/auth/jwt_test.go", nil)
	if len(goCmds) != 1 || goCmds[0] != "go test ./..." {
		t.Errorf("expected ['go test ./...'], got %v", goCmds)
	}

	// Task 2: Go build task
	goBuildCmds := InferTaskBuildCommands(projectRoot, languages, "Implement TokenService", "Add token validation in apps/api", nil)
	if len(goBuildCmds) != 1 || goBuildCmds[0] != "go build ./..." {
		t.Errorf("expected ['go build ./...'], got %v", goBuildCmds)
	}

	// Task 3: Frontend task
	webCmds := InferTaskBuildCommands(projectRoot, languages, "Design Cart Page", "Create component in apps/web/src/Cart.tsx", nil)
	if len(webCmds) != 1 || webCmds[0] != "npm test" {
		t.Errorf("expected ['npm test'], got %v", webCmds)
	}
}

func TestAdjustCommandForWorkDir(t *testing.T) {
	projectRoot := filepath.Clean("C:/projects/fashion-store")
	workDir := filepath.Clean("C:/projects/fashion-store/apps/api")

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "go test with package path including submodule prefix",
			input:    "go test ./apps/api/internal/auth",
			expected: "go test ./internal/auth",
		},
		{
			name:     "go test with single test file converted to package target",
			input:    "go test apps/api/internal/auth/jwt_test.go",
			expected: "go test ./internal/auth",
		},
		{
			name:     "go test wildcard with submodule prefix",
			input:    "go test apps/api/...",
			expected: "go test ./...",
		},
		{
			name:     "go build wildcard already relative",
			input:    "go build ./...",
			expected: "go build ./...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AdjustCommandForWorkDir(projectRoot, workDir, tt.input)
			if got != tt.expected {
				t.Errorf("AdjustCommandForWorkDir(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

