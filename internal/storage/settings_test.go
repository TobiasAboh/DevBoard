package storage

import (
	"testing"
)

func TestSettings_CRUD(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	defer db.Close()

	// 1. Get non-existent
	val, err := db.GetSetting("api_key")
	if err != nil {
		t.Fatalf("unexpected error getting unset setting: %v", err)
	}
	if val != "" {
		t.Errorf("expected empty string for unset setting, got %q", val)
	}

	// 2. Set setting
	if err := db.SetSetting("api_key", "secret-123"); err != nil {
		t.Fatalf("failed to set setting: %v", err)
	}

	val, err = db.GetSetting("api_key")
	if err != nil {
		t.Fatalf("failed to get setting: %v", err)
	}
	if val != "secret-123" {
		t.Errorf("expected 'secret-123', got %q", val)
	}

	// 3. Upsert
	if err := db.SetSetting("api_key", "secret-456"); err != nil {
		t.Fatalf("failed to update setting: %v", err)
	}
	val, _ = db.GetSetting("api_key")
	if val != "secret-456" {
		t.Errorf("expected 'secret-456', got %q", val)
	}

	// 4. GetAllSettings
	_ = db.SetSetting("provider", "gemini")
	all, err := db.GetAllSettings()
	if err != nil {
		t.Fatalf("failed to get all settings: %v", err)
	}
	if len(all) != 2 || all["api_key"] != "secret-456" || all["provider"] != "gemini" {
		t.Errorf("unexpected all settings: %+v", all)
	}

	// 5. DeleteSetting
	if err := db.DeleteSetting("provider"); err != nil {
		t.Fatalf("failed to delete setting: %v", err)
	}
	all, _ = db.GetAllSettings()
	if len(all) != 1 {
		t.Errorf("expected 1 setting remaining, got %d", len(all))
	}
}
