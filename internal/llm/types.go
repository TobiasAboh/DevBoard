package llm

import (
	"toodle/internal/storage"
)

type SuggestedRule struct {
	RuleType    string `json:"ruleType"`
	Command     string `json:"command"`
	Description string `json:"description"`
}

type PlanRequest struct {
	TaskTitle         string                 `json:"taskTitle"`
	TaskDescription   string                 `json:"taskDescription"`
	DetectedLanguages []string               `json:"detectedLanguages"`
	ContextSnippets   []*storage.TaskContext `json:"contextSnippets"`
}

type PlanResponse struct {
	Summary        string          `json:"summary"`
	Steps          []string        `json:"steps"`
	TargetFiles    []string        `json:"targetFiles"`
	SuggestedRules []SuggestedRule `json:"suggestedRules"`
}

type EvaluationRequest struct {
	TaskTitle       string   `json:"taskTitle"`
	TaskDescription string   `json:"taskDescription"`
	PlanSteps       []string `json:"planSteps"`
	Diff            string   `json:"diff"`
	ChangedFiles    []string `json:"changedFiles"`
}

type EvaluationResponse struct {
	Satisfied    bool     `json:"satisfied"`
	Reasoning    string   `json:"reasoning"`
	MissingItems []string `json:"missingItems"`
}

type FailureExplanationRequest struct {
	TaskTitle       string   `json:"taskTitle"`
	TaskDescription string   `json:"taskDescription"`
	Command         string   `json:"command"`
	Stdout          string   `json:"stdout"`
	Stderr          string   `json:"stderr"`
	ExitCode        int      `json:"exitCode"`
	ErrorMessage    string   `json:"errorMessage,omitempty"`
	ChangedFiles    []string `json:"changedFiles,omitempty"`
}

type FailureExplanationResponse struct {
	FailedTest     string   `json:"failedTest"`
	Explanation    string   `json:"explanation"`
	SuspectedFiles []string `json:"suspectedFiles"`
	NextSteps      []string `json:"nextSteps"`
}

// Scaffolding for Milestone 16: Autonomous Daily Task Generation
type DailyTaskPromptRequest struct {
	Goal              string   `json:"goal"`
	DetectedLanguages []string `json:"detectedLanguages"`
	ProjectSummary    string   `json:"projectSummary"`
	ExistingTasks     []string `json:"existingTasks,omitempty"`
}

type GeneratedTask struct {
	Title               string   `json:"title"`
	Description         string   `json:"description"`
	TargetFiles         []string `json:"targetFiles,omitempty"`
	VerificationCommand string   `json:"verificationCommand,omitempty"`
}

type DailyTaskPromptResponse struct {
	Summary string          `json:"summary"`
	Tasks   []GeneratedTask `json:"tasks"`
}
