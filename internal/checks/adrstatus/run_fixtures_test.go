package adrstatus

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func assertNoMachinePath(t *testing.T, text string, directories ...string) {
	t.Helper()
	for _, directory := range directories {
		if directory == "" {
			continue
		}
		variants := []string{
			directory,
			filepath.ToSlash(directory),
			strings.ReplaceAll(directory, `\`, `\\`),
		}
		for _, variant := range variants {
			if variant != "" && strings.Contains(text, variant) {
				t.Errorf("text contains machine-specific path %q:\n%s", variant, text)
			}
		}
	}
}

func snapshotTree(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		snapshot[filepath.ToSlash(relative)] = string(data) + "\x00" + info.Mode().String()
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot tree: %v", err)
	}
	return snapshot
}

func writeRunFile(t *testing.T, root, relativePath, content string) string {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", relativePath, err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", relativePath, err)
	}
	return fullPath
}

func writeRunBytes(t *testing.T, root, relativePath string, content []byte) string {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", relativePath, err)
	}
	if err := os.WriteFile(fullPath, content, 0o644); err != nil {
		t.Fatalf("write %s: %v", relativePath, err)
	}
	return fullPath
}

func writeRunJSON(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("marshal JSON fixture: %v", err)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func cloneRunMap(t *testing.T, value map[string]any) map[string]any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal config map: %v", err)
	}
	var cloned map[string]any
	if err := json.Unmarshal(data, &cloned); err != nil {
		t.Fatalf("unmarshal config map: %v", err)
	}
	return cloned
}

func adrDef(id, path string) map[string]any {
	return map[string]any{"id": id, "path": path}
}

func registryDef(path, section, entryPrefix string) map[string]any {
	return map[string]any{"path": path, "section": section, "entry_prefix": entryPrefix}
}

func claimDef(adrID, path, template string) map[string]any {
	return map[string]any{"adr_id": adrID, "path": path, "template": template}
}

func baseRunConfig() map[string]any {
	return map[string]any{
		"schema_version":       ConfigSchemaVersion,
		"root":                 "..",
		"status_prefix":        "**Статус:**",
		"superseded_by_prefix": "**Заменён:**",
		"status_vocabulary": map[string]any{
			"принято":    "accepted",
			"предложено": "draft",
			"заменено":   "superseded",
		},
		"adrs": []any{
			adrDef("ADR-0001", "docs/decisions/0001-first.md"),
			adrDef("ADR-0002", "docs/decisions/0002-second.md"),
		},
		"registries": []any{
			registryDef("docs/decisions/README.md", "Список ADR", "- ["),
		},
		"status_claims": []any{},
	}
}

func runADRProject(t *testing.T, base string, config map[string]any) Result {
	t.Helper()
	writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
	result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	return result
}

func assertADRErrorShape(t *testing.T, result Result) {
	t.Helper()
	if result.SchemaVersion != ResultSchemaVersion || result.Status != StatusError || ExitCode(result) != 2 {
		t.Errorf("result header=(%q, %q, exit %d), want error result/2", result.SchemaVersion, result.Status, ExitCode(result))
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Errorf("findings=%#v, want empty non-nil", result.Findings)
	}
	if result.Errors == nil || len(result.Errors) == 0 {
		t.Fatalf("errors=%#v, want non-empty", result.Errors)
	}
	wantSummary := Summary{ScanComplete: false, ErrorCount: len(result.Errors)}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}
	for _, item := range result.Errors {
		if item.Message == "" {
			t.Errorf("error=%+v has empty message", item)
		}
	}
}

func assertADRError(t *testing.T, item Error, kind ErrorKind, path *string, line *int, adrID *string) {
	t.Helper()
	if item.Kind != kind || !equalStringPtr(item.Path, path) || !equalIntPtr(item.Line, line) || !equalStringPtr(item.ADRID, adrID) {
		t.Errorf("error=%+v, want kind=%q path=%s line=%s adr_id=%s", item, kind, ptrText(path), ptrText(line), ptrText(adrID))
	}
	if item.Message == "" {
		t.Errorf("error=%+v has empty message", item)
	}
}

func assertADRFromFinding(t *testing.T, finding Finding, kind FindingKind, path string, line *int, adrID, relatedADRID, target *string) {
	t.Helper()
	if finding.Kind != kind || finding.Path != path || !equalIntPtr(finding.Line, line) ||
		!equalStringPtr(finding.ADRID, adrID) || !equalStringPtr(finding.RelatedADRID, relatedADRID) ||
		!equalStringPtr(finding.Target, target) {
		t.Errorf("finding=%+v, want kind=%q path=%q line=%s adr_id=%s related_adr_id=%s target=%s",
			finding, kind, path, ptrText(line), ptrText(adrID), ptrText(relatedADRID), ptrText(target))
	}
	if finding.Message == "" {
		t.Errorf("finding=%+v has empty message", finding)
	}
}

func equalStringPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func equalIntPtr(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func ptrText[T any](value *T) string {
	if value == nil {
		return "null"
	}
	data, _ := json.Marshal(*value)
	return string(data)
}

func TestRunFixtures(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: filepath.Join("testdata", "clean")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.SchemaVersion != ResultSchemaVersion || result.Status != StatusClean || ExitCode(result) != 0 {
			t.Fatalf("result header=(%q, %q, exit %d), want clean/0", result.SchemaVersion, result.Status, ExitCode(result))
		}
		if result.Findings == nil || len(result.Findings) != 0 || result.Errors == nil || len(result.Errors) != 0 {
			t.Fatalf("findings=%+v errors=%+v, want empty non-nil", result.Findings, result.Errors)
		}
		wantSummary := Summary{
			ScanComplete:             true,
			ADRsChecked:              4,
			SupersededADRsChecked:    2,
			SupersessionLinksChecked: 3,
			RegistriesChecked:        1,
			RegistryEntriesChecked:   4,
			StatusClaimsChecked:      1,
			FindingCount:             0,
			ErrorCount:               0,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("claims", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: filepath.Join("testdata", "claims")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || ExitCode(result) != 1 {
			t.Fatalf("status=%q exit=%d, want findings/1", result.Status, ExitCode(result))
		}
		if len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one finding", result.Findings, result.Errors)
		}
		assertADRFromFinding(t, result.Findings[0], FindingStaleADRStatusClaim, "README.md", nil, stringPtr("ADR-0001"), nil, nil)
		wantSummary := Summary{
			ScanComplete:           true,
			ADRsChecked:            2,
			RegistriesChecked:      1,
			RegistryEntriesChecked: 2,
			StatusClaimsChecked:    2,
			FindingCount:           1,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("supersession", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: filepath.Join("testdata", "supersession")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || ExitCode(result) != 1 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want findings/1 without errors", result)
		}
		if len(result.Findings) != 10 {
			t.Fatalf("findings=%+v, want 10", result.Findings)
		}
		path0001 := "docs/decisions/0001-first.md"
		line4 := intPtr(4)
		adr0001 := stringPtr("ADR-0001")
		assertADRFromFinding(t, result.Findings[0], FindingDanglingSuccessor, path0001, line4, adr0001, stringPtr("ADR-9999"), nil)
		assertADRFromFinding(t, result.Findings[1], FindingIncompleteSupersededChain, path0001, line4, adr0001, stringPtr("ADR-0003"), nil)
		assertADRFromFinding(t, result.Findings[2], FindingSelfSuccessor, path0001, line4, adr0001, stringPtr("ADR-0001"), nil)
		assertADRFromFinding(t, result.Findings[3], FindingUnexpectedSuccessor, path0001, line4, adr0001, stringPtr("ADR-0001"), nil)
		assertADRFromFinding(t, result.Findings[4], FindingUnexpectedSuccessor, path0001, line4, adr0001, stringPtr("ADR-0002"), nil)
		assertADRFromFinding(t, result.Findings[5], FindingUnexpectedSuccessor, path0001, line4, adr0001, stringPtr("ADR-0003"), nil)
		assertADRFromFinding(t, result.Findings[6], FindingUnexpectedSuccessor, path0001, line4, adr0001, stringPtr("ADR-9999"), nil)
		assertADRFromFinding(t, result.Findings[7], FindingSupersededChainCycle, "docs/decisions/0004-cycle-a.md", intPtr(4), stringPtr("ADR-0004"), nil, nil)
		assertADRFromFinding(t, result.Findings[8], FindingSupersededChainCycle, "docs/decisions/0005-cycle-b.md", intPtr(4), stringPtr("ADR-0005"), nil, nil)
		assertADRFromFinding(t, result.Findings[9], FindingSupersededADRMissingSuccessor, "docs/decisions/0006-no-successor.md", nil, stringPtr("ADR-0006"), nil, nil)
		wantSummary := Summary{
			ScanComplete:             true,
			ADRsChecked:              6,
			SupersededADRsChecked:    3,
			SupersessionLinksChecked: 6,
			RegistriesChecked:        1,
			RegistryEntriesChecked:   6,
			StatusClaimsChecked:      0,
			FindingCount:             10,
			ErrorCount:               0,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("registry", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: filepath.Join("testdata", "registry")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || ExitCode(result) != 1 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want findings/1 without errors", result)
		}
		if len(result.Findings) != 9 {
			t.Fatalf("findings=%+v, want 9", result.Findings)
		}
		regPath := "docs/decisions/README.md"
		assertADRFromFinding(t, result.Findings[0], FindingMissingRegistryEntry, regPath, nil, stringPtr("ADR-0004"), nil, nil)
		assertADRFromFinding(t, result.Findings[1], FindingDuplicateRegistryEntry, regPath, intPtr(6), stringPtr("ADR-0001"), nil, nil)
		assertADRFromFinding(t, result.Findings[2], FindingDuplicateRegistryEntry, regPath, intPtr(7), stringPtr("ADR-0001"), nil, nil)
		assertADRFromFinding(t, result.Findings[3], FindingRegistryEntryTargetMismatch, regPath, intPtr(7), stringPtr("ADR-0001"), nil, stringPtr("docs/decisions/0001-other.md"))
		assertADRFromFinding(t, result.Findings[4], FindingRegistryEntryTargetMismatch, regPath, intPtr(8), stringPtr("ADR-0002"), nil, stringPtr("docs/second.md"))
		assertADRFromFinding(t, result.Findings[5], FindingDuplicateRegistryEntry, regPath, intPtr(9), stringPtr("ADR-0002"), nil, nil)
		assertADRFromFinding(t, result.Findings[6], FindingRegistryEntryTargetMismatch, regPath, intPtr(9), stringPtr("ADR-0002"), nil, nil)
		assertADRFromFinding(t, result.Findings[7], FindingUnexpectedRegistryEntry, regPath, intPtr(10), stringPtr("ADR-9999"), nil, nil)
		assertADRFromFinding(t, result.Findings[8], FindingRegistryEntryTargetMismatch, regPath, intPtr(11), stringPtr("ADR-0003"), nil, stringPtr("docs/decisions/0003-wrong.md"))
		wantSummary := Summary{
			ScanComplete:           true,
			ADRsChecked:            4,
			RegistriesChecked:      1,
			RegistryEntriesChecked: 7,
			StatusClaimsChecked:    0,
			FindingCount:           9,
			ErrorCount:             0,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("status", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: filepath.Join("testdata", "status")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 7 {
			t.Fatalf("errors=%+v, want 7", result.Errors)
		}
		invalid := ErrorADRDocumentInvalid
		assertADRError(t, result.Errors[0], invalid, stringPtr("docs/decisions/0001-missing-status.md"), nil, stringPtr("ADR-0001"))
		assertADRError(t, result.Errors[1], invalid, stringPtr("docs/decisions/0002-multiple-status.md"), nil, stringPtr("ADR-0002"))
		assertADRError(t, result.Errors[2], invalid, stringPtr("docs/decisions/0003-empty-status.md"), intPtr(3), stringPtr("ADR-0003"))
		assertADRError(t, result.Errors[3], invalid, stringPtr("docs/decisions/0005-bad-successors.md"), intPtr(4), stringPtr("ADR-0005"))
		assertADRError(t, result.Errors[4], invalid, stringPtr("docs/decisions/0006-two-successors.md"), intPtr(5), stringPtr("ADR-0006"))
		assertADRError(t, result.Errors[5], invalid, stringPtr("docs/decisions/0007-dup-successors.md"), intPtr(4), stringPtr("ADR-0007"))
		assertADRError(t, result.Errors[6], ErrorUnknownADRStatus, stringPtr("docs/decisions/0004-unknown-status.md"), intPtr(3), stringPtr("ADR-0004"))
	})

	t.Run("errors", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: filepath.Join("testdata", "errors")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 5 {
			t.Fatalf("errors=%+v, want 5", result.Errors)
		}
		regPath := stringPtr("docs/decisions/README.md")
		assertADRError(t, result.Errors[0], ErrorRegistryInvalid, regPath, nil, nil)
		for index, line := range []int{6, 7, 8, 9} {
			assertADRError(t, result.Errors[index+1], ErrorRegistryInvalid, regPath, intPtr(line), nil)
		}
	})

	t.Run("missing-input", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: filepath.Join("testdata", "missing-input")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		wantPaths := []string{"README.md", "docs/decisions/0002-missing.md", "docs/decisions/README.md"}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want %d input_unreadable", result.Errors, len(wantPaths))
		}
		for index, wantPath := range wantPaths {
			assertADRError(t, result.Errors[index], ErrorInputUnreadable, stringPtr(wantPath), nil, nil)
		}
	})
}

func TestRunDeterministicAndNoMachinePaths(t *testing.T) {
	runEncoded := func(t *testing.T, dir string) []byte {
		t.Helper()
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: dir})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		encoded, err := EncodeJSON(result, false)
		if err != nil {
			t.Fatalf("EncodeJSON error: %v", err)
		}
		return encoded
	}

	for _, fixture := range []string{"clean", "claims", "supersession", "registry", "status", "errors", "missing-input"} {
		t.Run(fixture, func(t *testing.T) {
			dir := filepath.Join("testdata", fixture)
			first := runEncoded(t, dir)
			second := runEncoded(t, dir)
			if !bytes.Equal(first, second) {
				t.Errorf("repeated run differs:\nfirst=%s\nsecond=%s", first, second)
			}
		})
	}

	t.Run("temporary base path absent from result", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["adrs"] = []any{adrDef("ADR-0001", "docs/decisions/0001-first.md"), adrDef("ADR-0002", "docs/decisions/0002-missing.md")}
		writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
		encoded := runEncoded(t, base)
		assertNoMachinePath(t, string(encoded), base)
	})

	t.Run("mtime does not change the result", func(t *testing.T) {
		base := t.TempDir()
		writeADRRunProject(t, base, baseRunConfig(), map[string]string{
			"docs/decisions/0001-first.md":  "# ADR-0001\n\n**Статус:** принято\n",
			"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** предложено\n",
			"docs/decisions/README.md":      "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n",
		})
		first := runEncoded(t, base)
		past := filepath.Join(base, "docs", "decisions", "0001-first.md")
		if err := os.Chtimes(past, mustTime(t, "2001-01-01T00:00:00Z"), mustTime(t, "2001-01-01T00:00:00Z")); err != nil {
			t.Fatalf("chtimes: %v", err)
		}
		second := runEncoded(t, base)
		if !bytes.Equal(first, second) {
			t.Errorf("result changed after mtime change:\nfirst=%s\nsecond=%s", first, second)
		}
	})
}

func TestRunReadOnlySnapshot(t *testing.T) {
	base := t.TempDir()
	writeADRRunProject(t, base, baseRunConfig(), map[string]string{
		"docs/decisions/0001-first.md":  "# ADR-0001\n\n**Статус:** принято\n",
		"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** заменено\n**Заменён:** ADR-0001\n",
		"docs/decisions/README.md":      "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002: Wrong](0002-wrong.md)\n",
	})

	before := snapshotTree(t, base)
	result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusFindings {
		t.Fatalf("status=%q, want findings", result.Status)
	}
	after := snapshotTree(t, base)
	if len(after) != len(before) {
		t.Errorf("file count changed: before=%d after=%d", len(before), len(after))
	}
	for path, value := range before {
		if after[path] != value {
			t.Errorf("file %s changed during Run", path)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("Run created file %s", path)
		}
	}

	t.Run("non-colliding output is not written by Run", func(t *testing.T) {
		outputPath := filepath.Join(base, "result.json")
		if _, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: base,
			OutputPath: outputPath,
		}); err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if _, err := os.Stat(outputPath); !os.IsNotExist(err) {
			t.Errorf("Run created output file %q (err=%v), writing is the caller's responsibility", outputPath, err)
		}
	})
}
