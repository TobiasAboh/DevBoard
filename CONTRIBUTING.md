# Contributing to Devboard

Thank you for your interest in contributing to **Devboard**!

## Getting Started

1. Fork the repository and clone your fork:
   ```bash
   git clone https://github.com/<your-username>/DevBoard.git
   cd DevBoard
   ```
2. Install prerequisites:
   - **Go 1.24+**
   - **Node.js 20+**
   - **Wails CLI v2** (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
3. Start the desktop app in live-reload mode:
   ```bash
   wails dev
   ```

## Running Checks

Before opening a pull request, verify that backend tests and the frontend build pass:

```bash
go test ./...
npm --prefix frontend run build
```

## Pull Request Guidelines

- Keep pull requests focused on a single feature, improvement, or bug fix.
- Add or update unit tests in `internal/...` when modifying Go backend logic.
- Avoid committing local databases (`*.db`), API keys, or compiled binaries.
- Include screenshots or short clips for UI changes when helpful.

## Reporting Issues

- For bugs, include your OS, steps to reproduce, and any error output.
- For feature ideas, describe the workflow problem you are trying to solve.
