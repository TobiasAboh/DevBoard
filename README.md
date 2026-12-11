<div align="center">

# Devboard

**Tasks that know when your code is done.**

A local-first desktop task manager for developers that reads your codebase, generates step-by-step tasks with AI, and automatically verifies them as you save code.

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Wails v2](https://img.shields.io/badge/Wails-v2-DF0000)](https://wails.io/)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](https://react.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-10b981.svg)](LICENSE)

</div>

---

## Features

- **Taskman AI Planner** — Describe what you want to build and generate priority-ordered, step-by-step tasks mapped to real files and test commands in your repo.
- **Auto-Verification on Save** — A `.gitignore`-aware Go filesystem watcher detects code changes, runs build/test checks silently in the background, and verifies completion with deterministic checks + AI code review.
- **AI Failure Diagnosis** — Inspect raw compiler or test failures inline, or click **Ask AI** to pinpoint the root cause, suspected file, and suggested fix.
- **Miniboard Focus Funnel (`Alt+M`)** — Toggle a compact, always-on-top HUD showing at most 3 active tasks. Completed tasks celebrate and funnel the next task in automatically.
- **Multi-Project Overview & Kanban** — Manage multiple local repositories side-by-side with live metrics, filters, and structured task cards.
- **Local-First & Lightweight** — Native Wails 2 desktop binary (~17 MB) backed by local SQLite. Bring your own Gemini API key.

---

## Download

Visit the **[Devboard Website](https://tobiasaboh.github.io/DevBoard/)** or download pre-built binaries for **Windows**, **macOS**, and **Linux** directly from [GitHub Releases](https://github.com/TobiasAboh/DevBoard/releases/latest).

---

## Quick Start

1. Launch **Devboard**.
2. Click **+** in the sidebar to open a local project folder.
3. Open **Settings (⚙)** and add your free [Google Gemini API key](https://aistudio.google.com/apikey) to enable Taskman planning, AI code review verdicts, and AI failure diagnosis.
4. Click **✨ Taskman** to generate tasks (or **+ New Task** to add one manually), then code in your editor—Devboard verifies tasks automatically on save.

---

## Keyboard Shortcuts

| Shortcut | Action |
|---|---|
| `Alt + M` | Toggle Miniboard floating HUD |
| `Alt + V` | Trigger verification for active tasks |
| `Ctrl + Shift + V` | Trigger verification for the active project |

---

## Building from Source

### Prerequisites

- [Go 1.24+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation):
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
- *(Linux only)* `libgtk-3-dev` and `libwebkit2gtk-4.0-dev`
- *(Windows NSIS installer optional)* [NSIS](https://nsis.sourceforge.io/)

### Run in Development Mode

```bash
git clone https://github.com/TobiasAboh/DevBoard.git
cd DevBoard
wails dev
```

### Build Production Binary

```bash
# Standalone binary (output in build/bin/)
wails build

# Windows portable + NSIS installer
wails build -nsis
```

### Run Tests

```bash
go test ./...
npm --prefix frontend run build
```

---

## Project Structure

```text
├── app.go                   # Wails application bindings & event orchestration
├── main.go                  # Desktop window entrypoint
├── internal/
│   ├── project/             # Repo scanner, .gitignore filtering & stack detection
│   ├── indexer/             # Incremental SHA-256 file & symbol indexer
│   ├── explorer/            # Task-relevant file & context retrieval
│   ├── tasks/               # Task lifecycle & priority ordering
│   ├── watcher/             # Real-time filesystem watcher
│   ├── runner/              # Silent cross-platform build/test runner
│   ├── verifier/            # Deterministic + AI verification pipeline
│   ├── llm/                 # Gemini client, prompts & Taskman planner
│   ├── hotkey/              # Global OS-level hotkeys (Alt+M, Alt+V)
│   ├── notifier/            # Desktop notifications
│   └── storage/             # Local SQLite database & settings
├── frontend/                # React + TypeScript + Tailwind CSS desktop UI
├── website/                 # Static product landing page
└── .github/workflows/       # CI and multi-OS release automation
```

---

## Creating a Release

Releases are automated via GitHub Actions ([`.github/workflows/release.yml`](.github/workflows/release.yml)). Push a semver tag to build and publish binaries for Windows, macOS, and Linux:

```bash
git tag v0.1.0
git push origin v0.1.0
```

---

## Contributing

Contributions, bug reports, and feature ideas are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) to get started.

## License

Licensed under the [MIT License](LICENSE).
