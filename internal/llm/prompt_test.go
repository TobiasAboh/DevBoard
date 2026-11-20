package llm

import (
	"strings"
	"testing"
	"toodle/internal/storage"
)

func TestCleanJSONResponse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "plain json",
			input:    `{"summary": "test"}`,
			expected: `{"summary": "test"}`,
		},
		{
			name: "markdown fenced json",
			input: "```json\n" +
				`{"summary": "test"}` +
				"\n```",
			expected: `{"summary": "test"}`,
		},
		{
			name: "markdown fenced without language",
			input: "```\n" +
				`{"summary": "test"}` +
				"\n```",
			expected: `{"summary": "test"}`,
		},
		{
			name: "json with surrounding spaces and newlines",
			input: "  \n\n```json\n" +
				`{"summary": "test"}` +
				"\n```\n\n  ",
			expected: `{"summary": "test"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CleanJSONResponse(tt.input)
			if result != tt.expected {
				t.Errorf("CleanJSONResponse() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestBuildPlanPrompt(t *testing.T) {
	req := &PlanRequest{
		TaskTitle:         "Add User Authentication",
		TaskDescription:   "Support JWT login and token refresh",
		DetectedLanguages: []string{"Go", "TypeScript"},
		ContextSnippets: []*storage.TaskContext{
			{
				FilePath:        "internal/auth/login.go",
				SymbolName:      "LoginHandler",
				RelevanceReason: "Handles login requests",
				Snippet:         "func LoginHandler() {}",
			},
		},
	}

	prompt := BuildPlanPrompt(req)

	if !strings.Contains(prompt, "Add User Authentication") {
		t.Errorf("prompt missing task title")
	}
	if !strings.Contains(prompt, "Support JWT login") {
		t.Errorf("prompt missing task description")
	}
	if !strings.Contains(prompt, "internal/auth/login.go") {
		t.Errorf("prompt missing snippet file path")
	}
	if !strings.Contains(prompt, "LoginHandler") {
		t.Errorf("prompt missing snippet symbol name")
	}
	if !strings.Contains(prompt, "suggestedRules") {
		t.Errorf("prompt missing schema instructions")
	}
}

func TestBuildPlanPrompt_EmptySnippets(t *testing.T) {
	req := &PlanRequest{
		TaskTitle:         "Simple Task",
		TaskDescription:   "Description",
		DetectedLanguages: []string{"Go"},
		ContextSnippets:   nil,
	}

	prompt := BuildPlanPrompt(req)
	if !strings.Contains(prompt, "(None provided)") {
		t.Errorf("expected '(None provided)' when snippets are empty")
	}
}

func TestBuildEvalPrompt(t *testing.T) {
	req := &EvaluationRequest{
		TaskTitle:       "Add User Authentication",
		TaskDescription: "Support JWT login and token refresh",
		PlanSteps:       []string{"Create JWT generator", "Add middleware"},
		Diff:            "+ func GenerateToken() string { return \"\" }",
		ChangedFiles:    []string{"internal/auth/jwt.go"},
	}

	prompt := BuildEvalPrompt(req)

	if !strings.Contains(prompt, "Add User Authentication") {
		t.Errorf("prompt missing task title")
	}
	if !strings.Contains(prompt, "Create JWT generator") {
		t.Errorf("prompt missing plan steps")
	}
	if !strings.Contains(prompt, "internal/auth/jwt.go") {
		t.Errorf("prompt missing changed files")
	}
	if !strings.Contains(prompt, "+ func GenerateToken()") {
		t.Errorf("prompt missing diff")
	}
	if !strings.Contains(prompt, "satisfied") {
		t.Errorf("prompt missing schema instructions")
	}
}

func TestBuildFailureExplanationPrompt(t *testing.T) {
	req := &FailureExplanationRequest{
		TaskTitle:       "Implement User Auth",
		TaskDescription: "Add JWT token refresh endpoint",
		Command:         "go test ./internal/auth/...",
		Stdout:          "=== RUN TestTokenRefresh\n--- FAIL",
		Stderr:          "panic: nil pointer dereference",
		ExitCode:        1,
		ChangedFiles:    []string{"internal/auth/refresh.go", "internal/auth/jwt.go"},
	}

	prompt := BuildFailureExplanationPrompt(req)

	if !strings.Contains(prompt, "Implement User Auth") {
		t.Errorf("prompt missing task title")
	}
	if !strings.Contains(prompt, "Add JWT token refresh endpoint") {
		t.Errorf("prompt missing task description")
	}
	if !strings.Contains(prompt, "go test ./internal/auth/...") {
		t.Errorf("prompt missing failed command")
	}
	if !strings.Contains(prompt, "panic: nil pointer dereference") {
		t.Errorf("prompt missing stderr")
	}
	if !strings.Contains(prompt, "internal/auth/refresh.go") {
		t.Errorf("prompt missing changed files")
	}
	if !strings.Contains(prompt, "failedTest") || !strings.Contains(prompt, "suspectedFiles") {
		t.Errorf("prompt missing JSON schema fields")
	}
}
