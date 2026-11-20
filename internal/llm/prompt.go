package llm

import (
	"fmt"
	"strings"
)

func BuildPlanPrompt(req *PlanRequest) string {
	responseSchema := `
	{
  "summary": "...",
  "steps": ["Step 1...", "Step 2..."],
  "targetFiles": ["internal/..."],
  "suggestedRules": [
    {
      "ruleType": "command",
      "command": "go build ./...",
      "description": "..."
    }
  ]
}
	`
	context := ""
	for _, codeContext := range req.ContextSnippets {
		s := fmt.Sprintf(`File: %v (Symbol: %v, Reason: %v)
			Code:
			%v`, codeContext.FilePath, codeContext.SymbolName, codeContext.RelevanceReason, codeContext.Snippet)
		context += s + "\n\n"
	}

	if len(req.ContextSnippets) <= 0 {
		context = "(None provided)"
	}

	planPrompt := fmt.Sprintf(`You are a software engineering assistant helping a developer break down a task. 
		Your goal is to propose an implementation plan, list the step by step checklist identify which files to modify or create, suggest verification rules like a build command or test command(if the codebase has tests already written that can verify the task. 
		Respond ONLY with a valid JSON object matching this schema:
		%v
		The task details include:
	title: %v
	description: %v
	tech stack: %v
	codebase context: 
		%v
	`, responseSchema, req.TaskTitle, req.TaskDescription, strings.Join(req.DetectedLanguages, " "), context)

	return planPrompt
}

func BuildEvalPrompt(req *EvaluationRequest) string {
	responseSchema := `
	{
  "satisfied": true,
  "reasoning": "Explanation of the review verdict...",
  "missingItems": []
}
	`
	evalPrompt := fmt.Sprintf(`
		You are a strict code reviewer verifying if a developer's code changes(diff) satisfy a task.
		Respond ONLY with a valid JSON object matching this schema:
		%v
		Make use of these details:
		Task title: %v
		Task Description: %v 
		Planned Steps: %v
		Changed Files: %v
		Code Diff: %v
		`, responseSchema, req.TaskTitle, req.TaskDescription, strings.Join(req.PlanSteps, "\n"), strings.Join(req.ChangedFiles, " "), req.Diff)

	return evalPrompt
}

func CleanJSONResponse(rawResponse string) string {
	cleaned := strings.TrimSpace(rawResponse)

	if strings.HasPrefix(cleaned, "```json") {
		cleaned = strings.TrimPrefix(cleaned, "```json")
	} else if strings.HasPrefix(cleaned, "```") {
		cleaned = strings.TrimPrefix(cleaned, "```")
	}

	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	return cleaned
}

func BuildFailureExplanationPrompt(req *FailureExplanationRequest) string {
	responseSchema := `
	{
  "failedTest": "Test that failed",
  "explanation": "Explanation of why the test failed",
  "suspectedFiles": [],
  "nextSteps": []
}
	`

	explanationPrompt := fmt.Sprintf(`
		You are a senior debugging assistant. Your task is to give an explanation to why a task wasn't able to be completed using the information given about the task and its verification results.
		You response should ONLY be in valid JSON format conforming to this schema:
		%v

		Make use of these information:
		title: %v
		task description: %v
		failed command: %v
		exit code: %v
		stdout: %v
		stderr: %v
		changed files: %v
		`, responseSchema, req.TaskTitle, req.TaskDescription, req.Command, req.ExitCode, req.Stdout, req.Stderr, strings.Join(req.ChangedFiles, " "))

	return explanationPrompt
}
