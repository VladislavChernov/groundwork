package output

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestWriteJSONEmitsStableContractShape(t *testing.T) {
	result := contract.NewResult()
	result.Families = []string{"requirement"}
	result.Findings = []contract.Finding{contract.NewUnresolvedFinding(
		contract.SourceLocation{Path: "docs/guide.md", Line: 8},
		contract.Reference{Family: "requirement", Raw: "REQ-9"},
		"No matching target.",
	)}
	result.Summary = contract.Summary{
		ScanComplete:         true,
		SourceFilesScanned:   1,
		ReferencesDetected:   1,
		ReferencesUnresolved: 1,
	}
	result.Finalize()

	var buffer bytes.Buffer
	if err := WriteJSON(&buffer, *result); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	if !bytes.HasSuffix(buffer.Bytes(), []byte("\n")) {
		t.Fatal("default JSON output must end with a newline")
	}

	doc := decodeJSONObject(t, buffer.Bytes())
	requireKeys(t, doc,
		"schema_version", "status", "families", "findings", "errors", "excluded_sources", "summary")
	if doc["schema_version"] != contract.ResultSchemaVersion {
		t.Fatalf("schema_version=%v", doc["schema_version"])
	}
	if doc["status"] != string(contract.StatusFindings) {
		t.Fatalf("status=%v, want %q", doc["status"], contract.StatusFindings)
	}
	if families := requireStringArray(t, doc["families"], "families"); !slices.Equal(families, []string{"requirement"}) {
		t.Fatalf("families=%v", families)
	}
	if got := requireArray(t, doc["errors"], "errors"); len(got) != 0 {
		t.Fatalf("errors=%v, want empty array", got)
	}
	if got := requireArray(t, doc["excluded_sources"], "excluded_sources"); len(got) != 0 {
		t.Fatalf("excluded_sources=%v, want empty array", got)
	}

	findings := requireArray(t, doc["findings"], "findings")
	if len(findings) != 1 {
		t.Fatalf("findings length=%d, want 1", len(findings))
	}
	finding := requireObject(t, findings[0], "findings[0]")
	requireKeys(t, finding,
		"kind", "source", "reference", "target", "status", "reason", "message")
	if finding["kind"] != string(contract.FindingKindUnresolvedReference) {
		t.Fatalf("kind=%v", finding["kind"])
	}
	if finding["status"] != string(contract.FindingStatusUnresolved) {
		t.Fatalf("status=%v", finding["status"])
	}
	if finding["target"] != nil {
		t.Fatalf("target=%v, want null", finding["target"])
	}
	if finding["reason"] != nil {
		t.Fatalf("reason=%v, want null", finding["reason"])
	}

	source := requireObject(t, finding["source"], "finding.source")
	requireKeys(t, source, "path", "line")
	if source["path"] != "docs/guide.md" {
		t.Fatalf("source.path=%v", source["path"])
	}
	if line, ok := source["line"].(float64); !ok || line != 8 {
		t.Fatalf("source.line=%v, want 8", source["line"])
	}

	reference := requireObject(t, finding["reference"], "finding.reference")
	requireKeys(t, reference, "family", "raw")
	if reference["family"] != "requirement" || reference["raw"] != "REQ-9" {
		t.Fatalf("reference=%v", reference)
	}

	summary := requireObject(t, doc["summary"], "summary")
	requireKeys(t, summary,
		"scan_complete", "source_files_scanned", "source_files_excluded",
		"references_detected", "references_resolved", "references_unresolved",
		"references_ambiguous", "references_unscanned", "finding_count", "error_count")
	if summary["scan_complete"] != true {
		t.Fatalf("summary.scan_complete=%v", summary["scan_complete"])
	}
	if summary["finding_count"].(float64) != 1 {
		t.Fatalf("summary.finding_count=%v, want 1", summary["finding_count"])
	}
}

func TestWriteJSONPreservesEmptyArraysAndExplicitNulls(t *testing.T) {
	result := contract.NewResult()
	result.Status = contract.StatusError
	result.Errors = []contract.Error{{
		Kind:    contract.ErrorKindRootMissing,
		Message: "Root is missing.",
	}}
	result.Summary.ScanComplete = false
	result.Finalize()

	var buffer bytes.Buffer
	if err := WriteJSON(&buffer, *result); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	doc := decodeJSONObject(t, buffer.Bytes())

	for _, field := range []string{"families", "findings", "excluded_sources"} {
		if got := requireArray(t, doc[field], field); len(got) != 0 {
			t.Fatalf("%s=%v, want empty array", field, got)
		}
	}

	errorsValue := requireArray(t, doc["errors"], "errors")
	if len(errorsValue) != 1 {
		t.Fatalf("errors length=%d, want 1", len(errorsValue))
	}
	errorValue := requireObject(t, errorsValue[0], "errors[0]")
	requireKeys(t, errorValue, "kind", "path", "selector", "family", "candidates", "message")
	if errorValue["path"] != nil || errorValue["selector"] != nil || errorValue["family"] != nil {
		t.Fatalf("nullable error fields=%v/%v/%v, want nulls",
			errorValue["path"], errorValue["selector"], errorValue["family"])
	}
	if candidates := requireArray(t, errorValue["candidates"], "candidates"); len(candidates) != 0 {
		t.Fatalf("candidates=%v, want empty array", candidates)
	}

	zero := decodeJSONObject(t, mustEncode(t, contract.Result{}))
	for _, field := range []string{"families", "findings", "errors", "excluded_sources"} {
		if got := requireArray(t, zero[field], field); len(got) != 0 {
			t.Fatalf("zero-value %s=%v, want empty array", field, got)
		}
	}
	summary := requireObject(t, zero["summary"], "summary")
	if summary["scan_complete"] != false {
		t.Fatalf("zero-value summary.scan_complete=%v, want false", summary["scan_complete"])
	}
}

func TestEncodeJSONIsDeterministicWithoutMutatingInput(t *testing.T) {
	findingOne := contract.NewUnresolvedFinding(
		contract.SourceLocation{Path: "docs/a.md", Line: 2},
		contract.Reference{Family: "alpha", Raw: "A-2"},
		"missing target",
	)
	findingTwo := contract.NewUnresolvedFinding(
		contract.SourceLocation{Path: "docs/a.md", Line: 1},
		contract.Reference{Family: "alpha", Raw: "A-1"},
		"missing target",
	)
	profileError := contract.Error{
		Kind:       contract.ErrorKindInvalidProfile,
		Path:       contract.StringPtr("docs/profile.json"),
		Candidates: []string{},
		Message:    "Profile is invalid.",
	}
	configurationError := contract.Error{
		Kind:       contract.ErrorKindInvalidConfiguration,
		Candidates: []string{},
		Message:    "Configuration is invalid.",
	}
	excludedOne := contract.ExcludedSource{
		Path:      "docs/b.md",
		Selectors: []string{"docs/b/**", "**/b.md"},
	}
	excludedTwo := contract.ExcludedSource{
		Path:      "docs/a.md",
		Selectors: []string{"docs/archive/**", "**/a.md"},
	}
	summary := contract.Summary{
		ScanComplete:         false,
		SourceFilesScanned:   2,
		SourceFilesExcluded:  2,
		ReferencesDetected:   2,
		ReferencesUnresolved: 2,
		FindingCount:         2,
		ErrorCount:           2,
	}

	first := contract.Result{
		SchemaVersion:   contract.ResultSchemaVersion,
		Status:          contract.StatusError,
		Families:        []string{"zeta", "alpha"},
		Findings:        []contract.Finding{findingOne, findingTwo},
		Errors:          []contract.Error{profileError, configurationError},
		ExcludedSources: []contract.ExcludedSource{excludedOne, excludedTwo},
		Summary:         summary,
	}
	second := contract.Result{
		SchemaVersion:   contract.ResultSchemaVersion,
		Status:          contract.StatusError,
		Families:        []string{"alpha", "zeta"},
		Findings:        []contract.Finding{findingTwo, findingOne},
		Errors:          []contract.Error{configurationError, profileError},
		ExcludedSources: []contract.ExcludedSource{excludedTwo, excludedOne},
		Summary:         summary,
	}

	firstJSON := mustEncode(t, first)
	secondJSON := mustEncode(t, second)
	if !bytes.Equal(firstJSON, secondJSON) {
		t.Fatalf("equivalent results produced different JSON:\n%s\n%s", firstJSON, secondJSON)
	}

	if first.Families[0] != "zeta" {
		t.Fatalf("families mutated: %v", first.Families)
	}
	if first.Findings[0].Source.Line != 2 {
		t.Fatalf("findings mutated: %+v", first.Findings)
	}
	if first.Errors[0].Kind != contract.ErrorKindInvalidProfile {
		t.Fatalf("errors mutated: %+v", first.Errors)
	}
	if first.ExcludedSources[0].Path != "docs/b.md" {
		t.Fatalf("excluded sources mutated: %+v", first.ExcludedSources)
	}
}

func TestEncodeJSONOptions(t *testing.T) {
	result := contract.NewResult()
	result.Status = contract.StatusClean
	result.Summary.ScanComplete = true
	result.Summary.SourceFilesScanned = 1
	result.Finalize()

	compact, err := EncodeJSON(*result, JSONOptions{TrailingNewline: false})
	if err != nil {
		t.Fatalf("EncodeJSON compact: %v", err)
	}
	if bytes.Contains(compact, []byte("\n")) {
		t.Fatalf("compact output contains a newline:\n%s", compact)
	}
	if bytes.HasSuffix(compact, []byte("\n")) {
		t.Fatal("compact output must not end with a newline")
	}

	indented, err := EncodeJSON(*result, JSONOptions{Indent: "  ", TrailingNewline: true})
	if err != nil {
		t.Fatalf("EncodeJSON indented: %v", err)
	}
	if !bytes.HasSuffix(indented, []byte("\n")) {
		t.Fatal("indented output must end with a newline")
	}
	if !bytes.Contains(indented, []byte("\n  \"status\":")) {
		t.Fatalf("indented output has unexpected shape:\n%s", indented)
	}
}

func TestWriteJSONRejectsNilWriter(t *testing.T) {
	if err := WriteJSON(nil, *contract.NewResult()); err == nil {
		t.Fatal("expected nil writer error")
	}
}

func TestWriteFileWritesCanonicalJSONAtomically(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "result.json")
	result := contract.NewResult()
	result.Families = []string{"requirement"}
	result.Status = contract.StatusClean
	result.Summary.ScanComplete = true
	result.Summary.SourceFilesScanned = 1
	result.Finalize()

	if err := WriteFileWithOptions(path, *result, DefaultJSONOptions); err != nil {
		t.Fatalf("WriteFileWithOptions: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read result: %v", err)
	}
	if !bytes.HasSuffix(data, []byte("\n")) {
		t.Fatal("written result must end with a newline")
	}
	doc := decodeJSONObject(t, data)
	if doc["status"] != string(contract.StatusClean) {
		t.Fatalf("status=%v, want %q", doc["status"], contract.StatusClean)
	}

	// A second write replaces the target without leaving temporary siblings.
	if err := WriteFileWithOptions(path, *result, JSONOptions{Indent: "  ", TrailingNewline: true}); err != nil {
		t.Fatalf("second WriteFileWithOptions: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read output dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "result.json" {
		t.Fatalf("unexpected output directory contents: %v", entries)
	}
}

func TestWriteFileRejectsEmptyPath(t *testing.T) {
	if err := WriteFile("", *contract.NewResult()); err == nil {
		t.Fatal("expected empty path error")
	}
}

func mustEncode(t *testing.T, result contract.Result) []byte {
	t.Helper()
	data, err := EncodeJSON(result, DefaultJSONOptions)
	if err != nil {
		t.Fatalf("EncodeJSON: %v", err)
	}
	return data
}
