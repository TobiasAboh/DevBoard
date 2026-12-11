//go:build !windows

package notifier

import "log"

// Send is a stub for non-Windows platforms.
func Send(n Notification) error {
	log.Printf("[Notifier] Desktop notification: %s - %s", n.Title, n.Message)
	return nil
}
