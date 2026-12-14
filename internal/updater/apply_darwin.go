//go:build darwin

package updater

import (
	"fmt"
	"os/exec"
)

func detectInstalledWindowsBuild() bool {
	return false
}

func applyUpdate(downloadedPath, assetName string) (bool, error) {
	// Open the downloaded .dmg in Finder so the user can drag DevBoard.app to Applications
	cmd := exec.Command("open", downloadedPath)
	if err := cmd.Start(); err != nil {
		return false, fmt.Errorf("failed to open update disk image: %w", err)
	}
	return false, nil
}
