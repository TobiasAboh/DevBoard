package tasks

import (
	"testing"
	"time"

	"toodle/internal/project"
	"toodle/internal/storage"
)

func setupTestDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func setupProject(t *testing.T, db *storage.DB, id, name, path string) *project.Project {
	t.Helper()
	p := &project.Project{
		ID:        id,
		Name:      name,
		RootPath:  path,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := db.SaveProject(p, nil); err != nil {
		t.Fatalf("failed to seed project: %v", err)
	}
	return p
}

func TestTaskManager_CreateTask(t *testing.T) {
	db := setupTestDB(t)
	setupProject(t, db, "proj-1", "Devboard", "/repo")
	tm := NewTaskManager(db)

	t.Run("success", func(t *testing.T) {
		task, err := tm.CreateTask(CreateTaskRequest{
			ProjectID:   "proj-1",
			Title:       "Set up backend router",
			Description: "Configure Echo or standard mux",
		})
		if err != nil {
			t.Fatalf("unexpected error creating task: %v", err)
		}

		if task.ID == "" {
			t.Error("expected generated task ID to be non-empty")
		}
		if task.Title != "Set up backend router" {
			t.Errorf("expected title 'Set up backend router', got %q", task.Title)
		}
		if task.Status != storage.TaskStatusTodo {
			t.Errorf("expected initial status %q, got %q", storage.TaskStatusTodo, task.Status)
		}

		// Verify it was actually saved in DB
		saved, err := tm.GetTask(task.ID)
		if err != nil {
			t.Fatalf("failed to retrieve created task from db: %v", err)
		}
		if saved.Task.Title != task.Title {
			t.Errorf("expected saved title %q, got %q", task.Title, saved.Task.Title)
		}
	})

	t.Run("empty title", func(t *testing.T) {
		_, err := tm.CreateTask(CreateTaskRequest{
			ProjectID: "proj-1",
			Title:     "   ",
		})
		if err == nil {
			t.Error("expected error for empty task title, got nil")
		}
	})

	t.Run("project does not exist", func(t *testing.T) {
		_, err := tm.CreateTask(CreateTaskRequest{
			ProjectID: "non-existent-proj",
			Title:     "Valid title",
		})
		if err == nil {
			t.Error("expected error for non-existent project, got nil")
		}
	})
}

func TestTaskManager_GetTask(t *testing.T) {
	db := setupTestDB(t)
	setupProject(t, db, "proj-1", "Devboard", "/repo")
	tm := NewTaskManager(db)

	task, err := tm.CreateTask(CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Parse Go AST",
		Description: "Extract function declarations",
	})
	if err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	// Attach task context and verification rule directly via storage to verify aggregation
	_ = db.SaveTaskContext(&storage.TaskContext{
		ID:         "ctx-1",
		TaskID:     task.ID,
		FilePath:   "internal/indexer/parser.go",
		SymbolName: "Parse",
	})
	_ = db.SaveVerificationRule(&storage.VerificationRule{
		ID:       "rule-1",
		TaskID:   task.ID,
		RuleType: "test_command",
		Command:  "go test ./internal/indexer/...",
		Status:   storage.VerificationPending,
	})

	t.Run("existing task with aggregated details", func(t *testing.T) {
		detail, err := tm.GetTask(task.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if detail.Task.ID != task.ID {
			t.Errorf("expected task ID %q, got %q", task.ID, detail.Task.ID)
		}
		if len(detail.Context) != 1 || detail.Context[0].SymbolName != "Parse" {
			t.Errorf("expected 1 task context with Parse symbol, got %v", detail.Context)
		}
		if len(detail.VerificationRules) != 1 || detail.VerificationRules[0].Command != "go test ./internal/indexer/..." {
			t.Errorf("expected 1 verification rule, got %v", detail.VerificationRules)
		}
	})

	t.Run("task not found", func(t *testing.T) {
		_, err := tm.GetTask("non-existent-id")
		if err == nil {
			t.Error("expected error for non-existent task, got nil")
		}
	})
}

func TestTaskManager_ListTasks_Filter(t *testing.T) {
	db := setupTestDB(t)
	setupProject(t, db, "proj-1", "Devboard", "/repo")
	tm := NewTaskManager(db)

	t1, _ := tm.CreateTask(CreateTaskRequest{ProjectID: "proj-1", Title: "Task 1"})
	t2, _ := tm.CreateTask(CreateTaskRequest{ProjectID: "proj-1", Title: "Task 2"})
	t3, _ := tm.CreateTask(CreateTaskRequest{ProjectID: "proj-1", Title: "Task 3"})

	// Move t2 to in_progress
	inProg := storage.TaskStatusInProgress
	_, _ = tm.UpdateTask(t2.ID, UpdateTaskRequest{Status: &inProg})

	// Move t3 to in_progress then verifying then completed
	verifying := storage.TaskStatusVerifying
	completed := storage.TaskStatusCompleted
	_, _ = tm.UpdateTask(t3.ID, UpdateTaskRequest{Status: &inProg})
	_, _ = tm.UpdateTask(t3.ID, UpdateTaskRequest{Status: &verifying})
	_, _ = tm.UpdateTask(t3.ID, UpdateTaskRequest{Status: &completed})

	t.Run("list all without filter", func(t *testing.T) {
		tasks, err := tm.ListTasks("proj-1", TaskFilter{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(tasks) != 3 {
			t.Fatalf("expected 3 tasks, got %d", len(tasks))
		}
	})

	t.Run("filter by todo status", func(t *testing.T) {
		todoStatus := storage.TaskStatusTodo
		tasks, err := tm.ListTasks("proj-1", TaskFilter{Status: &todoStatus})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(tasks) != 1 || tasks[0].ID != t1.ID {
			t.Errorf("expected only Task 1 (todo), got %v", tasks)
		}
	})

	t.Run("filter by completed status", func(t *testing.T) {
		completedStatus := storage.TaskStatusCompleted
		tasks, err := tm.ListTasks("proj-1", TaskFilter{Status: &completedStatus})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(tasks) != 1 || tasks[0].ID != t3.ID {
			t.Errorf("expected only Task 3 (completed), got %v", tasks)
		}
	})
}

func TestTaskManager_UpdateTask(t *testing.T) {
	db := setupTestDB(t)
	setupProject(t, db, "proj-1", "Devboard", "/repo")
	tm := NewTaskManager(db)

	task, _ := tm.CreateTask(CreateTaskRequest{
		ProjectID:   "proj-1",
		Title:       "Initial Title",
		Description: "Initial Description",
	})

	t.Run("update title and description", func(t *testing.T) {
		newTitle := "Updated Title"
		newDesc := "Updated Description"
		updated, err := tm.UpdateTask(task.ID, UpdateTaskRequest{
			Title:       &newTitle,
			Description: &newDesc,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if updated.Title != newTitle || updated.Description != newDesc {
			t.Errorf("expected %q and %q, got %q and %q", newTitle, newDesc, updated.Title, updated.Description)
		}
	})

	t.Run("empty title rejected", func(t *testing.T) {
		emptyTitle := "   "
		_, err := tm.UpdateTask(task.ID, UpdateTaskRequest{
			Title: &emptyTitle,
		})
		if err == nil {
			t.Error("expected error for empty title update, got nil")
		}
	})

	t.Run("valid status transition", func(t *testing.T) {
		inProg := storage.TaskStatusInProgress
		updated, err := tm.UpdateTask(task.ID, UpdateTaskRequest{Status: &inProg})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if updated.Status != inProg {
			t.Errorf("expected status %q, got %q", inProg, updated.Status)
		}
	})

	t.Run("invalid status transition rejected", func(t *testing.T) {
		// Task is currently in_progress; transitioning directly to todo is allowed,
		// but let's test invalid transition from completed back to verifying without in_progress
		completed := storage.TaskStatusCompleted
		_, _ = tm.UpdateTask(task.ID, UpdateTaskRequest{Status: &completed})

		// Now task is completed. Attempting to transition directly to verifying is invalid.
		verifying := storage.TaskStatusVerifying
		_, err := tm.UpdateTask(task.ID, UpdateTaskRequest{Status: &verifying})
		if err == nil {
			t.Error("expected invalid transition error from completed to verifying, got nil")
		}
	})
}

func TestTaskManager_DeleteTask(t *testing.T) {
	db := setupTestDB(t)
	setupProject(t, db, "proj-1", "Devboard", "/repo")
	tm := NewTaskManager(db)

	task, _ := tm.CreateTask(CreateTaskRequest{ProjectID: "proj-1", Title: "To be deleted"})
	if err := tm.DeleteTask(task.ID); err != nil {
		t.Fatalf("unexpected error deleting task: %v", err)
	}

	_, err := tm.GetTask(task.ID)
	if err == nil {
		t.Error("expected not found error after deleting task, got nil")
	}
}

func TestVerification_CanCompleteTask(t *testing.T) {
	t.Run("no rules allows completion", func(t *testing.T) {
		if !CanCompleteTask(nil) {
			t.Error("expected true when rules list is nil")
		}
		if !CanCompleteTask([]*storage.VerificationRule{}) {
			t.Error("expected true when rules list is empty")
		}
	})

	t.Run("all passing rules allows completion", func(t *testing.T) {
		rules := []*storage.VerificationRule{
			{Status: storage.VerificationPassed},
			{Status: storage.VerificationPassed},
		}
		if !CanCompleteTask(rules) {
			t.Error("expected true when all rules are passed")
		}
	})

	t.Run("any pending or failed rule blocks completion", func(t *testing.T) {
		rules := []*storage.VerificationRule{
			{Status: storage.VerificationPassed},
			{Status: storage.VerificationPending},
		}
		if CanCompleteTask(rules) {
			t.Error("expected false when any rule is pending")
		}

		rules[1].Status = storage.VerificationFailed
		if CanCompleteTask(rules) {
			t.Error("expected false when any rule is failed")
		}
	})
}

func TestValidateStateTransition(t *testing.T) {
	tests := []struct {
		from    storage.TaskStatus
		to      storage.TaskStatus
		wantErr bool
	}{
		// Same state is always valid
		{storage.TaskStatusTodo, storage.TaskStatusTodo, false},
		{storage.TaskStatusInProgress, storage.TaskStatusInProgress, false},

		// Valid transitions
		{storage.TaskStatusTodo, storage.TaskStatusInProgress, false},
		{storage.TaskStatusTodo, storage.TaskStatusFailed, false},
		{storage.TaskStatusInProgress, storage.TaskStatusVerifying, false},
		{storage.TaskStatusInProgress, storage.TaskStatusTodo, false},
		{storage.TaskStatusInProgress, storage.TaskStatusFailed, false},
		{storage.TaskStatusVerifying, storage.TaskStatusCompleted, false},
		{storage.TaskStatusVerifying, storage.TaskStatusInProgress, false},
		{storage.TaskStatusVerifying, storage.TaskStatusFailed, false},
		{storage.TaskStatusCompleted, storage.TaskStatusInProgress, false},
		{storage.TaskStatusCompleted, storage.TaskStatusTodo, false},
		{storage.TaskStatusFailed, storage.TaskStatusInProgress, false},
		{storage.TaskStatusFailed, storage.TaskStatusTodo, false},

		// Invalid transitions
		{storage.TaskStatusTodo, storage.TaskStatusCompleted, true},
		{storage.TaskStatusTodo, storage.TaskStatusVerifying, true},
		{storage.TaskStatusCompleted, storage.TaskStatusVerifying, true},
		{storage.TaskStatusFailed, storage.TaskStatusCompleted, true},
		{storage.TaskStatusFailed, storage.TaskStatusVerifying, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			err := ValidateStateTransition(tt.from, tt.to)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateStateTransition(%q, %q) error = %v, wantErr %v", tt.from, tt.to, err, tt.wantErr)
			}
		})
	}
}
