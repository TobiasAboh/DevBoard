//go:build linux

package updater

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func detectInstalledWindowsBuild() bool {
	return false
}

func applyUpdate(downloadedPath, assetName string) (bool, error) {
	lower := strings.ToLower(assetName)
	if !strings.HasSuffix(lower, ".tar.gz") {
		// For .deb or other packages, open the containing directory or package via xdg-open
		_ = exec.Command("xdg-open", downloadedPath).Start()
		return false, nil
	}

	extractedBin, err := extractBinaryFromTarGz(downloadedPath)
	if err != nil {
		return false, err
	}

	currentExe, err := os.Executable()
	if err != nil {
		return false, fmt.Errorf("failed to resolve current executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(currentExe); err == nil {
		currentExe = resolved
	}

	// Atomically stage alongside currentExe and rename into place
	staged := currentExe + ".new"
	if err := copyFile(extractedBin, staged, 0o755); err != nil {
		// Likely requires elevated permissions (e.g. /usr/local/bin); let user install manually
		_ = exec.Command("xdg-open", filepath.Dir(downloadedPath)).Start()
		return false, nil
	}
	if err := os.Rename(staged, currentExe); err != nil {
		_ = os.Remove(staged)
		return false, fmt.Errorf("failed to replace executable: %w", err)
	}

	_ = os.Remove(extractedBin)
	_ = os.Remove(downloadedPath)

	// Relaunch updated binary
	cmd := exec.Command(currentExe)
	if err := cmd.Start(); err != nil {
		return false, fmt.Errorf("updated binary replaced, but failed to relaunch: %w", err)
	}
	return true, nil
}

func extractBinaryFromTarGz(archivePath string) (string, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return "", err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if hdr.Typeflag == tar.TypeReg {
			outPath := filepath.Join(filepath.Dir(archivePath), filepath.Base(hdr.Name))
			out, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				return "", err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return "", err
			}
			if err := out.Close(); err != nil {
				return "", err
			}
			return outPath, nil
		}
	}
	return "", fmt.Errorf("no binary found in archive %s", archivePath)
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
