package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"toodle/internal/explorer"
	"toodle/internal/hotkey"
	"toodle/internal/indexer"
	"toodle/internal/llm"
	"toodle/internal/notifier"
	"toodle/internal/project"
	"toodle/internal/runner"
	"toodle/internal/storage"
	"toodle/internal/tasks"
	"toodle/internal/updater"
	"toodle/internal/verifier"
	"toodle/internal/watcher"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type WindowGeometry struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	X      int `json:"x"`
	Y      int `json:"y"`
}

type App struct {
	ctx            context.Context
	db             *storage.DB
	dbInitErr      error
	tasks          *tasks.TaskManager
	index          *indexer.ProjectIndex
	runner         *runner.Runner
	verifier       *verifier.Verifier
	watcher        *watcher.Watcher
	planner        *llm.Planner
	activeProject  *project.Project
	hotkeyListener *hotkey.Listener
	updater        *updater.Updater
	pendingUpdate  *updater.UpdateInfo
	updateMu       sync.Mutex
	isUpdating     bool
	isMiniboard    bool
	savedGeometry  WindowGeometry
	windowMu       sync.Mutex
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	dbPath := storage.DefaultDatabasePath()
	db, err := storage.Open(dbPath)
	if err != nil {
		log.Printf("[App] Failed to open database at %s: %v — falling back to temp directory", dbPath, err)
		fallbackPath := filepath.Join(os.TempDir(), "devboard", "toodle.db")
		db, err = storage.Open(fallbackPath)
		if err != nil {
			a.dbInitErr = fmt.Errorf("failed to initialize database: %w", err)
			log.Printf("[App] %v", a.dbInitErr)
		} else {
			log.Printf("[App] Opened fallback database at %s", fallbackPath)
		}
	} else {
		log.Printf("[App] Opened database at %s", dbPath)
	}

	a.index = indexer.NewProjectIndex()
	if db != nil {
		a.db = db
		a.tasks = tasks.NewTaskManager(db)
		a.runner = runner.NewRunner(db, runner.RunnerOptions{})

		// Initialize planner when a Gemini API Key is configured; leave nil otherwise so
		// deterministic verification runs without AI and AI features prompt for a key.
		apiKey, _ := db.GetSetting("llm_api_key")
		model, _ := db.GetSetting("llm_model")
		if strings.TrimSpace(apiKey) != "" {
			a.planner = llm.NewPlanner(llm.NewGeminiClient(apiKey, model), db)
		} else {
			a.planner = nil
		}

		// Auto-restore last active project if available
		lastProjID, err := db.GetSetting("last_active_project_id")
		if err == nil && lastProjID != "" {
			proj, _, err := db.GetProject(lastProjID)
			if err == nil && proj != nil {
				go func() {
					time.Sleep(300 * time.Millisecond)
					if _, openErr := a.OpenProject(proj.Name, proj.RootPath); openErr != nil {
						log.Printf("[App] Auto-restore project failed: %v", openErr)
					}
				}()
			}
		}
	}

	// Initialize updater and run non-blocking startup check if enabled
	a.ensureUpdater()
	go func() {
		time.Sleep(2500 * time.Millisecond)
		if a.db != nil {
			autoCheck, _ := a.db.GetSetting("auto_check_updates")
			if autoCheck == "false" {
				return
			}
		}
		info, err := a.CheckForUpdates()
		if err != nil {
			log.Printf("[Updater] Startup update check skipped: %v", err)
			return
		}
		if info != nil && info.Available {
			log.Printf("[Updater] Update available: v%s -> v%s", info.CurrentVersion, info.LatestVersion)
		}
	}()

	// Start OS-level global hotkey listener for Alt+V (Verification) and Alt+M (Miniboard)
	a.hotkeyListener = hotkey.Start(a.ctx, func() {
		log.Printf("[App] Global hotkey Alt+V triggered!")
		runtime.EventsEmit(a.ctx, "hotkey:triggered", map[string]string{
			"key": "Alt+V",
		})
		a.checkAutoOpenMiniboard()
		results, err := a.TriggerVerification()
		if err != nil {
			log.Printf("[App] Global hotkey verification error: %v", err)
		} else {
			log.Printf("[App] Global hotkey verification completed (%d results)", len(results))
		}
	}, func() {
		log.Printf("[App] Global hotkey Alt+M triggered!")
		runtime.EventsEmit(a.ctx, "hotkey:triggered", map[string]string{
			"key": "Alt+M",
		})
		_ = a.ToggleMiniboard()
	})
}

func (a *App) shutdown(ctx context.Context) {
	if a.hotkeyListener != nil {
		a.hotkeyListener.Stop()
	}
	if a.watcher != nil {
		_ = a.watcher.Close()
	}
	if a.db != nil {
		_ = a.db.Close()
	}
}

func (a *App) SelectFolder() (string, error) {
	options := runtime.OpenDialogOptions{
		Title: "Select a Directory",
	}
	return runtime.OpenDirectoryDialog(a.ctx, options)
}

func (a *App) OpenProject(name string, rootPath string) (*project.Project, error) {
	if a.db == nil {
		if a.dbInitErr != nil {
			return nil, a.dbInitErr
		}
		return nil, fmt.Errorf("database not initialized")
	}

	rootPath = filepath.Clean(strings.TrimSpace(rootPath))
	if rootPath == "" || rootPath == "." {
		return nil, fmt.Errorf("project folder path is required")
	}
	stat, err := os.Stat(rootPath)
	if err != nil {
		return nil, fmt.Errorf("cannot access project folder: %w", err)
	}
	if !stat.IsDir() {
		return nil, fmt.Errorf("selected path is not a folder: %s", rootPath)
	}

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
	allSymbols := a.index.GetAllSymbols()
	if len(allSymbols) > 0 {
		_ = a.db.SaveSymbols(a.activeProject.ID, allSymbols)
	}

	// Persist as last active project
	_ = a.db.SetSetting("last_active_project_id", a.activeProject.ID)

	// 4. Ensure existing tasks in this project have verification rules and sanitize any stuck "verifying" status
	allTasks, err := a.db.ListTasks(a.activeProject.ID)
	if err == nil {
		for _, t := range allTasks {
			if t.Status == storage.TaskStatusVerifying {
				inProg := storage.TaskStatusInProgress
				_, _ = a.tasks.UpdateTask(t.ID, tasks.UpdateTaskRequest{Status: &inProg})
				t.Status = inProg
			}
		}
		if len(projectInfo.Languages) > 0 {
			for _, t := range allTasks {
				rules, err := a.db.GetVerificationRules(t.ID)
				if err == nil && len(rules) == 0 {
					var contextFiles []string
					ctxs, _ := a.db.GetTaskContext(t.ID)
					for _, c := range ctxs {
						contextFiles = append(contextFiles, c.FilePath)
					}
					cmds := runner.InferTaskBuildCommands(a.activeProject.RootPath, projectInfo.Languages, t.Title, t.Description, contextFiles)
					for _, cmd := range cmds {
						rule := &storage.VerificationRule{
							ID:       uuid.New().String(),
							TaskID:   t.ID,
							RuleType: "command",
							Command:  cmd,
							Status:   storage.VerificationPending,
						}
						_ = a.db.SaveVerificationRule(rule)
					}
				}
			}
		}
	}

	// 5. Initialize Verifier & Watcher for this project
	a.verifier = verifier.NewVerifier(a.activeProject.RootPath, a.db, a.tasks, a.runner, a.planner)
	a.verifier.OnStatusChange = func(task *storage.Task, oldStatus, newStatus storage.TaskStatus) {
		if newStatus == storage.TaskStatusVerifying {
			a.checkAutoOpenMiniboard()
		}
		runtime.EventsEmit(a.ctx, "task:status_changed", map[string]any{
			"task": task, "oldStatus": oldStatus, "newStatus": newStatus,
		})
	}
	a.verifier.OnTaskVerified = func(result *verifier.TaskVerificationResult) {
		runtime.EventsEmit(a.ctx, "task:verified", result)

		// Desktop & In-App Notifications (Milestone 15)
		task, err := a.tasks.GetTask(result.TaskID)
		if err == nil && task != nil {
			notifyComplete, _ := a.db.GetSetting("notify_complete")
			notifyFailure, _ := a.db.GetSetting("notify_failure")
			notifySystem, _ := a.db.GetSetting("notify_system")

			shouldNotifyComplete := notifyComplete == "" || notifyComplete == "true"
			shouldNotifyFailure := notifyFailure == "" || notifyFailure == "true"
			shouldNotifySystem := notifySystem == "" || notifySystem == "true"

			if result.Completed && shouldNotifyComplete {
				runtime.EventsEmit(a.ctx, "task:notification", map[string]any{
					"title":   fmt.Sprintf("Task Completed: %s", task.Task.Title),
					"message": "All verification tests and criteria passed!",
					"status":  "completed",
					"taskId":  task.Task.ID,
				})
				if shouldNotifySystem {
					go func() {
						_ = notifier.Send(notifier.Notification{
							Title:   fmt.Sprintf("Task Completed: %s", task.Task.Title),
							Message: "All verification tests passed successfully!",
							Status:  notifier.StatusCompleted,
							TaskID:  task.Task.ID,
						})
					}()
				}
			} else if !result.Completed && shouldNotifyFailure {
				failMsg := "Build or test error encountered. Check diagnosis."
				if result.Error != "" {
					lines := strings.Split(strings.TrimSpace(result.Error), "\n")
					if len(lines) > 0 && strings.TrimSpace(lines[0]) != "" {
						failMsg = strings.TrimSpace(lines[0])
					}
				}
				runtime.EventsEmit(a.ctx, "task:notification", map[string]any{
					"title":   fmt.Sprintf("Task Needs Attention: %s", task.Task.Title),
					"message": failMsg,
					"status":  "failed",
					"taskId":  task.Task.ID,
				})
				if shouldNotifySystem {
					go func() {
						_ = notifier.Send(notifier.Notification{
							Title:   fmt.Sprintf("Task Needs Attention: %s", task.Task.Title),
							Message: failMsg,
							Status:  notifier.StatusFailed,
							TaskID:  task.Task.ID,
						})
					}()
				}
			}
		}
	}

	// Stop previous watcher if switching projects
	if a.watcher != nil {
		_ = a.watcher.Close()
	}

	w, err := watcher.NewWatcher(a.activeProject.RootPath, a.db, a.index, watcher.WatcherOptions{})
	if err != nil {
		log.Printf("[App] Failed to create watcher: %v", err)
	} else {
		w.SetProjectID(a.activeProject.ID)
		a.watcher = w
		a.verifier.AttachWatcher(w)
		w.OnChange = func(events []watcher.FileChangeEvent) {
			var paths []string
			for _, e := range events {
				if watcher.IsSourceOrConfigFile(e.Path) {
					paths = append(paths, e.Path)
				}
			}
			if len(paths) == 0 {
				return
			}
			log.Printf("[Watcher] Source file change detected: %v", paths)
			runtime.EventsEmit(a.ctx, "watcher:file_changed", map[string]any{
				"files": paths,
			})
			runtime.EventsEmit(a.ctx, "project:index_updated", map[string]any{
				"files":        paths,
				"projectId":    a.activeProject.ID,
				"totalFiles":   a.index.TotalFiles(),
				"totalSymbols": a.index.TotalSymbols(),
			})
		}
		if err := w.AddRecursive(a.activeProject.RootPath); err != nil {
			log.Printf("[Watcher] AddRecursive warning: %v", err)
		}
		go func() {
			if err := w.Start(a.ctx); err != nil && err != context.Canceled {
				log.Printf("[Watcher] Start exited: %v", err)
			}
		}()
		log.Printf("[Watcher] Successfully started watching %s", a.activeProject.RootPath)
	}

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "project:opened", a.activeProject)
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
	if a.db == nil {
		return []project.Project{}, nil
	}
	return a.db.ListProjects()
}

func (a *App) CreateTask(title, description, verificationCommand string) (*storage.Task, error) {
	if a.db == nil || a.tasks == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	if a.activeProject == nil {
		return nil, fmt.Errorf("no active project open")
	}
	req := tasks.CreateTaskRequest{
		ProjectID:   a.activeProject.ID,
		Title:       title,
		Description: description,
	}
	task, err := a.tasks.CreateTask(req)
	if err != nil {
		return nil, err
	}

	// 1. Automatically explore relevant context and symbols in codebase
	exp := explorer.NewExplorer(a.db, a.index)
	_, _ = exp.ExploreTask(a.activeProject.RootPath, task, 5)

	// 2. Add verification rules: custom rule if provided and valid, otherwise project default check command
	trimmedCmd := strings.TrimSpace(verificationCommand)
	if trimmedCmd != "" && a.activeProject != nil {
		parts, err := runner.SplitCommand(trimmedCmd)
		if err == nil && len(parts) >= 2 {
			first := strings.ToLower(parts[0])
			if (first == "python" || first == "python3" || first == "node") && !strings.HasPrefix(parts[1], "-") {
				targetFile := filepath.Join(a.activeProject.RootPath, parts[1])
				if _, statErr := os.Stat(targetFile); os.IsNotExist(statErr) {
					// Referenced script does not exist; discard to prevent Errno 2 and fall back to default
					trimmedCmd = ""
				}
			}
		}
	}

	if trimmedCmd != "" {
		rule := &storage.VerificationRule{
			ID:       uuid.New().String(),
			TaskID:   task.ID,
			RuleType: "command",
			Command:  trimmedCmd,
			Status:   storage.VerificationPending,
		}
		_ = a.db.SaveVerificationRule(rule)
	} else {
		_, projectInfo, _ := a.db.GetProject(a.activeProject.ID)
		if projectInfo != nil && len(projectInfo.Languages) > 0 {
			cmds := runner.InferTaskBuildCommands(a.activeProject.RootPath, projectInfo.Languages, task.Title, task.Description, nil)
			for _, cmd := range cmds {
				rule := &storage.VerificationRule{
					ID:       uuid.New().String(),
					TaskID:   task.ID,
					RuleType: "command",
					Command:  cmd,
					Status:   storage.VerificationPending,
				}
				_ = a.db.SaveVerificationRule(rule)
			}
		}
	}

	return task, nil
}

func (a *App) ListTasks() ([]*storage.Task, error) {
	if a.activeProject == nil || a.tasks == nil {
		return []*storage.Task{}, nil
	}
	return a.tasks.ListTasks(a.activeProject.ID, tasks.TaskFilter{})
}

func (a *App) ListAllTasks() ([]*storage.Task, error) {
	if a.db == nil {
		return []*storage.Task{}, nil
	}
	projects, err := a.db.ListProjects()
	if err != nil {
		return nil, err
	}
	var all []*storage.Task
	for _, p := range projects {
		taskList, err := a.tasks.ListTasks(p.ID, tasks.TaskFilter{})
		if err == nil {
			all = append(all, taskList...)
		}
	}
	return all, nil
}

func (a *App) GetTask(taskID string) (*tasks.TaskDetail, error) {
	if a.tasks == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	return a.tasks.GetTask(taskID)
}

func (a *App) VerifyTask(taskID string) (*verifier.TaskVerificationResult, error) {
	if a.verifier == nil {
		return nil, fmt.Errorf("verifier not initialized: open a project first")
	}
	return a.verifier.VerifyTask(a.ctx, taskID, nil)
}

// ExplainTaskFailure manually triggers AI failure diagnosis on-demand for a failed task.
func (a *App) ExplainTaskFailure(taskID string) (*llm.FailureExplanationResponse, error) {
	if a.verifier == nil {
		return nil, fmt.Errorf("verifier not initialized: open a project first")
	}
	if a.planner == nil {
		return nil, fmt.Errorf("Gemini API key is not configured. Open Settings and add your Gemini API key.")
	}
	return a.verifier.ExplainTaskFailure(a.ctx, taskID)
}

// GenerateTaskPlan uses AI to explore codebase context and suggest checklist items + verification rules.
func (a *App) GenerateTaskPlan(taskID string) (*llm.PlanResponse, error) {
	if a.activeProject == nil {
		return nil, fmt.Errorf("no active project open: open a project first")
	}
	if a.planner == nil {
		return nil, fmt.Errorf("Gemini API key is not configured. Open Settings and add your Gemini API key.")
	}
	taskDetail, err := a.tasks.GetTask(taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	exp := explorer.NewExplorer(a.db, a.index)
	return a.planner.CreatePlan(a.ctx, &taskDetail.Task, exp)
}

// GenerateDailyTasks decomposes a high-level developer goal into actionable tasks based on codebase context (Milestone 16).
func (a *App) GenerateDailyTasks(goal string) (*llm.DailyTaskPromptResponse, error) {
	if a.activeProject == nil {
		return nil, fmt.Errorf("no active project open: open a project first")
	}
	if a.planner == nil {
		return nil, fmt.Errorf("Gemini API key is not configured. Open Settings and add your Gemini API key.")
	}
	return a.planner.GenerateDailyTasks(a.ctx, a.activeProject.ID, goal)
}

// TriggerVerification manually verifies all non-completed tasks in the active project (Alt+V / Ctrl+Shift+V).
func (a *App) TriggerVerification() ([]*verifier.TaskVerificationResult, error) {
	if a.verifier == nil || a.activeProject == nil {
		return nil, fmt.Errorf("no active project open: open a project first")
	}
	allTasks, err := a.tasks.ListTasks(a.activeProject.ID, tasks.TaskFilter{})
	if err != nil {
		return nil, err
	}
	var activeTasks []*storage.Task
	for _, t := range allTasks {
		if t.Status != storage.TaskStatusCompleted {
			activeTasks = append(activeTasks, t)
		}
	}
	if len(activeTasks) == 0 {
		return []*verifier.TaskVerificationResult{}, nil
	}
	return a.verifier.VerifyAffectedTasks(a.ctx, activeTasks, nil)
}

// GetSettings retrieves all persisted configuration keys.
func (a *App) GetSettings() (map[string]string, error) {
	if a.db == nil {
		return map[string]string{}, nil
	}
	return a.db.GetAllSettings()
}

// SaveSetting stores a configuration key and reloads services if necessary.
func (a *App) SaveSetting(key, value string) error {
	if a.db == nil {
		return fmt.Errorf("database not initialized")
	}
	if err := a.db.SetSetting(key, value); err != nil {
		return err
	}
	if key == "llm_api_key" || key == "llm_model" {
		apiKey, _ := a.db.GetSetting("llm_api_key")
		model, _ := a.db.GetSetting("llm_model")
		if strings.TrimSpace(apiKey) != "" {
			a.planner = llm.NewPlanner(llm.NewGeminiClient(apiKey, model), a.db)
		} else {
			a.planner = nil
		}
		if a.verifier != nil {
			a.verifier.SetPlanner(a.planner)
		}
	}
	return nil
}

// GetProjectIndexStats returns stats about the current in-memory & database index.
func (a *App) GetProjectIndexStats() (map[string]any, error) {
	if a.index == nil || a.activeProject == nil {
		return map[string]any{
			"totalFiles":   0,
			"totalSymbols": 0,
			"projectId":    "",
		}, nil
	}
	return map[string]any{
		"totalFiles":   a.index.TotalFiles(),
		"totalSymbols": a.index.TotalSymbols(),
		"projectId":    a.activeProject.ID,
	}, nil
}

func (a *App) checkAutoOpenMiniboard() {
	if a.db != nil {
		if val, _ := a.db.GetSetting("miniboard_on_verify"); val == "true" {
			_ = a.SetMiniboardMode(true)
		}
	}
}

// IsMiniboardMode returns whether the window is currently in compact Miniboard mode.
func (a *App) IsMiniboardMode() bool {
	a.windowMu.Lock()
	defer a.windowMu.Unlock()
	return a.isMiniboard
}

// ToggleMiniboard switches between full Devboard window and compact Miniboard.
func (a *App) ToggleMiniboard() error {
	return a.SetMiniboardMode(!a.IsMiniboardMode())
}

// SetMiniboardMode sets the window to compact floating Miniboard (always-on-top) or restores the full window.
func (a *App) SetMiniboardMode(enable bool) error {
	a.windowMu.Lock()
	defer a.windowMu.Unlock()

	if a.isMiniboard == enable {
		return nil
	}

	if enable {
		// 1. Save current window bounds before shrinking
		w, h := runtime.WindowGetSize(a.ctx)
		x, y := runtime.WindowGetPosition(a.ctx)
		if w >= 400 && h >= 400 {
			a.savedGeometry = WindowGeometry{Width: w, Height: h, X: x, Y: y}
		} else if a.savedGeometry.Width == 0 {
			a.savedGeometry = WindowGeometry{Width: 1024, Height: 768, X: 100, Y: 100}
		}

		miniW := 360
		miniH := 580
		posX := 100
		posY := 100

		screens, err := runtime.ScreenGetAll(a.ctx)
		if err == nil && len(screens) > 0 {
			var targetScreen runtime.Screen
			for _, s := range screens {
				if s.IsCurrent {
					targetScreen = s
					break
				}
			}
			if targetScreen.Size.Width == 0 {
				for _, s := range screens {
					if s.IsPrimary {
						targetScreen = s
						break
					}
				}
			}
			if targetScreen.Size.Width == 0 {
				targetScreen = screens[0]
			}

			if targetScreen.Size.Width > 0 {
				posX = targetScreen.Size.Width - miniW - 24
				posY = targetScreen.Size.Height - miniH - 52
				if posX < 0 {
					posX = 0
				}
				if posY < 0 {
					posY = 0
				}
			}
		}

		runtime.WindowSetSize(a.ctx, miniW, miniH)
		runtime.WindowSetPosition(a.ctx, posX, posY)
		runtime.WindowSetAlwaysOnTop(a.ctx, true)
		runtime.WindowShow(a.ctx)
		runtime.WindowUnminimise(a.ctx)
		a.isMiniboard = true
	} else {
		runtime.WindowSetAlwaysOnTop(a.ctx, false)
		restoreW := a.savedGeometry.Width
		restoreH := a.savedGeometry.Height
		if restoreW < 600 {
			restoreW = 1024
		}
		if restoreH < 500 {
			restoreH = 768
		}
		runtime.WindowSetSize(a.ctx, restoreW, restoreH)
		if a.savedGeometry.X >= 0 && a.savedGeometry.Y >= 0 {
			runtime.WindowSetPosition(a.ctx, a.savedGeometry.X, a.savedGeometry.Y)
		}
		runtime.WindowShow(a.ctx)
		runtime.WindowUnminimise(a.ctx)
		a.isMiniboard = false
	}

	runtime.EventsEmit(a.ctx, "miniboard:mode_changed", a.isMiniboard)
	return nil
}

// GetAppVersion returns the semantic version of this Devboard build.
func (a *App) GetAppVersion() string {
	return updater.NormalizeVersion(updater.CurrentVersion)
}

// GetPendingUpdate returns the cached update info if a newer release was already detected.
func (a *App) GetPendingUpdate() *updater.UpdateInfo {
	a.updateMu.Lock()
	defer a.updateMu.Unlock()
	if a.pendingUpdate != nil && a.pendingUpdate.Available {
		copyInfo := *a.pendingUpdate
		return &copyInfo
	}
	return nil
}

func (a *App) ensureUpdater() {
	if a.updater == nil {
		a.updater = updater.NewUpdater()
	}
	a.updater.OnProgress = func(p updater.UpdateProgress) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "update:progress", p)
		}
	}
}

// CheckForUpdates queries GitHub Releases for a newer version and notifies the UI if found.
func (a *App) CheckForUpdates() (*updater.UpdateInfo, error) {
	a.ensureUpdater()

	a.ensureUpdater()
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	checkCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	info, err := a.updater.CheckForUpdate(checkCtx)
	if err != nil {
		return nil, err
	}

	a.updateMu.Lock()
	if info.Available {
		a.pendingUpdate = info
	} else {
		a.pendingUpdate = nil
	}
	a.updateMu.Unlock()

	if info.Available && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "update:available", info)
	}

	return info, nil
}

// InstallUpdate downloads and applies the latest detected release, then exits the app if a restart is needed.
func (a *App) InstallUpdate() error {
	a.updateMu.Lock()
	if a.isUpdating {
		a.updateMu.Unlock()
		return fmt.Errorf("an update is already in progress")
	}
	info := a.pendingUpdate
	a.isUpdating = true
	a.updateMu.Unlock()

	defer func() {
		a.updateMu.Lock()
		a.isUpdating = false
		a.updateMu.Unlock()
	}()

	if info == nil || !info.Available {
		checked, err := a.CheckForUpdates()
		if err != nil {
			return fmt.Errorf("failed to check for updates: %w", err)
		}
		if !checked.Available {
			return fmt.Errorf("Devboard is already up to date (v%s)", checked.CurrentVersion)
		}
		info = checked
	}

	a.ensureUpdater()
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	shouldQuit, err := a.updater.DownloadAndApply(ctx, info)
	if err != nil {
		return err
	}

	if shouldQuit && a.ctx != nil {
		go func() {
			time.Sleep(900 * time.Millisecond)
			runtime.Quit(a.ctx)
		}()
	}

	return nil
}
