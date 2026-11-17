package llm

import "toodle/internal/storage"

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
