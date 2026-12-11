package hotkey

import "context"

// Handler is the callback invoked when the global hotkey is pressed.
type Handler func()

// Listener manages the background OS-level global hotkey listener.
type Listener struct {
	cancel context.CancelFunc
}

// Stop unregisters the hotkey and stops the listener.
func (l *Listener) Stop() {
	if l != nil && l.cancel != nil {
		l.cancel()
	}
}
