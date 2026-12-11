//go:build !windows

package runner

import "os/exec"

// SetSysProcAttr is a no-op on non-Windows platforms.
func SetSysProcAttr(cmd *exec.Cmd) {
	// No-op on POSIX/Linux/Darwin
}
