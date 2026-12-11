//go:build windows

package runner

import (
	"os/exec"
	"syscall"
)

// SetSysProcAttr configures process attributes on Windows so that no console
// window (cmd.exe / conhost.exe) is spawned or flashed on screen.
func SetSysProcAttr(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags = 0x08000000 // CREATE_NO_WINDOW
}
