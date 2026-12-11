package tasks

import (
	"errors"
	"fmt"
	"strings"

	"toodle/internal/storage"

	"github.com/google/uuid"
)

type TaskManager struct {
	db *storage.DB
}

func NewTaskManager(db *storage.DB) *TaskManager {
	return &TaskManager{
		db: db,
	}
}

func (tm *TaskManager) CreateTask(req CreateTaskRequest) (*storage.Task, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("task title cannot be empty")
	}

	targetProject, _, err := tm.db.GetProject(req.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify project: %w", err)
	}
	if targetProject == nil {
		return nil, fmt.Errorf("project %q does not exist", req.ProjectID)
	}

	task := &storage.Task{
		ID:          uuid.New().String(),
		ProjectID:   req.ProjectID,
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Status:      storage.TaskStatusTodo,
	}
	if err = tm.db.CreateTask(task); err != nil {
		return nil, fmt.Errorf("failed to save task: %w", err)
	}

	return task, nil
}

func (tm *TaskManager) GetTask(id string) (*TaskDetail, error) {
	task, err := tm.db.GetTask(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	if task == nil {
		return nil, fmt.Errorf("task %q not found", id)
	}

	context, err := tm.db.GetTaskContext(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task context: %w", err)
	}

	rules, err := tm.db.GetVerificationRules(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get verification rules: %w", err)
	}

	return &TaskDetail{
		Task:              *task,
		Context:           context,
		VerificationRules: rules,
	}, nil
}

func (tm *TaskManager) UpdateTask(id string, req UpdateTaskRequest) (*storage.Task, error) {
	task, err := tm.db.GetTask(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task:\n%w", err)
	}
	if task == nil {
		return nil, fmt.Errorf("task %q not found", id)
	}

	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return nil, errors.New("title cannot be empty")
		}
		task.Title = *req.Title
	}

	if req.Description != nil {
		task.Description = *req.Description
	}

	if req.Status != nil {
		if err := ValidateStateTransition(task.Status, *req.Status); err != nil {
			return nil, err
		}
		task.Status = *req.Status
	}

	if err := tm.db.UpdateTask(task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	return task, nil
}

func (tm *TaskManager) ListTasks(projectID string, filter TaskFilter) ([]*storage.Task, error) {
	allTasks, err := tm.db.ListTasks(projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	SortTasksByPriority(allTasks)

	if filter.Status == nil {
		return allTasks, nil
	}

	var filtered []*storage.Task
	for _, t := range allTasks {
		if t.Status == *filter.Status {
			filtered = append(filtered, t)
		}
	}
	return filtered, nil
}

func (tm *TaskManager) DeleteTask(id string) error {
	return tm.db.DeleteTask(id)
}
