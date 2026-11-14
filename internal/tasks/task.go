package tasks

import (
	"fmt"

	"toodle/internal/storage"
)

type TaskFilter struct {
	Status *storage.TaskStatus `json:"status,omitempty"`
}

type CreateTaskRequest struct {
	ProjectID   string   `json:"projectId"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	DependsOn   []string `json:"dependsOn,omitempty"`
}

type UpdateTaskRequest struct {
	Title       *string             `json:"title,omitempty"`
	Description *string             `json:"description,omitempty"`
	Status      *storage.TaskStatus `json:"status,omitempty"`
}

type TaskDetail struct {
	Task              storage.Task
	Context           []*storage.TaskContext
	VerificationRules []*storage.VerificationRule
	Dependencies      []string
	BlockedTasks      []string
}

func ValidateStateTransition(from, to storage.TaskStatus) error {
	if from == to {
		return nil
	}
	switch from {
	case storage.TaskStatusTodo:
		if to == storage.TaskStatusInProgress || to == storage.TaskStatusFailed {
			return nil
		}
	case storage.TaskStatusInProgress:
		if to == storage.TaskStatusVerifying || to == storage.TaskStatusCompleted || to == storage.TaskStatusTodo || to == storage.TaskStatusFailed {
			return nil
		}
	case storage.TaskStatusVerifying:
		if to == storage.TaskStatusCompleted || to == storage.TaskStatusInProgress || to == storage.TaskStatusFailed {
			return nil
		}
	case storage.TaskStatusCompleted:
		if to == storage.TaskStatusInProgress || to == storage.TaskStatusTodo {
			return nil
		}
	case storage.TaskStatusFailed:
		if to == storage.TaskStatusInProgress || to == storage.TaskStatusTodo {
			return nil
		}
	}
	return fmt.Errorf("invalid task status transition from %q to %q", from, to)
}
