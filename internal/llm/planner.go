package llm

import (
	"context"
	"fmt"

	"toodle/internal/explorer"
	"toodle/internal/runner"
	"toodle/internal/storage"

	"github.com/google/uuid"
)

type Planner struct {
	client LLMClient
	db     *storage.DB
}

func NewPlanner(client LLMClient, db *storage.DB) *Planner {
	return &Planner{
		client: client,
		db:     db,
	}
}

func (p *Planner) CreatePlan(ctx context.Context, task *storage.Task, explorer *explorer.Explorer) (*PlanResponse, error) {
	if task == nil {
		return nil, fmt.Errorf("task is nil")
	}
	project, projectInfo, err := p.db.GetProject(task.ProjectID)
	if err != nil {
		return nil, err
	}
	if project == nil || projectInfo == nil {
		return nil, fmt.Errorf("project not found: %s", task.ProjectID)
	}
	taskContexts, err := explorer.ExploreTask(project.RootPath, task, 2)
	if err != nil {
		return nil, fmt.Errorf("task exploration failed: %v", err)
	}
	req := &PlanRequest{
		TaskTitle:         task.Title,
		TaskDescription:   task.Description,
		DetectedLanguages: projectInfo.Languages,
		ContextSnippets:   taskContexts,
	}

	plan, err := p.client.GeneratePlan(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("plan generation failed: %v", err)
	}

	if p.db != nil && len(plan.SuggestedRules) > 0 {
		err := p.SaveRules(task.ID, plan.SuggestedRules)
		if err != nil {
			return nil, err
		}
	}

	return plan, nil
}

func (p *Planner) EvaluateTask(ctx context.Context, task *storage.Task, planSteps []string, diff string, changedFiles []string) (*EvaluationResponse, error) {
	if task == nil {
		return nil, fmt.Errorf("task is nil")
	}

	req := &EvaluationRequest{
		TaskTitle:       task.Title,
		TaskDescription: task.Description,
		PlanSteps:       planSteps,
		Diff:            diff,
		ChangedFiles:    changedFiles,
	}

	evaluation, err := p.client.EvaluateTaskCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to complete evaluation: %w", err)
	}

	return evaluation, nil
}

func (p *Planner) SaveRules(taskID string, rules []SuggestedRule) error {
	for _, r := range rules {
		vr := &storage.VerificationRule{
			ID:       uuid.New().String(),
			TaskID:   taskID,
			RuleType: r.RuleType,
			Command:  r.Command,
			Status:   storage.VerificationPending,
		}
		err := p.db.SaveVerificationRule(vr)
		if err != nil {
			return fmt.Errorf("failed to save verification rule: %w", err)
		}
	}

	return nil
}

func (p *Planner) AddCustomRule(taskID, ruleType, command string) error {
	vr := &storage.VerificationRule{
		ID:       uuid.New().String(),
		TaskID:   taskID,
		RuleType: ruleType,
		Command:  command,
		Status:   storage.VerificationPending,
	}
	return p.db.SaveVerificationRule(vr)
}

func (p *Planner) ExplainFailure(ctx context.Context, task *storage.Task, failedExec *runner.ExecutionResult, changedFiles []string) (*FailureExplanationResponse, error) {
	if task == nil {
		return nil, fmt.Errorf("task is nil")
	}
	if failedExec == nil {
		return nil, fmt.Errorf("execution result is nil")
	}

	req := &FailureExplanationRequest{
		TaskTitle:       task.Title,
		TaskDescription: task.Description,
		Command:         failedExec.Command,
		Stdout:          failedExec.Stdout,
		Stderr:          failedExec.Stderr,
		ExitCode:        failedExec.ExitCode,
		ErrorMessage:    failedExec.Error,
		ChangedFiles:    changedFiles,
	}

	return p.client.ExplainFailure(ctx, req)
}
