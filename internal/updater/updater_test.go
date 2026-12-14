package updater

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.1.0", "0.1.0", 0},
		{"v0.1.0", "0.1.0", 0},
		{"0.2.0", "0.1.0", 1},
		{"v0.1.1", "v0.1.0", 1},
		{"0.1.0", "0.2.0", -1},
		{"1.0.0", "0.9.9", 1},
		{"1.0.0", "1.0.0-beta.1", 1},
		{"1.0.0-beta.1", "1.0.0", -1},
		{"0.10.0", "0.2.0", 1},
		{"invalid", "0.1.0", 0},
	}

	for _, tc := range cases {
		got := CompareVersions(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d; want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestSelectAsset(t *testing.T) {
	assets := []githubAsset{
		{Name: "DevBoard-windows-amd64.exe", BrowserDownloadURL: "https://example.com/portable.exe", Size: 100},
		{Name: "DevBoard-windows-amd64-installer.exe", BrowserDownloadURL: "https://example.com/installer.exe", Size: 200},
		{Name: "DevBoard-macos-arm64.dmg", BrowserDownloadURL: "https://example.com/mac-arm64.dmg", Size: 300},
		{Name: "DevBoard-macos-amd64.dmg", BrowserDownloadURL: "https://example.com/mac-amd64.dmg", Size: 400},
		{Name: "DevBoard-linux-amd64.tar.gz", BrowserDownloadURL: "https://example.com/linux.tar.gz", Size: 500},
		{Name: "DevBoard-linux-amd64.deb", BrowserDownloadURL: "https://example.com/linux.deb", Size: 600},
	}

	if got := selectAsset("windows", "amd64", false, assets); got == nil || got.Name != "DevBoard-windows-amd64.exe" {
		t.Fatalf("expected portable exe for non-installed windows, got %+v", got)
	}
	if got := selectAsset("windows", "amd64", true, assets); got == nil || got.Name != "DevBoard-windows-amd64-installer.exe" {
		t.Fatalf("expected installer exe for installed windows, got %+v", got)
	}
	if got := selectAsset("darwin", "arm64", false, assets); got == nil || got.Name != "DevBoard-macos-arm64.dmg" {
		t.Fatalf("expected arm64 dmg for macOS arm64, got %+v", got)
	}
	if got := selectAsset("darwin", "amd64", false, assets); got == nil || got.Name != "DevBoard-macos-amd64.dmg" {
		t.Fatalf("expected amd64 dmg for macOS amd64, got %+v", got)
	}
	if got := selectAsset("linux", "amd64", false, assets); got == nil || got.Name != "DevBoard-linux-amd64.tar.gz" {
		t.Fatalf("expected tar.gz for linux, got %+v", got)
	}
}

func TestCheckForUpdate_AvailableAndUpToDate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/TobiasAboh/DevBoard/releases/latest" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(githubRelease{
			TagName:     "v0.2.0",
			Body:        "## What's New\n- Crisp SVG icons\n- Auto updater",
			HTMLURL:     "https://github.com/TobiasAboh/DevBoard/releases/tag/v0.2.0",
			PublishedAt: "2026-12-14T10:00:00Z",
			Assets: []githubAsset{
				{Name: "DevBoard-windows-amd64.exe", BrowserDownloadURL: "https://example.com/DevBoard-windows-amd64.exe", Size: 1024},
				{Name: "DevBoard-macos-arm64.dmg", BrowserDownloadURL: "https://example.com/DevBoard-macos-arm64.dmg", Size: 1024},
				{Name: "DevBoard-linux-amd64.tar.gz", BrowserDownloadURL: "https://example.com/DevBoard-linux-amd64.tar.gz", Size: 1024},
			},
		})
	}))
	defer srv.Close()

	u := &Updater{
		Repo:           DefaultRepo,
		APIBaseURL:     srv.URL,
		CurrentVersion: "0.1.0",
		HTTPClient:     srv.Client(),
	}

	info, err := u.CheckForUpdate(context.Background())
	if err != nil {
		t.Fatalf("CheckForUpdate returned error: %v", err)
	}
	if !info.Available {
		t.Fatalf("expected update to be available (0.1.0 -> 0.2.0)")
	}
	if info.LatestVersion != "0.2.0" {
		t.Errorf("expected latestVersion 0.2.0, got %q", info.LatestVersion)
	}
	if !strings.Contains(info.ReleaseNotes, "Auto updater") {
		t.Errorf("expected release notes to contain 'Auto updater', got %q", info.ReleaseNotes)
	}

	// Now check when already on 0.2.0
	u.CurrentVersion = "0.2.0"
	info2, err := u.CheckForUpdate(context.Background())
	if err != nil {
		t.Fatalf("CheckForUpdate (up-to-date) returned error: %v", err)
	}
	if info2.Available {
		t.Fatalf("expected update NOT to be available when already on 0.2.0")
	}
}

func TestDownloadAsset_Progress(t *testing.T) {
	payload := strings.Repeat("devboard-binary-payload-", 2048)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "49152")
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	var stages []string
	u := &Updater{
		CurrentVersion: "0.1.0",
		HTTPClient:     srv.Client(),
		OnProgress: func(p UpdateProgress) {
			stages = append(stages, p.Stage)
		},
	}

	path, err := u.DownloadAsset(context.Background(), &UpdateInfo{
		LatestVersion: "0.2.0",
		AssetName:     "DevBoard-test.bin",
		AssetURL:      srv.URL + "/DevBoard-test.bin",
		AssetSize:     int64(len(payload)),
	})
	if err != nil {
		t.Fatalf("DownloadAsset failed: %v", err)
	}
	defer os.Remove(path)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read downloaded file: %v", err)
	}
	if string(data) != payload {
		t.Fatalf("downloaded content mismatch: got %d bytes, want %d bytes", len(data), len(payload))
	}
	if len(stages) == 0 {
		t.Fatalf("expected progress callbacks to be emitted")
	}
}
