package tasks

import (
	"testing"
	"time"

	"toodle/internal/storage"
)

func TestSortTasksByPriority(t *testing.T) {
	now := time.Now()

	t1 := &storage.Task{
		ID:          "1",
		Title:       "Add unit tests for TokenService",
		Description: "Write tests for jwt.go",
		Status:      storage.TaskStatusInProgress,
		CreatedAt:   now.Add(4 * time.Minute),
	}
	t2 := &storage.Task{
		ID:          "2",
		Title:       "Implement token verification methods",
		Description: "Add VerifyToken method",
		Status:      storage.TaskStatusInProgress,
		CreatedAt:   now.Add(3 * time.Minute),
	}
	t3 := &storage.Task{
		ID:          "3",
		Title:       "Implement GenerateTokenPair method",
		Description: "Generate tokens",
		Status:      storage.TaskStatusInProgress,
		CreatedAt:   now.Add(2 * time.Minute),
	}
	t4 := &storage.Task{
		ID:          "4",
		Title:       "Define custom JWT Claims and TokenPair structs",
		Description: "Define struct types",
		Status:      storage.TaskStatusInProgress,
		CreatedAt:   now.Add(1 * time.Minute),
	}
	t5 := &storage.Task{
		ID:          "5",
		Title:       "Implement TokenService struct and constructor",
		Description: "Constructor and struct",
		Status:      storage.TaskStatusCompleted,
		CreatedAt:   now,
	}

	taskList := []*storage.Task{t1, t2, t3, t4, t5}
	SortTasksByPriority(taskList)

	// Expected order:
	// 1. t4 (Define custom JWT Claims - Tier 0, active)
	// 2. t3 (Implement GenerateTokenPair - Tier 1, active)
	// 3. t2 (Implement token verification - Tier 1, active)
	// 4. t1 (Add unit tests - Tier 2, active, at bottom of active)
	// 5. t5 (Completed - at the very bottom)
	if taskList[0].ID != "4" {
		t.Errorf("expected task 4 at index 0, got %s (%s)", taskList[0].ID, taskList[0].Title)
	}
	if taskList[1].ID != "3" {
		t.Errorf("expected task 3 at index 1, got %s (%s)", taskList[1].ID, taskList[1].Title)
	}
	if taskList[2].ID != "2" {
		t.Errorf("expected task 2 at index 2, got %s (%s)", taskList[2].ID, taskList[2].Title)
	}
	if taskList[3].ID != "1" {
		t.Errorf("expected task 1 (unit tests) at index 3, got %s (%s)", taskList[3].ID, taskList[3].Title)
	}
	if taskList[4].ID != "5" {
		t.Errorf("expected completed task 5 at index 4, got %s (%s)", taskList[4].ID, taskList[4].Title)
	}
}
