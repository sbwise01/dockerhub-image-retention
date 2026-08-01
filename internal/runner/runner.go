package runner

import (
	"context"
	"fmt"

	"github.com/sbwise01/dockerhub-image-retention/internal/cluster"
	"github.com/sbwise01/dockerhub-image-retention/internal/config"
	"github.com/sbwise01/dockerhub-image-retention/internal/dockerhub"
	jsonlog "github.com/sbwise01/dockerhub-image-retention/internal/log"
	"github.com/sbwise01/dockerhub-image-retention/internal/retention"
	"github.com/sbwise01/dockerhub-image-retention/internal/semver"
)

type Runner struct {
	Config config.Config
	Hub    *dockerhub.Client
	Logger *jsonlog.Logger
}

func (r *Runner) Run(ctx context.Context) error {
	configured := map[string]struct{}{}
	for _, repo := range r.Config.Repositories {
		configured[repo.Name] = struct{}{}
	}

	inUse, err := cluster.CollectInUseTags(ctx, configured)
	if err != nil {
		return err
	}

	for _, repoCfg := range r.Config.Repositories {
		if err := r.processRepo(ctx, repoCfg, inUse[repoCfg.Name]); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) processRepo(ctx context.Context, repoCfg config.Repository, inUse map[string]struct{}) error {
	tags, err := r.Hub.ListTags(ctx, repoCfg.Name)
	if err != nil {
		return fmt.Errorf("list tags for %q: %w", repoCfg.Name, err)
	}

	retentionKeep := retention.ComputeKeepSet(tags, r.Config.Retention)
	manualKeep := map[string]struct{}{}
	for _, tag := range repoCfg.KeepTags {
		manualKeep[tag] = struct{}{}
	}
	if inUse == nil {
		inUse = map[string]struct{}{}
	}

	var keepRetentionCount, keepManualCount, keepInClusterCount, deleteCandidates int

	for _, tag := range tags {
		reason, kept := classifyTag(tag, retentionKeep, manualKeep, inUse)
		if !kept {
			if _, ok := semver.ParseReleaseTag(tag); !ok {
				continue
			}
			deleteCandidates++
			r.Logger.TagDelete(repoCfg.Name, tag, "retention")
			if r.Config.DryRun {
				continue
			}
			if err := r.Hub.DeleteTag(ctx, repoCfg.Name, tag); err != nil {
				return fmt.Errorf("delete %q tag %q: %w", repoCfg.Name, tag, err)
			}
			continue
		}

		switch reason {
		case "in_cluster_use":
			keepInClusterCount++
		case "manual":
			keepManualCount++
		case "retention":
			keepRetentionCount++
		}
		r.Logger.TagKeep(repoCfg.Name, tag, reason)
	}

	r.Logger.RepoSummary(
		repoCfg.Name,
		len(tags),
		keepRetentionCount,
		keepManualCount,
		keepInClusterCount,
		deleteCandidates,
	)
	return nil
}

func classifyTag(
	tag string,
	retentionKeep, manualKeep, inUse map[string]struct{},
) (reason string, kept bool) {
	if _, ok := inUse[tag]; ok {
		return "in_cluster_use", true
	}
	if _, ok := manualKeep[tag]; ok {
		return "manual", true
	}
	if _, ok := retentionKeep[tag]; ok {
		return "retention", true
	}
	return "", false
}
