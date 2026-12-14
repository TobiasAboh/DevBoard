//go:build !windows && !darwin && !linux

package updater

import "fmt"

func detectInstalledWindowsBuild() bool {
	return false
}

func applyUpdate(downloadedPath, assetName string) (bool, error) {
	return false, fmt.Errorf("automatic installation is not supported on this platform; downloaded file is at %s", downloadedPath)
}
