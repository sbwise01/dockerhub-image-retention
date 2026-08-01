package image

import (
	"strings"
)

// ParseTaggedReference returns repo (namespace/name) and tag for Docker Hub style refs.
// Digest-only references are ignored per product requirements.
func ParseTaggedReference(image string) (repo string, tag string, ok bool) {
	ref := strings.TrimSpace(image)
	if ref == "" {
		return "", "", false
	}
	if strings.Contains(ref, "@") {
		return "", "", false
	}
	slash := strings.LastIndex(ref, "/")
	colon := strings.LastIndex(ref, ":")
	if colon <= slash {
		return "", "", false
	}
	tag = ref[colon+1:]
	if tag == "" {
		return "", "", false
	}
	repoPath := ref[:colon]
	repo = normalizeRepo(repoPath)
	if repo == "" {
		return "", "", false
	}
	return repo, tag, true
}

func normalizeRepo(path string) string {
	path = strings.TrimPrefix(path, "docker.io/")
	path = strings.TrimPrefix(path, "index.docker.io/")
	path = strings.TrimPrefix(path, "registry-1.docker.io/")
	path = strings.Trim(path, "/")
	if path == "" {
		return ""
	}
	return path
}
