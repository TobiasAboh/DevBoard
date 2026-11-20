package runner

import (
	"context"
	"fmt"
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

	result, err := ExecuteCommand(ctx, projectRoot, rule.Command, r.options)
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
