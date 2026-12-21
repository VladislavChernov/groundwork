package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/harnesscatalog"
)

func fixtureRoot() string {
	return filepath.Join("..", "..", "internal", "harnesscatalog", "testdata", "valid")
}

func cloneFixture(t *testing.T, source string) string {
	t.Helper()
	target := t.TempDir()
	err := filepath.WalkDir(source, func(fullPath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, fullPath)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, rel)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		input, err := os.Open(fullPath)
		if err != nil {
			return err
		}
		defer input.Close()
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return err
		}
		output, err := os.Create(destination)
		if err != nil {
			return err
		}
		if _, err := io.Copy(output, input); err != nil {
			output.Close()
			return err
		}
		return output.Close()
	})
	if err != nil {
		t.Fatalf("clone fixture: %v", err)
	}
	return target
}

func callRun(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRunValidWithOptions(t *testing.T) {
	root := fixtureRoot()
	code, stdout, stderr := callRun(
		"--root", root,
		"harness/manifest.json",
		"--version", "1.2.3",
		"--commit", "development",
		"--ci-watch-config", ".groundwork/ci-watch.json",
		"--bootstrap", "BOOTSTRAP.md",
	)
	if code != 0 {
		t.Fatalf("run() code = %d, want 0 (stderr=%q)", code, stderr)
	}
	if !strings.Contains(stdout, "harness manifest ok: 4 parts") {
		t.Errorf("stdout = %q, want manifest ok summary", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}

func TestRunConfigOnlyValidation(t *testing.T) {
	code, stdout, stderr := callRun(
		"--root", fixtureRoot(),
		"--ci-watch-config", ".groundwork/ci-watch.json",
		"--bootstrap", "BOOTSTRAP.md",
	)
	if code != 0 {
		t.Fatalf("run(config only) code = %d, want 0 (stderr=%q)", code, stderr)
	}
	if !strings.Contains(stdout, "harness validation ok") {
		t.Errorf("stdout = %q, want validation ok", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}

func TestRunStampAndVersionFile(t *testing.T) {
	root := cloneFixture(t, fixtureRoot())
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("2.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := callRun(
		"--root", root,
		"--stamp",
		"harness/manifest.json",
		"--version-file", "VERSION",
		"--commit", "abc123",
	)
	if code != 0 {
		t.Fatalf("stamped run() code = %d, want 0 (stderr=%q)", code, stderr)
	}
	if !strings.Contains(stdout, "harness_version=2.0.0") || !strings.Contains(stdout, "commit=abc123") {
		t.Errorf("stdout = %q, want stamped values", stdout)
	}
	stamped, err := harnesscatalog.Load(filepath.Join(root, "harness", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if stamped.HarnessVersion != "2.0.0" || stamped.Commit != "abc123" {
		t.Fatalf("stamped manifest = %+v", stamped)
	}
	for _, part := range stamped.Parts {
		if part.Version != "2.0.0" {
			t.Fatalf("part %q version = %q, want 2.0.0", part.ID, part.Version)
		}
	}
	code, _, stderr = callRun(
		"--root", root,
		"harness/manifest.json",
		"--version-file", "VERSION",
		"--commit", "abc123",
	)
	if code != 0 {
		t.Fatalf("validated stamped run() code = %d, want 0 (stderr=%q)", code, stderr)
	}
}

func TestRunValidationFailures(t *testing.T) {
	t.Run("broken manifest", func(t *testing.T) {
		broken := filepath.Join("..", "..", "internal", "harnesscatalog", "testdata", "broken")
		code, _, stderr := callRun("--root", broken, "harness/manifest.json")
		if code != 1 {
			t.Fatalf("run() code = %d, want 1 (stderr=%q)", code, stderr)
		}
		if !strings.Contains(stderr, "duplicate part id") {
			t.Errorf("stderr = %q, want duplicate part id", stderr)
		}
	})
	t.Run("version mismatch", func(t *testing.T) {
		code, _, stderr := callRun("--root", fixtureRoot(), "harness/manifest.json", "--version", "9.9.9")
		if code != 1 {
			t.Fatalf("run() code = %d, want 1 (stderr=%q)", code, stderr)
		}
		if !strings.Contains(stderr, "does not match expected version") {
			t.Errorf("stderr = %q, want version mismatch", stderr)
		}
	})
	t.Run("commit mismatch", func(t *testing.T) {
		code, _, stderr := callRun("--root", fixtureRoot(), "harness/manifest.json", "--commit", "ffffffff")
		if code != 1 {
			t.Fatalf("run() code = %d, want 1 (stderr=%q)", code, stderr)
		}
		if !strings.Contains(stderr, "does not match expected commit") {
			t.Errorf("stderr = %q, want commit mismatch", stderr)
		}
	})
	t.Run("missing bootstrap", func(t *testing.T) {
		code, _, stderr := callRun("--root", fixtureRoot(), "harness/manifest.json", "--bootstrap", "MISSING.md")
		if code != 1 {
			t.Fatalf("run() code = %d, want 1 (stderr=%q)", code, stderr)
		}
		if !strings.Contains(stderr, "MISSING.md") {
			t.Errorf("stderr = %q, want missing bootstrap path", stderr)
		}
	})
	t.Run("invalid ci config", func(t *testing.T) {
		root := cloneFixture(t, fixtureRoot())
		if err := os.WriteFile(filepath.Join(root, ".groundwork", "ci-watch.json"), []byte(`{"schema_version":"wrong"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		code, _, stderr := callRun("--root", root, "harness/manifest.json", "--ci-watch-config", ".groundwork/ci-watch.json")
		if code != 1 {
			t.Fatalf("run() code = %d, want 1 (stderr=%q)", code, stderr)
		}
		if !strings.Contains(stderr, "ci-watch config") {
			t.Errorf("stderr = %q, want ci-watch config error", stderr)
		}
	})
}

func TestRunUsageErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"no args", nil},
		{"two manifests", []string{"a.json", "b.json"}},
		{"unknown flag", []string{"--unknown", "manifest.json"}},
		{"stamp without version", []string{"--root", fixtureRoot(), "--stamp", "harness/manifest.json", "--commit", "abc"}},
		{"stamp without commit", []string{"--root", fixtureRoot(), "--stamp", "harness/manifest.json", "--version", "1.2.3"}},
		{"missing version file", []string{"--root", fixtureRoot(), "harness/manifest.json", "--version-file", "NOPE"}},
		{"empty version", []string{"--root", fixtureRoot(), "harness/manifest.json", "--version", " "}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := callRun(tc.args...)
			if code != 2 {
				t.Fatalf("run() code = %d, want 2 (stderr=%q)", code, stderr)
			}
			if !strings.Contains(stderr, "harness-validate:") {
				t.Errorf("stderr = %q, want harness-validate prefix", stderr)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	code, stdout, stderr := callRun("--help")
	if code != 0 {
		t.Fatalf("run(--help) code = %d, want 0 (stderr=%q)", code, stderr)
	}
	if !strings.Contains(stdout, "Usage:") || !strings.Contains(stdout, "--stamp") {
		t.Errorf("stdout = %q, want usage", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}
