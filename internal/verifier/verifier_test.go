package verifier

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"toodle/internal/llm"
	"toodle/internal/project"
	"toodle/internal/runner"
	"toodle/internal/storage"
	"toodle/internal/tasks"
	"toodle/internal/watcher"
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

func setupTestEnvironment(t *testing.T) (*storage.DB, *tasks.TaskManager, *runner.Runner, string) {
	t.Helper()
	db := setupTestDB(t)
	tempDir := t.TempDir()

	proj := &project.Project{
		ID:        "proj-1",
		Name:      "TestProject",
		RootPath:  tempDir,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := db.SaveProject(proj, nil); err != nil {
		t.Fatalf("failed to save project: %v", err)
	}

	tm := tasks.NewTaskManager(db)
	r := runner.NewRunner(db, runner.RunnerOptions{Timeout: 5 * time.Second})

	return db, tm, r, tempDir
}

func TestVerifier_VerifyTask_Success(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Passing Task",
		Description: "Should pass verification",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	rule := &storage.VerificationRule{
		ID:       "rule-1",
		TaskID:   task.ID,
		RuleType: "command",
		Command:  "go version",
		Status:   storage.VerificationPending,
	}
	if err := db.SaveVerificationRule(rule); err != nil {
		t.Fatalf("failed to save rule: %v", err)
	}

	v := NewVerifier(tempDir, db, tm, r, nil)

	type transition struct {
		from storage.TaskStatus
		to   storage.TaskStatus
	}
	var transitions []transition

	v.OnStatusChange = func(task *storage.Task, oldStatus, newStatus storage.TaskStatus) {
		transitions = append(transitions, transition{from: oldStatus, to: newStatus})
	}

	ctx := context.Background()
	result, err := v.VerifyTask(ctx, task.ID, nil)
	if err != nil {
		t.Fatalf("VerifyTask returned unexpected error: %v", err)
	}

	if !result.Completed {
		t.Errorf("expected Completed=true, got false (error: %s)", result.Error)
	}
	if len(result.RuleResults) != 1 || !result.RuleResults[0].Success {
		t.Errorf("expected 1 successful rule result")
	}

	// Verify DB state
	detail, err := tm.GetTask(task.ID)
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}
	if detail.Task.Status != storage.TaskStatusCompleted {
		t.Errorf("expected DB task status to be %q, got %q", storage.TaskStatusCompleted, detail.Task.Status)
	}

	// Check status transitions: todo -> in_progress -> verifying -> completed
	expectedTransitions := []transition{
		{from: storage.TaskStatusTodo, to: storage.TaskStatusInProgress},
		{from: storage.TaskStatusInProgress, to: storage.TaskStatusVerifying},
		{from: storage.TaskStatusVerifying, to: storage.TaskStatusCompleted},
	}
	if len(transitions) != len(expectedTransitions) {
		t.Fatalf("expected %d transitions, got %d: %+v", len(expectedTransitions), len(transitions), transitions)
	}
	for i, tr := range transitions {
		if tr != expectedTransitions[i] {
			t.Errorf("transition %d: expected %+v, got %+v", i, expectedTransitions[i], tr)
		}
	}
}

func TestVerifier_VerifyTask_Failure(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Failing Task",
		Description: "Should fail verification",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	rule := &storage.VerificationRule{
		ID:       "rule-fail",
		TaskID:   task.ID,
		RuleType: "command",
		Command:  "go vet nonexistent_file_xyz.go",
		Status:   storage.VerificationPending,
	}
	if err := db.SaveVerificationRule(rule); err != nil {
		t.Fatalf("failed to save rule: %v", err)
	}

	v := NewVerifier(tempDir, db, tm, r, nil)

	ctx := context.Background()
	result, err := v.VerifyTask(ctx, task.ID, nil)
	if err != nil {
		t.Fatalf("VerifyTask returned error: %v", err)
	}

	if result.Completed {
		t.Errorf("expected Completed=false, got true")
	}
	if len(result.RuleResults) != 1 || result.RuleResults[0].Success {
		t.Errorf("expected 1 failed rule result")
	}

	// Verify task did not become completed and is in_progress
	detail, err := tm.GetTask(task.ID)
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}
	if detail.Task.Status != storage.TaskStatusInProgress {
		t.Errorf("expected task status %q, got %q", storage.TaskStatusInProgress, detail.Task.Status)
	}
}

func TestVerifier_VerifyTask_NoRules_RequireRulesTrue(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "No Rules Task",
		Description: "Has no verification rules",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	v := NewVerifier(tempDir, db, tm, r, nil, VerifierOptions{
		AutoTransition:         true,
		RequireRulesToComplete: true,
	})

	ctx := context.Background()
	result, err := v.VerifyTask(ctx, task.ID, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Completed {
		t.Errorf("expected Completed=false when rules are required but none exist")
	}
	if result.Error == "" {
		t.Errorf("expected error message explaining no rules are defined")
	}

	detail, err := tm.GetTask(task.ID)
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}
	if detail.Task.Status != storage.TaskStatusInProgress {
		t.Errorf("expected task status %q, got %q", storage.TaskStatusInProgress, detail.Task.Status)
	}
}

func TestVerifier_VerifyTask_NoRules_RequireRulesFalse(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "No Rules Allowed Task",
		Description: "Has no verification rules but permitted",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	v := NewVerifier(tempDir, db, tm, r, nil, VerifierOptions{
		AutoTransition:         true,
		RequireRulesToComplete: false,
	})

	ctx := context.Background()
	result, err := v.VerifyTask(ctx, task.ID, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Completed {
		t.Errorf("expected Completed=true when RequireRulesToComplete=false")
	}

	detail, err := tm.GetTask(task.ID)
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}
	if detail.Task.Status != storage.TaskStatusCompleted {
		t.Errorf("expected task status %q, got %q", storage.TaskStatusCompleted, detail.Task.Status)
	}
}

func TestVerifier_VerifyTask_AlreadyCompleted(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Already Completed",
		Description: "Already completed task",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	inProg := storage.TaskStatusInProgress
	_, _ = tm.UpdateTask(task.ID, tasks.UpdateTaskRequest{Status: &inProg})
	completed := storage.TaskStatusCompleted
	_, _ = tm.UpdateTask(task.ID, tasks.UpdateTaskRequest{Status: &completed})

	v := NewVerifier(tempDir, db, tm, r, nil)

	ctx := context.Background()
	result, err := v.VerifyTask(ctx, task.ID, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Completed {
		t.Errorf("expected Completed=true for already completed task")
	}
}

func TestVerifier_VerifyTask_WithLLMEval_Satisfied(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "LLM Verified Task",
		Description: "Task evaluated by LLM",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	rule := &storage.VerificationRule{
		ID:       "rule-llm-1",
		TaskID:   task.ID,
		RuleType: "command",
		Command:  "go version",
		Status:   storage.VerificationPending,
	}
	_ = db.SaveVerificationRule(rule)

	mockClient := llm.NewMockClient()
	mockClient.EvaluationResponse = &llm.EvaluationResponse{
		Satisfied:    true,
		Reasoning:    "Implementation matches all requirements",
		MissingItems: nil,
	}
	planner := llm.NewPlanner(mockClient, db)

	v := NewVerifier(tempDir, db, tm, r, planner, VerifierOptions{AutoTransition: true, RequireRulesToComplete: true, AutoExplainFailure: true})

	ctx := context.Background()
	result, err := v.VerifyTask(ctx, task.ID, []string{"main.go"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Completed {
		t.Errorf("expected Completed=true when LLM is satisfied")
	}
	if result.LLMFeedback != "Implementation matches all requirements" {
		t.Errorf("unexpected LLM feedback: %q", result.LLMFeedback)
	}

	detail, _ := tm.GetTask(task.ID)
	if detail.Task.Status != storage.TaskStatusCompleted {
		t.Errorf("expected task to be completed")
	}
}

func TestVerifier_VerifyTask_WithLLMEval_NotSatisfied(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "LLM Unsatisfied Task",
		Description: "Task missing edge cases",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	rule := &storage.VerificationRule{
		ID:       "rule-llm-2",
		TaskID:   task.ID,
		RuleType: "command",
		Command:  "go version",
		Status:   storage.VerificationPending,
	}
	_ = db.SaveVerificationRule(rule)

	mockClient := llm.NewMockClient()
	mockClient.EvaluationResponse = &llm.EvaluationResponse{
		Satisfied:    false,
		Reasoning:    "Missing error handling for edge cases",
		MissingItems: []string{"timeout handling", "nil check"},
	}
	planner := llm.NewPlanner(mockClient, db)

	v := NewVerifier(tempDir, db, tm, r, planner, VerifierOptions{AutoTransition: true, RequireRulesToComplete: true, AutoExplainFailure: true})

	ctx := context.Background()
	result, err := v.VerifyTask(ctx, task.ID, []string{"main.go"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Completed {
		t.Errorf("expected Completed=false when LLM is not satisfied")
	}
	if result.LLMFeedback != "Missing error handling for edge cases" {
		t.Errorf("unexpected LLM feedback: %q", result.LLMFeedback)
	}
	if len(result.MissingItems) != 2 {
		t.Errorf("expected 2 missing items, got %d", len(result.MissingItems))
	}

	detail, _ := tm.GetTask(task.ID)
	if detail.Task.Status != storage.TaskStatusInProgress {
		t.Errorf("expected task status %q, got %q", storage.TaskStatusInProgress, detail.Task.Status)
	}
}

func TestVerifier_VerifyAffectedTasks(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task1, _ := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Task 1",
		Description: "First task",
	})
	_ = db.SaveVerificationRule(&storage.VerificationRule{
		ID:       "rule-t1",
		TaskID:   task1.ID,
		RuleType: "command",
		Command:  "go version",
		Status:   storage.VerificationPending,
	})

	task2, _ := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Task 2",
		Description: "Second task",
	})
	_ = db.SaveVerificationRule(&storage.VerificationRule{
		ID:       "rule-t2",
		TaskID:   task2.ID,
		RuleType: "command",
		Command:  "go vet nonexistent_file_xyz.go",
		Status:   storage.VerificationPending,
	})

	v := NewVerifier(tempDir, db, tm, r, nil)

	ctx := context.Background()
	results, err := v.VerifyAffectedTasks(ctx, []*storage.Task{task1, task2}, []string{"foo.go"})
	if err != nil {
		t.Fatalf("VerifyAffectedTasks returned error: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if !results[0].Completed {
		t.Errorf("expected task 1 to be completed")
	}
	if results[1].Completed {
		t.Errorf("expected task 2 to not be completed")
	}
}

func TestVerifier_AttachWatcher(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task, _ := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Watcher Linked Task",
		Description: "Linked to watcher callback",
	})
	_ = db.SaveVerificationRule(&storage.VerificationRule{
		ID:       "rule-watch",
		TaskID:   task.ID,
		RuleType: "command",
		Command:  "go version",
		Status:   storage.VerificationPending,
	})

	v := NewVerifier(tempDir, db, tm, r, nil)
	w, err := watcher.NewWatcher(tempDir, db, nil, watcher.WatcherOptions{})
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()

	v.AttachWatcher(w)

	if w.OnTasksAffected == nil {
		t.Fatalf("expected OnTasksAffected callback to be set by AttachWatcher")
	}

	// Trigger the callback directly as the watcher would when files change
	w.OnTasksAffected([]*storage.Task{task}, []string{"somefile.go"})

	// Verify task in DB became completed
	detail, err := tm.GetTask(task.ID)
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}
	if detail.Task.Status != storage.TaskStatusCompleted {
		t.Errorf("expected task status to be %q, got %q", storage.TaskStatusCompleted, detail.Task.Status)
	}
}

func TestVerifier_VerifyTask_FailureWithAIExplanation(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Failing Task with Diagnosis",
		Description: "Task that triggers failure explanation",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	rule := &storage.VerificationRule{
		ID:       "rule-fail-ai",
		TaskID:   task.ID,
		RuleType: "command",
		Command:  "go vet nonexistent_file_xyz.go",
		Status:   storage.VerificationPending,
	}
	if err := db.SaveVerificationRule(rule); err != nil {
		t.Fatalf("failed to save rule: %v", err)
	}

	mockClient := llm.NewMockClient()
	mockClient.FailureExplanationResponse = &llm.FailureExplanationResponse{
		FailedTest:     "go vet nonexistent_file_xyz.go",
		Explanation:    "Target Go source file does not exist in workspace",
		SuspectedFiles: []string{"nonexistent_file_xyz.go"},
		NextSteps:      []string{"Verify the filename", "Ensure build flags match"},
	}
	planner := llm.NewPlanner(mockClient, db)

	v := NewVerifier(tempDir, db, tm, r, planner, VerifierOptions{AutoTransition: true, RequireRulesToComplete: true, AutoExplainFailure: true})

	ctx := context.Background()
	result, err := v.VerifyTask(ctx, task.ID, []string{"main.go"})
	if err != nil {
		t.Fatalf("VerifyTask returned unexpected error: %v", err)
	}

	if result.Completed {
		t.Errorf("expected Completed=false on rule failure")
	}

	if result.FailureExplanation == nil {
		t.Fatalf("expected FailureExplanation to be populated, got nil")
	}

	if result.FailureExplanation.FailedTest != "go vet nonexistent_file_xyz.go" {
		t.Errorf("expected FailedTest 'go vet nonexistent_file_xyz.go', got %q", result.FailureExplanation.FailedTest)
	}

	if result.FailureExplanation.Explanation != "Target Go source file does not exist in workspace" {
		t.Errorf("unexpected explanation: %q", result.FailureExplanation.Explanation)
	}

	if len(result.FailureExplanation.NextSteps) != 2 {
		t.Errorf("expected 2 next steps, got %d", len(result.FailureExplanation.NextSteps))
	}

	detail, err := tm.GetTask(task.ID)
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}
	if detail.Task.Status != storage.TaskStatusInProgress {
		t.Errorf("expected task status %q, got %q", storage.TaskStatusInProgress, detail.Task.Status)
	}
}

func TestVerifier_AutoVerificationWithoutExistingRules(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	// Update project metadata to have Go language detected
	proj, _, _ := db.GetProject("proj-1")
	_ = db.SaveProject(proj, &project.ProjectInfo{
		Languages: []string{"Go"},
	})

	// Create task with NO rules
	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Task without initial rules",
		Description: "Should infer default project build rule",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	v := NewVerifier(tempDir, db, tm, r, nil)
	ctx := context.Background()

	result, err := v.VerifyTask(ctx, task.ID, []string{"main.go"})
	if err != nil {
		t.Fatalf("VerifyTask failed: %v", err)
	}

	// It should have generated default rules for Go
	rules, err := db.GetVerificationRules(task.ID)
	if err != nil {
		t.Fatalf("GetVerificationRules failed: %v", err)
	}
	if len(rules) == 0 {
		t.Fatalf("expected default rules to be generated, got 0")
	}

	if result == nil {
		t.Fatalf("expected non-nil result")
	}
}

func TestVerifier_VerifyTask_MonorepoGoSubmodule(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	// Simulate monorepo: apps/api has go.mod, root does not!
	apiDir := filepath.Join(tempDir, "apps", "api")
	_ = os.MkdirAll(apiDir, 0755)
	_ = os.WriteFile(filepath.Join(tempDir, "package.json"), []byte("{}"), 0644)
	_ = os.WriteFile(filepath.Join(apiDir, "go.mod"), []byte("module test/api\n\ngo 1.22"), 0644)
	_ = os.WriteFile(filepath.Join(apiDir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0644)

	proj, _, _ := db.GetProject("proj-1")
	_ = db.SaveProject(proj, &project.ProjectInfo{
		Languages: []string{"Go", "TypeScript"},
	})

	// Create task targeting apps/api
	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Add auth service",
		Description: "Create a new handler in `apps/api/main.go`",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	v := NewVerifier(tempDir, db, tm, r, nil)
	ctx := context.Background()

	result, err := v.VerifyTask(ctx, task.ID, []string{"apps/api/main.go"})
	if err != nil {
		t.Fatalf("VerifyTask failed: %v", err)
	}

	if !result.Completed {
		t.Fatalf("expected task to be completed without monorepo go.mod error, got error: %s", result.Error)
	}
}

func TestVerifier_ExtractDiffOrContent_ReadsContextAndDescriptionFiles(t *testing.T) {
	db, tm, r, tempDir := setupTestEnvironment(t)
	defer db.Close()

	// Create a file in a subfolder
	subDir := filepath.Join(tempDir, "apps", "api", "internal", "auth")
	_ = os.MkdirAll(subDir, 0755)
	filePath := filepath.Join(subDir, "jwt.go")
	_ = os.WriteFile(filePath, []byte("package auth\n\ntype TokenService struct{}\n"), 0644)

	task, err := tm.CreateTask(tasks.CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Implement TokenService",
		Description: "Define struct in apps/api/internal/auth/jwt.go",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	detail, _ := tm.GetTask(task.ID)
	v := NewVerifier(tempDir, db, tm, r, nil)

	// Call extractDiffOrContent with EMPTY changedFiles (simulating manual verify or no new changes)
	content := v.extractDiffOrContent(context.Background(), detail, nil)
	if !strings.Contains(content, "TokenService") {
		t.Errorf("expected content to contain 'TokenService', got: %s", content)
	}
	if !strings.Contains(content, "jwt.go") {
		t.Errorf("expected content to mention 'jwt.go', got: %s", content)
	}
}


