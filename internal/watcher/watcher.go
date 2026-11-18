package watcher

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"toodle/internal/indexer"
	"toodle/internal/project"
	"toodle/internal/storage"

	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	fsWatcher       *fsnotify.Watcher
	projectRoot     string
	options         WatcherOptions
	index           *indexer.ProjectIndex
	db              *storage.DB
	OnChange        func(events []FileChangeEvent)
	OnTasksAffected func(tasks []*storage.Task, changedFiles []string)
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
			relativePath, err := filepath.Rel(w.projectRoot, event.Name)
			if err != nil {
				log.Println("path err:", err)
				continue
			}
			relativePath = filepath.ToSlash(relativePath)
			if w.shouldSkipDir(relativePath) {
				continue
			}
			if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
				w.AddRecursive(event.Name)
			}
			pending[relativePath] = FileChangeEvent{
				Path:      relativePath,
				FullPath:  event.Name,
				Type:      w.classifyOp(event.Op),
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

func (w *Watcher) FindAffectedTasks(changedFiles []string) ([]*storage.Task, error) {
	checked := make(map[string]bool)
	var result []*storage.Task
	if w.db == nil {
		return nil, nil
	}

	project, err := w.db.GetProjectByPath(w.projectRoot)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, nil
	}
	tasks, err := w.db.ListTasks(project.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}

	for _, task := range tasks {
		if task.Status == storage.TaskStatusInProgress || task.Status == storage.TaskStatusTodo || task.Status == storage.TaskStatusVerifying {
			taskContext, err := w.db.GetTaskContext(task.ID)
			if err != nil {
				return nil, fmt.Errorf("failed to get task context: %w", err)
			}
			for _, tc := range taskContext {
				for _, file := range changedFiles {
					_, ok := checked[task.ID]
					if tc.FilePath == file && !ok {
						result = append(result, task)
						checked[task.ID] = true
					}
				}
			}
		}
	}

	return result, nil
}

func (w *Watcher) HandleBatch(batch []FileChangeEvent) {
	var changedPaths []string

	for _, event := range batch {
		changedPaths = append(changedPaths, event.Path)

		// 1. Update ProjectIndex incrementally
		if w.index != nil {
			if event.Type == ChangeDelete {
				w.index.RemoveFile(event.Path)
			} else {
				content, err := os.ReadFile(event.FullPath)
				if err == nil {
					_ = w.index.UpdateFile(event.Path, content, time.Now().Format(time.RFC3339))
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

	// 3. Fire callbacks
	if w.OnChange != nil {
		w.OnChange(batch)
	}
	if w.OnTasksAffected != nil && len(affected) > 0 {
		w.OnTasksAffected(affected, changedPaths)
	}
}

func (w *Watcher) shouldSkipDir(name string) bool {
	for _, def := range project.DefaultExcludedDirs {
		if name == def {
			return true
		}
	}

	for _, excl := range w.options.Exclusions {
		if name == excl {
			return true
		}
	}

	return false
}

func (w *Watcher) classifyOp(op fsnotify.Op) ChangeType {
	if op.Has(fsnotify.Create) {
		return ChangeCreate
	}
	if op.Has(fsnotify.Remove) || op.Has(fsnotify.Rename) {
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
