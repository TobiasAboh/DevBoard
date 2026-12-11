package hotkey

import (
	"context"
	"testing"
	"time"
)

func TestHotkeyStartAndStop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	triggered := false
	l := Start(ctx, func() {
		triggered = true
	})

	if l == nil {
		t.Fatal("expected non-nil listener")
	}

	// Wait 100ms
	time.Sleep(100 * time.Millisecond)

	// Stop the listener
	l.Stop()

	// Wait 100ms for shutdown
	time.Sleep(100 * time.Millisecond)

	_ = triggered
}
