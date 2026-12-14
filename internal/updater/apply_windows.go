//go:build windows

package updater

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	modShell32       = syscall.NewLazyDLL("shell32.dll")
	procShellExecute = modShell32.NewProc("ShellExecuteW")
)

const (
	swShowNormal = 1
	errCancelled = syscall.Errno(1223) // ERROR_CANCELLED
)

func launchElevated(exePath string) error {
	verbPtr, err := syscall.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	filePtr, err := syscall.UTF16PtrFromString(exePath)
	if err != nil {
		return err
	}
	dirPtr, err := syscall.UTF16PtrFromString(filepath.Dir(exePath))
	if err != nil {
		return err
	}

	ret, _, callErr := procShellExecute.Call(
		0,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(filePtr)),
		0,
		uintptr(unsafe.Pointer(dirPtr)),
		swShowNormal,
	)
	if ret <= 32 {
		if ret == 5 || callErr == errCancelled {
			return fmt.Errorf("administrator permission was canceled")
		}
		if callErr != nil && callErr != syscall.Errno(0) {
			return fmt.Errorf("failed to launch installer (code %d): %w", ret, callErr)
		}
		return fmt.Errorf("failed to launch installer (ShellExecute code %d)", ret)
	}
	return nil
}

func detectInstalledWindowsBuild() bool {
	exePath, err := os.Executable()
	if err != nil {
		return false
	}
	dir := filepath.Dir(exePath)
	if _, err := os.Stat(filepath.Join(dir, "uninstall.exe")); err == nil {
		return true
	}
	lower := strings.ToLower(exePath)
	return strings.Contains(lower, `\program files`) || strings.Contains(lower, `\appdata\local\programs\`)
}

func escapePowerShellSingleQuoted(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func applyUpdate(downloadedPath, assetName string) (bool, error) {
	lowerName := strings.ToLower(assetName)

	// Case 1: NSIS Installer — launch via ShellExecuteW ("runas") to trigger UAC cleanly
	if strings.Contains(lowerName, "installer") {
		if err := launchElevated(downloadedPath); err != nil {
			return false, err
		}
		return true, nil
	}

	// Case 2: Portable executable — replace current executable after exit and relaunch
	currentExe, err := os.Executable()
	if err != nil {
		return false, fmt.Errorf("failed to resolve current executable path: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(currentExe); err == nil {
		currentExe = resolved
	}

	// If running via `go run` from a temporary go-build directory, launch the downloaded binary directly
	lowerExe := strings.ToLower(currentExe)
	if strings.Contains(lowerExe, `go-build`) {
		cmd := exec.Command(downloadedPath)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CreationFlags: 0x00000008, // DETACHED_PROCESS
		}
		if err := cmd.Start(); err != nil {
			return false, fmt.Errorf("failed to launch updated binary: %w", err)
		}
		return true, nil
	}

	scriptPath := filepath.Join(filepath.Dir(downloadedPath), "apply-update.ps1")
	pid := os.Getpid()
	psScript := fmt.Sprintf(`
$ErrorActionPreference = 'SilentlyContinue'
$targetPid = %d
$src = '%s'
$dst = '%s'

try {
    Wait-Process -Id $targetPid -Timeout 15
} catch {}

Start-Sleep -Milliseconds 350

$copied = $false
for ($i = 0; $i -lt 15; $i++) {
    try {
        Copy-Item -LiteralPath $src -Destination $dst -Force -ErrorAction Stop
        $copied = $true
        break
    } catch {
        Start-Sleep -Milliseconds 400
    }
}

if ($copied) {
    Start-Process -FilePath $dst
    Remove-Item -LiteralPath $src -Force -ErrorAction SilentlyContinue
}
Remove-Item -LiteralPath $MyInvocation.MyCommand.Path -Force -ErrorAction SilentlyContinue
`, pid, escapePowerShellSingleQuoted(downloadedPath), escapePowerShellSingleQuoted(currentExe))

	if err := os.WriteFile(scriptPath, []byte(psScript), 0o700); err != nil {
		return false, fmt.Errorf("failed to write updater helper script: %w", err)
	}

	cmd := exec.Command(
		"powershell",
		"-NoProfile",
		"-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-WindowStyle", "Hidden",
		"-File", scriptPath,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000 | 0x00000008, // CREATE_NO_WINDOW | DETACHED_PROCESS
	}
	if err := cmd.Start(); err != nil {
		return false, fmt.Errorf("failed to start updater script: %w", err)
	}

	return true, nil
}
