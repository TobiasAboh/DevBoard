package watcher

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"toodle/internal/indexer"
	"toodle/internal/project"
	"toodle/internal/storage"

	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	fsWatcher       *fsnotify.Watcher
	projectRoot     string
	projectID       string
	options         WatcherOptions
	index           *indexer.ProjectIndex
	db              *storage.DB
	OnChange        func(events []FileChangeEvent)
	OnTasksAffected func(tasks []*storage.Task, changedFiles []string)
}

func normalizePath(p string) string {
	p = filepath.Clean(p)
	if len(p) >= 2 && p[1] == ':' {
		p = strings.ToUpper(p[:1]) + p[1:]
	}
	return p
}

func (w *Watcher) SetProjectID(id string) {
	w.projectID = id
}

func NewWatcher(projectRoot string, db *storage.DB, index *indexer.ProjectIndex, opts WatcherOptions) (*Watcher, error) {
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create new watcher: %w", err)
	}

	if opts.DebounceDuration <= 0 {
		opts.DebounceDuration = 200 * time.Millisecond
	}
	return &Watcher{
		fsWatcher:   fsWatcher,
		projectRoot: projectRoot,
		db:          db,
		index:       index,
		options:     opts,
	}, nil
}

func (w *Watcher) Start(ctx context.Context) error {
	pending := make(map[string]FileChangeEvent)
	var debounceTimer *time.Timer
	var timerCh <-chan time.Time

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err, ok := <-w.fsWatcher.Errors:
			if !ok {
				return nil
			}
			log.Printf("watcher error: %v", err)
		case event, ok := <-w.fsWatcher.Events:
			if !ok {
				return nil
			}
			cleanRoot := normalizePath(w.projectRoot)
			cleanEvent := normalizePath(event.Name)
			relativePath, err := filepath.Rel(cleanRoot, cleanEvent)
			if err != nil {
				log.Println("path err:", err)
				continue
			}
			relativePath = filepath.ToSlash(relativePath)
			if w.shouldSkipPath(relativePath) {
				continue
			}
			if info, err := os.Stat(cleanEvent); err == nil && info.IsDir() {
				_ = w.AddRecursive(cleanEvent)
			}
			pending[relativePath] = FileChangeEvent{
				Path:      relativePath,
				FullPath:  cleanEvent,
				Type:      w.classifyOp(event.Op, cleanEvent),
				Timestamp: time.Now(),
			}

			if debounceTimer == nil {
				debounceTimer = time.NewTimer(w.options.DebounceDuration)
				timerCh = debounceTimer.C
			} else {
				if !debounceTimer.Stop() {
					select {
					case <-debounceTimer.C:
					default:
					}
				}
				debounceTimer.Reset(w.options.DebounceDuration)
			}
		case <-timerCh:
			var batch []FileChangeEvent
			for _, file := range pending {
				batch = append(batch, file)
			}
			pending = make(map[string]FileChangeEvent)
			debounceTimer = nil
			timerCh = nil
			w.HandleBatch(batch)
		}
	}
}

var sourceExtensions = map[string]bool{
	".go": true, ".py": true, ".ts": true, ".tsx": true,
	".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
	".rs": true, ".java": true, ".kt": true, ".kts": true,
	".c": true, ".cpp": true, ".cc": true, ".h": true, ".hpp": true,
	".cs": true, ".rb": true, ".php": true, ".dart": true,
	".swift": true, ".html": true, ".css": true, ".scss": true,
	".sql": true, ".sh": true, ".bash": true,
	".json": true, ".yaml": true, ".yml": true, ".toml": true,
	".xml": true, ".md": true, ".env": true,
}

func IsSourceOrConfigFile(p string) bool {
	ext := strings.ToLower(filepath.Ext(p))
	return sourceExtensions[ext]
}

func (w *Watcher) FindAffectedTasks(changedFiles []string) ([]*storage.Task, error) {
	checked := make(map[string]bool)
	var result []*storage.Task
	if w.db == nil {
		return nil, nil
	}

	var proj *project.Project
	var err error
	if w.projectID != "" {
		proj, _, err = w.db.GetProject(w.projectID)
	}
	if proj == nil {
		proj, err = w.db.GetProjectByPath(w.projectRoot)
		if err != nil || proj == nil {
			proj, err = w.db.GetProjectByPath(normalizePath(w.projectRoot))
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if proj == nil {
		return nil, nil
	}

	tasks, err := w.db.ListTasks(proj.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}

	var normChanged []string
	for _, f := range changedFiles {
		clean := filepath.ToSlash(filepath.Clean(f))
		if IsSourceOrConfigFile(clean) {
			normChanged = append(normChanged, clean)
		}
	}

	if len(normChanged) == 0 {
		return nil, nil
	}

	var fallbackTasks []*storage.Task
	var allActiveTasks []*storage.Task

	for _, task := range tasks {
		if task.Status == storage.TaskStatusInProgress ||
			task.Status == storage.TaskStatusTodo ||
			task.Status == storage.TaskStatusVerifying ||
			task.Status == storage.TaskStatusFailed {
			allActiveTasks = append(allActiveTasks, task)

			taskContext, err := w.db.GetTaskContext(task.ID)
			if err != nil {
				return nil, fmt.Errorf("failed to get task context: %w", err)
			}

			if len(taskContext) > 0 {
				for _, tc := range taskContext {
					cleanTcPath := filepath.ToSlash(filepath.Clean(tc.FilePath))
					for _, file := range normChanged {
						if strings.EqualFold(cleanTcPath, file) && !checked[task.ID] {
							result = append(result, task)
							checked[task.ID] = true
						}
					}
				}
			} else {
				fallbackTasks = append(fallbackTasks, task)
			}
		}
	}

	// If no tasks matched specifically by context files, fall back to active tasks
	// (first those without explicit context restrictions, then any non-completed task in the project).
	if len(result) == 0 {
		candidates := fallbackTasks
		if len(candidates) == 0 {
			candidates = allActiveTasks
		}
		if len(candidates) > 0 {
			var inProgressOnly []*storage.Task
			for _, ft := range candidates {
				if ft.Status == storage.TaskStatusInProgress || ft.Status == storage.TaskStatusVerifying {
					inProgressOnly = append(inProgressOnly, ft)
				}
			}
			if len(inProgressOnly) > 0 {
				result = inProgressOnly
			} else {
				result = candidates
			}
		}
	}

	return result, nil
}

func (w *Watcher) HandleBatch(batch []FileChangeEvent) {
	var changedPaths []string

	for _, event := range batch {
		changedPaths = append(changedPaths, event.Path)

		// 1. Update ProjectIndex incrementally (both in-memory AST and persistent storage)
		if event.Type == ChangeDelete {
			if w.index != nil {
				_ = w.index.RemoveFile(event.Path)
			}
			if w.db != nil && w.projectID != "" {
				_ = w.db.DeleteFile(w.projectID, event.Path)
				_ = w.db.DeleteSymbolsByFile(w.projectID, event.Path)
			}
		} else {
			content, err := os.ReadFile(event.FullPath)
			if err == nil {
				hashBytes := sha256.Sum256(content)
				hash := hex.EncodeToString(hashBytes[:])

				if w.index != nil {
					_ = w.index.UpdateFile(event.Path, content, hash)
				}

				if w.db != nil && w.projectID != "" {
					fi, statErr := os.Stat(event.FullPath)
					if statErr == nil && !fi.IsDir() {
						pf := project.ProjectFile{
							Path:         event.Path,
							Name:         filepath.Base(event.Path),
							Extension:    filepath.Ext(event.Path),
							Size:         fi.Size(),
							ContentHash:  hash,
							HashSkipped:  false,
							LastModified: fi.ModTime(),
						}
						_ = w.db.SaveFiles(w.projectID, []project.ProjectFile{pf})
					}

					// Update persistent database symbols for this file
					_ = w.db.DeleteSymbolsByFile(w.projectID, event.Path)
					if w.index != nil {
						if fileIdx, ok := w.index.GetFileIndex(event.Path); ok && len(fileIdx.Symbols) > 0 {
							_ = w.db.SaveSymbols(w.projectID, fileIdx.Symbols)
						}
					}
				}
			}
		}
	}

	// 2. Identify affected tasks
	var affected []*storage.Task
	if w.db != nil {
		if tasks, err := w.FindAffectedTasks(changedPaths); err == nil {
			affected = tasks
		}
	}

	log.Printf("[Watcher] Batch of %d file(s) changed & indexed: %v -> %d task(s) affected", len(changedPaths), changedPaths, len(affected))

	// 3. Fire callbacks (run OnTasksAffected asynchronously so long verifications never block fsnotify)
	if w.OnChange != nil {
		w.OnChange(batch)
	}
	if w.OnTasksAffected != nil && len(affected) > 0 {
		affectedCopy := append([]*storage.Task(nil), affected...)
		pathsCopy := append([]string(nil), changedPaths...)
		go w.OnTasksAffected(affectedCopy, pathsCopy)
	}
}

func (w *Watcher) shouldSkipPath(relPath string) bool {
	relPath = filepath.ToSlash(filepath.Clean(relPath))
	if relPath == "." || relPath == "" {
		return true
	}

	base := filepath.Base(relPath)
	// Skip SQLite DB and temporary database lock files
	if strings.HasPrefix(base, "toodle.db") || strings.HasSuffix(base, ".db") ||
		strings.HasSuffix(base, ".db-wal") || strings.HasSuffix(base, ".db-shm") ||
		strings.HasSuffix(base, ".db-journal") || strings.HasPrefix(base, "etilqs_") {
		return true
	}

	// Skip hidden files, system files, or editor temporary/swap/binary files
	if strings.HasPrefix(base, ".") && base != "." {
		return true
	}
	ext := strings.ToLower(filepath.Ext(base))
	switch ext {
	case ".tmp", ".swp", ".lock", ".log", ".pyc", ".pyo", ".class",
		".exe", ".syso", ".o", ".a", ".dll", ".so", ".dylib", ".out":
		return true
	}
	if strings.HasSuffix(base, "~") || strings.HasPrefix(base, "#") {
		return true
	}

	// Check path segments against exclusions
	segments := strings.Split(relPath, "/")
	for _, seg := range segments {
		// Skip ANY hidden directory (starts with '.')
		if strings.HasPrefix(seg, ".") && seg != "." && seg != ".." {
			return true
		}
		switch strings.ToLower(seg) {
		case "node_modules", "__pycache__", "venv", ".venv", "target", "dist", "build", "out",
			"bin", "coverage", ".nyc_output", ".pytest_cache", ".tox", ".cache":
			return true
		}
		for _, def := range project.DefaultExcludedDirs {
			if strings.EqualFold(seg, def) {
				return true
			}
		}
		for _, excl := range w.options.Exclusions {
			if strings.EqualFold(seg, excl) {
				return true
			}
		}
	}

	return false
}

func (w *Watcher) shouldSkipDir(name string) bool {
	if strings.HasPrefix(name, ".") && name != "." && name != ".." {
		return true
	}
	switch strings.ToLower(name) {
	case "node_modules", "__pycache__", "venv", ".venv", "target", "dist", "build", "out",
		"bin", "coverage", ".nyc_output", ".pytest_cache", ".tox", ".cache":
		return true
	}
	for _, def := range project.DefaultExcludedDirs {
		if strings.EqualFold(name, def) {
			return true
		}
	}

	for _, excl := range w.options.Exclusions {
		if strings.EqualFold(name, excl) {
			return true
		}
	}

	return false
}

func (w *Watcher) classifyOp(op fsnotify.Op, fullPath string) ChangeType {
	if op.Has(fsnotify.Remove) {
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			return ChangeDelete
		}
	}
	if op.Has(fsnotify.Create) {
		return ChangeCreate
	}
	if op.Has(fsnotify.Rename) {
		if _, err := os.Stat(fullPath); err == nil {
			return ChangeModify
		}
		return ChangeDelete
	}
	return ChangeModify
}

func (w *Watcher) AddRecursive(root string) error {
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			return nil
		}

		if path != root && w.shouldSkipDir(d.Name()) {
			return filepath.SkipDir
		}

		if err = w.fsWatcher.Add(path); err != nil {
			return fmt.Errorf("failed to add directory to watcher: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to add directories recursively: %w", err)
	}
	return nil
}

func (w *Watcher) Close() error {
	if w.fsWatcher != nil {
		return w.fsWatcher.Close()
	}
	return nil
}
