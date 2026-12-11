package runner

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"

	"toodle/internal/project"
	"toodle/internal/storage"
)

func setupTestDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}
	return db
}

func TestSplitCommand(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
		wantErr  bool
	}{
		{
			name:     "simple command",
			input:    "go test ./...",
			expected: []string{"go", "test", "./..."},
			wantErr:  false,
		},
		{
			name:     "double quotes with spaces",
			input:    `go test -run "Test User Auth" ./...`,
			expected: []string{"go", "test", "-run", "Test User Auth", "./..."},
			wantErr:  false,
		},
		{
			name:     "single quotes with spaces",
			input:    `git commit -m 'feature: initial commit'`,
			expected: []string{"git", "commit", "-m", "feature: initial commit"},
			wantErr:  false,
		},
		{
			name:     "extra spaces and tabs",
			input:    "go    build \t  ./...",
			expected: []string{"go", "build", "./..."},
			wantErr:  false,
		},
		{
			name:     "empty command",
			input:    "   ",
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "unclosed quote",
			input:    `go test -run "Test Auth`,
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := SplitCommand(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SplitCommand(%q) err = %v, wantErr = %v", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr {
				if len(result) != len(tt.expected) {
					t.Fatalf("expected len %d, got %d (%v)", len(tt.expected), len(result), result)
				}
				for i := range result {
					if result[i] != tt.expected[i] {
						t.Errorf("arg[%d] = %q, want %q", i, result[i], tt.expected[i])
					}
				}
			}
		})
	}
}

func TestExecuteCommand_Success(t *testing.T) {
	tempDir := t.TempDir()
	opts := RunnerOptions{Timeout: 10 * time.Second}

	res, err := ExecuteCommand(context.Background(), tempDir, "go version", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !res.Success {
		t.Errorf("expected Success=true, got false (error: %s)", res.Error)
	}
	if res.ExitCode != 0 {
		t.Errorf("expected ExitCode=0, got %d", res.ExitCode)
	}
	if !strings.Contains(res.Stdout, "go version") {
		t.Errorf("expected stdout to contain 'go version', got %q", res.Stdout)
	}
	if res.Duration <= 0 {
		t.Errorf("expected positive duration")
	}
}

func TestExecuteCommand_Failure(t *testing.T) {
	tempDir := t.TempDir()
	opts := RunnerOptions{Timeout: 10 * time.Second}

	// Running a failing command
	res, err := ExecuteCommand(context.Background(), tempDir, "go vet nonexistent_file_xyz.go", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.Success {
		t.Errorf("expected Success=false for invalid file")
	}
	if res.ExitCode == 0 {
		t.Errorf("expected non-zero ExitCode")
	}
}

func TestExecuteCommand_Timeout(t *testing.T) {
	tempDir := t.TempDir()
	// Set very short timeout
	opts := RunnerOptions{Timeout: 50 * time.Millisecond}

	// Cross-platform sleep command to trigger timeout
	cmdStr := "sleep 1"
	if runtime.GOOS == "windows" {
		cmdStr = "powershell -Command Start-Sleep -Milliseconds 1000"
	}

	res, err := ExecuteCommand(context.Background(), tempDir, cmdStr, opts)
	if err == nil {
		t.Fatalf("expected timeout error, got nil")
	}

	if res == nil {
		t.Fatalf("expected non-nil result on timeout")
	}
	if res.Success {
		t.Errorf("expected Success=false on timeout")
	}
	if !strings.Contains(res.Error, "timed out") {
		t.Errorf("expected error message to contain 'timed out', got %q", res.Error)
	}
}

func TestRunner_RunRule_SuccessAndPersistence(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tempDir := t.TempDir()

	proj := &project.Project{
		ID:        "proj-1",
		Name:      "Test Project",
		RootPath:  tempDir,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := db.SaveProject(proj, nil); err != nil {
		t.Fatalf("failed to save project: %v", err)
	}

	task := &storage.Task{
		ID:        "task-1",
		ProjectID: "proj-1",
		Title:     "Test Task",
		Status:    storage.TaskStatusInProgress,
	}
	if err := db.CreateTask(task); err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	rule := &storage.VerificationRule{
		ID:       "rule-1",
		TaskID:   "task-1",
		RuleType: "command",
		Command:  "go version",
		Status:   storage.VerificationPending,
	}
	if err := db.SaveVerificationRule(rule); err != nil {
		t.Fatalf("failed to save rule: %v", err)
	}

	runner := NewRunner(db, RunnerOptions{Timeout: 5 * time.Second})

	res, err := runner.RunRule(context.Background(), tempDir, rule)
	if err != nil {
		t.Fatalf("RunRule returned error: %v", err)
	}

	if !res.Success {
		t.Errorf("expected rule to pass")
	}
	if res.RuleID != "rule-1" {
		t.Errorf("expected RuleID='rule-1', got %q", res.RuleID)
	}

	// Verify persistence in SQLite
	rules, err := db.GetVerificationRules("task-1")
	if err != nil {
		t.Fatalf("failed to get rules: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 rule in DB, got %d", len(rules))
	}
	if rules[0].Status != storage.VerificationPassed {
		t.Errorf("expected rule status 'passed', got %q", rules[0].Status)
	}
	if rules[0].LastRunAt == nil {
		t.Errorf("expected LastRunAt to be updated")
	}
}

func TestRunner_RunRule_ExpectedOutput(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tempDir := t.TempDir()
	runner := NewRunner(db, RunnerOptions{Timeout: 5 * time.Second})

	// Rule 1: Expected output matches
	rulePass := &storage.VerificationRule{
		ID:             "rule-pass",
		TaskID:         "task-1",
		Command:        "go version",
		ExpectedOutput: "go version",
		Status:         storage.VerificationPending,
	}
	res, _ := runner.RunRule(context.Background(), tempDir, rulePass)
	if !res.Success {
		t.Errorf("expected rule to pass when ExpectedOutput is present")
	}

	// Rule 2: Expected output missing
	ruleFail := &storage.VerificationRule{
		ID:             "rule-fail",
		TaskID:         "task-1",
		Command:        "go version",
		ExpectedOutput: "missing_token_12345",
		Status:         storage.VerificationPending,
	}
	res2, _ := runner.RunRule(context.Background(), tempDir, ruleFail)
	if res2.Success {
		t.Errorf("expected rule to fail when ExpectedOutput is missing")
	}
}

func TestRunner_RunTaskRules(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tempDir := t.TempDir()

	proj := &project.Project{
		ID:        "proj-1",
		Name:      "Test Project",
		RootPath:  tempDir,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_ = db.SaveProject(proj, nil)

	task := &storage.Task{
		ID:        "task-1",
		ProjectID: "proj-1",
		Title:     "Batch Task",
		Status:    storage.TaskStatusInProgress,
	}
	_ = db.CreateTask(task)

	// Rule 1: passing rule
	_ = db.SaveVerificationRule(&storage.VerificationRule{
		ID:       "rule-1",
		TaskID:   "task-1",
		Command:  "go version",
		Status:   storage.VerificationPending,
	})

	// Rule 2: failing rule
	_ = db.SaveVerificationRule(&storage.VerificationRule{
		ID:       "rule-2",
		TaskID:   "task-1",
		Command:  "go vet nonexistent.go",
		Status:   storage.VerificationPending,
	})

	runner := NewRunner(db, RunnerOptions{Timeout: 5 * time.Second})

	results, allPassed, err := runner.RunTaskRules(context.Background(), tempDir, "task-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if allPassed {
		t.Errorf("expected allPassed=false because rule-2 fails")
	}
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
}

func TestDefaultBuildCommand(t *testing.T) {
	languages := []string{"Go", "TypeScript", "Python", "Go"}
	commands := DefaultBuildCommand(languages)

	if len(commands) != 3 {
		t.Fatalf("expected 3 commands (de-duplicated), got %d", len(commands))
	}

	expected := []string{"go build ./...", "npm test", "pytest"}
	for i, cmd := range commands {
		if cmd != expected[i] {
			t.Errorf("command[%d] = %q, want %q", i, cmd, expected[i])
		}
	}
}
