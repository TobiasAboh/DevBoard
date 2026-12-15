package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	DefaultRepo       = "TobiasAboh/DevBoard"
	DefaultAPIBaseURL = "https://api.github.com"
)

// Updater checks GitHub Releases for newer builds and downloads/applies them.
type Updater struct {
	Repo           string
	APIBaseURL     string
	CurrentVersion string
	HTTPClient     *http.Client
	OnProgress     func(UpdateProgress)
}

// NewUpdater constructs an Updater configured for Devboard's GitHub repository.
func NewUpdater() *Updater {
	return &Updater{
		Repo:           DefaultRepo,
		APIBaseURL:     DefaultAPIBaseURL,
		CurrentVersion: CurrentVersion,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (u *Updater) emitProgress(p UpdateProgress) {
	if u.OnProgress != nil {
		u.OnProgress(p)
	}
}

func (u *Updater) httpClient() *http.Client {
	if u.HTTPClient != nil {
		return u.HTTPClient
	}
	return &http.Client{Timeout: 20 * time.Second}
}

func (u *Updater) currentVersion() string {
	if strings.TrimSpace(u.CurrentVersion) != "" {
		return NormalizeVersion(u.CurrentVersion)
	}
	return NormalizeVersion(CurrentVersion)
}

func (u *Updater) apiBase() string {
	if strings.TrimSpace(u.APIBaseURL) != "" {
		return strings.TrimRight(u.APIBaseURL, "/")
	}
	return DefaultAPIBaseURL
}

func (u *Updater) repo() string {
	if strings.TrimSpace(u.Repo) != "" {
		return u.Repo
	}
	return DefaultRepo
}

// CheckForUpdate queries GitHub Releases for the latest stable release and compares it
// against the currently running version.
func (u *Updater) CheckForUpdate(ctx context.Context) (*UpdateInfo, error) {
	u.emitProgress(UpdateProgress{
		Stage:   "checking",
		Message: "Checking for updates...",
	})

	endpoint := fmt.Sprintf("%s/repos/%s/releases/latest", u.apiBase(), u.repo())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build update request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", fmt.Sprintf("Devboard-Updater/%s", u.currentVersion()))

	resp, err := u.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to contact GitHub Releases: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return &UpdateInfo{
			CurrentVersion: u.currentVersion(),
			LatestVersion:  u.currentVersion(),
			Available:      false,
		}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("GitHub Releases returned HTTP %d", resp.StatusCode)
	}

	var release githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("failed to parse release metadata: %w", err)
	}

	current := u.currentVersion()
	latest := NormalizeVersion(release.TagName)
	if latest == "" {
		latest = current
	}

	available := !release.Draft && !release.Prerelease && CompareVersions(latest, current) > 0
	isInstalled := detectInstalledWindowsBuild()
	asset := selectAsset(runtime.GOOS, runtime.GOARCH, isInstalled, release.Assets)

	info := &UpdateInfo{
		CurrentVersion: current,
		LatestVersion:  latest,
		Available:      available,
		ReleaseNotes:   strings.TrimSpace(release.Body),
		ReleaseURL:     release.HTMLURL,
		PublishedAt:    release.PublishedAt,
	}
	if asset != nil {
		info.AssetName = asset.Name
		info.AssetURL = asset.BrowserDownloadURL
		info.AssetSize = asset.Size
	}

	return info, nil
}

// selectAsset chooses the best matching release asset for the given OS/arch.
func selectAsset(goos, goarch string, isInstalledWin bool, assets []githubAsset) *githubAsset {
	if len(assets) == 0 {
		return nil
	}

	findExact := func(name string) *githubAsset {
		for i := range assets {
			if strings.EqualFold(assets[i].Name, name) {
				return &assets[i]
			}
		}
		return nil
	}

	findContains := func(substrs ...string) *githubAsset {
		for i := range assets {
			lower := strings.ToLower(assets[i].Name)
			match := true
			for _, sub := range substrs {
				if !strings.Contains(lower, strings.ToLower(sub)) {
					match = false
					break
				}
			}
			if match {
				return &assets[i]
			}
		}
		return nil
	}

	switch goos {
	case "windows":
		if isInstalledWin {
			if a := findExact("DevBoard-windows-amd64-installer.exe"); a != nil {
				return a
			}
			if a := findContains("windows", "installer", ".exe"); a != nil {
				return a
			}
		}
		if a := findExact("DevBoard-windows-amd64.exe"); a != nil {
			return a
		}
		if a := findExact("DevBoard-windows-amd64-installer.exe"); a != nil {
			return a
		}
		return findContains("windows", ".exe")

	case "darwin":
		archName := "arm64"
		if goarch == "amd64" {
			archName = "amd64"
		}
		if a := findExact(fmt.Sprintf("DevBoard-macos-%s.dmg", archName)); a != nil {
			return a
		}
		if a := findContains("macos", archName, ".dmg"); a != nil {
			return a
		}
		return findContains("macos", ".dmg")

	case "linux":
		if a := findExact("DevBoard-linux-amd64.tar.gz"); a != nil {
			return a
		}
		if a := findContains("linux", ".tar.gz"); a != nil {
			return a
		}
		if a := findExact("DevBoard-linux-amd64.deb"); a != nil {
			return a
		}
		return findContains("linux")
	}

	return nil
}

// DownloadAsset downloads the release asset to a temporary file with automatic HTTP Range
// resume and retries on transient network drops, emitting real-time progress updates.
func (u *Updater) DownloadAsset(ctx context.Context, info *UpdateInfo) (string, error) {
	if info == nil || strings.TrimSpace(info.AssetURL) == "" {
		return "", fmt.Errorf("no downloadable update asset available for %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	parsed, err := url.Parse(info.AssetURL)
	if err != nil {
		return "", fmt.Errorf("invalid asset URL: %w", err)
	}
	if parsed.Scheme != "https" && parsed.Hostname() != "127.0.0.1" && parsed.Hostname() != "localhost" {
		return "", fmt.Errorf("refusing to download update over insecure scheme %q", parsed.Scheme)
	}

	updateDir := filepath.Join(os.TempDir(), "devboard-update")
	if err := os.MkdirAll(updateDir, 0o755); err != nil {
		return "", fmt.Errorf("failed to create temp update directory: %w", err)
	}

	safeName := filepath.Base(info.AssetName)
	if safeName == "" || safeName == "." || safeName == string(filepath.Separator) {
		safeName = "devboard-update.bin"
	}
	destPath := filepath.Join(updateDir, safeName)
	partPath := destPath + ".part"
	_ = os.Remove(partPath)

	// Build a resilient download client (HTTP/1.1 keep-alive avoids stalled HTTP/2 streams on flaky links)
	var transport http.RoundTripper
	if u.HTTPClient != nil && u.HTTPClient.Transport != nil {
		transport = u.HTTPClient.Transport
	} else {
		transport = &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   20 * time.Second,
				KeepAlive: 15 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   20 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			ExpectContinueTimeout: 2 * time.Second,
			ForceAttemptHTTP2:     false,
		}
	}
	dlClient := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Minute,
	}

	const maxAttempts = 5
	var downloaded int64
	total := info.AssetSize
	buf := make([]byte, 32*1024)
	lastEmit := time.Time{}

	u.emitProgress(UpdateProgress{
		Stage:   "downloading",
		Percent: 0,
		Total:   total,
		Message: fmt.Sprintf("Downloading %s...", info.AssetName),
	})

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if ctx.Err() != nil {
			_ = os.Remove(partPath)
			return "", ctx.Err()
		}

		if attempt > 1 {
			backoff := time.Duration(attempt-1) * time.Second
			if backoff > 4*time.Second {
				backoff = 4 * time.Second
			}
			pct := 0.0
			if total > 0 {
				pct = float64(downloaded) / float64(total) * 100.0
			}
			u.emitProgress(UpdateProgress{
				Stage:      "downloading",
				Percent:    pct,
				Downloaded: downloaded,
				Total:      total,
				Message:    fmt.Sprintf("Connection interrupted — resuming (%d/%d)...", attempt, maxAttempts),
			})
			select {
			case <-ctx.Done():
				_ = os.Remove(partPath)
				return "", ctx.Err()
			case <-time.After(backoff):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, info.AssetURL, nil)
		if err != nil {
			_ = os.Remove(partPath)
			return "", fmt.Errorf("failed to create download request: %w", err)
		}
		req.Header.Set("User-Agent", fmt.Sprintf("Devboard-Updater/%s", u.currentVersion()))
		if downloaded > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", downloaded))
		}

		resp, err := dlClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("failed to download update: %w", err)
			continue
		}

		// Handle HTTP status & Range negotiation
		if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && total > 0 && downloaded >= total {
			resp.Body.Close()
			lastErr = nil
			break
		}
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
			resp.Body.Close()
			if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
				lastErr = fmt.Errorf("download failed with HTTP %d", resp.StatusCode)
				continue
			}
			_ = os.Remove(partPath)
			return "", fmt.Errorf("download failed with HTTP %d", resp.StatusCode)
		}

		openFlags := os.O_CREATE | os.O_WRONLY
		if resp.StatusCode == http.StatusPartialContent && downloaded > 0 {
			openFlags |= os.O_APPEND
			if total <= 0 && resp.ContentLength > 0 {
				total = downloaded + resp.ContentLength
			}
		} else {
			// Server sent full content; restart from byte 0
			openFlags |= os.O_TRUNC
			downloaded = 0
			if resp.ContentLength > 0 {
				total = resp.ContentLength
			}
		}

		out, err := os.OpenFile(partPath, openFlags, 0o644)
		if err != nil {
			resp.Body.Close()
			_ = os.Remove(partPath)
			return "", fmt.Errorf("failed to open download file: %w", err)
		}

		var streamErr error
		for {
			n, readErr := resp.Body.Read(buf)
			if n > 0 {
				if _, writeErr := out.Write(buf[:n]); writeErr != nil {
					out.Close()
					resp.Body.Close()
					_ = os.Remove(partPath)
					return "", fmt.Errorf("failed writing update file: %w", writeErr)
				}
				downloaded += int64(n)

				now := time.Now()
				if now.Sub(lastEmit) >= 120*time.Millisecond || readErr == io.EOF {
					pct := 0.0
					if total > 0 {
						pct = float64(downloaded) / float64(total) * 100.0
						if pct > 100 {
							pct = 100
						}
					}
					u.emitProgress(UpdateProgress{
						Stage:      "downloading",
						Percent:    pct,
						Downloaded: downloaded,
						Total:      total,
						Message:    fmt.Sprintf("Downloading v%s...", info.LatestVersion),
					})
					lastEmit = now
				}
			}
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				streamErr = fmt.Errorf("error reading update stream: %w", readErr)
				break
			}
		}

		closeErr := out.Close()
		resp.Body.Close()
		if closeErr != nil {
			_ = os.Remove(partPath)
			return "", fmt.Errorf("failed to finalize update file: %w", closeErr)
		}

		if streamErr != nil {
			lastErr = streamErr
			continue
		}

		// Verify completeness when expected size is known (guards against silent truncated EOF)
		if total > 0 && downloaded < total {
			lastErr = fmt.Errorf("incomplete download: received %d of %d bytes", downloaded, total)
			continue
		}

		lastErr = nil
		break
	}

	if lastErr != nil {
		_ = os.Remove(partPath)
		return "", lastErr
	}

	_ = os.Remove(destPath)
	if err := os.Rename(partPath, destPath); err != nil {
		_ = os.Remove(partPath)
		return "", fmt.Errorf("failed to finalize downloaded update: %w", err)
	}

	u.emitProgress(UpdateProgress{
		Stage:      "downloading",
		Percent:    100,
		Downloaded: downloaded,
		Total:      downloaded,
		Message:    "Download complete",
	})

	return destPath, nil
}

// DownloadAndApply downloads the release asset and invokes the platform-specific installer.
// Returns true if the application should exit so the update can finish replacing the binary.
func (u *Updater) DownloadAndApply(ctx context.Context, info *UpdateInfo) (bool, error) {
	downloadedPath, err := u.DownloadAsset(ctx, info)
	if err != nil {
		u.emitProgress(UpdateProgress{
			Stage:   "error",
			Message: "Update download failed",
			Error:   err.Error(),
		})
		return false, err
	}

	u.emitProgress(UpdateProgress{
		Stage:   "installing",
		Percent: 100,
		Message: fmt.Sprintf("Installing Devboard v%s...", info.LatestVersion),
	})

	shouldQuit, err := applyUpdate(downloadedPath, info.AssetName)
	if err != nil {
		u.emitProgress(UpdateProgress{
			Stage:   "error",
			Message: "Failed to apply update",
			Error:   err.Error(),
		})
		return false, err
	}

	if shouldQuit {
		u.emitProgress(UpdateProgress{
			Stage:   "restarting",
			Percent: 100,
			Message: "Restarting Devboard to finish update...",
		})
	} else {
		u.emitProgress(UpdateProgress{
			Stage:   "ready",
			Percent: 100,
			Message: fmt.Sprintf("Update downloaded to %s", downloadedPath),
		})
	}

	return shouldQuit, nil
}
