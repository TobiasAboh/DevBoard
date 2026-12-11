package tasks

import (
	"sort"
	"strings"
	"toodle/internal/storage"
)

// GetTaskPriorityTier returns a tier score for a task based on codebase context:
// Tier 0: Foundational building blocks (setup, schemas, types, structs, constructors, configs)
// Tier 1: Core feature implementation, handlers, endpoints, logic methods
// Tier 2: Verification, testing, benchmarks, cleanup (lowest priority, at bottom)
func GetTaskPriorityTier(title, description string) int {
	text := strings.ToLower(title + " " + description)

	// Tier 2: Testing and verification always come last
	isTest := strings.Contains(text, "test") ||
		strings.Contains(text, "tests") ||
		strings.Contains(text, "e2e") ||
		strings.Contains(text, "benchmark") ||
		strings.Contains(text, "clean") ||
		strings.Contains(text, "cleanup") ||
		strings.Contains(text, "lint")

	if isTest {
		return 2
	}

	// Tier 0: Foundation, definitions, structs, schemas, constructor, configs
	isFoundation := strings.Contains(text, "setup") ||
		strings.Contains(text, "init") ||
		strings.Contains(text, "scaffold") ||
		strings.Contains(text, "define") ||
		strings.Contains(text, "struct") ||
		strings.Contains(text, "constructor") ||
		strings.Contains(text, "model") ||
		strings.Contains(text, "models") ||
		strings.Contains(text, "schema") ||
		strings.Contains(text, "migration") ||
		strings.Contains(text, "type") ||
		strings.Contains(text, "types") ||
		strings.Contains(text, "interface") ||
		strings.Contains(text, "config") ||
		strings.Contains(text, "prerequisite")

	if isFoundation {
		return 0
	}

	// Tier 1: Core feature implementation
	return 1
}

// SortTasksByPriority orders tasks so foundational/prerequisite tasks are first,
// core feature methods are next, and test/verification tasks are at the bottom.
// Within each tier, tasks preserve created_at order.
// Completed tasks are sorted to the bottom of the list.
func SortTasksByPriority(taskList []*storage.Task) {
	sort.SliceStable(taskList, func(i, j int) bool {
		// Completed tasks go to the bottom
		iCompleted := taskList[i].Status == storage.TaskStatusCompleted
		jCompleted := taskList[j].Status == storage.TaskStatusCompleted
		if iCompleted != jCompleted {
			return !iCompleted // active tasks first, completed tasks last
		}

		tierI := GetTaskPriorityTier(taskList[i].Title, taskList[i].Description)
		tierJ := GetTaskPriorityTier(taskList[j].Title, taskList[j].Description)
		if tierI != tierJ {
			return tierI < tierJ
		}

		return taskList[i].CreatedAt.Before(taskList[j].CreatedAt)
	})
}
