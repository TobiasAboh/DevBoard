package project

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	gitignore "github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

// HashFile computes a SHA-256 hash of the file at the given path by streaming
// its contents through the hasher, keeping memory usage low regardless of file
// size.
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

// ScanProject walks the project directory tree rooted at root and returns a
// ProjectInfo describing the structure. It applies default and user-defined
// exclusion rules, optionally respects .gitignore files (root and nested),
// and handles symlinks and inaccessible paths gracefully.
func ScanProject(name string, root string, options ScanOptions) (ProjectInfo, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return ProjectInfo{}, fmt.Errorf("failed to resolve root path: %w", err)
	}

	rules, err := GetExcluded(options)
	if err != nil {
		return ProjectInfo{}, fmt.Errorf("failed to parse exclusion rules: %w", err)
	}

	// Collect gitignore patterns from root and nested .gitignore files.
	var gitPatterns []gitignore.Pattern
	var matcher gitignore.Matcher

	if options.RespectGitIgnore {
		patterns, err := ReadGitIgnore(absRoot, nil)
		if err != nil {
			return ProjectInfo{}, fmt.Errorf("failed to read root .gitignore: %w", err)
		}
		gitPatterns = append(gitPatterns, patterns...)
		matcher = gitignore.NewMatcher(gitPatterns)
	}

	projectInfo := ProjectInfo{Name: name, RootPath: absRoot, ScannedAt: time.Now()}

	err = filepath.WalkDir(absRoot, func(currentPath string, d fs.DirEntry, err error) error {

		// ---- Handle walk errors (inaccessible paths) ----
		if err != nil {
			relPath, relErr := filepath.Rel(absRoot, currentPath)
			if relErr != nil {
				relPath = currentPath
			}
			relPath = filepath.ToSlash(relPath)

			projectInfo.SkippedPaths = append(projectInfo.SkippedPaths, SkippedPath{
				Path:   relPath,
				Reason: fmt.Sprintf("inaccessible: %v", err),
			})

			// Skip the directory subtree if the entry is a directory.
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		relativePath, err := filepath.Rel(absRoot, currentPath)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}
		relativePath = filepath.ToSlash(relativePath)

		// Skip the root directory entry itself.
		if relativePath == "." {
			return nil
		}

		// ---- Handle symlinks ----
		if d.Type()&fs.ModeSymlink != 0 {
			return handleSymlink(currentPath, relativePath, d, options, &projectInfo)
		}

		// ---- Apply user-defined exclusion rules ----
		if d.IsDir() {
			if matchesExclusion(rules.Dirs, relativePath) {
				return filepath.SkipDir
			}
		} else {
			if matchesExclusion(rules.Files, relativePath) {
				return nil
			}
		}

		// ---- Apply .gitignore patterns ----
		if options.RespectGitIgnore && matcher != nil {
			pathComponents := strings.Split(relativePath, "/")
			if matcher.Match(pathComponents, d.IsDir()) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		// ---- Process directories ----
		if d.IsDir() {
			// Read nested .gitignore if present and add its patterns.
			if options.RespectGitIgnore {
				domain := strings.Split(relativePath, "/")
				patterns, readErr := ReadGitIgnore(
					filepath.Join(absRoot, relativePath),
					domain,
				)
				if readErr != nil {
					return fmt.Errorf("failed to read .gitignore in %s: %w", relativePath, readErr)
				}
				if len(patterns) > 0 {
					gitPatterns = append(gitPatterns, patterns...)
					matcher = gitignore.NewMatcher(gitPatterns)
				}
			}
			projectInfo.Directories = append(projectInfo.Directories, relativePath)
			return nil
		}

		// ---- Process files ----
		info, err := d.Info()
		if err != nil {
			projectInfo.SkippedPaths = append(projectInfo.SkippedPaths, SkippedPath{
				Path:   relativePath,
				Reason: fmt.Sprintf("failed to get file info: %v", err),
			})
			return nil
		}

		projectFile := ProjectFile{
			Path:         relativePath,
			Name:         d.Name(),
			Extension:    filepath.Ext(currentPath),
			Size:         info.Size(),
			LastModified: info.ModTime(),
		}

		if options.MaxFileSize > 0 && info.Size() > options.MaxFileSize {
			projectFile.HashSkipped = true
		} else {
			contentHash, hashErr := HashFile(currentPath)
			if hashErr != nil {
				projectInfo.SkippedPaths = append(projectInfo.SkippedPaths, SkippedPath{
					Path:   relativePath,
					Reason: fmt.Sprintf("failed to hash: %v", hashErr),
				})
				return nil
			}
			projectFile.ContentHash = contentHash
		}

		projectInfo.Files = append(projectInfo.Files, projectFile)
		return nil
	})

	if err != nil {
		return ProjectInfo{}, fmt.Errorf("failed to scan project: %w", err)
	}

	if !options.SkipTechDetection {
		tech := DetectTechnologies(absRoot, projectInfo.Files)
		projectInfo.Languages = tech.Languages
		projectInfo.Frameworks = tech.Frameworks
		projectInfo.BuildTools = tech.BuildTools
		projectInfo.PackageManagers = tech.PackageManagers
		projectInfo.Dependencies = tech.Dependencies
		projectInfo.ConfigFiles = tech.ConfigFiles
	}

	return projectInfo, nil
}

// handleSymlink processes a symlink entry encountered during the walk.
// With FollowSymlinks disabled, it records the path and skips. With
// FollowSymlinks enabled, it resolves file symlinks and processes them
// using the target's metadata, but always skips directory symlinks to
// prevent infinite cycles.
func handleSymlink(
	currentPath string,
	relativePath string,
	d fs.DirEntry,
	options ScanOptions,
	projectInfo *ProjectInfo,
) error {
	if !options.FollowSymlinks {
		projectInfo.SkippedPaths = append(projectInfo.SkippedPaths, SkippedPath{
			Path:   relativePath,
			Reason: "symlink (FollowSymlinks disabled)",
		})
		return nil
	}

	// Resolve the symlink target.
	targetInfo, statErr := os.Stat(currentPath)
	if statErr != nil {
		projectInfo.SkippedPaths = append(projectInfo.SkippedPaths, SkippedPath{
			Path:   relativePath,
			Reason: fmt.Sprintf("broken symlink: %v", statErr),
		})
		return nil
	}

	// Never follow directory symlinks to avoid cycles.
	if targetInfo.IsDir() {
		projectInfo.SkippedPaths = append(projectInfo.SkippedPaths, SkippedPath{
			Path:   relativePath,
			Reason: "directory symlink (skipped to avoid cycles)",
		})
		return nil
	}

	// Process symlinked file using the target's metadata.
	projectFile := ProjectFile{
		Path:         relativePath,
		Name:         d.Name(),
		Extension:    filepath.Ext(currentPath),
		Size:         targetInfo.Size(),
		LastModified: targetInfo.ModTime(),
	}

	if options.MaxFileSize > 0 && targetInfo.Size() > options.MaxFileSize {
		projectFile.HashSkipped = true
	} else {
		contentHash, hashErr := HashFile(currentPath)
		if hashErr != nil {
			projectInfo.SkippedPaths = append(projectInfo.SkippedPaths, SkippedPath{
				Path:   relativePath,
				Reason: fmt.Sprintf("failed to hash symlink target: %v", hashErr),
			})
			return nil
		}
		projectFile.ContentHash = contentHash
	}

	projectInfo.Files = append(projectInfo.Files, projectFile)
	return nil
}
