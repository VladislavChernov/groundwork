package docsasbuilt

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestResultCanonicalSortsAndDerivesStatus(t *testing.T) {
	result := Result{
		Findings: []Finding{
			newFinding(FindingMissingTarget, "b.md", 2, 1, stringPtr("z.go"), "1", "m1"),
			newFinding(FindingInvalidReference, "a.md", 1, 2, nil, "2", "m2"),
			{Kind: FindingInvalidRange, Path: "a.md", Message: "m3"},
			{Kind: FindingMissingTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("a.go"), Message: "m4"},
		},
		Errors: []Error{
			newError(ErrorInputUnreadable, stringPtr("b.md"), "e1"),
			newError(ErrorRootInvalid, nil, "e2"),
			newError(ErrorInputUnreadable, stringPtr("a.md"), "e3"),
			newError(ErrorConfigUnreadable, nil, "e4"),
		},
		Summary: Summary{ScanComplete: true, DocumentsChecked: 7, ReferencesChecked: 9},
	}

	canonical := result.Canonical()
	if canonical.SchemaVersion != ResultSchemaVersion {
		t.Errorf("schema_version=%q, want %q", canonical.SchemaVersion, ResultSchemaVersion)
	}
	if canonical.Status != StatusError || canonical.Findings == nil || len(canonical.Findings) != 0 {
		t.Fatalf("canonical findings/status=(%+v, %q), want error with empty findings", canonical.Findings, canonical.Status)
	}
	wantSummary := Summary{ScanComplete: false, ErrorCount: 4}
	if canonical.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", canonical.Summary, wantSummary)
	}
	wantErrors := []Error{
		{Kind: ErrorConfigUnreadable, Message: "e4"},
		{Kind: ErrorInputUnreadable, Path: stringPtr("a.md"), Message: "e3"},
		{Kind: ErrorInputUnreadable, Path: stringPtr("b.md"), Message: "e1"},
		{Kind: ErrorRootInvalid, Message: "e2"},
	}
	if !reflect.DeepEqual(canonical.Errors, wantErrors) {
		t.Errorf("errors=%+v, want %+v", canonical.Errors, wantErrors)
	}
	if ExitCode(canonical) != 2 {
		t.Errorf("exit code=%d, want 2", ExitCode(canonical))
	}
	// Canonical must not mutate the caller's slices.
	if len(result.Findings) != 4 || result.Findings[0].Path != "b.md" {
		t.Errorf("input findings mutated: %+v", result.Findings)
	}

	withoutErrors := Result{
		Findings: result.Findings,
		Summary:  Summary{ScanComplete: true, DocumentsChecked: 3, ReferencesChecked: 4},
	}.Canonical()
	if withoutErrors.Status != StatusFindings || withoutErrors.Errors == nil || len(withoutErrors.Errors) != 0 {
		t.Fatalf("result=(%+v, %q), want findings with empty non-nil errors", withoutErrors.Errors, withoutErrors.Status)
	}
	wantSummary = Summary{
		ScanComplete:      true,
		DocumentsChecked:  3,
		ReferencesChecked: 4,
		FindingCount:      4,
	}
	if withoutErrors.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", withoutErrors.Summary, wantSummary)
	}
	wantFindings := []Finding{
		{Kind: FindingInvalidRange, Path: "a.md", Message: "m3"},
		{Kind: FindingMissingTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("a.go"), Message: "m4"},
		{Kind: FindingInvalidReference, Path: "a.md", Line: intPtr(1), Column: intPtr(2), Range: "2", Message: "m2"},
		{Kind: FindingMissingTarget, Path: "b.md", Line: intPtr(2), Column: intPtr(1), Target: stringPtr("z.go"), Range: "1", Message: "m1"},
	}
	if !reflect.DeepEqual(withoutErrors.Findings, wantFindings) {
		t.Errorf("findings=%+v, want %+v", withoutErrors.Findings, wantFindings)
	}
	if ExitCode(withoutErrors) != 1 {
		t.Errorf("exit code=%d, want 1", ExitCode(withoutErrors))
	}

	clean := Result{Summary: Summary{ScanComplete: true, DocumentsChecked: 1}}.Canonical()
	if clean.Status != StatusClean || clean.Findings == nil || clean.Errors == nil ||
		len(clean.Findings) != 0 || len(clean.Errors) != 0 {
		t.Errorf("clean result=%+v, want empty non-nil collections and clean status", clean)
	}
	if ExitCode(clean) != 0 {
		t.Errorf("exit code=%d, want 0", ExitCode(clean))
	}
}

func TestResultCanonicalSortsNullableFindingFields(t *testing.T) {
	result := Result{
		Findings: []Finding{
			{Kind: FindingMissingTarget, Path: "a.md", Line: intPtr(2), Column: intPtr(1), Target: stringPtr("b.go"), Range: "1", Message: "m"},
			{Kind: FindingMissingTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(2), Target: stringPtr("a.go"), Range: "2", Message: "m"},
			{Kind: FindingMissingTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("b.go"), Range: "2", Message: "m"},
			{Kind: FindingInvalidRange, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("a.go"), Range: "2", Message: "m"},
			{Kind: FindingInvalidRange, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("a.go"), Range: "1", Message: "z"},
			{Kind: FindingInvalidRange, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("a.go"), Range: "1", Message: "a"},
			{Kind: FindingInvalidRange, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: nil, Range: "1", Message: "m"},
			{Kind: FindingInvalidRange, Path: "a.md", Line: intPtr(1), Column: nil, Target: nil, Range: "1", Message: "m"},
			{Kind: FindingInvalidRange, Path: "a.md", Line: nil, Column: intPtr(1), Target: nil, Range: "1", Message: "m"},
		},
		Summary: Summary{ScanComplete: true},
	}.Canonical()

	if result.Status != StatusFindings || len(result.Findings) != 9 {
		t.Fatalf("status=%q findings=%d, want findings/9", result.Status, len(result.Findings))
	}
	want := []struct {
		line, column *int
		target       *string
		kind         FindingKind
		rng          string
		message      string
	}{
		{nil, intPtr(1), nil, FindingInvalidRange, "1", "m"},
		{intPtr(1), nil, nil, FindingInvalidRange, "1", "m"},
		{intPtr(1), intPtr(1), nil, FindingInvalidRange, "1", "m"},
		{intPtr(1), intPtr(1), stringPtr("a.go"), FindingInvalidRange, "1", "a"},
		{intPtr(1), intPtr(1), stringPtr("a.go"), FindingInvalidRange, "1", "z"},
		{intPtr(1), intPtr(1), stringPtr("a.go"), FindingInvalidRange, "2", "m"},
		{intPtr(1), intPtr(1), stringPtr("b.go"), FindingMissingTarget, "2", "m"},
		{intPtr(1), intPtr(2), stringPtr("a.go"), FindingMissingTarget, "2", "m"},
		{intPtr(2), intPtr(1), stringPtr("b.go"), FindingMissingTarget, "1", "m"},
	}
	for index, expected := range want {
		got := result.Findings[index]
		if !equalIntPtr(got.Line, expected.line) || !equalIntPtr(got.Column, expected.column) ||
			!equalStringPtr(got.Target, expected.target) || got.Kind != expected.kind ||
			got.Range != expected.rng || got.Message != expected.message {
			t.Errorf("findings[%d]=%+v, want line=%s column=%s target=%s kind=%q range=%q message=%q",
				index, got, ptrText(expected.line), ptrText(expected.column), ptrText(expected.target),
				expected.kind, expected.rng, expected.message)
		}
	}
}

func TestResultJSONShapeAndKeys(t *testing.T) {
	findingsResult := Result{
		Findings: []Finding{
			newFinding(FindingInvalidReference, "docs/guide.md", 3, 4, nil, "1", "bad path"),
			newFinding(FindingInvalidRange, "docs/guide.md", 5, 6, stringPtr("src/main.go"), "10-20", "bad range"),
		},
		Summary: Summary{ScanComplete: true, DocumentsChecked: 1, ReferencesChecked: 2},
	}
	encoded, err := EncodeJSON(findingsResult, false)
	if err != nil {
		t.Fatalf("EncodeJSON error: %v", err)
	}
	if !strings.HasSuffix(string(encoded), "\n") || strings.Count(string(encoded), "\n") != 1 {
		t.Errorf("compact JSON must be one line with a trailing newline: %q", string(encoded))
	}
	assertJSONKeys(t, encoded, "", []string{"schema_version", "status", "findings", "errors", "summary"})
	assertJSONKeys(t, encoded, "findings", []string{"kind", "path", "line", "column", "target", "range", "message"})
	assertJSONKeys(t, encoded, "summary", []string{
		"scan_complete", "documents_checked", "references_checked", "finding_count", "error_count",
	})

	var decoded struct {
		SchemaVersion string `json:"schema_version"`
		Status        string `json:"status"`
		Findings      []struct {
			Kind    string  `json:"kind"`
			Path    string  `json:"path"`
			Line    *int    `json:"line"`
			Column  *int    `json:"column"`
			Target  *string `json:"target"`
			Range   string  `json:"range"`
			Message string  `json:"message"`
		} `json:"findings"`
		Errors  []json.RawMessage `json:"errors"`
		Summary Summary           `json:"summary"`
	}
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}
	if decoded.SchemaVersion != ResultSchemaVersion || decoded.Status != "findings" {
		t.Errorf("header=(%q, %q), want findings result", decoded.SchemaVersion, decoded.Status)
	}
	if decoded.Errors == nil || len(decoded.Errors) != 0 {
		t.Errorf("errors=%s, want []", string(encoded))
	}
	if len(decoded.Findings) != 2 {
		t.Fatalf("findings=%+v, want 2", decoded.Findings)
	}
	if decoded.Findings[0].Kind != "invalid_asbuilt_reference" || decoded.Findings[0].Target != nil ||
		decoded.Findings[0].Line == nil || *decoded.Findings[0].Line != 3 ||
		decoded.Findings[0].Column == nil || *decoded.Findings[0].Column != 4 ||
		decoded.Findings[0].Range != "1" || decoded.Findings[0].Message != "bad path" {
		t.Errorf("findings[0]=%+v, want invalid_asbuilt_reference with null target", decoded.Findings[0])
	}
	if decoded.Findings[1].Target == nil || *decoded.Findings[1].Target != "src/main.go" {
		t.Errorf("findings[1]=%+v, want normalized target", decoded.Findings[1])
	}

	errorResult := errorResult(
		newError(ErrorConfigUnreadable, nil, "config missing"),
		newError(ErrorInputUnreadable, stringPtr("docs/guide.md"), "input missing"),
	)
	encodedError, err := EncodeJSON(errorResult, true)
	if err != nil {
		t.Fatalf("EncodeJSON error result: %v", err)
	}
	if !strings.Contains(string(encodedError), "\n  \"schema_version\": ") ||
		!strings.Contains(string(encodedError), "\n      \"kind\": \"config_unreadable\"") ||
		strings.ContainsRune(string(encodedError), '\t') {
		t.Errorf("pretty output is not two-space indented:\n%s", encodedError)
	}
	assertJSONKeys(t, encodedError, "", []string{"schema_version", "status", "findings", "errors", "summary"})
	assertJSONKeys(t, encodedError, "errors", []string{"kind", "path", "message"})
	if !strings.Contains(string(encodedError), `"findings": []`) {
		t.Errorf("error result findings must encode as []:\n%s", encodedError)
	}
	if !strings.Contains(string(encodedError), `"path": null`) {
		t.Errorf("config_unreadable path must encode as null:\n%s", encodedError)
	}
	if !strings.Contains(string(encodedError), `"path": "docs/guide.md"`) {
		t.Errorf("input_unreadable path missing from output:\n%s", encodedError)
	}
	if !strings.Contains(string(encodedError), `"scan_complete": false`) ||
		!strings.Contains(string(encodedError), `"error_count": 2`) {
		t.Errorf("error summary invalid:\n%s", encodedError)
	}
}

func TestResultJSONEmptySlicesEncodeAsArrays(t *testing.T) {
	result := Result{Summary: Summary{ScanComplete: true}}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	text := string(encoded)
	if !strings.Contains(text, `"findings":[]`) || !strings.Contains(text, `"errors":[]`) {
		t.Errorf("empty collections must encode as []: %s", text)
	}
	if !strings.Contains(text, `"status":"clean"`) {
		t.Errorf("zero findings must encode clean status: %s", text)
	}
}

func assertJSONKeys(t *testing.T, data []byte, field string, want []string) {
	t.Helper()
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("unmarshal JSON: %v", err)
	}
	target := root
	if field == "findings" || field == "errors" {
		var items []map[string]json.RawMessage
		if err := json.Unmarshal(root[field], &items); err != nil {
			t.Fatalf("unmarshal %s: %v", field, err)
		}
		if len(items) == 0 {
			t.Fatalf("%s is empty, cannot inspect item keys", field)
		}
		target = items[0]
	} else if field != "" {
		var subsection map[string]json.RawMessage
		if err := json.Unmarshal(root[field], &subsection); err != nil {
			t.Fatalf("unmarshal %s: %v", field, err)
		}
		target = subsection
	}
	if len(target) != len(want) {
		t.Errorf("%s keys=%v, want exact set %v", field, mapKeys(target), want)
	}
	for _, key := range want {
		if _, ok := target[key]; !ok {
			t.Errorf("%s missing key %q", field, key)
		}
	}
}

func mapKeys(values map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	return keys
}
