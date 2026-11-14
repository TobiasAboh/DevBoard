package storage

import (
	"time"
)

// TaskStatus represents the current state of a development task.
type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusVerifying  TaskStatus = "verifying"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
)

// Task represents a developer task connected to a project.
type Task struct {
	ID          string     `json:"id"`
	ProjectID   string     `json:"projectId"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// TaskContext links specific files, symbols, or code sections relevant to a task.
type TaskContext struct {
	ID              string `json:"id"`
	TaskID          string `json:"taskId"`
	FilePath        string `json:"filePath"`
	SymbolName      string `json:"symbolName,omitempty"`
	RelevanceReason string `json:"relevanceReason,omitempty"`
	Snippet         string `json:"snippet,omitempty"`
}

// VerificationStatus represents the validation state of a verification rule.
type VerificationStatus string

const (
	VerificationPending VerificationStatus = "pending"
	VerificationPassed  VerificationStatus = "passed"
	VerificationFailed  VerificationStatus = "failed"
)

// VerificationRule defines criteria (test commands, checks) to verify a task.
type VerificationRule struct {
	ID             string             `json:"id"`
	TaskID         string             `json:"taskId"`
	RuleType       string             `json:"ruleType"` // e.g. "test_command", "file_exists"
	Command        string             `json:"command"`
	ExpectedOutput string             `json:"expectedOutput,omitempty"`
	Status         VerificationStatus `json:"status"`
	LastRunAt      *time.Time         `json:"lastRunAt,omitempty"`
}
