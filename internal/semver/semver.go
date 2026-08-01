package semver

import (
	"fmt"
	"strconv"
	"strings"

	xmod "golang.org/x/mod/semver"
)

type Release struct {
	Tag   string
	Major int
	Minor int
	Patch int
}

func ParseReleaseTag(tag string) (Release, bool) {
	raw := strings.TrimSpace(tag)
	if raw == "" {
		return Release{}, false
	}
	normalized := raw
	if !strings.HasPrefix(normalized, "v") && !strings.HasPrefix(normalized, "V") {
		normalized = "v" + normalized
	} else if strings.HasPrefix(normalized, "V") {
		normalized = "v" + normalized[1:]
	}
	if !xmod.IsValid(normalized) {
		return Release{}, false
	}
	if xmod.Prerelease(normalized) != "" {
		return Release{}, false
	}
	body := strings.TrimPrefix(normalized, "v")
	parts := strings.Split(body, ".")
	if len(parts) != 3 {
		return Release{}, false
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return Release{}, false
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return Release{}, false
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return Release{}, false
	}
	return Release{Tag: raw, Major: major, Minor: minor, Patch: patch}, true
}

func Compare(a, b Release) int {
	return xmod.Compare("v"+fmt.Sprintf("%d.%d.%d", a.Major, a.Minor, a.Patch), "v"+fmt.Sprintf("%d.%d.%d", b.Major, b.Minor, b.Patch))
}
