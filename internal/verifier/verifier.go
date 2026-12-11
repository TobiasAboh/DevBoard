package verifier

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"toodle/internal/llm"
	"toodle/internal/runner"
	"toodle/internal/storage"
	"toodle/internal/tasks"
	"toodle/internal/watcher"

	"github.com/google/uuid"
)

type Verifier struct {
	projectRoot    string
	db             *storage.DB
	tasks          *tasks.TaskManager
	runner         *runner.Runner
	planner        *llm.Planner
	options        VerifierOptions
	mu             sync.Mutex
	verifying      map[string]bool
	lastVerified   map[string]time.Time
	OnStatusChange func(task *storage.Task, oldStatus, newStatus storage.TaskStatus)
	OnTaskVerified func(result *TaskVerificationResult)
}

func NewVerifier(projectRoot string, db *storage.DB, tm *tasks.TaskManager, r *runner.Runner, p *llm.Planner, opts ...VerifierOptions) *Verifier {
	options := VerifierOptions{
		AutoTransition:         true,
		RequireRulesToComplete: true,
		AutoExplainFailure:     false,
	}
	if len(opts) > 0 {
		options = opts[0]
	}
	return &Verifier{
		projectRoot:  projectRoot,
		db:           db,
		tasks:        tm,
		runner:       r,
		planner:      p,
		options:      options,
		verifying:    make(map[string]bool),
		lastVerified: make(map[string]time.Time),
	}
}

func (v *Verifier) runBuildCheck(ctx context.Context, projectID string, taskDetail *tasks.TaskDetail, changedFiles []string) (*runner.ExecutionResult, error) {
	if v.db == nil || len(v.projectRoot) == 0 {
		return nil, nil
	}

	_, projectInfo, err := v.db.GetProject(projectID)
	if err != nil || projectInfo == nil || len(projectInfo.Languages) == 0 {
		return nil, nil
	}

	var candidatePaths []string
	candidatePaths = append(candidatePaths, changedFiles...)
	var taskHints []string
	if taskDetail != nil {
		for _, c := range taskDetail.Context {
			candidatePaths = append(candidatePaths, c.FilePath)
		}
		taskHints = append(taskHints, taskDetail.Task.Title, taskDetail.Task.Description)
		taskHints = append(taskHints, runner.ExtractFilePathsFromText(taskDetail.Task.Description)...)
		taskHints = append(taskHints, runner.ExtractFilePathsFromText(taskDetail.Task.Title)...)
	}

	// Filter languages if task is clearly associated with a specific language
	languagesToCheck := projectInfo.Languages
	if taskDetail != nil {
		combined := strings.ToLower(taskDetail.Task.Title + " " + taskDetail.Task.Description)
		for _, cp := range candidatePaths {
			combined += " " + strings.ToLower(cp)
		}
		isGo := strings.Contains(combined, ".go") || strings.Contains(combined, "golang") || strings.Contains(combined, "apps/api")
		isRust := strings.Contains(combined, ".rs") || strings.Contains(combined, "cargo")
		isPython := strings.Contains(combined, ".py") || strings.Contains(combined, "python")
		isNode := strings.Contains(combined, ".ts") || strings.Contains(combined, ".tsx") || strings.Contains(combined, ".js") || strings.Contains(combined, "react") || strings.Contains(combined, "next") || strings.Contains(combined, "apps/web")

		if isGo && !isRust && !isPython && !isNode {
			languagesToCheck = []string{"go"}
		} else if isRust && !isGo && !isPython && !isNode {
			languagesToCheck = []string{"rust"}
		} else if isPython && !isGo && !isRust && !isNode {
			languagesToCheck = []string{"python"}
		}
	}

	for _, lang := range languagesToCheck {
		switch strings.ToLower(lang) {
		case "python":
			workDir := runner.ResolveWorkDirForCommand(v.projectRoot, "python", candidatePaths, taskHints...)
			checkCmd := `python -m compileall -q -x "(\.git|\.venv|venv|node_modules)" .`
			res, err := runner.ExecuteCommand(ctx, workDir, checkCmd, runner.RunnerOptions{Timeout: 15 * time.Second})
			if err != nil || (res != nil && !res.Success) {
				return res, err
			}
		case "go":
			goModAtRoot := false
			if _, statErr := os.Stat(filepath.Join(v.projectRoot, "go.mod")); statErr == nil {
				goModAtRoot = true
			}
			goWorkAtRoot := false
			if _, statErr := os.Stat(filepath.Join(v.projectRoot, "go.work")); statErr == nil {
				goWorkAtRoot = true
			}

			subModules := runner.FindModuleRoots(v.projectRoot, "go.mod")
			if !goModAtRoot && !goWorkAtRoot && len(subModules) == 0 {
				continue
			}

			workDir := runner.ResolveWorkDirForCommand(v.projectRoot, "go build ./...", candidatePaths, taskHints...)
			if _, statErr := os.Stat(filepath.Join(workDir, "go.mod")); statErr == nil || workDir == v.projectRoot {
				res, err := runner.ExecuteCommand(ctx, workDir, "go build ./...", runner.RunnerOptions{Timeout: 20 * time.Second})
				if err != nil || (res != nil && !res.Success) {
					return res, err
				}
			} else if len(subModules) > 0 {
				for _, sm := range subModules {
					res, err := runner.ExecuteCommand(ctx, sm, "go build ./...", runner.RunnerOptions{Timeout: 20 * time.Second})
					if err != nil || (res != nil && !res.Success) {
						return res, err
					}
				}
			}
		case "rust":
			cargoAtRoot := false
			if _, statErr := os.Stat(filepath.Join(v.projectRoot, "Cargo.toml")); statErr == nil {
				cargoAtRoot = true
			}
			subCargo := runner.FindModuleRoots(v.projectRoot, "Cargo.toml")
			if !cargoAtRoot && len(subCargo) == 0 {
				continue
			}

			workDir := runner.ResolveWorkDirForCommand(v.projectRoot, "cargo check", candidatePaths, taskHints...)
			res, err := runner.ExecuteCommand(ctx, workDir, "cargo check", runner.RunnerOptions{Timeout: 20 * time.Second})
			if err != nil || (res != nil && !res.Success) {
				return res, err
			}
		}
	}

	return nil, nil
}

func (v *Verifier) VerifyTask(ctx context.Context, taskID string, changedFiles []string) (*TaskVerificationResult, error) {
	v.mu.Lock()
	if v.verifying[taskID] {
		v.mu.Unlock()
		log.Printf("[Verifier] Task %s is already verifying; skipping duplicate trigger", taskID)
		return &TaskVerificationResult{TaskID: taskID}, nil
	}
	if last, ok := v.lastVerified[taskID]; ok && time.Since(last) < 2*time.Second {
		v.mu.Unlock()
		log.Printf("[Verifier] Task %s was verified %v ago; throttling to prevent loops", taskID, time.Since(last))
		return &TaskVerificationResult{TaskID: taskID}, nil
	}
	v.verifying[taskID] = true
	v.lastVerified[taskID] = time.Now()
	v.mu.Unlock()

	var finalStatus storage.TaskStatus = storage.TaskStatusInProgress
	defer func() {
		v.mu.Lock()
		delete(v.verifying, taskID)
		v.mu.Unlock()

		// Safety check: ensure task is never stuck in verifying in SQLite on unexpected error/abort
		t, getErr := v.tasks.GetTask(taskID)
		if getErr == nil && t != nil && t.Task.Status == storage.TaskStatusVerifying {
			updated, updateErr := v.tasks.UpdateTask(taskID, tasks.UpdateTaskRequest{Status: &finalStatus})
			if updateErr == nil && v.OnStatusChange != nil {
				v.OnStatusChange(updated, storage.TaskStatusVerifying, finalStatus)
			}
		}
	}()

	taskDetail, err := v.tasks.GetTask(taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// Auto-detect changed files if not provided (e.g. from manual verify trigger)
	if len(changedFiles) == 0 && len(v.projectRoot) > 0 {
		changedFiles = v.detectChangedFiles(ctx)
	}

	// 1. If already completed, nothing to verify
	if taskDetail.Task.Status == storage.TaskStatusCompleted {
		res := &TaskVerificationResult{TaskID: taskID, Completed: true}
		if v.OnTaskVerified != nil {
			v.OnTaskVerified(res)
		}
		return res, nil
	}

	// 2. Transition status to Verifying (handling Todo / Failed -> InProgress -> Verifying)
	currentStatus := taskDetail.Task.Status
	if currentStatus == storage.TaskStatusTodo || currentStatus == storage.TaskStatusFailed {
		inProg := storage.TaskStatusInProgress
		updated, err := v.tasks.UpdateTask(taskID, tasks.UpdateTaskRequest{Status: &inProg})
		if err != nil {
			return nil, fmt.Errorf("failed to transition to in_progress: %w", err)
		}
		if v.OnStatusChange != nil {
			v.OnStatusChange(updated, currentStatus, inProg)
		}
		currentStatus = inProg
	}

	if currentStatus == storage.TaskStatusInProgress {
		verifying := storage.TaskStatusVerifying
		updated, err := v.tasks.UpdateTask(taskID, tasks.UpdateTaskRequest{Status: &verifying})
		if err != nil {
			return nil, fmt.Errorf("failed to transition to verifying: %w", err)
		}
		if v.OnStatusChange != nil {
			v.OnStatusChange(updated, currentStatus, verifying)
		}
	}

	// 3. Check rule requirement (auto-infer from project default build commands if none)
	if len(taskDetail.VerificationRules) == 0 && v.db != nil {
		_, projectInfo, _ := v.db.GetProject(taskDetail.Task.ProjectID)
		if projectInfo != nil && len(projectInfo.Languages) > 0 {
			var contextFiles []string
			for _, c := range taskDetail.Context {
				contextFiles = append(contextFiles, c.FilePath)
			}
			cmds := runner.InferTaskBuildCommands(v.projectRoot, projectInfo.Languages, taskDetail.Task.Title, taskDetail.Task.Description, contextFiles)
			for _, cmd := range cmds {
				rule := &storage.VerificationRule{
					ID:       uuid.New().String(),
					TaskID:   taskID,
					RuleType: "command",
					Command:  cmd,
					Status:   storage.VerificationPending,
				}
				_ = v.db.SaveVerificationRule(rule)
				taskDetail.VerificationRules = append(taskDetail.VerificationRules, rule)
			}
		}
	}

	if len(taskDetail.VerificationRules) == 0 && v.options.RequireRulesToComplete {
		inProg := storage.TaskStatusInProgress
		updated, _ := v.tasks.UpdateTask(taskID, tasks.UpdateTaskRequest{Status: &inProg})
		if v.OnStatusChange != nil {
			v.OnStatusChange(updated, storage.TaskStatusVerifying, inProg)
		}
		return &TaskVerificationResult{
			TaskID:    taskID,
			Completed: false,
			Error:     "no verification rules defined for task",
		}, nil
	}

	// 4. Deterministic build/syntax pre-check (runs before rules and AI evaluation to save tokens)
	buildCheck, _ := v.runBuildCheck(ctx, taskDetail.Task.ProjectID, taskDetail, changedFiles)
	if buildCheck != nil && !buildCheck.Success {
		errText := strings.TrimSpace(buildCheck.Stdout + "\n" + buildCheck.Stderr)
		if errText == "" {
			errText = buildCheck.Error
		}
		result := &TaskVerificationResult{
			TaskID:      taskID,
			Completed:   false,
			RuleResults: []*runner.ExecutionResult{buildCheck},
			Error:       errText,
		}
		if v.options.AutoExplainFailure && v.planner != nil {
			explanation, _ := v.planner.ExplainFailure(ctx, &taskDetail.Task, buildCheck, changedFiles)
			if explanation != nil {
				result.FailureExplanation = explanation
			}
		}

		finalStatus = storage.TaskStatusInProgress
		updated, _ := v.tasks.UpdateTask(taskID, tasks.UpdateTaskRequest{Status: &finalStatus})
		if v.OnStatusChange != nil {
			v.OnStatusChange(updated, storage.TaskStatusVerifying, finalStatus)
		}
		if v.OnTaskVerified != nil {
			v.OnTaskVerified(result)
		}
		return result, nil
	}

	// 5. Run verification rules using runner
	ruleResults, allPassed, err := v.runner.RunTaskRules(ctx, v.projectRoot, taskID)
	if err != nil {
		return &TaskVerificationResult{
			TaskID:      taskID,
			Completed:   false,
			RuleResults: ruleResults,
			Error:       err.Error(),
		}, err
	}

	result := &TaskVerificationResult{
		TaskID:      taskID,
		RuleResults: ruleResults,
	}

	// 6. Optional LLM Evaluation or Failure Handling
	if allPassed && v.planner != nil {
		diff := v.extractDiffOrContent(ctx, taskDetail, changedFiles)
		evalFiles := make([]string, 0, len(changedFiles)+len(taskDetail.Context)+4)
		evalFiles = append(evalFiles, changedFiles...)
		seenEvalFiles := make(map[string]bool)
		for _, f := range evalFiles {
			seenEvalFiles[filepath.Clean(f)] = true
		}
		for _, c := range taskDetail.Context {
			clean := filepath.Clean(c.FilePath)
			if !seenEvalFiles[clean] {
				evalFiles = append(evalFiles, c.FilePath)
				seenEvalFiles[clean] = true
			}
		}
		for _, p := range runner.ExtractFilePathsFromText(taskDetail.Task.Description + " " + taskDetail.Task.Title) {
			clean := filepath.Clean(p)
			if !seenEvalFiles[clean] {
				evalFiles = append(evalFiles, p)
				seenEvalFiles[clean] = true
			}
		}

		eval, err := v.planner.EvaluateTask(ctx, &taskDetail.Task, nil, diff, evalFiles)
		if err != nil {
			result.Error = fmt.Sprintf("llm evaluation error: %v", err)
			allPassed = false
		} else if eval != nil {
			result.LLMFeedback = eval.Reasoning
			result.MissingItems = eval.MissingItems
			if !eval.Satisfied {
				allPassed = false
			}
		}
	} else if !allPassed {
		// Find the first failing rule execution to extract error message
		var firstFailed *runner.ExecutionResult
		for _, res := range ruleResults {
			if res != nil && !res.Success {
				firstFailed = res
				break
			}
		}
		if firstFailed != nil {
			errText := strings.TrimSpace(firstFailed.Stderr)
			if errText == "" {
				errText = strings.TrimSpace(firstFailed.Stdout)
			}
			if errText == "" {
				errText = firstFailed.Error
			}
			result.Error = errText

			if v.options.AutoExplainFailure && v.planner != nil {
				explanation, err := v.planner.ExplainFailure(ctx, &taskDetail.Task, firstFailed, changedFiles)
				if err == nil && explanation != nil {
					result.FailureExplanation = explanation
				}
			}
		}
	}

	// 7. Transition final task status
	result.Completed = allPassed
	if allPassed && v.options.AutoTransition {
		finalStatus = storage.TaskStatusCompleted
	} else {
		finalStatus = storage.TaskStatusInProgress
	}

	updated, err := v.tasks.UpdateTask(taskID, tasks.UpdateTaskRequest{Status: &finalStatus})
	if err != nil {
		return nil, fmt.Errorf("failed to update final task status: %w", err)
	}
	if v.OnStatusChange != nil {
		v.OnStatusChange(updated, storage.TaskStatusVerifying, finalStatus)
	}

	if v.OnTaskVerified != nil {
		v.OnTaskVerified(result)
	}

	return result, nil
}

func (v *Verifier) ExplainTaskFailure(ctx context.Context, taskID string) (*llm.FailureExplanationResponse, error) {
	if v.planner == nil {
		return nil, fmt.Errorf("AI planner not configured. Please set your Gemini API key in Settings.")
	}
	taskDetail, err := v.tasks.GetTask(taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	var failedExec *runner.ExecutionResult
	// Check build check first
	buildCheck, _ := v.runBuildCheck(ctx, taskDetail.Task.ProjectID, taskDetail, nil)
	if buildCheck != nil && !buildCheck.Success {
		failedExec = buildCheck
	} else {
		// Check task rules
		ruleResults, _, _ := v.runner.RunTaskRules(ctx, v.projectRoot, taskID)
		for _, res := range ruleResults {
			if res != nil && !res.Success {
				failedExec = res
				break
			}
		}
	}

	if failedExec == nil {
		return nil, fmt.Errorf("no build error or test failure found for this task")
	}

	changedFiles := v.detectChangedFiles(ctx)
	return v.planner.ExplainFailure(ctx, &taskDetail.Task, failedExec, changedFiles)
}

func (v *Verifier) SetPlanner(p *llm.Planner) {
	v.planner = p
}

func (v *Verifier) detectChangedFiles(ctx context.Context) []string {
	var files []string
	if len(v.projectRoot) == 0 {
		return files
	}

	gitCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	// 1. Try git diff --name-only HEAD
	cmdHead := exec.CommandContext(gitCtx, "git", "--no-pager", "diff", "--name-only", "HEAD")
	runner.SetSysProcAttr(cmdHead)
	cmdHead.Dir = v.projectRoot
	if out, err := cmdHead.Output(); err == nil && len(strings.TrimSpace(string(out))) > 0 {
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && watcher.IsSourceOrConfigFile(line) {
				files = append(files, line)
			}
		}
	}

	// 2. Try unstaged git diff --name-only
	if len(files) == 0 {
		cmdUnstaged := exec.CommandContext(gitCtx, "git", "--no-pager", "diff", "--name-only")
		runner.SetSysProcAttr(cmdUnstaged)
		cmdUnstaged.Dir = v.projectRoot
		if out, err := cmdUnstaged.Output(); err == nil && len(strings.TrimSpace(string(out))) > 0 {
			for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				line = strings.TrimSpace(line)
				if line != "" && watcher.IsSourceOrConfigFile(line) {
					files = append(files, line)
				}
			}
		}
	}

	// 3. Untracked files via git status --porcelain -uall (ensure directories are expanded into individual files)
	cmdStatus := exec.CommandContext(gitCtx, "git", "status", "--porcelain", "-uall")
	runner.SetSysProcAttr(cmdStatus)
	cmdStatus.Dir = v.projectRoot
	if out, err := cmdStatus.Output(); err == nil && len(strings.TrimSpace(string(out))) > 0 {
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			line = strings.TrimSpace(line)
			if len(line) > 3 {
				f := strings.TrimSpace(line[3:])
				if watcher.IsSourceOrConfigFile(f) {
					found := false
					for _, existing := range files {
						if existing == f {
							found = true
							break
						}
					}
					if !found {
						files = append(files, f)
					}
				}
			}
		}
	}

	return files
}

func (v *Verifier) extractDiffOrContent(ctx context.Context, taskDetail *tasks.TaskDetail, changedFiles []string) string {
	if len(v.projectRoot) == 0 {
		return ""
	}

	diffCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	var diffText string
	// 1. Try git diff HEAD
	cmd := exec.CommandContext(diffCtx, "git", "--no-pager", "diff", "HEAD")
	runner.SetSysProcAttr(cmd)
	cmd.Dir = v.projectRoot
	if out, err := cmd.Output(); err == nil && len(strings.TrimSpace(string(out))) > 0 {
		diffText = string(out)
	} else {
		// 2. Try unstaged git diff
		cmdUnstaged := exec.CommandContext(diffCtx, "git", "--no-pager", "diff")
		runner.SetSysProcAttr(cmdUnstaged)
		cmdUnstaged.Dir = v.projectRoot
		if out, err := cmdUnstaged.Output(); err == nil && len(strings.TrimSpace(string(out))) > 0 {
			diffText = string(out)
		}
	}

	var sb strings.Builder
	if len(diffText) > 0 {
		sb.WriteString("--- Git Diff ---\n")
		sb.WriteString(diffText)
		sb.WriteString("\n\n")
	}

	// Collect all candidate files to inspect:
	// a) changedFiles
	// b) task context files
	// c) files referenced in task title / description
	filesToRead := make(map[string]bool)
	for _, f := range changedFiles {
		filesToRead[filepath.Clean(f)] = true
	}
	if taskDetail != nil {
		for _, c := range taskDetail.Context {
			filesToRead[filepath.Clean(c.FilePath)] = true
		}
		for _, f := range runner.ExtractFilePathsFromText(taskDetail.Task.Description) {
			filesToRead[filepath.Clean(f)] = true
		}
		for _, f := range runner.ExtractFilePathsFromText(taskDetail.Task.Title) {
			filesToRead[filepath.Clean(f)] = true
		}
	}

	var fileContentsWritten bool
	for relPath := range filesToRead {
		fullPath := filepath.Join(v.projectRoot, relPath)
		data, err := os.ReadFile(fullPath)
		displayPath := relPath

		// Fallback: search submodules if not found directly
		if err != nil {
			normTarget := filepath.ToSlash(relPath)
			_ = filepath.Walk(v.projectRoot, func(p string, fi os.FileInfo, wErr error) error {
				if wErr != nil || fi.IsDir() {
					return nil
				}
				slashP := filepath.ToSlash(p)
				if strings.HasSuffix(slashP, normTarget) {
					if d, rErr := os.ReadFile(p); rErr == nil {
						data = d
						err = nil
						if r, rErr2 := filepath.Rel(v.projectRoot, p); rErr2 == nil {
							displayPath = r
						}
						return filepath.SkipAll
					}
				}
				return nil
			})
		}

		if err == nil && len(data) > 0 {
			fileContentsWritten = true
			sb.WriteString(fmt.Sprintf("--- Current File: %s ---\n", filepath.ToSlash(displayPath)))
			if len(data) > 16000 {
				sb.WriteString(string(data[:16000]) + "\n...[truncated]\n\n")
			} else {
				sb.Write(data)
				sb.WriteString("\n\n")
			}
		}
	}

	// 4. Fallback if no specific changed files were read: read key source files in root
	if !fileContentsWritten {
		entries, err := os.ReadDir(v.projectRoot)
		if err == nil {
			for _, entry := range entries {
				if !entry.IsDir() && watcher.IsSourceOrConfigFile(entry.Name()) {
					fullPath := filepath.Join(v.projectRoot, entry.Name())
					data, readErr := os.ReadFile(fullPath)
					if readErr == nil {
						sb.WriteString(fmt.Sprintf("--- Current File: %s ---\n", entry.Name()))
						if len(data) > 16000 {
							sb.WriteString(string(data[:16000]) + "\n...[truncated]\n\n")
						} else {
							sb.Write(data)
							sb.WriteString("\n\n")
						}
					}
				}
			}
		}
	}

	return sb.String()
}

func (v *Verifier) VerifyAffectedTasks(ctx context.Context, affectedTasks []*storage.Task, changedFiles []string) ([]*TaskVerificationResult, error) {
	var result []*TaskVerificationResult
	for _, t := range affectedTasks {
		vr, err := v.VerifyTask(ctx, t.ID, changedFiles)
		if err != nil && vr == nil {
			result = append(result, &TaskVerificationResult{TaskID: t.ID, Error: err.Error()})
		} else {
			result = append(result, vr)
		}
	}

	return result, nil
}

func (v *Verifier) AttachWatcher(w *watcher.Watcher) {
	if w == nil {
		return
	}
	w.OnTasksAffected = func(tasks []*storage.Task, changedFiles []string) {
		if v.db != nil {
			mode, err := v.db.GetSetting("verification_trigger_mode")
			if err == nil && mode == "manual" {
				log.Printf("[Verifier] Auto-verification on file save is disabled (manual mode active). Project index updated in background.")
				return
			}
		}
		log.Printf("[Verifier] Auto-verifying %d affected task(s) on files: %v", len(tasks), changedFiles)
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		_, _ = v.VerifyAffectedTasks(ctx, tasks, changedFiles)
	}
}
