package tasks

import "toodle/internal/storage"

type AddVerificationRuleRequest struct {
	RuleType       string `json:"ruleType"`
	Command        string `json:"command"`
	ExpectedOutput string `json:"expectedOutput,omitempty"`
}

func CanCompleteTask(rules []*storage.VerificationRule) bool {
	if len(rules) == 0 {
		return true
	}

	for _, r := range rules {
		if r.Status != storage.VerificationPassed {
			return false
		}
	}
	return true
}
