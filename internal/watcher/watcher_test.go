package watcher

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"toodle/internal/indexer"
	"toodle/internal/project"
	"toodle/internal/storage"
)

func setupTestDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}
	return db
}

func TestWatcher_AddRecursive_SkipsExcluded(t *testing.T) {
	tempDir := t.TempDir()

	// Create directories
	srcDir := filepath.Join(tempDir, "src", "components")
	gitDir := filepath.Join(tempDir, ".git")
	nmDir := filepath.Join(tempDir, "node_modules")

	_ = os.MkdirAll(srcDir, 0755)
	_ = os.MkdirAll(gitDir, 0755)
	_ = os.MkdirAll(nmDir, 0755)

	w, err := NewWatcher(tempDir, nil, nil, WatcherOptions{})
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()

	if err := w.AddRecursive(tempDir); err != nil {
		t.Fatalf("AddRecursive failed: %v", err)
	}

	watchList := w.fsWatcher.WatchList()
	watchMap := make(map[string]bool)
	for _, p := range watchList {
		watchMap[p] = true
	}

	if !watchMap[tempDir] {
		t.Errorf("expected root dir %s to be watched", tempDir)
	}
	if !watchMap[srcDir] {
		t.Errorf("expected %s to be watched", srcDir)
	}
	if watchMap[gitDir] {
		t.Errorf(".git should not be watched")
	}
	if watchMap[nmDir] {
		t.Errorf("node_modules should not be watched")
	}
}

func TestWatcher_HandleBatch_UpdatesIndex(t *testing.T) {
	tempDir := t.TempDir()
	sourceFile := filepath.Join(tempDir, "service.go")
	code := `package main
func ServiceHandler() {}
`
	if err := os.WriteFile(sourceFile, []byte(code), 0644); err != nil {
		t.Fatalf("failed to write source: %v", err)
	}

	idx := indexer.NewProjectIndex()
	w, err := NewWatcher(tempDir, nil, idx, WatcherOptions{})
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()

	relPath := "service.go"
	batch := []FileChangeEvent{
		{
			Path:      relPath,
			FullPath:  sourceFile,
			Type:      ChangeCreate,
			Timestamp: time.Now(),
		},
	}

	// 1. Process batch - file added
	w.HandleBatch(batch)

	fileIdx, exists := idx.GetFileIndex(relPath)
	if !exists || fileIdx == nil {
		t.Fatalf("expected file %s to be in index", relPath)
	}
	if len(fileIdx.Symbols) == 0 {
		t.Errorf("expected symbols to be extracted into index")
	}

	// 2. Process batch - file deleted
	deleteBatch := []FileChangeEvent{
		{
			Path:      relPath,
			FullPath:  sourceFile,
			Type:      ChangeDelete,
			Timestamp: time.Now(),
		},
	}
	w.HandleBatch(deleteBatch)

	if _, exists := idx.GetFileIndex(relPath); exists {
		t.Errorf("expected file %s to be removed from index", relPath)
	}
}

func TestWatcher_HandleBatch_UpdatesDatabaseAndIndex(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tempDir := t.TempDir()
	proj := &project.Project{
		ID:        "proj-indexer-test",
		Name:      "IndexTestProj",
		RootPath:  tempDir,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := db.SaveProject(proj, nil); err != nil {
		t.Fatalf("failed to save project: %v", err)
	}

	sourceFile := filepath.Join(tempDir, "calculator.py")
	code := `def add(a, b):
    return a + b

def subtract(a, b):
    return a - b
`
	if err := os.WriteFile(sourceFile, []byte(code), 0644); err != nil {
		t.Fatalf("failed to write source: %v", err)
	}

	idx := indexer.NewProjectIndex()
	w, err := NewWatcher(tempDir, db, idx, WatcherOptions{})
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()
	w.SetProjectID(proj.ID)

	relPath := "calculator.py"
	batch := []FileChangeEvent{
		{
			Path:      relPath,
			FullPath:  sourceFile,
			Type:      ChangeCreate,
			Timestamp: time.Now(),
		},
	}

	// Process batch: incremental index & database update
	w.HandleBatch(batch)

	// 1. Verify in-memory index
	fileIdx, exists := idx.GetFileIndex(relPath)
	if !exists || fileIdx == nil {
		t.Fatalf("expected file %s to be in in-memory index", relPath)
	}
	if len(fileIdx.Symbols) < 2 {
		t.Errorf("expected at least 2 symbols in index, got %d", len(fileIdx.Symbols))
	}

	// 2. Verify database project_files
	dbFile, err := db.GetFile(proj.ID, relPath)
	if err != nil || dbFile == nil {
		t.Fatalf("expected file record in db: %v", err)
	}
	if dbFile.ContentHash == "" {
		t.Errorf("expected non-empty content hash in db")
	}

	// 3. Verify database symbols
	dbSymbols, err := db.GetSymbolsByFile(proj.ID, relPath)
	if err != nil {
		t.Fatalf("failed to get symbols from db: %v", err)
	}
	if len(dbSymbols) < 2 {
		t.Errorf("expected at least 2 symbols in db, got %d", len(dbSymbols))
	}

	// 4. Delete file batch
	deleteBatch := []FileChangeEvent{
		{
			Path:      relPath,
			FullPath:  sourceFile,
			Type:      ChangeDelete,
			Timestamp: time.Now(),
		},
	}
	w.HandleBatch(deleteBatch)

	if _, exists := idx.GetFileIndex(relPath); exists {
		t.Errorf("expected file %s to be purged from index", relPath)
	}
	deletedDbFile, _ := db.GetFile(proj.ID, relPath)
	if deletedDbFile != nil {
		t.Errorf("expected file to be purged from db")
	}
	remainingSymbols, _ := db.GetSymbolsByFile(proj.ID, relPath)
	if len(remainingSymbols) != 0 {
		t.Errorf("expected symbols to be purged from db, got %d", len(remainingSymbols))
	}
}

func TestWatcher_FindAffectedTasks(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tempDir := t.TempDir()

	proj := &project.Project{
		ID:        "proj-1",
		Name:      "TestProj",
		RootPath:  tempDir,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := db.SaveProject(proj, nil); err != nil {
		t.Fatalf("failed to save project: %v", err)
	}

	// Task 1: in_progress, linked to auth.go
	task1 := &storage.Task{
		ID:        "task-1",
		ProjectID: "proj-1",
		Title:     "Auth Task",
		Status:    storage.TaskStatusInProgress,
	}
	_ = db.CreateTask(task1)
	_ = db.SaveTaskContext(&storage.TaskContext{
		ID:       "tc-1",
		TaskID:   "task-1",
		FilePath: "auth.go",
	})

	// Task 2: in_progress, linked to db.go
	task2 := &storage.Task{
		ID:        "task-2",
		ProjectID: "proj-1",
		Title:     "DB Task",
		Status:    storage.TaskStatusInProgress,
	}
	_ = db.CreateTask(task2)
	_ = db.SaveTaskContext(&storage.TaskContext{
		ID:       "tc-2",
		TaskID:   "task-2",
		FilePath: "db.go",
	})

	// Task 3: completed, linked to auth.go (should be ignored because it is already completed)
	task3 := &storage.Task{
		ID:        "task-3",
		ProjectID: "proj-1",
		Title:     "Old Auth Task",
		Status:    storage.TaskStatusCompleted,
	}
	_ = db.CreateTask(task3)
	_ = db.SaveTaskContext(&storage.TaskContext{
		ID:       "tc-3",
		TaskID:   "task-3",
		FilePath: "auth.go",
	})

	w, err := NewWatcher(tempDir, db, nil, WatcherOptions{})
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()

	affected, err := w.FindAffectedTasks([]string{"auth.go"})
	if err != nil {
		t.Fatalf("FindAffectedTasks error: %v", err)
	}

	if len(affected) != 1 {
		t.Fatalf("expected 1 affected task, got %d", len(affected))
	}
	if affected[0].ID != "task-1" {
		t.Errorf("expected task-1, got %s", affected[0].ID)
	}
}

func TestWatcher_Start_Debouncing(t *testing.T) {
	tempDir := t.TempDir()

	w, err := NewWatcher(tempDir, nil, nil, WatcherOptions{
		DebounceDuration: 50 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()

	if err := w.AddRecursive(tempDir); err != nil {
		t.Fatalf("AddRecursive failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	var receivedBatches [][]FileChangeEvent
	batchCh := make(chan struct{}, 10)

	w.OnChange = func(events []FileChangeEvent) {
		mu.Lock()
		receivedBatches = append(receivedBatches, events)
		mu.Unlock()
		batchCh <- struct{}{}
	}

	go func() {
		_ = w.Start(ctx)
	}()

	testFile := filepath.Join(tempDir, "test.txt")

	// Rapidly write 3 times to testFile to trigger multiple events
	_ = os.WriteFile(testFile, []byte("line 1\n"), 0644)
	time.Sleep(10 * time.Millisecond)
	_ = os.WriteFile(testFile, []byte("line 2\n"), 0644)
	time.Sleep(10 * time.Millisecond)
	_ = os.WriteFile(testFile, []byte("line 3\n"), 0644)

	// Wait for the debounced batch to fire
	select {
	case <-batchCh:
		// Success
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for debounced batch")
	}

	// Give a small grace period to ensure no duplicate batches fire
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	count := len(receivedBatches)
	mu.Unlock()

	if count != 1 {
		t.Errorf("expected exactly 1 debounced batch, got %d", count)
	}
}

func TestWatcher_FindAffectedTasks_FallbackWithoutContext(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tempDir := t.TempDir()
	proj := &project.Project{
		ID:        "proj-fb",
		Name:      "FallbackProj",
		RootPath:  tempDir,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_ = db.SaveProject(proj, nil)

	// Task with NO task_context rows
	task := &storage.Task{
		ID:        "task-no-ctx",
		ProjectID: "proj-fb",
		Title:     "General Task",
		Status:    storage.TaskStatusInProgress,
	}
	_ = db.CreateTask(task)

	w, err := NewWatcher(tempDir, db, nil, WatcherOptions{})
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()
	w.SetProjectID("proj-fb")

	affected, err := w.FindAffectedTasks([]string{"src/anything.go"})
	if err != nil {
		t.Fatalf("FindAffectedTasks failed: %v", err)
	}

	if len(affected) != 1 {
		t.Fatalf("expected 1 affected task as fallback, got %d", len(affected))
	}
	if affected[0].ID != "task-no-ctx" {
		t.Errorf("expected task-no-ctx, got %s", affected[0].ID)
	}
}

func TestWatcher_FindAffectedTasks_FallbackForUnmatchedSourceFileAndFailedTask(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tempDir := t.TempDir()
	proj := &project.Project{
		ID:        "proj-fb-2",
		Name:      "AoC",
		RootPath:  tempDir,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_ = db.SaveProject(proj, nil)

	taskTodo := &storage.Task{
		ID:        "task-todo",
		ProjectID: "proj-fb-2",
		Title:     "Define Node struct",
		Status:    storage.TaskStatusTodo,
	}
	taskFailed := &storage.Task{
		ID:        "task-failed",
		ProjectID: "proj-fb-2",
		Title:     "Build graph",
		Status:    storage.TaskStatusFailed,
	}
	_ = db.CreateTask(taskTodo)
	_ = db.CreateTask(taskFailed)
	_ = db.SaveTaskContext(&storage.TaskContext{
		ID:       "tc-main",
		TaskID:   "task-todo",
		FilePath: "main.go",
	})
	_ = db.SaveTaskContext(&storage.TaskContext{
		ID:       "tc-main-2",
		TaskID:   "task-failed",
		FilePath: "main.go",
	})

	w, err := NewWatcher(tempDir, db, nil, WatcherOptions{})
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()
	w.SetProjectID("proj-fb-2")

	// Saving a brand new Go file not in task_context should still fall back to active/failed tasks
	affected, err := w.FindAffectedTasks([]string{"node.go"})
	if err != nil {
		t.Fatalf("FindAffectedTasks failed: %v", err)
	}
	if len(affected) != 2 {
		t.Fatalf("expected 2 affected tasks (todo + failed), got %d", len(affected))
	}
}

func TestWatcher_ShouldSkipPath(t *testing.T) {
	w := &Watcher{}

	cases := []struct {
		path     string
		expected bool
	}{
		{"toodle.db", true},
		{"toodle.db-wal", true},
		{".git/HEAD", true},
		{"node_modules/pkg/index.js", true},
		{"src/component.tsx~", true},
		{".vscode/settings.json", true},
		{"main.go", false},
		{"internal/watcher/watcher.go", false},
		{"src/App.tsx", false},
	}

	for _, c := range cases {
		got := w.shouldSkipPath(c.path)
		if got != c.expected {
			t.Errorf("shouldSkipPath(%q) = %v; want %v", c.path, got, c.expected)
		}
	}
}
