package runner

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var ignoredDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	".turbo":       true,
	"dist":         true,
	"build":        true,
	".next":        true,
	"target":       true,
	"bin":          true,
	"obj":          true,
	".venv":        true,
	"venv":         true,
	".idea":        true,
	".vscode":      true,
}

var filePathRegex = regexp.MustCompile(`[a-zA-Z0-9_\-\./\\]+\.[a-zA-Z0-9]+`)

// ExtractFilePathsFromText extracts potential file paths or source file references
// mentioned in descriptions, titles, or backticked strings.
func ExtractFilePathsFromText(text string) []string {
	if text == "" {
		return nil
	}
	matches := filePathRegex.FindAllString(text, -1)
	var result []string
	seen := make(map[string]bool)
	for _, m := range matches {
		cleaned := strings.Trim(m, "`'\",;:()")
		cleaned = filepath.Clean(cleaned)
		if cleaned != "." && cleaned != "/" && cleaned != "\\" && !seen[cleaned] {
			// Check if it has a file extension or directory slash
			if strings.Contains(cleaned, ".") || strings.Contains(cleaned, "/") || strings.Contains(cleaned, "\\") {
				result = append(result, cleaned)
				seen[cleaned] = true
			}
		}
	}
	return result
}

// FindModuleRoots scans projectRoot for directories containing the specified manifest file
// (e.g. "go.mod", "Cargo.toml", "package.json", "pyproject.toml").
// Common noisy directories (node_modules, .git, vendor, etc.) are ignored.
func FindModuleRoots(projectRoot string, manifestName string) []string {
	var roots []string
	manifestLower := strings.ToLower(manifestName)

	_ = filepath.Walk(projectRoot, func(currentPath string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			base := filepath.Base(currentPath)
			if ignoredDirs[base] {
				return filepath.SkipDir
			}
			return nil
		}

		if strings.ToLower(info.Name()) == manifestLower {
			roots = append(roots, filepath.Dir(currentPath))
		}
		return nil
	})

	return roots
}

// FindNearestAncestorWith walks upward from startDir towards stopDir, looking for any of the target manifest files.
// Returns the directory containing the manifest, or "" if not found.
func FindNearestAncestorWith(startDir string, stopDir string, targetManifests ...string) string {
	curr, err := filepath.Abs(startDir)
	if err != nil {
		curr = startDir
	}
	stop, err := filepath.Abs(stopDir)
	if err != nil {
		stop = stopDir
	}

	for {
		for _, manifest := range targetManifests {
			target := filepath.Join(curr, manifest)
			if fi, err := os.Stat(target); err == nil && !fi.IsDir() {
				return curr
			}
		}

		if curr == stop || filepath.Dir(curr) == curr {
			break
		}
		curr = filepath.Dir(curr)
	}

	return ""
}

// ResolveWorkDirForCommand determines the most appropriate working directory
// in which to execute cmdStr. For monorepos or multi-module projects, it searches for
// the enclosing module/package directory for Go, Rust, Node, or Python based on context
// files, task description hints, or discovered module manifests.
func ResolveWorkDirForCommand(projectRoot string, cmdStr string, contextFiles []string, hints ...string) string {
	if projectRoot == "" {
		return ""
	}

	cmdTrimmed := strings.TrimSpace(cmdStr)
	if cmdTrimmed == "" {
		return projectRoot
	}

	parts, _ := SplitCommand(cmdTrimmed)
	if len(parts) == 0 {
		return projectRoot
	}
	exe := strings.ToLower(parts[0])

	// Aggregate all path hints
	var candidatePaths []string
	candidatePaths = append(candidatePaths, contextFiles...)
	for _, h := range hints {
		candidatePaths = append(candidatePaths, ExtractFilePathsFromText(h)...)
	}

	switch {
	case exe == "go":
		return resolveGoWorkDir(projectRoot, candidatePaths)
	case exe == "cargo":
		return resolveManifestWorkDir(projectRoot, candidatePaths, "Cargo.toml")
	case exe == "npm" || exe == "pnpm" || exe == "yarn" || exe == "bun" || exe == "npx":
		return resolveNodeWorkDir(projectRoot, candidatePaths)
	case exe == "python" || exe == "python3" || exe == "pytest" || exe == "poetry" || exe == "pipenv":
		return resolvePythonWorkDir(projectRoot, candidatePaths)
	default:
		// Generic fallback: check if any context path has a valid ancestor directory inside projectRoot
		for _, cp := range candidatePaths {
			absPath := cp
			if !filepath.IsAbs(absPath) {
				absPath = filepath.Join(projectRoot, cp)
			}
			dir := absPath
			if fi, err := os.Stat(absPath); err == nil && !fi.IsDir() {
				dir = filepath.Dir(absPath)
			}
			if fi, err := os.Stat(dir); err == nil && fi.IsDir() && strings.HasPrefix(dir, projectRoot) {
				return dir
			}
		}
		return projectRoot
	}
}

func resolveGoWorkDir(projectRoot string, candidatePaths []string) string {
	// 1. Try finding nearest go.mod from candidate file paths
	for _, cp := range candidatePaths {
		absPath := cp
		if !filepath.IsAbs(absPath) {
			absPath = filepath.Join(projectRoot, cp)
		}
		startDir := absPath
		if fi, err := os.Stat(absPath); err == nil && !fi.IsDir() {
			startDir = filepath.Dir(absPath)
		}
		if found := FindNearestAncestorWith(startDir, projectRoot, "go.mod"); found != "" {
			return found
		}
	}

	// 2. If projectRoot has go.mod or go.work, default to projectRoot
	if _, err := os.Stat(filepath.Join(projectRoot, "go.mod")); err == nil {
		return projectRoot
	}
	if _, err := os.Stat(filepath.Join(projectRoot, "go.work")); err == nil {
		return projectRoot
	}

	// 3. Project root lacks go.mod: scan for Go module roots in subdirectories
	moduleRoots := FindModuleRoots(projectRoot, "go.mod")
	if len(moduleRoots) == 1 {
		return moduleRoots[0]
	}
	if len(moduleRoots) > 1 {
		// Try to match candidate paths against module roots
		for _, m := range moduleRoots {
			for _, cp := range candidatePaths {
				normalizedCP := filepath.Clean(cp)
				normalizedM := filepath.Clean(m)
				if strings.Contains(normalizedCP, normalizedM) || strings.Contains(normalizedM, normalizedCP) {
					return m
				}
			}
		}
		return moduleRoots[0]
	}

	return projectRoot
}

func resolveManifestWorkDir(projectRoot string, candidatePaths []string, manifest string) string {
	// 1. Try nearest manifest from candidate paths
	for _, cp := range candidatePaths {
		absPath := cp
		if !filepath.IsAbs(absPath) {
			absPath = filepath.Join(projectRoot, cp)
		}
		startDir := absPath
		if fi, err := os.Stat(absPath); err == nil && !fi.IsDir() {
			startDir = filepath.Dir(absPath)
		}
		if found := FindNearestAncestorWith(startDir, projectRoot, manifest); found != "" {
			return found
		}
	}

	// 2. Check if projectRoot has the manifest
	if _, err := os.Stat(filepath.Join(projectRoot, manifest)); err == nil {
		return projectRoot
	}

	// 3. Scan subdirectories
	moduleRoots := FindModuleRoots(projectRoot, manifest)
	if len(moduleRoots) == 1 {
		return moduleRoots[0]
	}
	if len(moduleRoots) > 1 {
		for _, m := range moduleRoots {
			for _, cp := range candidatePaths {
				normalizedCP := filepath.Clean(cp)
				normalizedM := filepath.Clean(m)
				if strings.Contains(normalizedCP, normalizedM) || strings.Contains(normalizedM, normalizedCP) {
					return m
				}
			}
		}
		return moduleRoots[0]
	}

	return projectRoot
}

func resolveNodeWorkDir(projectRoot string, candidatePaths []string) string {
	// In monorepos (turbo, pnpm workspace), if candidate file points to a specific sub-package,
	// check if sub-package has package.json.
	for _, cp := range candidatePaths {
		absPath := cp
		if !filepath.IsAbs(absPath) {
			absPath = filepath.Join(projectRoot, cp)
		}
		startDir := absPath
		if fi, err := os.Stat(absPath); err == nil && !fi.IsDir() {
			startDir = filepath.Dir(absPath)
		}
		// If found in a subfolder before reaching projectRoot, prefer subfolder if root is not reached
		found := FindNearestAncestorWith(startDir, projectRoot, "package.json")
		if found != "" && found != projectRoot {
			return found
		}
	}

	if _, err := os.Stat(filepath.Join(projectRoot, "package.json")); err == nil {
		return projectRoot
	}

	moduleRoots := FindModuleRoots(projectRoot, "package.json")
	if len(moduleRoots) > 0 {
		return moduleRoots[0]
	}

	return projectRoot
}

func resolvePythonWorkDir(projectRoot string, candidatePaths []string) string {
	for _, cp := range candidatePaths {
		absPath := cp
		if !filepath.IsAbs(absPath) {
			absPath = filepath.Join(projectRoot, cp)
		}
		startDir := absPath
		if fi, err := os.Stat(absPath); err == nil && !fi.IsDir() {
			startDir = filepath.Dir(absPath)
		}
		if found := FindNearestAncestorWith(startDir, projectRoot, "pyproject.toml", "requirements.txt", "setup.py"); found != "" {
			return found
		}
	}

	if _, err := os.Stat(filepath.Join(projectRoot, "pyproject.toml")); err == nil {
		return projectRoot
	}
	if _, err := os.Stat(filepath.Join(projectRoot, "requirements.txt")); err == nil {
		return projectRoot
	}

	moduleRoots := FindModuleRoots(projectRoot, "pyproject.toml")
	if len(moduleRoots) > 0 {
		return moduleRoots[0]
	}

	return projectRoot
}

// AdjustCommandForWorkDir adjusts paths in cmdStr when executing inside workDir
// (e.g. when workDir is a subdirectory like "apps/api" inside projectRoot).
func AdjustCommandForWorkDir(projectRoot, workDir, cmdStr string) string {
	if projectRoot == "" || workDir == "" || projectRoot == workDir {
		return cmdStr
	}

	relDir, err := filepath.Rel(projectRoot, workDir)
	if err != nil || relDir == "." {
		return cmdStr
	}

	// Normalize relDir with forward slashes (e.g. "apps/api")
	relSlash := filepath.ToSlash(relDir)
	relSlash = strings.TrimPrefix(relSlash, "./")

	parts, err := SplitCommand(cmdStr)
	if err != nil || len(parts) == 0 {
		return cmdStr
	}

	exe := strings.ToLower(parts[0])
	isGoTest := exe == "go" && len(parts) > 1 && parts[1] == "test"

	var adjustedParts []string
	adjustedParts = append(adjustedParts, parts[0])

	for i := 1; i < len(parts); i++ {
		arg := parts[i]

		// Flags like -v, -run, etc. are preserved as-is
		if strings.HasPrefix(arg, "-") {
			adjustedParts = append(adjustedParts, arg)
			continue
		}

		// Normalize arg path
		normArg := filepath.ToSlash(arg)
		hasDotSlash := strings.HasPrefix(normArg, "./")
		normArg = strings.TrimPrefix(normArg, "./")

		if normArg == relSlash {
			if isGoTest {
				adjustedParts = append(adjustedParts, "./...")
			} else {
				adjustedParts = append(adjustedParts, ".")
			}
			continue
		}

		prefix := relSlash + "/"
		if strings.HasPrefix(normArg, prefix) {
			subPath := strings.TrimPrefix(normArg, prefix)
			if subPath == "..." {
				adjustedParts = append(adjustedParts, "./...")
			} else if isGoTest && strings.HasSuffix(subPath, ".go") {
				pkgDir := filepath.ToSlash(filepath.Dir(subPath))
				if pkgDir == "." || pkgDir == "" {
					adjustedParts = append(adjustedParts, ".")
				} else {
					adjustedParts = append(adjustedParts, "./"+pkgDir)
				}
			} else {
				if hasDotSlash || !strings.HasPrefix(subPath, ".") {
					adjustedParts = append(adjustedParts, "./"+subPath)
				} else {
					adjustedParts = append(adjustedParts, subPath)
				}
			}
			continue
		}

		if isGoTest && strings.HasSuffix(normArg, ".go") {
			pkgDir := filepath.ToSlash(filepath.Dir(normArg))
			if pkgDir == "." || pkgDir == "" {
				adjustedParts = append(adjustedParts, ".")
			} else {
				adjustedParts = append(adjustedParts, "./"+pkgDir)
			}
			continue
		}

		adjustedParts = append(adjustedParts, arg)
	}

	var sb strings.Builder
	for i, p := range adjustedParts {
		if i > 0 {
			sb.WriteString(" ")
		}
		if strings.Contains(p, " ") {
			sb.WriteString(`"` + p + `"`)
		} else {
			sb.WriteString(p)
		}
	}
	return sb.String()
}

// based on language hints in the task's context files, description, title, and project languages.
func InferTaskBuildCommands(projectRoot string, languages []string, taskTitle, taskDesc string, contextFiles []string) []string {
	combinedText := strings.ToLower(taskTitle + " " + taskDesc)
	for _, cf := range contextFiles {
		combinedText += " " + strings.ToLower(cf)
	}

	// 1. Check if the task is clearly associated with Go
	isGo := strings.Contains(combinedText, ".go") ||
		strings.Contains(combinedText, "golang") ||
		strings.Contains(combinedText, "go.mod") ||
		strings.Contains(combinedText, "apps/api") ||
		strings.Contains(combinedText, "backend")

	// 2. Check if the task is clearly associated with Rust
	isRust := strings.Contains(combinedText, ".rs") ||
		strings.Contains(combinedText, "cargo") ||
		strings.Contains(combinedText, "crates/")

	// 3. Check if the task is clearly associated with TypeScript / JavaScript / Frontend
	isNode := strings.Contains(combinedText, ".ts") ||
		strings.Contains(combinedText, ".tsx") ||
		strings.Contains(combinedText, ".js") ||
		strings.Contains(combinedText, ".jsx") ||
		strings.Contains(combinedText, "react") ||
		strings.Contains(combinedText, "next.js") ||
		strings.Contains(combinedText, "apps/web") ||
		strings.Contains(combinedText, "package.json")

	// 4. Check if the task is clearly associated with Python
	isPython := strings.Contains(combinedText, ".py") ||
		strings.Contains(combinedText, "pytest") ||
		strings.Contains(combinedText, "python") ||
		strings.Contains(combinedText, "pyproject.toml")

	// If specific language detected, return only the relevant command
	if isGo {
		if strings.Contains(combinedText, "test") {
			return []string{"go test ./..."}
		}
		return []string{"go build ./..."}
	}
	if isRust {
		if strings.Contains(combinedText, "test") {
			return []string{"cargo test"}
		}
		return []string{"cargo check"}
	}
	if isNode {
		return []string{"npm test"}
	}
	if isPython {
		return []string{"pytest"}
	}

	// If no specific language was detected from the task description/context:
	if len(languages) == 1 {
		return DefaultBuildCommand(languages)
	}

	if len(languages) > 1 {
		// If root has a package.json with scripts, npm test is a reasonable default
		if _, err := os.Stat(filepath.Join(projectRoot, "package.json")); err == nil {
			return []string{"npm test"}
		}
		// Otherwise use the first detected language to avoid conflicting commands
		return DefaultBuildCommand([]string{languages[0]})
	}

	return nil
}

