package indexingengine

import (
	"context"
	"fmt"
	// "github.com/wailsapp/wails/v2/pkg/runtime"
)

type Watcher struct {
	ctx context.Context
}

func NewWatcher() *Watcher {
	return &Watcher{}
}

func (w *Watcher) StartWatcher(path string) {
	fmt.Println("Starting Watcher")
}
