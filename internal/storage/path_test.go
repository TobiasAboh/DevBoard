package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyDatabase(t *testing.T) {
	tmp := t.TempDir()
	legacy := filepath.Join(tmp, "legacy", "toodle.db")
	target := filepath.Join(tmp, "appdata", "Devboard", "toodle.db")

	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatalf("mkdir legacy: %v", err)
	}
	payload := []byte("sqlite-legacy-data")
	if err := os.WriteFile(legacy, payload, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}

	migrateLegacyDatabase(legacy, target)

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("expected migrated file at %s: %v", target, err)
	}
	if string(got) != string(payload) {
		t.Fatalf("migrated payload mismatch: got %q, want %q", string(got), string(payload))
	}

	// Ensure existing target is never overwritten by subsequent migration calls
	updated := []byte("newer-target-data")
	if err := os.WriteFile(target, updated, 0o644); err != nil {
		t.Fatalf("write updated target: %v", err)
	}
	migrateLegacyDatabase(legacy, target)
	got2, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target after second migrate: %v", err)
	}
	if string(got2) != string(updated) {
		t.Fatalf("expected existing target to remain untouched, got %q", string(got2))
	}
}
