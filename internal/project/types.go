package project

import "time"

// ProjectInfo holds the results of scanning a project directory.
type ProjectInfo struct {
	Name            string
	RootPath        string
	Languages       []string
	Frameworks      []string
	BuildTools      []string
	PackageManagers []string
	Dependencies    []string
	ConfigFiles     []string
	Files           []ProjectFile
	Directories     []string
	SkippedPaths    []SkippedPath
	ScannedAt       time.Time
}

// ProjectFile describes a single file discovered during a project scan.
type ProjectFile struct {
	Path         string
	Name         string
	Extension    string
	Size         int64
	LastModified time.Time
	ContentHash  string
	HashSkipped  bool
}

// SkippedPath records a file or directory that was encountered during
// scanning but could not be processed (permission errors, symlinks, etc.).
type SkippedPath struct {
	Path   string
	Reason string
}

// DetectionResult contains technologies, dependencies, and tools detected
// in a project.
type DetectionResult struct {
	Languages       []string
	Frameworks      []string
	BuildTools      []string
	PackageManagers []string
	Dependencies    []string
	ConfigFiles     []string
}

// Project represents a persisted project record.
type Project struct {
	ID        string
	Name      string
	RootPath  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ScanOptions controls the behaviour of ScanProject.
type ScanOptions struct {
	MaxFileSize         int64
	RespectGitIgnore    bool
	FollowSymlinks      bool
	NoDefaultExclusions bool
	SkipTechDetection   bool
	ExcludeDirs         []string
	ExcludeFiles        []string
}
