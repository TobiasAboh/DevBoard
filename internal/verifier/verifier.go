package verifier

import (
	"context"
	"fmt"

	"toodle/internal/llm"
	"toodle/internal/runner"
	"toodle/internal/storage"
	"toodle/internal/tasks"
	"toodle/internal/watcher"
)

type Verifier struct {
	projectRoot    string
	db             *storage.DB
	tasks          *tasks.TaskManager
	runner         *runner.Runner
	planner        *llm.Planner
	options        VerifierOptions
	OnStatusChange func(task *storage.Task, oldStatus, newStatus storage.TaskStatus)
}

func NewVerifier(projectRoot string, db *storage.DB, tm *tasks.TaskManager, r *runner.Runner, p *llm.Planner, opts ...VerifierOptions) *Verifier {
	if len(opts) == 0 {
		opts = []VerifierOptions{{AutoTransition: true, RequireRulesToComplete: true}}
	}
	return &Verifier{
		projectRoot: projectRoot,
		db:          db,
		tasks:       tm,
		runner:      r,
		planner:     p,
		options:     opts[0],
	}
}

func (v *Verifier) VerifyTask(ctx context.Context, taskID string, changedFiles []string) (*TaskVerificationResult, error) {
	taskDetail, err := v.tasks.GetTask(taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// 1. If already completed, nothing to verify
	if taskDetail.Task.Status == storage.TaskStatusCompleted {
		return &TaskVerificationResult{TaskID: taskID, Completed: true}, nil
	}

	// 2. Transition status to Verifying (handling Todo -> InProgress -> Verifying)
	currentStatus := taskDetail.Task.Status
	if currentStatus == storage.TaskStatusTodo {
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

	// 3. Check rule requirement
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

	// 4. Run verification rules using runner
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

	// 5. Optional LLM Evaluation or Failure Explanation
	if allPassed && v.planner != nil {
		eval, err := v.planner.EvaluateTask(ctx, &taskDetail.Task, nil, "", changedFiles)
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
	} else if !allPassed && v.planner != nil {
		// Find the first failing rule execution to explain
		var firstFailed *runner.ExecutionResult
		for _, res := range ruleResults {
			if res != nil && !res.Success {
				firstFailed = res
				break
			}
		}
		if firstFailed != nil {
			explanation, err := v.planner.ExplainFailure(ctx, &taskDetail.Task, firstFailed, changedFiles)
			if err == nil && explanation != nil {
				result.FailureExplanation = explanation
			}
		}
	}

	// 6. Transition final task status
	result.Completed = allPassed
	var finalStatus storage.TaskStatus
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

	return result, nil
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
		_, _ = v.VerifyAffectedTasks(context.Background(), tasks, changedFiles)
	}
}
