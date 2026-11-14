package storage

import (
	"path/filepath"
	"testing"
	"time"

	"toodle/internal/indexer"
	"toodle/internal/project"
)

func newTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func TestOpen_DiskAndMigrations(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_devboard.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open disk database: %v", err)
	}
	defer db.Close()

	// Verify table existence
	var count int
	err = db.Conn().QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name='projects';`).Scan(&count)
	if err != nil || count != 1 {
		t.Errorf("expected projects table to exist, count: %d, err: %v", count, err)
	}
}

func TestProjectRepository(t *testing.T) {
	db := newTestDB(t)

	proj := &project.Project{
		ID:       "proj-1",
		Name:     "Devboard",
		RootPath: "/path/to/devboard",
	}

	info := &project.ProjectInfo{
		Name:            "Devboard",
		RootPath:        "/path/to/devboard",
		Languages:       []string{"Go", "TypeScript"},
		Frameworks:      []string{"Wails", "React"},
		BuildTools:      []string{"go", "Vite"},
		PackageManagers: []string{"Go Modules", "pnpm"},
		Dependencies:    []string{"github.com/wailsapp/wails/v2", "react"},
		ConfigFiles:     []string{"wails.json", "package.json"},
	}

	// 1. Save Project
	if err := db.SaveProject(proj, info); err != nil {
		t.Fatalf("SaveProject failed: %v", err)
	}

	// 2. Get Project by ID
	p, retrievedInfo, err := db.GetProject("proj-1")
	if err != nil {
		t.Fatalf("GetProject failed: %v", err)
	}
	if p == nil || p.Name != "Devboard" {
		t.Fatalf("expected project Devboard, got %v", p)
	}
	if len(retrievedInfo.Languages) != 2 || retrievedInfo.Languages[0] != "Go" {
		t.Errorf("expected languages [Go, TypeScript], got %v", retrievedInfo.Languages)
	}
	if len(retrievedInfo.Frameworks) != 2 || retrievedInfo.Frameworks[0] != "Wails" {
		t.Errorf("expected frameworks [Wails, React], got %v", retrievedInfo.Frameworks)
	}

	// 3. Get Project by RootPath
	byPath, err := db.GetProjectByPath("/path/to/devboard")
	if err != nil || byPath == nil || byPath.ID != "proj-1" {
		t.Errorf("expected to find project by path, got %v, err: %v", byPath, err)
	}

	// 4. List Projects
	list, err := db.ListProjects()
	if err != nil || len(list) != 1 {
		t.Errorf("expected 1 project in list, got %d, err: %v", len(list), err)
	}

	// 5. Delete Project
	if err := db.DeleteProject("proj-1"); err != nil {
		t.Fatalf("DeleteProject failed: %v", err)
	}
	pDeleted, _, _ := db.GetProject("proj-1")
	if pDeleted != nil {
		t.Error("project should have been deleted")
	}
}

func TestFileRepository(t *testing.T) {
	db := newTestDB(t)

	proj := &project.Project{ID: "proj-1", Name: "P1", RootPath: "/p1"}
	if err := db.SaveProject(proj, nil); err != nil {
		t.Fatalf("SaveProject failed: %v", err)
	}

	files := []project.ProjectFile{
		{
			Path:         "main.go",
			Name:         "main.go",
			Extension:    ".go",
			Size:         120,
			ContentHash:  "hash-main",
			LastModified: time.Now(),
		},
		{
			Path:         "pkg/util.go",
			Name:         "util.go",
			Extension:    ".go",
			Size:         240,
			ContentHash:  "hash-util",
			LastModified: time.Now(),
		},
	}

	// 1. Batch Save Files
	if err := db.SaveFiles("proj-1", files); err != nil {
		t.Fatalf("SaveFiles failed: %v", err)
	}

	// 2. Get All Files
	retrieved, err := db.GetFiles("proj-1")
	if err != nil || len(retrieved) != 2 {
		t.Fatalf("expected 2 files, got %d, err: %v", len(retrieved), err)
	}

	// 3. Get Single File
	single, err := db.GetFile("proj-1", "pkg/util.go")
	if err != nil || single == nil || single.ContentHash != "hash-util" {
		t.Errorf("expected to retrieve pkg/util.go with hash-util, got %v", single)
	}

	// 4. Delete File
	if err := db.DeleteFile("proj-1", "main.go"); err != nil {
		t.Fatalf("DeleteFile failed: %v", err)
	}
	remaining, _ := db.GetFiles("proj-1")
	if len(remaining) != 1 || remaining[0].Path != "pkg/util.go" {
		t.Errorf("expected 1 file remaining (pkg/util.go), got %v", remaining)
	}
}

func TestSymbolRepository(t *testing.T) {
	db := newTestDB(t)

	proj := &project.Project{ID: "proj-1", Name: "P1", RootPath: "/p1"}
	_ = db.SaveProject(proj, nil)

	symbols := []indexer.Symbol{
		{
			ID:         "internal/scanner.go:ScanProject",
			FilePath:   "internal/scanner.go",
			Name:       "ScanProject",
			Kind:       indexer.SymbolFunction,
			StartLine:  20,
			EndLine:    45,
			StartCol:   1,
			EndCol:     2,
			Signature:  "func ScanProject()",
			Docstring:  "ScanProject scans the project directory.",
			IsExported: true,
		},
		{
			ID:         "internal/scanner.go:HashFile",
			FilePath:   "internal/scanner.go",
			Name:       "HashFile",
			Kind:       indexer.SymbolFunction,
			StartLine:  50,
			EndLine:    65,
			Signature:  "func HashFile(path string) string",
			IsExported: true,
		},
		{
			ID:         "internal/models.go:User",
			FilePath:   "internal/models.go",
			Name:       "User",
			Kind:       indexer.SymbolStruct,
			StartLine:  10,
			EndLine:    15,
			Signature:  "type User struct",
			IsExported: true,
		},
	}

	// 1. Batch Save Symbols
	if err := db.SaveSymbols("proj-1", symbols); err != nil {
		t.Fatalf("SaveSymbols failed: %v", err)
	}

	// 2. Get All Symbols
	all, err := db.GetSymbols("proj-1")
	if err != nil || len(all) != 3 {
		t.Fatalf("expected 3 symbols, got %d, err: %v", len(all), err)
	}

	// 3. Get Symbols By File
	scannerSyms, err := db.GetSymbolsByFile("proj-1", "internal/scanner.go")
	if err != nil || len(scannerSyms) != 2 {
		t.Fatalf("expected 2 symbols for scanner.go, got %d, err: %v", len(scannerSyms), err)
	}

	// 4. Get Symbols By Name
	byName, err := db.GetSymbolsByName("proj-1", "ScanProject")
	if err != nil || len(byName) != 1 || byName[0].Name != "ScanProject" {
		t.Errorf("expected ScanProject symbol, got %v", byName)
	}

	// 5. Search Symbols (exact, prefix, partial match)
	searchResults, err := db.SearchSymbols("proj-1", "Scan", 10)
	if err != nil || len(searchResults) == 0 {
		t.Fatalf("expected search results for 'Scan', got %v, err: %v", searchResults, err)
	}
	if searchResults[0].Name != "ScanProject" {
		t.Errorf("expected ScanProject ranked first, got %s", searchResults[0].Name)
	}

	// 6. Delete Symbols by file
	if err := db.DeleteSymbolsByFile("proj-1", "internal/models.go"); err != nil {
		t.Fatalf("DeleteSymbolsByFile failed: %v", err)
	}
	remaining, _ := db.GetSymbols("proj-1")
	if len(remaining) != 2 {
		t.Errorf("expected 2 symbols remaining, got %d", len(remaining))
	}
}

func TestTaskRepository(t *testing.T) {
	db := newTestDB(t)

	proj := &project.Project{ID: "proj-1", Name: "P1", RootPath: "/p1"}
	_ = db.SaveProject(proj, nil)

	task := &Task{
		ID:          "task-101",
		ProjectID:   "proj-1",
		Title:       "Implement File Watcher",
		Description: "Watch for file changes and trigger re-index",
		Status:      TaskStatusTodo,
	}

	// 1. Create Task
	if err := db.CreateTask(task); err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}

	// 2. Get Task
	retrieved, err := db.GetTask("task-101")
	if err != nil || retrieved == nil || retrieved.Title != task.Title {
		t.Fatalf("expected task %s, got %v, err: %v", task.Title, retrieved, err)
	}

	// 3. Update Task Status
	retrieved.Status = TaskStatusInProgress
	retrieved.Description = "In progress updating files"
	if err := db.UpdateTask(retrieved); err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}
	updated, _ := db.GetTask("task-101")
	if updated.Status != TaskStatusInProgress {
		t.Errorf("expected status in_progress, got %s", updated.Status)
	}

	// 4. Task Context
	tc := &TaskContext{
		ID:              "tc-1",
		TaskID:          "task-101",
		FilePath:        "internal/watcher/watcher.go",
		SymbolName:      "StartWatcher",
		RelevanceReason: "Entry point for filesystem monitoring",
		Snippet:         "func StartWatcher() {}",
	}
	if err := db.SaveTaskContext(tc); err != nil {
		t.Fatalf("SaveTaskContext failed: %v", err)
	}

	contexts, err := db.GetTaskContext("task-101")
	if err != nil || len(contexts) != 1 || contexts[0].SymbolName != "StartWatcher" {
		t.Errorf("expected 1 task context, got %v, err: %v", contexts, err)
	}

	// 5. Verification Rules
	now := time.Now()
	vr := &VerificationRule{
		ID:             "vr-1",
		TaskID:         "task-101",
		RuleType:       "test_command",
		Command:        "go test ./internal/watcher/...",
		ExpectedOutput: "PASS",
		Status:         VerificationPending,
		LastRunAt:      &now,
	}
	if err := db.SaveVerificationRule(vr); err != nil {
		t.Fatalf("SaveVerificationRule failed: %v", err)
	}

	rules, err := db.GetVerificationRules("task-101")
	if err != nil || len(rules) != 1 || rules[0].Command != vr.Command {
		t.Fatalf("expected 1 verification rule, got %v, err: %v", rules, err)
	}

	// Update verification rule status
	vr.Status = VerificationPassed
	if err := db.UpdateVerificationRule(vr); err != nil {
		t.Fatalf("UpdateVerificationRule failed: %v", err)
	}
	updatedRules, _ := db.GetVerificationRules("task-101")
	if updatedRules[0].Status != VerificationPassed {
		t.Errorf("expected rule status passed, got %s", updatedRules[0].Status)
	}

	// 6. Delete Task
	if err := db.DeleteTask("task-101"); err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}
	deletedTask, _ := db.GetTask("task-101")
	if deletedTask != nil {
		t.Error("task should have been deleted")
	}
}

func TestCascadeDeletion(t *testing.T) {
	db := newTestDB(t)

	// Create project
	proj := &project.Project{ID: "proj-cascade", Name: "Cascade", RootPath: "/cascade"}
	_ = db.SaveProject(proj, nil)

	// Add file
	_ = db.SaveFiles("proj-cascade", []project.ProjectFile{
		{Path: "main.go", Name: "main.go", Size: 10, LastModified: time.Now()},
	})

	// Add symbol
	_ = db.SaveSymbols("proj-cascade", []indexer.Symbol{
		{ID: "main.go:Main", FilePath: "main.go", Name: "Main", Kind: indexer.SymbolFunction, StartLine: 1, EndLine: 5},
	})

	// Add task
	_ = db.CreateTask(&Task{ID: "task-c1", ProjectID: "proj-cascade", Title: "Task", Status: TaskStatusTodo})

	// Add task context and verification rule
	_ = db.SaveTaskContext(&TaskContext{ID: "tc-c1", TaskID: "task-c1", FilePath: "main.go"})
	_ = db.SaveVerificationRule(&VerificationRule{ID: "vr-c1", TaskID: "task-c1", RuleType: "cmd", Command: "echo hi", Status: VerificationPending})

	// Delete project
	if err := db.DeleteProject("proj-cascade"); err != nil {
		t.Fatalf("DeleteProject failed: %v", err)
	}

	// Verify all cascades deleted
	files, _ := db.GetFiles("proj-cascade")
	if len(files) != 0 {
		t.Errorf("files should have been cascade deleted, got %d", len(files))
	}

	symbols, _ := db.GetSymbols("proj-cascade")
	if len(symbols) != 0 {
		t.Errorf("symbols should have been cascade deleted, got %d", len(symbols))
	}

	tasks, _ := db.ListTasks("proj-cascade")
	if len(tasks) != 0 {
		t.Errorf("tasks should have been cascade deleted, got %d", len(tasks))
	}

	contexts, _ := db.GetTaskContext("task-c1")
	if len(contexts) != 0 {
		t.Errorf("task context should have been cascade deleted, got %d", len(contexts))
	}

	rules, _ := db.GetVerificationRules("task-c1")
	if len(rules) != 0 {
		t.Errorf("verification rules should have been cascade deleted, got %d", len(rules))
	}
}
