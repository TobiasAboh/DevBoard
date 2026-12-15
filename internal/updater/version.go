package updater

import (
	"strconv"
	"strings"
)

// CurrentVersion is the semantic version of this Devboard build.
// It is overridden at release build time via:
// -ldflags "-X toodle/internal/updater.CurrentVersion=0.2.0"
var CurrentVersion = "0.1.6"

type semver struct {
	major      int
	minor      int
	patch      int
	prerelease string
}

func parseSemver(raw string) (semver, bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if s == "" {
		return semver{}, false
	}

	// Strip build metadata (+...)
	if idx := strings.IndexByte(s, '+'); idx != -1 {
		s = s[:idx]
	}

	var pre string
	if idx := strings.IndexByte(s, '-'); idx != -1 {
		pre = s[idx+1:]
		s = s[:idx]
	}

	parts := strings.Split(s, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return semver{}, false
	}

	nums := [3]int{}
	for i := 0; i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return semver{}, false
		}
		nums[i] = n
	}

	return semver{
		major:      nums[0],
		minor:      nums[1],
		patch:      nums[2],
		prerelease: pre,
	}, true
}

// CompareVersions compares two semantic version strings (with or without leading "v").
// Returns 1 if a > b, -1 if a < b, and 0 if equal (or unparseable).
func CompareVersions(a, b string) int {
	va, okA := parseSemver(a)
	vb, okB := parseSemver(b)
	if !okA || !okB {
		return 0
	}

	if va.major != vb.major {
		if va.major > vb.major {
			return 1
		}
		return -1
	}
	if va.minor != vb.minor {
		if va.minor > vb.minor {
			return 1
		}
		return -1
	}
	if va.patch != vb.patch {
		if va.patch > vb.patch {
			return 1
		}
		return -1
	}

	// Final release > prerelease (e.g. 1.0.0 > 1.0.0-beta.1)
	if va.prerelease == "" && vb.prerelease != "" {
		return 1
	}
	if va.prerelease != "" && vb.prerelease == "" {
		return -1
	}
	if va.prerelease == vb.prerelease {
		return 0
	}
	if va.prerelease > vb.prerelease {
		return 1
	}
	return -1
}

// NormalizeVersion strips a leading "v" and trims whitespace.
func NormalizeVersion(v string) string {
	s := strings.TrimSpace(v)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	return s
}
