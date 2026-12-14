package selfcheck

import (
	"os"
	"path/filepath"
	"testing"
)

func manifestPath(name string) string {
	return filepath.Join("..", "testdata", "selfcheck", name)
}

func TestRunRepositoryManifest(t *testing.T) {
	report := Run(manifestPath("manifest.json"))
	if report.Status != "passed" {
		t.Fatalf("status=%q diagnostics=%v failing=%v", report.Status, report.Diagnostics, report.FailingCases)
	}
	if len(report.Cases) < 10 {
		t.Fatalf("cases=%d, want repository fixture coverage", len(report.Cases))
	}
}

func TestRunDeliberatelyBrokenExpectedCase(t *testing.T) {
	report := Run(manifestPath("manifest-broken.json"))
	if report.Status != "failed" {
		t.Fatalf("status=%q, want failed", report.Status)
	}
	if len(report.FailingCases) != 1 || report.FailingCases[0] != "deliberately_wrong_expected" {
		t.Fatalf("failing cases=%v", report.FailingCases)
	}
}

func TestRunRejectsAbsoluteCasePath(t *testing.T) {
	dir := t.TempDir()
	manifest := filepath.Join(dir, "manifest.json")
	data := []byte(`{"schema_version":"groundwork-self-check-manifest-v1","cases":{"absolute":{"profile":"C:/profile.json","result":"expected.json","expected_exit":0}}}`)
	if err := os.WriteFile(manifest, data, 0o644); err != nil {
		t.Fatal(err)
	}
	report := Run(manifest)
	if report.Status != "failed" || len(report.FailingCases) != 1 {
		t.Fatalf("status=%q failing=%v diagnostics=%v", report.Status, report.FailingCases, report.Diagnostics)
	}
}
