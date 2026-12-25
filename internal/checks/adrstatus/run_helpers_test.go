package adrstatus

import (
	"path/filepath"
	"testing"
	"time"
)

func writeADRRunProject(t *testing.T, base string, config map[string]any, files map[string]string) {
	t.Helper()
	writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
	for relativePath, content := range files {
		writeRunFile(t, base, relativePath, content)
	}
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse time %q: %v", value, err)
	}
	return parsed
}
