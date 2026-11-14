package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func createTestFile(t *testing.T, dir, relPath, content string) {
	t.Helper()
	fullPath := filepath.Join(dir, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("failed to create directories for %s: %v", relPath, err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", relPath, err)
	}
}

func contains(slice []string, item string) bool {
	return slices.Contains(slice, item)
}

func TestDetectTechnologies_GoProject(t *testing.T) {
	root := t.TempDir()
	goModContent := `module example.com/my-go-app

go 1.22

require (
	github.com/gin-gonic/gin v1.9.1
	github.com/spf13/cobra v1.8.0
	github.com/stretchr/testify v1.8.4 // indirect
)

require github.com/wailsapp/wails/v2 v2.8.0
`
	createTestFile(t, root, "go.mod", goModContent)
	createTestFile(t, root, "main.go", "package main\nfunc main() {}")
	createTestFile(t, root, "wails.json", `{"name": "my-go-app"}`)

	info, err := ScanProject("test-go", root, ScanOptions{})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// Languages
	if !contains(info.Languages, "Go") {
		t.Errorf("expected Go in Languages, got %v", info.Languages)
	}

	// Package managers
	if !contains(info.PackageManagers, "Go Modules") {
		t.Errorf("expected Go Modules in PackageManagers, got %v", info.PackageManagers)
	}

	// Build tools
	if !contains(info.BuildTools, "go") {
		t.Errorf("expected go in BuildTools, got %v", info.BuildTools)
	}
	if !contains(info.BuildTools, "Wails CLI") {
		t.Errorf("expected Wails CLI in BuildTools, got %v", info.BuildTools)
	}

	// Frameworks
	if !contains(info.Frameworks, "Gin") {
		t.Errorf("expected Gin in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.Frameworks, "Wails") {
		t.Errorf("expected Wails in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.Frameworks, "Cobra") {
		t.Errorf("expected Cobra in Frameworks, got %v", info.Frameworks)
	}

	// Dependencies (direct should be present, indirect should be ignored)
	if !contains(info.Dependencies, "github.com/gin-gonic/gin") {
		t.Errorf("expected direct dependency github.com/gin-gonic/gin, got %v", info.Dependencies)
	}
	if contains(info.Dependencies, "github.com/stretchr/testify") {
		t.Errorf("indirect dependency github.com/stretchr/testify should not be included, got %v", info.Dependencies)
	}

	// Config files
	if !contains(info.ConfigFiles, "go.mod") {
		t.Errorf("expected go.mod in ConfigFiles, got %v", info.ConfigFiles)
	}
	if !contains(info.ConfigFiles, "wails.json") {
		t.Errorf("expected wails.json in ConfigFiles, got %v", info.ConfigFiles)
	}
}

func TestDetectTechnologies_NodeReactTypeScript(t *testing.T) {
	root := t.TempDir()
	packageJSONContent := `{
  "name": "my-react-app",
  "packageManager": "pnpm@9.1.0",
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "tailwindcss": "^3.4.1"
  },
  "devDependencies": {
    "typescript": "^5.4.0",
    "vite": "^5.2.0"
  }
}`
	createTestFile(t, root, "package.json", packageJSONContent)
	createTestFile(t, root, "tsconfig.json", "{}")
	createTestFile(t, root, "vite.config.ts", "export default {}")
	createTestFile(t, root, "pnpm-lock.yaml", "lockfileVersion: '9.0'")
	createTestFile(t, root, "src/App.tsx", "export default function App() {}")

	info, err := ScanProject("test-node", root, ScanOptions{})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	// Languages
	if !contains(info.Languages, "JavaScript") {
		t.Errorf("expected JavaScript in Languages, got %v", info.Languages)
	}
	if !contains(info.Languages, "TypeScript") {
		t.Errorf("expected TypeScript in Languages, got %v", info.Languages)
	}

	// Frameworks
	if !contains(info.Frameworks, "React") {
		t.Errorf("expected React in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.Frameworks, "Tailwind CSS") {
		t.Errorf("expected Tailwind CSS in Frameworks, got %v", info.Frameworks)
	}

	// Build tools
	if !contains(info.BuildTools, "Vite") {
		t.Errorf("expected Vite in BuildTools, got %v", info.BuildTools)
	}

	// Package manager
	if !contains(info.PackageManagers, "pnpm") {
		t.Errorf("expected pnpm in PackageManagers, got %v", info.PackageManagers)
	}

	// Dependencies
	if !contains(info.Dependencies, "react") {
		t.Errorf("expected react in Dependencies, got %v", info.Dependencies)
	}

	// Config files
	if !contains(info.ConfigFiles, "package.json") {
		t.Errorf("expected package.json in ConfigFiles, got %v", info.ConfigFiles)
	}
	if !contains(info.ConfigFiles, "tsconfig.json") {
		t.Errorf("expected tsconfig.json in ConfigFiles, got %v", info.ConfigFiles)
	}
	if !contains(info.ConfigFiles, "vite.config.ts") {
		t.Errorf("expected vite.config.ts in ConfigFiles, got %v", info.ConfigFiles)
	}
}

func TestDetectTechnologies_PythonProject(t *testing.T) {
	root := t.TempDir()
	reqsContent := `# Core dependencies
Flask==3.0.0
fastapi>=0.110.0
torch
celery
requests
`
	createTestFile(t, root, "requirements.txt", reqsContent)
	createTestFile(t, root, "app.py", "print('hello')")
	createTestFile(t, root, ".env", "SECRET=123")

	info, err := ScanProject("test-python", root, ScanOptions{})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	if !contains(info.Languages, "Python") {
		t.Errorf("expected Python in Languages, got %v", info.Languages)
	}
	if !contains(info.PackageManagers, "pip") {
		t.Errorf("expected pip in PackageManagers, got %v", info.PackageManagers)
	}
	if !contains(info.Frameworks, "Flask") {
		t.Errorf("expected Flask in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.Frameworks, "FastAPI") {
		t.Errorf("expected FastAPI in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.Frameworks, "PyTorch") {
		t.Errorf("expected PyTorch in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.Frameworks, "Celery") {
		t.Errorf("expected Celery in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.Dependencies, "Flask") {
		t.Errorf("expected Flask in Dependencies, got %v", info.Dependencies)
	}
	if !contains(info.ConfigFiles, "requirements.txt") {
		t.Errorf("expected requirements.txt in ConfigFiles, got %v", info.ConfigFiles)
	}
	if !contains(info.ConfigFiles, ".env") {
		t.Errorf("expected .env in ConfigFiles, got %v", info.ConfigFiles)
	}
}

func TestDetectTechnologies_RustProject(t *testing.T) {
	root := t.TempDir()
	cargoContent := `[package]
name = "my-service"
version = "0.1.0"
edition = "2021"

[dependencies]
actix-web = "4"
tokio = { version = "1", features = ["full"] }
serde = { version = "1.0", features = ["derive"] }
`
	createTestFile(t, root, "Cargo.toml", cargoContent)
	createTestFile(t, root, "src/main.rs", "fn main() {}")

	info, err := ScanProject("test-rust", root, ScanOptions{})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	if !contains(info.Languages, "Rust") {
		t.Errorf("expected Rust in Languages, got %v", info.Languages)
	}
	if !contains(info.PackageManagers, "Cargo") {
		t.Errorf("expected Cargo in PackageManagers, got %v", info.PackageManagers)
	}
	if !contains(info.BuildTools, "Cargo") {
		t.Errorf("expected Cargo in BuildTools, got %v", info.BuildTools)
	}
	if !contains(info.Frameworks, "Actix Web") {
		t.Errorf("expected Actix Web in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.Frameworks, "Tokio") {
		t.Errorf("expected Tokio in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.Dependencies, "actix-web") {
		t.Errorf("expected actix-web in Dependencies, got %v", info.Dependencies)
	}
}

func TestDetectTechnologies_DartFlutter(t *testing.T) {
	root := t.TempDir()
	pubspecContent := `name: my_flutter_app
description: A new Flutter project.
environment:
  sdk: '>=3.0.0 <4.0.0'

dependencies:
  flutter:
    sdk: flutter
  http: ^1.2.0
  provider: ^6.1.0
`
	createTestFile(t, root, "pubspec.yaml", pubspecContent)
	createTestFile(t, root, "lib/main.dart", "void main() {}")

	info, err := ScanProject("test-dart", root, ScanOptions{})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	if !contains(info.Languages, "Dart") {
		t.Errorf("expected Dart in Languages, got %v", info.Languages)
	}
	if !contains(info.Frameworks, "Flutter") {
		t.Errorf("expected Flutter in Frameworks, got %v", info.Frameworks)
	}
	if !contains(info.PackageManagers, "Pub") {
		t.Errorf("expected Pub in PackageManagers, got %v", info.PackageManagers)
	}
	if !contains(info.Dependencies, "http") {
		t.Errorf("expected http in Dependencies, got %v", info.Dependencies)
	}
}

func TestDetectTechnologies_ExtensionFallback(t *testing.T) {
	root := t.TempDir()
	createTestFile(t, root, "script.py", "print('hello')")
	createTestFile(t, root, "index.html", "<h1>Hello</h1>")
	createTestFile(t, root, "styles.css", "body { margin: 0; }")
	createTestFile(t, root, "setup.sh", "#!/bin/bash")
	createTestFile(t, root, "schema.sql", "CREATE TABLE users (id INT);")

	info, err := ScanProject("test-fallback", root, ScanOptions{})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	expectedLangs := []string{"Python", "HTML", "CSS", "Shell", "SQL"}
	for _, l := range expectedLangs {
		if !contains(info.Languages, l) {
			t.Errorf("expected %s in Languages from extension fallback, got %v", l, info.Languages)
		}
	}
}

func TestDetectTechnologies_SkipTechDetection(t *testing.T) {
	root := t.TempDir()
	createTestFile(t, root, "go.mod", "module example.com/test\ngo 1.22\n")
	createTestFile(t, root, "main.go", "package main\n")

	info, err := ScanProject("test-skip", root, ScanOptions{
		SkipTechDetection: true,
	})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	if len(info.Languages) > 0 {
		t.Errorf("expected Languages to be empty when SkipTechDetection is true, got %v", info.Languages)
	}
	if len(info.PackageManagers) > 0 {
		t.Errorf("expected PackageManagers to be empty when SkipTechDetection is true, got %v", info.PackageManagers)
	}
}
