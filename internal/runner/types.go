package runner

import "time"

type ExecutionResult struct {
	RuleID   string        `json:"ruleId,omitempty"`
	Command  string        `json:"command"`
	Success  bool          `json:"success"`
	ExitCode int           `json:"exitCode"`
	Stdout   string        `json:"stdout"`
	Stderr   string        `json:"stderr"`
	Duration time.Duration `json:"duration"`
	Error    string        `json:"error,omitempty"`
}

type RunnerOptions struct {
	Timeout       time.Duration
	MaxOutputSize int
}
