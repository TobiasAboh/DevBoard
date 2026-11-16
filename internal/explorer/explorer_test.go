package explorer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"toodle/internal/indexer"
	"toodle/internal/project"
	"toodle/internal/storage"
)

func TestExploreTask_Integration(t *testing.T) {
	tempDir := t.TempDir()

	// 1. Create a dummy project on disk
	scannerCode := `package scanner

import "fmt"

// HashFile computes the sha256 checksum of a file.
func HashFile(filePath string) (string, error) {
	fmt.Println("hashing file")
	return "dummy-hash", nil
}

func HelperFunc() {}
`
	srcDir := filepath.Join(tempDir, "internal", "project")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatalf("failed to create dirs: %v", err)
	}
	srcFile := filepath.Join(srcDir, "scanner.go")
	if err := os.WriteFile(srcFile, []byte(scannerCode), 0644); err != nil {
		t.Fatalf("failed to write source file: %v", err)
	}

	// 2. Set up in-memory DB and seed project and task
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	defer db.Close()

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
		ID:          "task-1",
		ProjectID:   "proj-1",
		Title:       "Add caching to HashFile in internal/project/scanner.go",
		Description: "Avoid rehashing unchanged files",
		Status:      storage.TaskStatusTodo,
	}
	if err := db.CreateTask(task); err != nil {
		t.Fatalf("failed to create task: %v", err)
	}

	// 3. Index the project
	idx := indexer.NewProjectIndex()
	relPath := filepath.ToSlash(filepath.Join("internal", "project", "scanner.go"))
	if err := idx.UpdateFile(relPath, []byte(scannerCode), "v1"); err != nil {
		t.Fatalf("failed to index file: %v", err)
	}

	// 4. Run Explorer
	explorer := &Explorer{
		db:    db,
		index: idx,
	}

	contexts, err := explorer.ExploreTask(tempDir, task, 5)
	if err != nil {
		t.Fatalf("ExploreTask failed: %v", err)
	}

	if len(contexts) == 0 {
		t.Fatal("expected at least 1 context, got 0")
	}

	top := contexts[0]
	if top.SymbolName != "HashFile" {
		t.Errorf("expected top symbol to be HashFile, got %s", top.SymbolName)
	}
	if !strings.Contains(top.Snippet, "func HashFile") {
		t.Errorf("expected snippet to contain 'func HashFile', got %q", top.Snippet)
	}
	if top.TaskID != task.ID {
		t.Errorf("expected TaskID %s, got %s", task.ID, top.TaskID)
	}

	// 5. Verify saved in SQLite database
	savedContexts, err := db.GetTaskContext(task.ID)
	if err != nil {
		t.Fatalf("failed to get saved context from db: %v", err)
	}
	if len(savedContexts) == 0 {
		t.Error("expected context to be persisted in database")
	}
	if savedContexts[0].SymbolName != "HashFile" {
		t.Errorf("expected persisted symbol to be HashFile, got %s", savedContexts[0].SymbolName)
	}

	fmt.Printf("Context successfully persisted: Symbol %s with snippet length %d\n", savedContexts[0].SymbolName, len(savedContexts[0].Snippet))
}
