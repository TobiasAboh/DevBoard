//go:build !windows

package hotkey

import (
	"context"
	"log"
)

// Start is a fallback for non-Windows platforms.
func Start(ctx context.Context, onVerify Handler, onMiniboard ...Handler) *Listener {
	log.Printf("[GlobalHotkey] Global hotkeys not supported on this platform")
	return &Listener{}
}
