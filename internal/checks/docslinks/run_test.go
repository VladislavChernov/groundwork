package docslinks

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
	"github.com/VladislavChernov/groundwork/internal/profile"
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

func TestRunRejectsInvalidBoundaryBeforeScan(t *testing.T) {
	root := t.TempDir()
	copyTree(t, fixturePath("clean"), root)
	profilePath := filepath.Join(root, "profile.json")
	doc := readProfileDocument(t, profilePath)
	setRequirementPattern(doc, map[string]any{"boundary": map[string]any{"after": map[string]any{"kind": "edge"}}})
	writeProfileDocument(t, profilePath, doc, true)

	result, err := Run(Options{ProfilePath: profilePath})
	if err != nil {
		t.Fatalf("Run returned Go error: %v", err)
	}
	if result.ExitCode() != contract.ExitError || !hasKind(result, contract.ErrorKindInvalidProfile) {
		t.Fatalf("Run result=%+v, want invalid_profile / exit 2", result)
	}
	if result.Summary.ScanComplete || result.Summary.SourceFilesScanned != 0 || len(result.Findings) != 0 {
		t.Errorf("invalid boundary must stop before scan, got summary=%+v findings=%+v", result.Summary, result.Findings)
	}
}

func TestRunDetectionSettingEditsStaleApproval(t *testing.T) {
	tests := []struct {
		name     string
		fixture  string
		familyID string
		changes  map[string]any
	}{
		{
			name:     "adding boundary",
			fixture:  "clean",
			familyID: "requirement",
			changes:  map[string]any{"boundary": map[string]any{"after": map[string]any{"kind": "word"}}},
		},
		{
			name:     "adding case folding",
			fixture:  "clean",
			familyID: "requirement",
			changes:  map[string]any{"case_folding": "ascii"},
		},
		{
			name:     "changing boundary",
			fixture:  "token-boundary",
			familyID: "digit-ref",
			changes:  map[string]any{"boundary": map[string]any{"after": map[string]any{"kind": "word", "chars": "-"}}},
		},
		{
			name:     "changing case folding",
			fixture:  "token-boundary",
			familyID: "digit-ref",
			changes:  map[string]any{"case_folding": "none"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, fixturePath(tt.fixture), root)
			profilePath := filepath.Join(root, "profile.json")
			doc := readProfileDocument(t, profilePath)
			setFamilyPattern(doc, tt.familyID, tt.changes)
			writeProfileDocument(t, profilePath, doc, false)

			result, err := Run(Options{ProfilePath: profilePath})
			if err != nil {
				t.Fatalf("Run returned Go error: %v", err)
			}
			if result.ExitCode() != contract.ExitError || !hasKind(result, contract.ErrorKindProfileApprovalStale) {
				t.Fatalf("Run result=%+v, want profile_approval_stale / exit 2", result)
			}
			if result.Summary.ScanComplete || len(result.Findings) != 0 {
				t.Errorf("stale approval must stop before scan, got summary=%+v findings=%+v", result.Summary, result.Findings)
			}
		})
	}
}

func readProfileDocument(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read profile: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode profile: %v", err)
	}
	return doc
}

func setRequirementPattern(doc map[string]any, changes map[string]any) {
	setFamilyPattern(doc, "requirement", changes)
}

func setFamilyPattern(doc map[string]any, familyID string, changes map[string]any) {
	families := doc["families"].([]any)
	for _, item := range families {
		family := item.(map[string]any)
		if family["id"] != familyID {
			continue
		}
		syntax := family["syntax"].(map[string]any)
		pattern := syntax["pattern"].(map[string]any)
		for key, value := range changes {
			pattern[key] = value
		}
		return
	}
	panic("profile does not declare requested family " + familyID)
}

func writeProfileDocument(t *testing.T, path string, doc map[string]any, refreshApproval bool) {
	t.Helper()
	if refreshApproval {
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatalf("marshal profile for binding refresh: %v", err)
		}
		parsed, err := profile.Parse(data)
		if err != nil {
			t.Fatalf("parse profile for binding refresh: %v", err)
		}
		scopeBinding, errs := parsed.ScopeBinding()
		if len(errs) != 0 {
			t.Fatalf("compute scope binding: %+v", errs)
		}
		familyBindings, errs := parsed.FamilyBindings()
		if len(errs) != 0 {
			t.Fatalf("compute family bindings: %+v", errs)
		}
		approval := doc["approval"].(map[string]any)
		approval["scope_binding"] = scopeBinding
		approval["family_binding"] = familyBindings
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatalf("write profile: %v", err)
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

func TestEnumerateRegularFilesRejectsLimitOverflow(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	previous := maxEnumeratedFiles
	maxEnumeratedFiles = 2
	defer func() { maxEnumeratedFiles = previous }()

	_, err := enumerateRegularFiles(root)
	if !errors.Is(err, errFileLimitExceeded) {
		t.Fatalf("err=%v, want errFileLimitExceeded", err)
	}
}

func TestRunEnumeratedFileLimitIsInvalidConfiguration(t *testing.T) {
	root := t.TempDir()
	copyTree(t, fixturePath("clean"), root)

	previous := maxEnumeratedFiles
	maxEnumeratedFiles = 2
	defer func() { maxEnumeratedFiles = previous }()

	result, err := Run(Options{ProfilePath: filepath.Join(root, "profile.json")})
	if err != nil {
		t.Fatalf("Run returned Go error: %v", err)
	}
	if result.Status != contract.StatusError || !hasKind(result, contract.ErrorKindInvalidConfiguration) {
		t.Fatalf("result=%+v, want error with invalid_configuration", result)
	}
	if result.Summary.ScanComplete {
		t.Fatal("scan_complete must be false after file-limit failure")
	}
}
