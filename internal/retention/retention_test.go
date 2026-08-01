package retention

import (
	"testing"

	"github.com/sbwise01/dockerhub-image-retention/internal/config"
)

func TestComputeKeepSet_acceptanceExample(t *testing.T) {
	cfg := config.Retention{Majors: 3, Minors: 3, Patches: 5}
	tags := []string{"3.1.0", "3.0.2", "2.5.1", "2.5.0", "1.9.9", "1.0.0"}
	keep := ComputeKeepSet(tags, cfg)

	wantKeep := map[string]struct{}{
		"3.1.0": {},
		"3.0.2": {},
		"2.5.1": {},
		"1.9.9": {},
	}
	for tag := range wantKeep {
		if _, ok := keep[tag]; !ok {
			t.Fatalf("expected keep %q", tag)
		}
	}
	wantDelete := []string{"2.5.0", "1.0.0"}
	for _, tag := range wantDelete {
		if _, ok := keep[tag]; ok {
			t.Fatalf("expected delete candidate %q", tag)
		}
	}
	if len(keep) != len(wantKeep) {
		t.Fatalf("keep set size = %d, want %d: %v", len(keep), len(wantKeep), keep)
	}
}

func TestComputeKeepSet_ignoresPrerelease(t *testing.T) {
	cfg := config.Retention{Majors: 3, Minors: 3, Patches: 5}
	keep := ComputeKeepSet([]string{"1.0.0-rc.1", "1.0.0"}, cfg)
	if _, ok := keep["1.0.0"]; !ok {
		t.Fatal("expected 1.0.0 kept")
	}
}

func TestComputeKeepSet_keepsMultiplePatchesOnHighestMajor(t *testing.T) {
	cfg := config.Retention{Majors: 1, Minors: 1, Patches: 2}
	keep := ComputeKeepSet([]string{"2.1.2", "2.1.1", "2.1.0"}, cfg)
	if _, ok := keep["2.1.2"]; !ok {
		t.Fatal("expected 2.1.2 kept")
	}
	if _, ok := keep["2.1.1"]; !ok {
		t.Fatal("expected 2.1.1 kept")
	}
	if _, ok := keep["2.1.0"]; ok {
		t.Fatal("expected 2.1.0 deleted")
	}
}
