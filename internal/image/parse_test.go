package image

import "testing"

func TestParseTaggedReference(t *testing.T) {
	tests := []struct {
		image    string
		repo     string
		tag      string
		ok       bool
	}{
		{"sbwise/acruet-user:2.0.0", "sbwise/acruet-user", "2.0.0", true},
		{"docker.io/sbwise/acruet-user:2.0.0", "sbwise/acruet-user", "2.0.0", true},
		{"index.docker.io/sbwise/acruet-user:2.0.0", "sbwise/acruet-user", "2.0.0", true},
		{"sbwise/acruet-user@sha256:abc", "", "", false},
		{"sbwise/acruet-user", "", "", false},
	}
	for _, tc := range tests {
		repo, tag, ok := ParseTaggedReference(tc.image)
		if ok != tc.ok || repo != tc.repo || tag != tc.tag {
			t.Fatalf("ParseTaggedReference(%q) = (%q, %q, %v), want (%q, %q, %v)", tc.image, repo, tag, ok, tc.repo, tc.tag, tc.ok)
		}
	}
}
