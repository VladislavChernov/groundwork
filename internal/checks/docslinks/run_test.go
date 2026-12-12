package docslinks

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func fixturePath(parts ...string) string {
	base := []string{"..", "..", "testdata", "docslinks"}
	return filepath.Join(append(base, parts...)...)
}

func copyTree(t *testing.T, source, destination string) {
	t.Helper()

	err := filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy fixture tree: %v", err)
	}
}

func TestRunRequiresProfile(t *testing.T) {
	result, err := Run(Options{})
	if err != nil {
		t.Fatalf("Run returned Go error: %v", err)
	}
	if result.Status != contract.StatusError {
		t.Errorf("status=%q, want error", result.Status)
	}
	if len(result.Errors) != 1 || result.Errors[0].Kind != contract.ErrorKindInvalidConfiguration {
		t.Errorf("errors=%+v, want invalid_configuration", result.Errors)
	}
}

func TestRunProfileUnreadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-profile.json")

	result, err := Run(Options{ProfilePath: path})
	if err != nil {
		t.Fatalf("Run returned Go error: %v", err)
	}
	if result.Status != contract.StatusError {
		t.Errorf("status=%q, want error", result.Status)
	}
	if len(result.Errors) != 1 || result.Errors[0].Kind != contract.ErrorKindInputUnreadable {
		t.Fatalf("errors=%+v, want input_unreadable", result.Errors)
	}
	if result.Errors[0].Path == nil {
		t.Errorf("input_unreadable must carry a path")
	}
	if result.Summary.ScanComplete {
		t.Errorf("scan_complete must be false")
	}
}

func TestRunRequestRootOverridesConfiguredRoot(t *testing.T) {
	emptyRoot := t.TempDir()

	result, err := Run(Options{
		ProfilePath: fixturePath("clean", "profile.json"),
		RootPath:    emptyRoot,
	})
	if err != nil {
		t.Fatalf("Run returned Go error: %v", err)
	}
	if result.Status != contract.StatusError {
		t.Errorf("status=%q, want error: the empty request root must win over the configured root", result.Status)
	}
	if result.Summary.ScanComplete {
		t.Errorf("scan_complete must be false")
	}
}

func TestRunMissingRegistry(t *testing.T) {
	root := t.TempDir()
	copyTree(t, fixturePath("clean"), root)

	for _, rel := range []string{
		filepath.Join("docs", "requirements", "catalog.json"),
		filepath.Join("docs", "decisions", "catalog.json"),
	} {
		if err := os.Remove(filepath.Join(root, rel)); err != nil {
			t.Fatalf("remove catalog %s: %v", rel, err)
		}
	}

	result, err := Run(Options{ProfilePath: filepath.Join(root, "profile.json")})
	if err != nil {
		t.Fatalf("Run returned Go error: %v", err)
	}
	if result.Status != contract.StatusError {
		t.Errorf("status=%q, want error", result.Status)
	}
	if !hasKind(result, contract.ErrorKindMissingRegistry) {
		t.Errorf("errors=%+v, want missing_registry", result.Errors)
	}
}

func TestRunInvalidRegistry(t *testing.T) {
	root := t.TempDir()
	copyTree(t, fixturePath("clean"), root)

	catalog := filepath.Join(root, "docs", "requirements", "catalog.json")
	if err := os.WriteFile(catalog, []byte("{ not json"), 0o644); err != nil {
		t.Fatalf("write invalid catalog: %v", err)
	}

	result, err := Run(Options{ProfilePath: filepath.Join(root, "profile.json")})
	if err != nil {
		t.Fatalf("Run returned Go error: %v", err)
	}
	if result.Status != contract.StatusError {
		t.Errorf("status=%q, want error", result.Status)
	}
	if !hasKind(result, contract.ErrorKindInvalidRegistry) {
		t.Errorf("errors=%+v, want invalid_registry", result.Errors)
	}
}

func hasKind(result contract.Result, kind contract.ErrorKind) bool {
	for _, item := range result.Errors {
		if item.Kind == kind {
			return true
		}
	}
	return false
}
