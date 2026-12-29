package docsasbuilt

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunTargetSymlinkIsMissing(t *testing.T) {
	base := t.TempDir()
	config := baseRunConfig()
	config["documents"] = []any{"docs/guide.md"}
	writeDocsAsbuiltProject(t, base, config, map[string]string{
		"docs/guide.md": "final.go:99\nlinked/inner.go:99\n",
		"real.go":       "package main\n",
		"real/inner.go": "package main\n",
	})
	if err := os.Symlink(filepath.Join(base, "real.go"), filepath.Join(base, "final.go")); err != nil {
		t.Skipf("symlink creation unsupported: %v", err)
	}
	if err := os.Symlink(filepath.Join(base, "real"), filepath.Join(base, "linked")); err != nil {
		t.Skipf("directory symlink creation unsupported: %v", err)
	}

	result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusFindings || ExitCode(result) != 1 || len(result.Errors) != 0 {
		t.Fatalf("result=(%q, exit %d, errors %d), want findings/1/0", result.Status, ExitCode(result), len(result.Errors))
	}
	if len(result.Findings) != 2 {
		t.Fatalf("findings=%+v, want 2 missing_asbuilt_target", result.Findings)
	}
	finalTarget := "final.go"
	linkedTarget := "linked/inner.go"
	assertRunFinding(t, result.Findings[0], FindingMissingTarget, "docs/guide.md", 1, 1, &finalTarget, "99")
	assertRunFinding(t, result.Findings[1], FindingMissingTarget, "docs/guide.md", 2, 1, &linkedTarget, "99")
}

func TestRunUnreadableTarget(t *testing.T) {
	base := t.TempDir()
	writeDocsAsbuiltProject(t, base, baseRunConfig(), map[string]string{
		"docs/guide.md": "secret.go:99\n",
		"secret.go":     "package main\n",
	})
	targetPath := filepath.Join(base, "secret.go")
	if err := os.Chmod(targetPath, 0); err != nil {
		t.Skipf("chmod unsupported: %v", err)
	}
	defer os.Chmod(targetPath, 0o644)
	if _, err := os.ReadFile(targetPath); err == nil {
		t.Skip("environment allows reading mode-000 file")
	}

	result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusFindings || ExitCode(result) != 1 || len(result.Errors) != 0 {
		t.Fatalf("result=(%q, exit %d, errors %d), want findings/1/0", result.Status, ExitCode(result), len(result.Errors))
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings=%+v, want 1 unreadable_asbuilt_target", result.Findings)
	}
	target := "secret.go"
	assertRunFinding(t, result.Findings[0], FindingUnreadableTarget, "docs/guide.md", 1, 1, &target, "99")
}
