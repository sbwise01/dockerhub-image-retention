package log

import (
	"encoding/json"
	"os"
	"time"
)

type Logger struct {
	dryRun bool
}

func New(dryRun bool) *Logger {
	return &Logger{dryRun: dryRun}
}

func (l *Logger) emit(fields map[string]any) {
	fields["time"] = time.Now().UTC().Format(time.RFC3339)
	fields["dryRun"] = l.dryRun
	_ = json.NewEncoder(os.Stdout).Encode(fields)
}

func (l *Logger) RepoSummary(repo string, tagsExamined, keepRetention, keepManual, keepInCluster, deleteCandidates int) {
	l.emit(map[string]any{
		"level":             "info",
		"event":             "repo_summary",
		"repo":              repo,
		"tagsExamined":      tagsExamined,
		"keepRetention":     keepRetention,
		"keepManual":        keepManual,
		"keepInCluster":     keepInCluster,
		"deleteCandidates":  deleteCandidates,
	})
}

func (l *Logger) TagKeep(repo, tag, reason string) {
	l.emit(map[string]any{
		"level":  "info",
		"event":  "tag_action",
		"repo":   repo,
		"tag":    tag,
		"action": "keep",
		"reason": reason,
	})
}

func (l *Logger) TagDelete(repo, tag, reason string) {
	action := "delete"
	if l.dryRun {
		action = "would_delete"
	}
	l.emit(map[string]any{
		"level":  "info",
		"event":  "tag_action",
		"repo":   repo,
		"tag":    tag,
		"action": action,
		"reason": reason,
	})
}

func (l *Logger) Error(message string, err error) {
	fields := map[string]any{
		"level":   "error",
		"event":   "error",
		"message": message,
	}
	if err != nil {
		fields["error"] = err.Error()
	}
	l.emit(fields)
}

func (l *Logger) Info(message string, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	fields["level"] = "info"
	fields["event"] = "info"
	fields["message"] = message
	l.emit(fields)
}
