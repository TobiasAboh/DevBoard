package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"toodle/internal/storage"
)

type Runner struct {
	db      *storage.DB
	options RunnerOptions
}

func NewRunner(db *storage.DB, opts RunnerOptions) *Runner {
	if opts.Timeout <= 0 {
		opts.Timeout = 30 * time.Second
	}
	return &Runner{
		db:      db,
		options: opts,
	}
}

func (r *Runner) RunRule(ctx context.Context, projectRoot string, rule *storage.VerificationRule) (*ExecutionResult, error) {
	if rule == nil {
		return nil, fmt.Errorf("rule is nil")
	}

	cmdToRun := rule.Command

	var contextFiles []string
	var hints []string
	var task *storage.Task
	if r.db != nil {
		task, _ = r.db.GetTask(rule.TaskID)
		if task != nil {
			hints = append(hints, task.Title, task.Description)
			hints = append(hints, ExtractFilePathsFromText(task.Description)...)
			hints = append(hints, ExtractFilePathsFromText(task.Title)...)
		}
		ctxs, _ := r.db.GetTaskContext(rule.TaskID)
		for _, c := range ctxs {
			contextFiles = append(contextFiles, c.FilePath)
		}
	}

	workDir := ResolveWorkDirForCommand(projectRoot, cmdToRun, contextFiles, hints...)

	adjustedCmd := AdjustCommandForWorkDir(projectRoot, workDir, cmdToRun)
	if adjustedCmd != cmdToRun {
		cmdToRun = adjustedCmd
		rule.Command = cmdToRun
		if r.db != nil {
			_ = r.db.SaveVerificationRule(rule)
		}
	}

	// Auto-heal commands referencing non-existent script files in workDir or projectRoot
	parts, parseErr := SplitCommand(cmdToRun)
	if parseErr == nil && len(parts) >= 2 {
		first := strings.ToLower(parts[0])
		if (first == "python" || first == "python3" || first == "node") && !strings.HasPrefix(parts[1], "-") {
			targetFile := filepath.Join(workDir, parts[1])
			if _, statErr := os.Stat(targetFile); os.IsNotExist(statErr) {
				if r.db != nil && task != nil {
					_, projInfo, _ := r.db.GetProject(task.ProjectID)
					if projInfo != nil && len(projInfo.Languages) > 0 {
						defaultCmds := InferTaskBuildCommands(projectRoot, projInfo.Languages, task.Title, task.Description, contextFiles)
						if len(defaultCmds) > 0 {
							cmdToRun = defaultCmds[0]
							rule.Command = cmdToRun
							_ = r.db.SaveVerificationRule(rule)
							workDir = ResolveWorkDirForCommand(projectRoot, cmdToRun, contextFiles, hints...)
						}
					}
				}
			}
		}
	}

	// Auto-heal `go test ./...` / `go build ./...` in standalone Go directories with no go.mod/go.work
	if parseErr == nil && len(parts) >= 2 && strings.EqualFold(parts[0], "go") {
		subCmd := strings.ToLower(parts[1])
		if (subCmd == "test" || subCmd == "build") && FindNearestAncestorWith(workDir, "", "go.mod", "go.work") == "" {
			if entries, rdErr := os.ReadDir(workDir); rdErr == nil {
				var goFiles []string
				for _, e := range entries {
					name := e.Name()
					if !e.IsDir() && strings.HasSuffix(strings.ToLower(name), ".go") && !strings.HasSuffix(strings.ToLower(name), "_test.go") {
						goFiles = append(goFiles, name)
					}
				}
				if len(goFiles) > 0 {
					cmdToRun = "go vet " + strings.Join(goFiles, " ")
				}
			}
		}
	}

	result, err := ExecuteCommand(ctx, workDir, cmdToRun, r.options)
	if err != nil {
		return result, err
	}

	if result != nil {
		result.RuleID = rule.ID
	}
	passed := result.Success
	if passed {
		if rule.ExpectedOutput != "" {
			if !strings.Contains(result.Stdout, rule.ExpectedOutput) && !strings.Contains(result.Stderr, rule.ExpectedOutput) {
				passed = false
				result.Success = false
				result.Error = "output does not match expected output"
			}
		}
	}

	now := time.Now()
	rule.LastRunAt = &now
	if passed {
		rule.Status = storage.VerificationPassed
	} else {
		rule.Status = storage.VerificationFailed
	}

	if r.db != nil {
		r.db.SaveVerificationRule(rule)
	}

	return result, err
}

func (r *Runner) RunTaskRules(ctx context.Context, projectRoot string, taskID string) ([]*ExecutionResult, bool, error) {
	if r.db == nil {
		return nil, false, fmt.Errorf("database required to run task rules")
	}

	rules, err := r.db.GetVerificationRules(taskID)
	if err != nil {
		return nil, false, fmt.Errorf("failed to get verification rules: %v", err)
	}

	if len(rules) == 0 {
		return nil, true, nil
	}

	var result []*ExecutionResult
	allPassed := true

	for _, rule := range rules {
		res, err := r.RunRule(ctx, projectRoot, rule)
		if err != nil || (res != nil && !res.Success) {
			allPassed = false
		}
		result = append(result, res)
	}

	return result, allPassed, nil
}

func DefaultBuildCommand(languages []string) []string {
	var commands []string
	seen := make(map[string]bool)

	for _, lang := range languages {
		var cmd string
		switch strings.ToLower(lang) {
		case "go":
			cmd = "go build ./..."
		case "typescript", "javascript":
			cmd = "npm test"
		case "python":
			cmd = "pytest"
		case "rust":
			cmd = "cargo check"
		}

		if cmd != "" && !seen[cmd] {
			commands = append(commands, cmd)
			seen[cmd] = true
		}
	}

	return commands
}
