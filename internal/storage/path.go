package storage

import (
	"io"
	"os"
	"path/filepath"
)

const (
	appDataDirName = "Devboard"
	dbFileName     = "toodle.db"
)

// DefaultDatabasePath returns a writable, persistent path for the SQLite database
// inside the OS user config/application-data directory:
//   - Windows: %AppData%\Devboard\toodle.db
//   - macOS:   ~/Library/Application Support/Devboard/toodle.db
//   - Linux:   ~/.config/Devboard/toodle.db
//
// If the target database does not exist yet and a legacy ./toodle.db exists in the
// current working directory, it is copied over once so existing local data is preserved.
func DefaultDatabasePath() string {
	var baseDir string
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		baseDir = filepath.Join(cfgDir, appDataDirName)
	} else if homeDir, err := os.UserHomeDir(); err == nil && homeDir != "" {
		baseDir = filepath.Join(homeDir, ".devboard")
	} else {
		baseDir = filepath.Join(os.TempDir(), "devboard")
	}

	targetPath := filepath.Join(baseDir, dbFileName)
	migrateLegacyDatabase(dbFileName, targetPath)
	return targetPath
}

// migrateLegacyDatabase copies a legacy database file (e.g. ./toodle.db) to targetPath
// if targetPath does not already exist. Errors are ignored so startup continues cleanly.
func migrateLegacyDatabase(legacyPath, targetPath string) {
	if _, err := os.Stat(targetPath); err == nil {
		return // Target already exists
	}

	absLegacy, err1 := filepath.Abs(legacyPath)
	absTarget, err2 := filepath.Abs(targetPath)
	if err1 == nil && err2 == nil && absLegacy == absTarget {
		return
	}

	info, err := os.Stat(legacyPath)
	if err != nil || info.IsDir() || info.Size() == 0 {
		return
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return
	}

	_ = copyFileIfPresent(legacyPath, targetPath)
	_ = copyFileIfPresent(legacyPath+"-wal", targetPath+"-wal")
	_ = copyFileIfPresent(legacyPath+"-shm", targetPath+"-shm")
}

func copyFileIfPresent(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}
