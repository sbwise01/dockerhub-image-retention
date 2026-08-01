package retention

import (
	"sort"

	"github.com/sbwise01/dockerhub-image-retention/internal/config"
	"github.com/sbwise01/dockerhub-image-retention/internal/semver"
)

func ComputeKeepSet(tags []string, cfg config.Retention) map[string]struct{} {
	releases := make([]semver.Release, 0, len(tags))
	for _, tag := range tags {
		release, ok := semver.ParseReleaseTag(tag)
		if !ok {
			continue
		}
		releases = append(releases, release)
	}
	if len(releases) == 0 {
		return map[string]struct{}{}
	}

	majorSet := map[int]struct{}{}
	for _, release := range releases {
		majorSet[release.Major] = struct{}{}
	}
	majorNums := sortedKeys(majorSet)
	if len(majorNums) > cfg.Majors {
		majorNums = majorNums[:cfg.Majors]
	}
	if len(majorNums) == 0 {
		return map[string]struct{}{}
	}

	highestMajor := majorNums[0]
	kept := map[string]struct{}{}
	byMajor := groupByMajor(releases)

	for _, major := range majorNums {
		majorTags := byMajor[major]
		if major == highestMajor {
			keepHighestMajor(majorTags, cfg, kept)
			continue
		}
		keepSingleLatestInMajor(majorTags, kept)
	}
	return kept
}

func keepHighestMajor(tags []semver.Release, cfg config.Retention, kept map[string]struct{}) {
	byMinor := map[int][]semver.Release{}
	for _, tag := range tags {
		byMinor[tag.Minor] = append(byMinor[tag.Minor], tag)
	}
	minorNums := sortedKeysInt(byMinor)
	if len(minorNums) > cfg.Minors {
		minorNums = minorNums[:cfg.Minors]
	}
	for _, minor := range minorNums {
		line := byMinor[minor]
		sort.Slice(line, func(i, j int) bool {
			return semver.Compare(line[i], line[j]) > 0
		})
		limit := cfg.Patches
		if len(line) < limit {
			limit = len(line)
		}
		for i := 0; i < limit; i++ {
			kept[line[i].Tag] = struct{}{}
		}
	}
}

func keepSingleLatestInMajor(tags []semver.Release, kept map[string]struct{}) {
	if len(tags) == 0 {
		return
	}
	sort.Slice(tags, func(i, j int) bool {
		return semver.Compare(tags[i], tags[j]) > 0
	})
	kept[tags[0].Tag] = struct{}{}
}

func groupByMajor(releases []semver.Release) map[int][]semver.Release {
	byMajor := map[int][]semver.Release{}
	for _, release := range releases {
		byMajor[release.Major] = append(byMajor[release.Major], release)
	}
	return byMajor
}

func sortedKeys(set map[int]struct{}) []int {
	keys := make([]int, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(keys)))
	return keys
}

func sortedKeysInt[T any](m map[int][]T) []int {
	keys := make([]int, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(keys)))
	return keys
}
