//go:build linux || darwin

package docsasbuilt

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestRunSpecialFileTargetIsMissing(t *testing.T) {
	base := t.TempDir()
	writeDocsAsbuiltProject(t, base, baseRunConfig(), map[string]string{
		"docs/guide.md": "pipe.go:1\n",
	})
	if err := syscall.Mkfifo(filepath.Join(base, "pipe.go"), 0o644); err != nil {
		t.Skipf("mkfifo unsupported: %v", err)
	}

	result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusFindings || ExitCode(result) != 1 || len(result.Errors) != 0 {
		t.Fatalf("result=(%q, exit %d, errors %d), want findings/1/0", result.Status, ExitCode(result), len(result.Errors))
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings=%+v, want 1 missing_asbuilt_target", result.Findings)
	}
	target := "pipe.go"
	assertRunFinding(t, result.Findings[0], FindingMissingTarget, "docs/guide.md", 1, 1, &target, "1")
}
