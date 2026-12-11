# Devboard — Project Handoff & Development Roadmap

## 1. Project Overview

**Devboard** is a developer-focused task management application that connects tasks directly to a software project’s codebase.

The goal is to go beyond ordinary task management. Devboard should understand a project's structure, help users create meaningful development tasks, generate tests or verification criteria for those tasks, and monitor code changes to determine when tasks have been completed.

### Core concept

1. A user creates a task describing something they want to implement or fix.
2. Devboard explores the project to understand its structure and relevant code.
3. An AI model uses that context to help break down the task and generate verification criteria.
4. The user reviews and approves the proposed task plan and tests.
5. Devboard monitors relevant file changes.
6. When the verification criteria pass, Devboard can mark the task as completed.

The application should combine deterministic code operations with AI-assisted reasoning. The AI should not be responsible for everything.

## 2. Technology Stack

| Component | Technology |
|---|---|
| Desktop framework | Wails 2 |
| Frontend | React + TypeScript |
| Backend | Go |
| Database | SQLite (planned) |
| AI integration | LLM API (planned) |
| File monitoring | Go filesystem watcher (planned) |
| Code parsing | Tree-sitter or language-specific parsers (planned) |

The frontend UI will be implemented separately. The current development focus is the Go backend and project exploration functionality.

## 3. Proposed Architecture

The following is the proposed backend structure. It is an architectural target, not a description of everything already implemented.

```text
internal/
├── project/
│   ├── manager.go
│   ├── scanner.go
│   ├── filter.go
│   ├── detector.go
│   ├── structure.go
│   ├── gitignore.go
│   └── types.go
│
├── indexer/
│   ├── indexer.go
│   ├── parser.go
│   └── symbols.go
│
├── explorer/
│   ├── explorer.go
│   ├── context.go
│   └── relevance.go
│
├── tasks/
│   ├── manager.go
│   ├── task.go
│   └── verification.go
│
├── watcher/
│   └── watcher.go
│
├── runner/
│   ├── runner.go
│   └── extensions.go
│
├── llm/
│   ├── client.go
│   └── prompts.go
│
└── storage/
    ├── database.go
    └── repositories/
```

### Responsibilities

- **project:** Scans a project, filters files, detects technologies, and maintains project-level metadata.
- **indexer:** Reads source files and extracts useful code information, such as functions, classes, and relationships.
- **explorer:** Determines which files and code sections are relevant to a particular task.
- **tasks:** Handles task creation, updates, status, and verification criteria.
- **watcher:** Monitors project changes and notifies other components.
- **runner:** Executes tests and verification commands.
- **llm:** Handles communication with AI models and prompt construction.
- **storage:** Persists projects, tasks, indexes, and related data.

## 4. Project Exploration Engine

Project exploration is the first major backend feature.

Devboard needs to understand both existing projects and newly created projects.

### Existing projects

When a user selects an existing project, Devboard should:

1. Identify the project root.
2. Scan its directory structure.
3. Apply exclusion rules and `.gitignore` patterns.
4. Collect file metadata and hashes.
5. Detect programming languages, frameworks, dependencies, and package managers.
6. Identify important project configuration files.
7. Eventually index source files and extract code symbols.

### New projects

For a new project, Devboard should:

1. Create or receive the project directory.
2. Scan the initial structure.
3. Detect the selected language and framework.
4. Identify dependencies and project configuration.
5. Build the initial index when the indexer is implemented.

### Task-specific exploration

A full project scan does not mean every source file should be sent to an AI model.

Instead, the intended flow is:

```text
User creates task
       |
       v
Check project index
       |
       v
Update stale project information
       |
       v
Analyze task description
       |
       v
Find relevant files and symbols
       |
       v
Retrieve relevant code
       |
       v
Build task context
       |
       v
Send context to AI
```

This should reduce unnecessary file reading, token usage, and AI costs.

## 5. Current Development Progress

### Project scanner

The `internal/project` package is currently being developed.

The scanner is intended to:

- Recursively traverse project directories.
- Record directories and files.
- Store file paths relative to the project root.
- Record file names, extensions, sizes, and modification times.
- Generate SHA-256 hashes for files.
- Respect a configurable maximum file size.
- Apply user-defined exclusions.
- Respect `.gitignore` patterns.

The scanner should not read every file's contents into memory. Hashing is performed by streaming file contents.

### Current scanner implementation

The latest shared `ScanProject` implementation:

- Resolves the project root to an absolute path.
- Uses `filepath.WalkDir` to traverse the project.
- Uses `filepath.Rel` to calculate paths relative to the project root.
- Normalizes stored relative paths with `filepath.ToSlash`.
- Uses the actual file path when calling `HashFile`.
- Skips hashing files larger than `MaxFileSize`.
- Records oversized files with `HashSkipped: true`.
- Retains the absolute project root in `ProjectInfo.RootPath`.

The scanner implementation still needs integration testing, particularly for exclusions and `.gitignore` behaviour.

### File hashing

The current hashing approach uses SHA-256:

```go
func HashFile(filePath string) (string, error) {
    file, err := os.Open(filePath)
    if err != nil {
        return "", fmt.Errorf("failed to open file: %w", err)
    }
    defer file.Close()

    hasher := sha256.New()

    if _, err := io.Copy(hasher, file); err != nil {
        return "", fmt.Errorf("failed to copy file to hasher: %w", err)
    }

    return hex.EncodeToString(hasher.Sum(nil)), nil
}
```

### File size handling

Files larger than the configured `MaxFileSize` should still be recorded in the project structure, but their contents should not be hashed.

This is useful because the scanner can retain structural information without spending unnecessary time processing large files.

## 6. Latest Feature: Relative Exclusions and `.gitignore` Support

This is the latest feature currently under development.

The original exclusion approach was too simplistic because it relied on file or directory names. For example, excluding `generated` by name could accidentally exclude unrelated directories with the same name elsewhere in the project.

The updated approach should support paths relative to the project root.

Example:

```go
ScanOptions{
    ExcludedDirs: []string{
        "backend/generated",
    },
    ExcludedFiles: []string{
        ".env",
    },
}
```

This should exclude only the specified paths.

### `.gitignore` support

Devboard should optionally respect `.gitignore` files.

The dependency selected for this is:

```bash
go get github.com/go-git/go-git/v5@v5.19.3
```

The dependency installation succeeded after resolving an earlier DNS issue.

The intended implementation should support:

- Root `.gitignore` patterns.
- Nested `.gitignore` files.
- Directory exclusions.
- Wildcard patterns.
- Negation patterns such as `!important.log`.
- Relative exclusion paths.
- Optional `.gitignore` processing through `RespectGitignore`.

Important: nested `.gitignore` files and negation patterns need to be tested carefully. The implementation should respect Git's directory-scoped matching behaviour rather than treating all patterns as global.

## 7. Immediate Next Task: Write Scanner Tests

Before implementing additional features, write a small test suite for the latest scanner changes.

Use Go's standard `testing` package and `t.TempDir()` to create temporary project directories. Tests should not depend on a real project or the developer's machine.

### Suggested test directory

```text
test-project/
├── .gitignore
├── README.md
├── debug.log
├── important.log
├── .env
├── frontend/
│   ├── .gitignore
│   ├── generated/
│   │   └── api.ts
│   └── src/
│       └── App.tsx
├── backend/
│   ├── main.go
│   └── generated/
│       └── api.go
└── large-file.json
```

Root `.gitignore`:

```gitignore
*.log
!important.log
node_modules/
```

Nested `frontend/.gitignore`:

```gitignore
generated/
```

Example scan options:

```go
ScanOptions{
    MaxFileSize:      1024,
    RespectGitignore: true,
    ExcludedDirs: []string{
        "backend/generated",
    },
    ExcludedFiles: []string{
        ".env",
    },
}
```

### Tests to implement

**1. `TestScanProject_RelativePaths`**

Verify that file paths are stored relative to the project root and use forward slashes.

Expected examples:

```text
README.md
frontend/src/App.tsx
backend/main.go
```

No absolute paths should appear in `ProjectFile.Path`.

**2. `TestScanProject_MaxFileSize`**

Create a file larger than the configured maximum.

Verify:

- The file still appears in `ProjectInfo.Files`.
- Its `HashSkipped` field is true.
- Its `ContentHash` is empty.

Also verify that a smaller file is hashed normally.

**3. `TestScanProject_RelativeExclusions`**

Verify that:

- `backend/generated` is excluded.
- `backend/main.go` remains included.
- `.env` is excluded.
- Other unrelated files with the same names in different locations are not accidentally excluded.

**4. `TestScanProject_RootGitignore`**

Verify that:

- `debug.log` is excluded.
- `important.log` is included because of the negation rule.
- `README.md` remains included.

**5. `TestScanProject_NestedGitignore`**

Verify that `frontend/generated/api.ts` is excluded by the nested `.gitignore`.

Also verify that unrelated directories named `generated` are not excluded by that nested rule.

**6. `TestScanProject_GitignoreNegation`**

Verify that negation rules behave correctly within their applicable directory scope.

**7. `TestScanProject_MissingGitignore`**

Verify that scanning succeeds when no `.gitignore` file exists.

### Important testing considerations

- Use temporary directories rather than hardcoded machine paths.
- Create test files with `os.WriteFile`.
- Use `t.TempDir()` for automatic cleanup.
- Test both `RespectGitignore: true` and `false`.
- Check the actual contents of `ProjectInfo.Files`, not just whether the scanner returns an error.
- Test nested `.gitignore` behaviour and negation rules independently.

Do not move on to the indexer until the scanner's current behaviour is covered by tests.

## 8. Full Development Roadmap

### Milestone 1 — Complete the project scanner

- [x] Finish relative path exclusions.
- [x] Finish root `.gitignore` support.
- [x] Finish nested `.gitignore` support.
- [x] Verify wildcard and negation behaviour.
- [x] Verify maximum file size handling.
- [x] Add scanner tests.
- [x] Handle inaccessible files and directories appropriately.
- [x] Review symlink handling to avoid unintended traversal.
- [x] Ensure default exclusions cover common generated and dependency directories where appropriate.

**Deliverable:** A reliable project scanner that returns a structured project representation. *(Completed with 21 unit & integration tests passing)*

### Milestone 2 — Technology detection

Detect:

- [x] Programming languages.
- [x] Frameworks.
- [x] Package managers.
- [x] Dependencies.
- [x] Build tools.
- [x] Important configuration files.

Examples of files to inspect:

```text
package.json
go.mod
go.sum
Cargo.toml
requirements.txt
pyproject.toml
pubspec.yaml
pom.xml
build.gradle
```

Detection should use project files and their contents where appropriate, rather than relying only on file extensions.

**Deliverable:** `ProjectInfo` contains useful technology and dependency information.

### Milestone 3 — Implement the project indexer

The indexer:

- [x] Reads relevant source code files based on scanner output.
- [x] Extracts functions, methods, classes, interfaces, structs, constants, and variables across Go, TypeScript/JavaScript, and Python.
- [x] Records symbol locations (file path, line ranges, column ranges), signatures, containers, and docstrings.
- [x] Extracts import statements and tracks which files import which packages.
- [x] Provides fast in-memory query methods (`GetSymbolsByName`, `GetSymbolsByKind`, `GetFilesImporting`).
- [x] Makes project code searchable via ranked relevance search (`SearchSymbols`).
- [x] Supports incremental indexing and file updates via content hashes without re-indexing unchanged files.

**Deliverable:** A searchable project index that can provide useful code context. *(Completed with 6 comprehensive test suites passing; 34 tests total in repository)*

### Milestone 4 — Database and persistence

SQLite storage for project information, file structures, symbol indexes, and tasks:

- [x] Embedded SQLite using pure-Go `modernc.org/sqlite` (no CGO required).
- [x] Auto-migrations for tables: `projects`, `project_files`, `symbols`, `tasks`, `task_context`, `verification_rules`.
- [x] Indexed queries for fast lookups across project IDs, file paths, symbol names, and task statuses.
- [x] Foreign key cascade deletions across project hierarchies.
- [x] Repository layer for projects, files, symbol search/lookup, tasks, task contexts, and verification rules.

**Deliverable:** Project and task information survives application restarts. *(Completed with 6 unit & integration test suites passing; 40 tests total in repository)*

### Milestone 5 — Task management

Implement task creation and management:

- [x] Create tasks with title and project validation.
- [x] Edit tasks (titles, descriptions).
- [x] Delete tasks.
- [x] Change task status with finite state machine validation (`ValidateStateTransition`).
- [x] Associate tasks with projects.
- [x] Store task descriptions, linked context files/symbols, and verification rules.
- [x] Task filtering by status in `ListTasks`.
- [x] Verification criteria rule helpers (`CanCompleteTask`).

**Deliverable:** A functional task management backend. *(Completed with 7 unit & integration test suites passing; 47 tests total in repository)*

### Milestone 6 — Task-specific project exploration

Connect the task manager to the project indexer to build rich task context:

- [x] Task description analysis and weighted keyword extraction (`AnalyzeTask`).
- [x] Pattern scanners for file hints, exact symbols, and quoted code tokens.
- [x] Compound identifier splitting and stopword/noise filtering.
- [x] Ranked symbol search across `ProjectIndex` (`FindRelevantSymbols`).
- [x] Bounds-safe source code snippet extraction (`ExtractSnippet`).
- [x] Explorer service orchestrating exploration and SQLite persistence (`ExploreTask`).

**Deliverable:** Devboard can identify the parts of a project relevant to a task. *(Completed with 8 unit & integration test suites passing; 53 tests total in repository)*

### Milestone 7 — AI task planning and test generation

- [x] Provider-agnostic `LLMClient` interface and `MockClient` for reproducible testing (`internal/llm/client.go`).
- [x] Structured data models for planning and semantic evaluation (`internal/llm/types.go`).
- [x] Context-aware prompt generation for planning and code review/diff evaluation (`internal/llm/prompt.go`).
- [x] Markdown fence extraction and JSON sanitization (`CleanJSONResponse`).
- [x] Autonomous planner service orchestrating context exploration, plan generation, auto-rule saving, and diff evaluation (`internal/llm/planner.go`).
- [x] User customization support via `AddCustomRule`.

**Deliverable:** AI-assisted task planning and verification generation. *(Completed with 9 unit and integration test suites passing in `internal/llm`; 62 tests total across repository)*

### Milestone 8 — Filesystem watcher

- [x] Recursive directory monitoring with `fsnotify`, automatically skipping default noise directories (`.git`, `node_modules`, `.idea`, etc.) and custom exclusions (`internal/watcher/watcher.go`).
- [x] Operation classification (`ChangeCreate`, `ChangeModify`, `ChangeDelete`) including editor atomic swap handling via `fsnotify.Rename` (`classifyOp`).
- [x] Sliding-window timer debouncing to collapse rapid editor writes into unified change batches (`Start`).
- [x] Auto-registration of dynamically created directories.
- [x] Incremental updating and pruning of `ProjectIndex` without requiring full re-scans (`HandleBatch`).
- [x] Real-time task impact analysis identifying active tasks linked to modified files (`FindAffectedTasks`).
- [x] Event dispatches via `OnChange` and `OnTasksAffected` callbacks.

**Deliverable:** Devboard can react to changes in the user's project. *(Completed with 4 unit and integration test suites passing in `internal/watcher`; 66 tests total across repository)*

### Milestone 9 — Test runner and language extensions

- [x] Robust command parsing with quote-awareness (`"..."` and `'...'`) and whitespace normalization (`internal/runner/exec.go#SplitCommand`).
- [x] Safe process execution with `exec.CommandContext`, directory isolation, timeout safeguards, and stdout/stderr capture (`internal/runner/exec.go#ExecuteCommand`).
- [x] Verification rule runner evaluating exit codes and optional `ExpectedOutput` substrings (`internal/runner/runner.go#RunRule`).
- [x] Automated rule status updates (`VerificationPassed` / `VerificationFailed`) and `LastRunAt` SQLite persistence.
- [x] Batch task rule execution returning overall pass/fail status (`RunTaskRules`).
- [x] Multi-language de-duplicated check commands (`DefaultBuildCommand`).

**Deliverable:** A modular verification system that can run project tests. *(Completed with 8 unit and integration test suites passing in `internal/runner`; 74 tests total across repository)*

### Milestone 10 — Automatic task verification

- [x] End-to-end task verification orchestrator linking watcher, runner, and tasks (`internal/verifier/verifier.go`).
- [x] Strict state machine compliance (`todo` -> `in_progress` -> `verifying` -> `completed` / `in_progress`).
- [x] Configurable completion policies (`AutoTransition`, `RequireRulesToComplete`).
- [x] Optional LLM verification evaluation via `llm.Planner`.
- [x] Batch verification for affected tasks (`VerifyAffectedTasks`).
- [x] Event hook integration via `AttachWatcher` responding to filesystem changes.

**Deliverable:** Tasks can be verified against actual project changes. *(Completed with 9 unit and integration tests passing in `internal/verifier`; 83 tests total across repository)*

### Milestone 11 — AI feedback and failure explanations

- [x] Structured diagnostic feedback models (`FailureExplanationRequest`, `FailureExplanationResponse` in `internal/llm/types.go`).
- [x] Context-aware debugging prompt generation with strict JSON schema (`BuildFailureExplanationPrompt` in `internal/llm/prompt.go`).
- [x] Provider-agnostic LLM interface method and mock support (`ExplainFailure` in `internal/llm/client.go`).
- [x] Planner orchestration mapping test execution results to diagnostic requests (`ExplainFailure` in `internal/llm/planner.go`).
- [x] Verifier integration populating `result.FailureExplanation` whenever test execution fails (`internal/verifier/verifier.go`).

**Deliverable:** Useful AI feedback tied to real verification results. *(Completed with 4 unit & integration test suites passing in `internal/llm` and `internal/verifier`; 139 tests total across repository)*

### Milestone 12 — Wails frontend integration

- [x] Full Go backend integration with Wails runtime in `app.go`.
- [x] Project selection, persistence, scanning, and indexing via Wails IPC (`OpenProject`, `ListProjects`, `GetActiveProject`).
- [x] Real-time filesystem watcher connected to verifier with reactive UI updates (`task:status_changed` Wails events).
- [x] Dedicated, separated modals for Open Project (`NewProjectModal.tsx`) and Task Creation (`NewTaskModal.tsx`).
- [x] Enhanced responsive Sidebar with live Project Switcher and navigation tabs (`Sidebar.tsx`).
- [x] Rich task cards with status badges (`todo`, `in_progress`, `verifying`, `completed`, `failed`), interactive test verification triggers (`VerifyTask`), and expandable AI failure explanation diagnostic drawers (`Overview.tsx`).
- [x] Clean frontend compilation and complete executable binary generation with `wails build`.

**Deliverable:** A usable desktop application. *(Completed; built production executable at `build/bin/toodle.exe`)*

### Milestone 13 — Settings, API configuration & production build

- [x] SQLite `settings` table with key-value persistence (`internal/storage/settings.go`).
- [x] Live `GeminiClient` HTTP client implementation for AI planning and evaluation (`internal/llm/gemini.go`).
- [x] Settings modal in frontend UI for managing API keys, models, and preferences (`frontend/src/component/settingsModal.tsx`).
- [x] Real-time task evaluation animations: top scanline beam (`animate-scanline`), ambient amber glow (`animate-pulse-glow`), and dual-ring radar spinner on verifying cards.
- [x] Production application packaging with `wails build` generating `build/bin/toodle.exe`.

**Deliverable:** A stable, production-ready Devboard release with live API configuration.

### Milestone 14 — Global hotkey verification trigger

Enable manual verification triggering from anywhere on the OS:
- [x] Register system-level global hotkey (`Alt+V`) that triggers verification even when Devboard is minimized or out of focus.
- [x] Win32 `RegisterHotKey` loop implemented on dedicated goroutine in `internal/hotkey/hotkey_windows.go`.
- [x] Scaffolding integrated: `App.TriggerVerification()` in `app.go` and in-app hotkey listener.

**Deliverable:** System-wide instant verification trigger (`Alt+V`).

### Milestone 15 — Desktop system notifications

Configurable notifications for background verification results:
- [x] Native OS desktop notifications when background tasks complete or fail via PowerShell WinRT toast API (`internal/notifier/notifier_windows.go`).
- [x] Configurable notification toggle switches in Settings with smooth transitions and animated track/knob.
- [x] Web Audio chimes for in-app toasts (rising arpeggio on success, gentle descending tone on failure).
- [x] Integrated into `app.go` `OnTaskVerified` reading SQLite settings (`notify_complete`, `notify_failure`, `notify_system`).

**Deliverable:** Real-time desktop alerts on verification outcomes with customizable settings switches.

### Milestone 16 — Autonomous daily task generation (AI Goal-to-Tasks Planner)

AI-assisted task synthesis from high-level developer goals:
- [x] Developer inputs plain English goals for the day (e.g., "Implement user authentication with JWT and refresh tokens").
- [x] Devboard inspects project codebase structure, language, AST symbols, and existing tasks.
- [x] `internal/llm/planner.go` constructs rich context prompt and calls Gemini API (`GenerateDailyTasks`) or fallback mock planner.
- [x] Backend decomposes goal into modular tasks with titles, descriptions, target files, and build/test verification commands.
- [x] Interactive two-step review modal (`frontend/src/component/generateTasksModal.tsx`) allowing developers to select/deselect tasks, edit titles/descriptions/commands, and import them in one batch into the project.
- [x] Main viewport header includes "✨ Plan with AI" button next to "+ New Task".
- [x] Kanban toolbar kept minimal (redundant task creation buttons removed; action buttons consolidated in main viewport header).

**Deliverable:** Automated AI task decomposition connected to the codebase with one-click import into Devboard.

### Milestone 17 — Miniboard Floating Companion (Spotify-style Miniplayer)

Compact floating always-on-top companion window:
- [x] Window state manager (`SetMiniboardMode`, `ToggleMiniboard`, `IsMiniboardMode`) resizing to 360x580 at bottom-right corner with `WindowSetAlwaysOnTop(true)`.
- [x] Global system-wide hotkey `Alt+M` registered in `internal/hotkey/hotkey_windows.go` to toggle Miniboard from anywhere.
- [x] 3-task focus funnel: displays at most 3 active tasks for the active project; as tasks complete, backlog tasks automatically funnel in.
- [x] Dedicated Completed tab for the active project with `✓ Verified` badges and expandable AI review feedback.
- [x] Dual settings integration: "Auto-open on verify" setting toggle switch accessible in both the full Settings modal and inside the Miniboard itself.
- [x] Full functionality in miniature: manual `► Verify` buttons, error log boxes, `✨ Ask AI` diagnostics, and quick `+ New Task` input.

**Deliverable:** Floating, always-on-top Miniboard companion for single active project focus.

## 9. Important Architectural Decisions

### Keep deterministic operations outside the LLM

Go should handle:

- Filesystem traversal.
- File hashing.
- Exclusion rules.
- Project indexing.
- Change detection.
- Test execution.
- Task status persistence.

The LLM should handle:

- Understanding task descriptions.
- Reasoning about code.
- Suggesting implementation plans.
- Generating verification criteria.
- Explaining failures.

This separation makes the application more predictable and easier to debug.

### Do not send entire projects to the AI

Use the project index to retrieve relevant files and code sections. Only provide the AI with the context it needs for a particular task.

### Keep the indexer independent of task management

The indexer should understand the codebase regardless of which tasks exist. The explorer should use the indexer to retrieve context for individual tasks.

### Build incrementally

Do not implement all the proposed architecture at once. Complete and test each milestone before introducing unnecessary complexity.

## 10. Instructions for the Next Agent

The immediate priority is to continue the work in `internal/project`.

Current state:

- Devboard is a Go + Wails 2 + React/TypeScript desktop application.
- The project exploration engine is under development.
- The project scanner is the current focus.
- Relative paths and configurable exclusions are being implemented.
- `.gitignore` support is the latest feature under development.
- `github.com/go-git/go-git/v5` has been installed successfully.
- The indexer has **not** been implemented.
- SQLite persistence, task management, AI integration, watcher, and test runner are future milestones.

### Current State & Completed Features

- **Devboard Core:** Full Go + Wails 2 + React/TypeScript desktop architecture.
- **Milestone 1-8:** Scanner, indexer, explorer, tasks manager, watcher, runner, and SQLite storage completed and fully tested.
- **Milestone 9-13:** Gemini LLM integration with automatic verification and prompt engineering.
- **Tasks Kanban View:** Cross-project Kanban board where tasks for each project are displayed in vertical columns, with instant search, status filtering (`All`, `In Progress`, `Completed`, `Failed`), on-card manual verification, build error display, and on-demand AI diagnostics.
- **UI & Contrast Refinement:** Resolved sidebar 50% opacity issue (`slideFadeIn` fixed to 100%), improved navigation button contrast, and aligned radio options in Devboard Settings.
- **Trigger Modes:** Settings option for automatic verification on file save vs. manual verification only.
- **Milestone 14 Completed:** OS-level global hotkey listener (`Alt+V`) implemented via Windows `RegisterHotKey` in `internal/hotkey`. Triggers task verification across active projects even when Devboard is unfocused or minimized.
- **Kanban Card Bounds & Vertical Flex Fix:** Resolved card height squashing on smaller window heights by adding `shrink-0` and `min-h-fit` to `KanbanTaskCard`. Cards retain their full vertical height and padding, `mt-auto` pins the footer cleanly, and the column smoothly scrolls (`overflow-y-auto`) rather than truncating/cutting off card footers.

- **Milestone 15 Completed:** Native Windows desktop toast notification system implemented in `internal/notifier`. Automatically alerts the developer when tasks pass (`✓ Task Completed`) or fail (`⚠️ Task Needs Attention`) in the background. Includes SQLite-persisted settings toggles (`notify_complete`, `notify_failure`, `notify_system`, `notify_sound`) in Devboard Settings and synthesized Web Audio chimes for in-app toasts.

- **Milestone 16 Completed:** Autonomous Daily Task Generation (AI Goal-to-Tasks Planner). Developers can describe high-level daily goals in plain English; Gemini analyzes the project context, symbols, and languages to synthesize granular tasks with automated verification commands, which can be previewed, customized, and imported directly to the board.
- **Pragmatic AI Reviewer Guidelines:** Updated task completion evaluation prompts (`internal/llm/prompt.go`) to prevent pedantic rejections. The AI reviewer is explicitly instructed to never penalize developers for implementing features ahead of time (working ahead / doing calculations early), to accept natural string/naming variations and synonyms (e.g. "addition" vs "add"), and to default to passing when core functional progress is delivered.
- **Decoupled Viewport Top Header & Content Box:** Separated the top header row (`Calculator / Tasks Kanban`, `✨ Plan with AI`, `+ New Task`) from the main content viewport box (`frontend/src/component/viewport.tsx`). The top header row remains fixed at `left-80 right-3 top-3` alongside the `DEVBOARD` title box, ensuring project breadcrumbs never slide behind the `DEVBOARD` title when the sidebar is toggled. The main viewport box below it (`top-[68px] bottom-3 right-3`) smoothly expands from `left-80` to `left-3` to use full screen width.
- **Milestone 17 Completed:** Miniboard Floating Companion (Spotify-style Miniplayer). Developers can toggle a compact 360x580 always-on-top floating Kanban window (`Alt+M` or header button). Limits visible tasks to a 3-task focus funnel, auto-funnels backlog tasks as tasks complete, provides a dedicated Completed tab, and includes the "Auto-open on verify" setting directly inside both the Miniboard and the full Settings modal.

---

**Current development position:** Milestones 1 through 17 fully implemented, verified, and compiled.

**Project name:** Devboard.