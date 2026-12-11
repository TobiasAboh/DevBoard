package verifier

import (
	"toodle/internal/llm"
	"toodle/internal/runner"
)

type TaskVerificationResult struct {
	TaskID             string                          `json:"taskId"`
	Completed          bool                            `json:"completed"`
	RuleResults        []*runner.ExecutionResult       `json:"ruleResults,omitempty"`
	LLMFeedback        string                          `json:"llmFeedback,omitempty"`
	MissingItems       []string                        `json:"missingItems,omitempty"`
	Error              string                          `json:"error,omitempty"`
	FailureExplanation *llm.FailureExplanationResponse `json:"failureExplanation"`
}

type VerifierOptions struct {
	AutoTransition         bool `json:"autoTransition"`
	RequireRulesToComplete bool `json:"requireRulesToComplete"`
	AutoExplainFailure     bool `json:"autoExplainFailure"`
}
