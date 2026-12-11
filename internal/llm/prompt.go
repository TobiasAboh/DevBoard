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
  "reasoning": "Constructive summary of the implementation review...",
  "missingItems": []
}
	`
	evalPrompt := fmt.Sprintf(`
		You are a pragmatic, supportive senior code reviewer evaluating whether a developer's task is satisfied by the current codebase and recent changes.
		Respond ONLY with a valid JSON object matching this schema:
		%v

		CRITICAL EVALUATION GUIDELINES (BE PRAGMATIC, NOT PEDANTIC):
		1. Focus on core functional achievement: If the main purpose of the task (e.g. creating the calculator user loop, implementing arithmetic operations, handling user inputs) is implemented and functioning in the code, mark "satisfied": true.
		2. NEVER penalize or fail a task for implementing MORE than requested or working ahead:
		   - If a task description mentions pacing constraints like "do not implement actual calculations yet" or "only scaffold for now", but the developer went ahead and implemented the calculations or connected functions, that is EXCELLENT progress. NEVER consider extra progress a contradiction or reason to fail.
		3. NEVER reject over minor string, label, or synonym differences:
		   - Accept natural naming variations and synonyms (e.g., "addition" vs "add", "subtraction" vs "subtract", "quit" vs "exit", uppercase vs lowercase, slight variations in prompt strings or messages). These are completely valid implementations.
		4. Lenient on non-critical secondary details:
		   - If the core structure and major operations exist, do NOT fail the task just because a minor secondary branch (like a specific exit check, default else fallback, or one optional operator) was omitted or deferred. You may note minor polish suggestions in "reasoning", but still set "satisfied": true if the primary objective is met.
		5. Codebase state over diff history: As long as the requested logic or entity exists and functions properly in the code, the task is SATISFIED ("satisfied": true).
		6. Do NOT reject based on semantic phrasing like "create" vs "modify" vs "refactor": If the task is "Create add function" and the code contains a working 'add' function, mark it satisfied even if the function was already present, refactored, renamed, or modified.
		7. Default to passing: Set "satisfied": true whenever the user has made a genuine, working implementation of the task's primary goal. Only set "satisfied": false if the core feature or function is completely missing, entirely unaddressed, or contains fatal syntax/runtime errors.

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

// Scaffolding for Milestone 16: Autonomous Daily Task Generation
func BuildDailyTaskPrompt(req *DailyTaskPromptRequest) string {
	responseSchema := `
	{
  "summary": "High-level summary of the day's tasks...",
  "tasks": [
    {
      "title": "Short actionable task title",
      "description": "Specific implementation details and verification requirements",
      "targetFiles": ["main.py"],
      "verificationCommand": "pytest"
    }
  ]
}
	`

	existingTasksStr := "None"
	if len(req.ExistingTasks) > 0 {
		existingTasksStr = strings.Join(req.ExistingTasks, ", ")
	}

	return fmt.Sprintf(`
		You are an expert software engineering lead. A developer has described what they want to accomplish today in their project.
		Your goal is to break this down into 2-5 clear, modular, verifiable tasks suited for Devboard.
		Each task must have:
		- title: A concise, actionable title (e.g., "Implement division function", "Add pytest test cases")
		- description: Specific implementation instructions and logic requirements. Format clearly using backticks for code symbols, types, and file paths, and use concise bullet points (- item) for fields, methods, or step-by-step criteria. Focus on what to build and deliver. Do NOT include artificial negative pacing constraints (such as "do not implement calculations yet" or "only scaffold, do not connect functions") because developers naturally implement features end-to-end and should not be penalized for doing so.
		- targetFiles: List of file paths to modify or create. Must match actual files from Project Context where applicable (do NOT guess non-existent files).
		- verificationCommand: Non-interactive automated test or build check command (e.g., "pytest", "go test ./...", "npm test", "cargo check", or "python -m py_compile <file>").
		  CRITICAL REQUIREMENT: Devboard executes verificationCommand in a background process without a terminal. It must NEVER be an interactive script command (like running a file with an input/while loop) and must NEVER reference files that do not exist. If no specific test suite file exists, use the standard test runner (e.g., "pytest" for Python, "go test ./..." for Go) or a compile check.

		Respond ONLY with a valid JSON object matching this schema:
		%v

		User Goal: %v
		Project Technologies: %v
		Project Context: %v
		Already Existing Tasks in Project: %v
	`, responseSchema, req.Goal, strings.Join(req.DetectedLanguages, ", "), req.ProjectSummary, existingTasksStr)
}
