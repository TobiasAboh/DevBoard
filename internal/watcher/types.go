package watcher

import (
	"time"
)

type ChangeType string

const (
	ChangeCreate ChangeType = "create"
	ChangeModify ChangeType = "modify"
	ChangeDelete ChangeType = "delete"
)

type FileChangeEvent struct {
	Path      string
	FullPath  string
	Type      ChangeType
	Timestamp time.Time
}

type WatcherOptions struct {
	DebounceDuration time.Duration
	Exclusions       []string
}
