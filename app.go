package main

import (
	"context"
	"fmt"
	"time"

	"toodle/internal/indexer"
	"toodle/internal/llm"
	"toodle/internal/project"
	"toodle/internal/runner"
	"toodle/internal/storage"
	"toodle/internal/tasks"
	"toodle/internal/verifier"
	"toodle/internal/watcher"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx           context.Context
	db            *storage.DB
	tasks         *tasks.TaskManager
	index         *indexer.ProjectIndex
	runner        *runner.Runner
	verifier      *verifier.Verifier
	watcher       *watcher.Watcher
	planner       *llm.Planner
	activeProject *project.Project
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	db, err := storage.Open("toodle.db")
	if err != nil {
		fmt.Printf("failed to initialize database: %v\n", err)
		return
	}
	a.db = db
	a.tasks = tasks.NewTaskManager(db)
	a.index = indexer.NewProjectIndex()
	a.runner = runner.NewRunner(db, runner.RunnerOptions{})
	// Mock or live LLM client can be configured here
	a.planner = llm.NewPlanner(llm.NewMockClient(), db)
}

func (a *App) shutdown(ctx context.Context) error {
	if a.watcher != nil {
		_ = a.watcher.Close()
	}
	if a.db != nil {
		_ = a.db.Close()
	}
	return nil
}

func (a *App) SelectFolder() (string, error) {
	options := runtime.OpenDialogOptions{
		Title: "Select a Directory",
	}
	return runtime.OpenDirectoryDialog(a.ctx, options)
}

func (a *App) OpenProject(name string, rootPath string) (*project.Project, error) {
	// 1. Check if project already exists in SQLite, or create new
	existing, err := a.db.GetProjectByPath(rootPath)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing project: %w", err)
	}

	if existing != nil {
		a.activeProject = existing
	} else {
		a.activeProject = &project.Project{
			ID:        uuid.New().String(),
			Name:      name,
			RootPath:  rootPath,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
	}

	// 2. Scan project
	projectInfo, err := project.ScanProject(a.activeProject.Name, a.activeProject.RootPath, project.ScanOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to scan project: %w", err)
	}

	if err := a.db.SaveProject(a.activeProject, &projectInfo); err != nil {
		return nil, fmt.Errorf("failed to save project: %w", err)
	}

	_ = a.db.SaveFiles(a.activeProject.ID, projectInfo.Files)

	// 3. Index files
	if err := a.index.IndexProject(a.activeProject.RootPath, projectInfo.Files); err != nil {
		return nil, fmt.Errorf("failed to index project files: %w", err)
	}

	// 4. Initialize Verifier & Watcher for this project
	a.verifier = verifier.NewVerifier(a.activeProject.RootPath, a.db, a.tasks, a.runner, a.planner)
	a.verifier.OnStatusChange = func(task *storage.Task, oldStatus, newStatus storage.TaskStatus) {
		runtime.EventsEmit(a.ctx, "task:status_changed", map[string]any{
			"task": task, "oldStatus": oldStatus, "newStatus": newStatus,
		})
	}

	// Stop previous watcher if switching projects
	if a.watcher != nil {
		_ = a.watcher.Close()
	}

	w, err := watcher.NewWatcher(a.activeProject.RootPath, a.db, a.index, watcher.WatcherOptions{})
	if err == nil {
		a.watcher = w
		a.verifier.AttachWatcher(w)
		_ = w.AddRecursive(a.activeProject.RootPath)
		go func() {
			_ = w.Start(a.ctx)
		}()
	}

	return a.activeProject, nil
}

func (a *App) GetActiveProject() (*project.Project, error) {
	if a.activeProject == nil {
		return nil, fmt.Errorf("no active project")
	}
	return a.activeProject, nil
}

func (a *App) ListProjects() ([]project.Project, error) {
	return a.db.ListProjects()
}

func (a *App) CreateTask(title, description string) (*storage.Task, error) {
	if a.activeProject == nil {
		return nil, fmt.Errorf("no active project open")
	}
	req := tasks.CreateTaskRequest{
		ProjectID:   a.activeProject.ID,
		Title:       title,
		Description: description,
	}
	return a.tasks.CreateTask(req)
}

func (a *App) ListTasks() ([]*storage.Task, error) {
	if a.activeProject == nil {
		return []*storage.Task{}, nil
	}
	return a.tasks.ListTasks(a.activeProject.ID, tasks.TaskFilter{})
}

func (a *App) GetTask(taskID string) (*tasks.TaskDetail, error) {
	return a.tasks.GetTask(taskID)
}

func (a *App) VerifyTask(taskID string) (*verifier.TaskVerificationResult, error) {
	if a.verifier == nil {
		return nil, fmt.Errorf("verifier not initialized: open a project first")
	}
	return a.verifier.VerifyTask(a.ctx, taskID, nil)
}
