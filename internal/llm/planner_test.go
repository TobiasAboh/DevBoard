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
