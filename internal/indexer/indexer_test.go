package indexer

import (
	"os"
	"path/filepath"
	"testing"

	"toodle/internal/project"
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

func TestGoParser_ExtractsSymbols(t *testing.T) {
	src := `// Package auth provides authentication primitives.
package auth

import (
	"context"
	"fmt"
)

const DefaultTimeout = 30
var ErrNotFound = fmt.Errorf("not found")

// User represents an authenticated account.
type User struct {
	ID   string
	Name string
}

// Authenticator authenticates credentials.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (*User, error)
}

// Service handles authentication business logic.
type Service struct {
	auth Authenticator
}

// Login validates user credentials.
func (s *Service) Login(ctx context.Context, username, password string) (*User, error) {
	return nil, nil
}

// HashPassword hashes a raw password string.
func HashPassword(raw string) (string, error) {
	return "hashed", nil
}
`
	idx := NewProjectIndex()
	err := idx.UpdateFile("pkg/auth/auth.go", []byte(src), "hash1")
	if err != nil {
		t.Fatalf("UpdateFile failed: %v", err)
	}

	fi, exists := idx.GetFileIndex("pkg/auth/auth.go")
	if !exists {
		t.Fatal("expected file index to exist")
	}

	if fi.Language != "Go" {
		t.Errorf("expected language Go, got %s", fi.Language)
	}

	// Verify imports
	expectedImports := []string{"context", "fmt"}
	for _, imp := range expectedImports {
		found := false
		for _, actual := range fi.Imports {
			if actual == imp {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected import %s in %v", imp, fi.Imports)
		}
	}

	// Verify functions & methods
	hashFn := idx.GetSymbolsByName("HashPassword")
	if len(hashFn) != 1 {
		t.Fatalf("expected 1 HashPassword symbol, got %d", len(hashFn))
	}
	if hashFn[0].Kind != SymbolFunction {
		t.Errorf("expected SymbolFunction, got %v", hashFn[0].Kind)
	}
	if !hashFn[0].IsExported {
		t.Error("HashPassword should be exported")
	}
	if hashFn[0].Docstring != "HashPassword hashes a raw password string." {
		t.Errorf("unexpected docstring: %q", hashFn[0].Docstring)
	}

	loginMethod := idx.GetSymbolsByName("Login")
	if len(loginMethod) != 1 {
		t.Fatalf("expected 1 Login symbol, got %d", len(loginMethod))
	}
	if loginMethod[0].Kind != SymbolMethod {
		t.Errorf("expected SymbolMethod, got %v", loginMethod[0].Kind)
	}
	if loginMethod[0].Container != "Service" {
		t.Errorf("expected container Service, got %s", loginMethod[0].Container)
	}

	// Verify structs and interfaces
	userStruct := idx.GetSymbolsByName("User")
	if len(userStruct) != 1 || userStruct[0].Kind != SymbolStruct {
		t.Errorf("expected User struct, got %v", userStruct)
	}

	authIface := idx.GetSymbolsByName("Authenticator")
	if len(authIface) != 1 || authIface[0].Kind != SymbolInterface {
		t.Errorf("expected Authenticator interface, got %v", authIface)
	}

	// Verify constants & variables
	timeoutConst := idx.GetSymbolsByName("DefaultTimeout")
	if len(timeoutConst) != 1 || timeoutConst[0].Kind != SymbolConstant {
		t.Errorf("expected DefaultTimeout constant, got %v", timeoutConst)
	}
}

func TestTSParser_ExtractsSymbols(t *testing.T) {
	src := `import { useState } from 'react';
import axios from 'axios';

// Configuration interface
export interface AppConfig {
    apiUrl: string;
    timeout: number;
}

export type ThemeMode = 'dark' | 'light';

/**
 * Main application component
 */
export function App() {
    return null;
}

export const fetchUsers = async (page: number) => {
    return [];
};

export class UserService {
    private client: any;

    async getUser(id: string) {
        return null;
    }
}
`
	idx := NewProjectIndex()
	err := idx.UpdateFile("frontend/src/App.tsx", []byte(src), "hash-ts")
	if err != nil {
		t.Fatalf("UpdateFile failed: %v", err)
	}

	fi, exists := idx.GetFileIndex("frontend/src/App.tsx")
	if !exists {
		t.Fatal("expected file index to exist")
	}
	if fi.Language != "TypeScript" {
		t.Errorf("expected language TypeScript, got %s", fi.Language)
	}

	// Interfaces
	ifaces := idx.GetSymbolsByKind(SymbolInterface)
	if len(ifaces) != 1 || ifaces[0].Name != "AppConfig" {
		t.Errorf("expected AppConfig interface, got %v", ifaces)
	}

	// Types
	types := idx.GetSymbolsByKind(SymbolType)
	if len(types) != 1 || types[0].Name != "ThemeMode" {
		t.Errorf("expected ThemeMode type, got %v", types)
	}

	// Functions (App + arrow fetchUsers)
	funcs := idx.GetSymbolsByName("App")
	if len(funcs) != 1 || funcs[0].Kind != SymbolFunction {
		t.Errorf("expected App function, got %v", funcs)
	}
	if funcs[0].Docstring != "Main application component" {
		t.Errorf("expected docstring for App, got %q", funcs[0].Docstring)
	}

	arrowFuncs := idx.GetSymbolsByName("fetchUsers")
	if len(arrowFuncs) != 1 || arrowFuncs[0].Kind != SymbolFunction {
		t.Errorf("expected fetchUsers arrow function, got %v", arrowFuncs)
	}

	// Class & Class Method
	classes := idx.GetSymbolsByKind(SymbolClass)
	if len(classes) != 1 || classes[0].Name != "UserService" {
		t.Errorf("expected UserService class, got %v", classes)
	}

	methods := idx.GetSymbolsByKind(SymbolMethod)
	if len(methods) != 1 || methods[0].Name != "getUser" || methods[0].Container != "UserService" {
		t.Errorf("expected getUser method in UserService, got %v", methods)
	}
}

func TestPythonParser_ExtractsSymbols(t *testing.T) {
	src := `import os
from datetime import datetime

# Calculate hash
def compute_hash(data: str) -> str:
    return "hash"

class TaskRunner:
    # Initialize runner
    def __init__(self, timeout: int = 10):
        self.timeout = timeout

    def run_task(self, name: str):
        pass
`
	idx := NewProjectIndex()
	err := idx.UpdateFile("backend/runner.py", []byte(src), "hash-py")
	if err != nil {
		t.Fatalf("UpdateFile failed: %v", err)
	}

	fi, exists := idx.GetFileIndex("backend/runner.py")
	if !exists {
		t.Fatal("expected file index to exist")
	}
	if fi.Language != "Python" {
		t.Errorf("expected language Python, got %s", fi.Language)
	}

	// Top-level function
	fn := idx.GetSymbolsByName("compute_hash")
	if len(fn) != 1 || fn[0].Kind != SymbolFunction {
		t.Errorf("expected compute_hash function, got %v", fn)
	}

	// Class
	cls := idx.GetSymbolsByName("TaskRunner")
	if len(cls) != 1 || cls[0].Kind != SymbolClass {
		t.Errorf("expected TaskRunner class, got %v", cls)
	}

	// Methods inside class
	methods := idx.GetSymbolsByKind(SymbolMethod)
	if len(methods) != 2 {
		t.Fatalf("expected 2 methods (__init__, run_task), got %d", len(methods))
	}
	for _, m := range methods {
		if m.Container != "TaskRunner" {
			t.Errorf("expected container TaskRunner, got %s", m.Container)
		}
	}
}

func TestProjectIndex_IncrementalUpdateAndRemoval(t *testing.T) {
	idx := NewProjectIndex()

	srcV1 := `package main
func TaskA() {}
func TaskB() {}
`
	err := idx.UpdateFile("main.go", []byte(srcV1), "v1")
	if err != nil {
		t.Fatalf("UpdateFile v1 failed: %v", err)
	}

	if idx.TotalSymbols() != 2 {
		t.Errorf("expected 2 symbols, got %d", idx.TotalSymbols())
	}

	// Updating with the same hash should be a no-op
	err = idx.UpdateFile("main.go", []byte(srcV1), "v1")
	if err != nil {
		t.Fatalf("UpdateFile repeat failed: %v", err)
	}
	if idx.TotalSymbols() != 2 {
		t.Errorf("expected 2 symbols after no-op update, got %d", idx.TotalSymbols())
	}

	// Updating with modified content: TaskB removed, TaskC added
	srcV2 := `package main
func TaskA() {}
func TaskC() {}
`
	err = idx.UpdateFile("main.go", []byte(srcV2), "v2")
	if err != nil {
		t.Fatalf("UpdateFile v2 failed: %v", err)
	}

	if len(idx.GetSymbolsByName("TaskB")) != 0 {
		t.Error("TaskB should have been removed")
	}
	if len(idx.GetSymbolsByName("TaskC")) != 1 {
		t.Error("TaskC should be present")
	}
	if len(idx.GetSymbolsByName("TaskA")) != 1 {
		t.Error("TaskA should still be present")
	}

	// Remove file entirely
	err = idx.RemoveFile("main.go")
	if err != nil {
		t.Fatalf("RemoveFile failed: %v", err)
	}

	if idx.TotalFiles() != 0 {
		t.Errorf("expected 0 files after removal, got %d", idx.TotalFiles())
	}
	if idx.TotalSymbols() != 0 {
		t.Errorf("expected 0 symbols after removal, got %d", idx.TotalSymbols())
	}
	if len(idx.GetSymbolsByName("TaskA")) != 0 {
		t.Error("TaskA should be completely purged")
	}
}

func TestProjectIndex_SearchRanking(t *testing.T) {
	idx := NewProjectIndex()

	src := `package service

// ScanProject scans the given project directory.
func ScanProject() {}

// ScanFile scans an individual file.
func ScanFile() {}

// QuickScan runs a fast scan.
func QuickScan() {}

// OtherHelper performs secondary duties.
func OtherHelper() {}
`
	err := idx.UpdateFile("service.go", []byte(src), "hash-search")
	if err != nil {
		t.Fatalf("UpdateFile failed: %v", err)
	}

	// Exact match "ScanProject"
	results := idx.SearchSymbols("ScanProject", 5)
	if len(results) == 0 {
		t.Fatal("expected at least 1 search result")
	}
	if results[0].Name != "ScanProject" {
		t.Errorf("expected exact match ScanProject first, got %s", results[0].Name)
	}

	// Prefix search "Scan"
	results = idx.SearchSymbols("Scan", 5)
	if len(results) < 2 {
		t.Fatalf("expected at least 2 prefix matches for 'Scan', got %d", len(results))
	}
	for _, s := range results {
		if s.Name != "ScanProject" && s.Name != "ScanFile" && s.Name != "QuickScan" {
			t.Errorf("unexpected search match: %s", s.Name)
		}
	}
}

func TestProjectIndex_IntegrationWithScanProject(t *testing.T) {
	root := t.TempDir()

	createTestFile(t, root, "go.mod", "module example.com/test\ngo 1.22\n")
	createTestFile(t, root, "main.go", `package main
func StartApp() {}
`)
	createTestFile(t, root, "src/components.tsx", `
export function Button() { return null; }
export function Modal() { return null; }
`)
	createTestFile(t, root, "scripts/helper.py", `
def run_script():
    pass
`)

	info, err := project.ScanProject("integration-test", root, project.ScanOptions{})
	if err != nil {
		t.Fatalf("ScanProject failed: %v", err)
	}

	idx := NewProjectIndex()
	err = idx.IndexProject(root, info.Files)
	if err != nil {
		t.Fatalf("IndexProject failed: %v", err)
	}

	if idx.TotalFiles() != 3 {
		t.Errorf("expected 3 indexed source files, got %d", idx.TotalFiles())
	}

	// Verify symbols across all three languages
	if len(idx.GetSymbolsByName("StartApp")) != 1 {
		t.Error("expected StartApp symbol from Go")
	}
	if len(idx.GetSymbolsByName("Button")) != 1 {
		t.Error("expected Button symbol from TypeScript")
	}
	if len(idx.GetSymbolsByName("Modal")) != 1 {
		t.Error("expected Modal symbol from TypeScript")
	}
	if len(idx.GetSymbolsByName("run_script")) != 1 {
		t.Error("expected run_script symbol from Python")
	}

	all := idx.GetAllSymbols()
	if len(all) != 4 {
		t.Errorf("expected 4 total symbols across project, got %d", len(all))
	}
}
