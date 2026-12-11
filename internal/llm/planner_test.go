package llm

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toodle/internal/explorer"
	"toodle/internal/indexer"
	"toodle/internal/project"
	"toodle/internal/runner"
	"toodle/internal/storage"
)

func setupTestDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}
	return db
}

func TestPlanner_CreatePlan_Success(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tempDir := t.TempDir()
	sourceFile := filepath.Join(tempDir, "auth.go")
	code := `package auth

func AuthenticateUser(token string) bool {
	return token != ""
}
`
	if err := os.WriteFile(sourceFile, []byte(code), 0644); err != nil {
		t.Fatalf("failed to write test source: %v", err)
	}

	idx := indexer.NewProjectIndex()
	if err := idx.UpdateFile("auth.go", []byte(code), "v1"); err != nil {
		t.Fatalf("failed to index file: %v", err)
	}
	exp := explorer.NewExplorer(db, idx)

	proj := &project.Project{
		ID:        "proj-1",
		Name:      "AuthService",
		RootPath:  tempDir,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	projInfo := &project.ProjectInfo{
		Languages: []string{"Go"},
	}
	if err := db.SaveProject(proj, projInfo); err != nil {
		t.Fatalf("failed to save project: %v", err)
	}

	task := &storage.Task{
		ID:          "task-1",
		ProjectID:   "proj-1",
		Title:       "Support AuthenticateUser token refresh",
		Description: "Update AuthenticateUser in auth.go",
		Status:      storage.TaskStatusTodo,
	}
	if err := db.CreateTask(task); err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	mockClient := NewMockClient()
	mockClient.PlanResponse = &PlanResponse{
		Summary:     "Refactor AuthenticateUser to support token refresh",
		Steps:       []string{"Add refresh logic", "Run build check"},
		TargetFiles: []string{"auth.go"},
		SuggestedRules: []SuggestedRule{
			{
				RuleType:    "command",
				Command:     "go build ./...",
				Description: "Ensure auth package compiles",
			},
		},
	}

	planner := NewPlanner(mockClient, db)
	ctx := context.Background()

	plan, err := planner.CreatePlan(ctx, task, exp)
	if err != nil {
		t.Fatalf("CreatePlan returned unexpected error: %v", err)
	}

	if plan.Summary != mockClient.PlanResponse.Summary {
		t.Errorf("expected summary %q, got %q", mockClient.PlanResponse.Summary, plan.Summary)
	}
	if len(plan.Steps) != 2 {
		t.Errorf("expected 2 plan steps, got %d", len(plan.Steps))
	}

	// Verify rules were automatically persisted to SQLite
	rules, err := db.GetVerificationRules(task.ID)
	if err != nil {
		t.Fatalf("failed to get verification rules: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 verification rule in DB, got %d", len(rules))
	}
	if rules[0].Command != "go build ./..." {
		t.Errorf("expected command 'go build ./...', got %q", rules[0].Command)
	}
	if rules[0].Status != storage.VerificationPending {
		t.Errorf("expected pending status, got %q", rules[0].Status)
	}
}

func TestPlanner_CreatePlan_NilTask(t *testing.T) {
	planner := NewPlanner(NewMockClient(), nil)
	_, err := planner.CreatePlan(context.Background(), nil, nil)
	if err == nil {
		t.Fatalf("expected error when task is nil")
	}
}

func TestPlanner_CreatePlan_ProjectNotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	planner := NewPlanner(NewMockClient(), db)
	task := &storage.Task{
		ID:        "task-unknown",
		ProjectID: "proj-missing",
	}

	_, err := planner.CreatePlan(context.Background(), task, nil)
	if err == nil {
		t.Fatalf("expected error when project does not exist")
	}
}

func TestPlanner_EvaluateTask(t *testing.T) {
	mockClient := NewMockClient()
	mockClient.EvaluationResponse = &EvaluationResponse{
		Satisfied:    true,
		Reasoning:    "Implementation satisfies all task criteria",
		MissingItems: nil,
	}

	planner := NewPlanner(mockClient, nil)
	task := &storage.Task{
		ID:          "task-1",
		Title:       "Implement Feature",
		Description: "Detailed description",
	}

	res, err := planner.EvaluateTask(context.Background(), task, []string{"Step 1"}, "+ new code", []string{"file.go"})
	if err != nil {
		t.Fatalf("EvaluateTask returned unexpected error: %v", err)
	}

	if !res.Satisfied {
		t.Errorf("expected Satisfied=true")
	}
	if res.Reasoning != "Implementation satisfies all task criteria" {
		t.Errorf("unexpected reasoning: %s", res.Reasoning)
	}
}

func TestPlanner_AddCustomRule(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	proj := &project.Project{
		ID:        "proj-1",
		Name:      "CustomProj",
		RootPath:  "/tmp/dummy",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := db.SaveProject(proj, nil); err != nil {
		t.Fatalf("failed to save project: %v", err)
	}

	task := &storage.Task{
		ID:        "task-custom",
		ProjectID: "proj-1",
		Title:     "Custom Rule Task",
		Status:    storage.TaskStatusTodo,
	}
	if err := db.CreateTask(task); err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	planner := NewPlanner(NewMockClient(), db)
	err := planner.AddCustomRule(task.ID, "command", "go test -v ./...")
	if err != nil {
		t.Fatalf("AddCustomRule returned error: %v", err)
	}

	rules, err := db.GetVerificationRules(task.ID)
	if err != nil {
		t.Fatalf("failed to fetch rules: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(rules))
	}
	if rules[0].Command != "go test -v ./..." {
		t.Errorf("expected command 'go test -v ./...', got %q", rules[0].Command)
	}
	if rules[0].Status != storage.VerificationPending {
		t.Errorf("expected status pending, got %q", rules[0].Status)
	}
}

func TestPlanner_ExplainFailure_Success(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	task := &storage.Task{
		ID:          "task-fail-1",
		ProjectID:   "proj-1",
		Title:       "User Registration",
		Description: "Register new users with hashed passwords",
		Status:      storage.TaskStatusInProgress,
	}

	execResult := &runner.ExecutionResult{
		RuleID:   "rule-1",
		Command:  "go test ./internal/auth/...",
		Success:  false,
		ExitCode: 1,
		Stdout:   "=== RUN TestRegister\n--- FAIL: TestRegister (0.01s)",
		Stderr:   "password hash length mismatch",
		Error:    "exit status 1",
	}

	mockClient := NewMockClient()
	mockClient.FailureExplanationResponse = &FailureExplanationResponse{
		FailedTest:     "TestRegister",
		Explanation:    "Password hash algorithm produced output of unexpected length",
		SuspectedFiles: []string{"internal/auth/hash.go"},
		NextSteps:      []string{"Inspect hash salt length", "Verify bcrypt parameters"},
	}

	planner := NewPlanner(mockClient, db)
	ctx := context.Background()

	resp, err := planner.ExplainFailure(ctx, task, execResult, []string{"internal/auth/hash.go"})
	if err != nil {
		t.Fatalf("ExplainFailure failed: %v", err)
	}

	if resp.FailedTest != "TestRegister" {
		t.Errorf("expected FailedTest 'TestRegister', got %q", resp.FailedTest)
	}
	if resp.Explanation != mockClient.FailureExplanationResponse.Explanation {
		t.Errorf("unexpected explanation: %q", resp.Explanation)
	}
	if len(resp.SuspectedFiles) != 1 || resp.SuspectedFiles[0] != "internal/auth/hash.go" {
		t.Errorf("unexpected suspected files: %v", resp.SuspectedFiles)
	}
	if len(resp.NextSteps) != 2 {
		t.Errorf("expected 2 next steps, got %d", len(resp.NextSteps))
	}
}

func TestPlanner_ExplainFailure_NilInputs(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	planner := NewPlanner(NewMockClient(), db)
	ctx := context.Background()

	_, err := planner.ExplainFailure(ctx, nil, &runner.ExecutionResult{}, nil)
	if err == nil {
		t.Errorf("expected error for nil task")
	}

	_, err = planner.ExplainFailure(ctx, &storage.Task{}, nil, nil)
	if err == nil {
		t.Errorf("expected error for nil execution result")
	}
}

func TestPlanner_GenerateDailyTasks(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	proj := &project.Project{
		ID:        "proj-daily",
		Name:      "CalculatorApp",
		RootPath:  "/projects/calc",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	pInfo := &project.ProjectInfo{
		Languages: []string{"Python"},
	}
	if err := db.SaveProject(proj, pInfo); err != nil {
		t.Fatalf("failed to save project: %v", err)
	}

	mockClient := NewMockClient()
	mockClient.DailyTasksResponse = &DailyTaskPromptResponse{
		Summary: "Breakdown of multiplication and division features",
		Tasks: []GeneratedTask{
			{
				Title:               "Implement multiplication function",
				Description:         "Add multiply(a, b) in calc.py with docstrings",
				TargetFiles:         []string{"calc.py"},
				VerificationCommand: "pytest tests/test_calc.py",
			},
			{
				Title:               "Implement division with zero check",
				Description:         "Add divide(a, b) in calc.py raising ValueError on zero divisor",
				TargetFiles:         []string{"calc.py"},
				VerificationCommand: "pytest tests/test_calc.py",
			},
		},
	}

	planner := NewPlanner(mockClient, db)
	ctx := context.Background()

	resp, err := planner.GenerateDailyTasks(ctx, "proj-daily", "Implement multiply and divide")
	if err != nil {
		t.Fatalf("GenerateDailyTasks failed: %v", err)
	}

	if len(resp.Tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(resp.Tasks))
	}
	if resp.Tasks[0].Title != "Implement multiplication function" {
		t.Errorf("unexpected task title: %s", resp.Tasks[0].Title)
	}
	if resp.Tasks[1].VerificationCommand != "pytest tests/test_calc.py" {
		t.Errorf("unexpected verification command: %s", resp.Tasks[1].VerificationCommand)
	}
}
