package docsconsistency

import (
	"bytes"
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestResultCanonicalSorting(t *testing.T) {
	findings := []Finding{
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "b.md", Line: intPtr(1), Column: intPtr(1), Message: "m"},
		{Kind: FindingRetiredTermFound, TermID: "t1", Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "m"},
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "a.md", Line: intPtr(2), Column: intPtr(1), Message: "m"},
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "z"},
		{Kind: FindingUnusedException, TermID: "t0", Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "b"},
		{Kind: FindingUnusedException, TermID: "unused", Path: "a.md", Line: nil, Column: nil, Message: "u"},
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "a.md", Line: intPtr(1), Column: intPtr(5), Message: "m"},
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "a"},
	}
	excluded := []ExcludedSource{
		{Path: "docs/z.md", Selectors: []string{"b/**", "a/**"}},
		{Path: "docs/a.md", Selectors: []string{"z/**", "c/**"}},
	}
	originalFindings := append([]Finding(nil), findings...)
	originalExcluded := []ExcludedSource{
		{Path: "docs/z.md", Selectors: []string{"b/**", "a/**"}},
		{Path: "docs/a.md", Selectors: []string{"z/**", "c/**"}},
	}

	result := Result{
		Status:          StatusClean,
		Findings:        findings,
		Errors:          nil,
		ExcludedSources: excluded,
		Summary: Summary{
			ScanComplete:        true,
			SourceFilesScanned:  3,
			SourceFilesExcluded: 99,
			RetiredTermsChecked: 2,
			ProbesChecked:       4,
			MatchesDetected:     9,
			MatchesExcepted:     1,
			ExceptionsTotal:     2,
			ExceptionsUsed:      1,
			FindingCount:        99,
			ErrorCount:          5,
		},
	}

	canonical := result.Canonical()
	if canonical.Status != StatusFindings || ExitCode(canonical) != 1 {
		t.Fatalf("status=%q exit=%d, want findings/1", canonical.Status, ExitCode(canonical))
	}
	wantOrder := []Finding{
		{Kind: FindingUnusedException, TermID: "unused", Path: "a.md", Line: nil, Column: nil, Message: "u"},
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "a"},
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "z"},
		{Kind: FindingUnusedException, TermID: "t0", Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "b"},
		{Kind: FindingRetiredTermFound, TermID: "t1", Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "m"},
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "a.md", Line: intPtr(1), Column: intPtr(5), Message: "m"},
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "a.md", Line: intPtr(2), Column: intPtr(1), Message: "m"},
		{Kind: FindingRetiredTermFound, TermID: "t0", Path: "b.md", Line: intPtr(1), Column: intPtr(1), Message: "m"},
	}
	if !reflect.DeepEqual(canonical.Findings, wantOrder) {
		t.Errorf("findings order:\n got=%+v\nwant=%+v", canonical.Findings, wantOrder)
	}
	wantExcluded := []ExcludedSource{
		{Path: "docs/a.md", Selectors: []string{"c/**", "z/**"}},
		{Path: "docs/z.md", Selectors: []string{"a/**", "b/**"}},
	}
	if !reflect.DeepEqual(canonical.ExcludedSources, wantExcluded) {
		t.Errorf("excluded_sources=%+v, want %+v", canonical.ExcludedSources, wantExcluded)
	}
	wantSummary := Summary{
		ScanComplete:        true,
		SourceFilesScanned:  3,
		SourceFilesExcluded: 2,
		RetiredTermsChecked: 2,
		ProbesChecked:       4,
		MatchesDetected:     9,
		MatchesExcepted:     1,
		ExceptionsTotal:     2,
		ExceptionsUsed:      1,
		FindingCount:        8,
		ErrorCount:          0,
	}
	if canonical.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", canonical.Summary, wantSummary)
	}
	if !reflect.DeepEqual(result.Findings, originalFindings) {
		t.Error("Canonical mutated the original findings slice")
	}
	if !reflect.DeepEqual(result.ExcludedSources, originalExcluded) {
		t.Error("Canonical mutated the original excluded_sources slice")
	}

	cleanInput := result
	cleanInput.Findings = nil
	clean := cleanInput.Canonical()
	if clean.Status != StatusClean || ExitCode(clean) != 0 {
		t.Errorf("clean status=%q exit=%d, want clean/0", clean.Status, ExitCode(clean))
	}
	if clean.Findings == nil || len(clean.Findings) != 0 {
		t.Errorf("clean findings=%#v, want empty non-nil", clean.Findings)
	}
	if clean.Summary.FindingCount != 0 || clean.Summary.ErrorCount != 0 {
		t.Errorf("clean counts=%+v, want zero finding/error counts", clean.Summary)
	}
}

func TestResultErrorCanonicalSortingAndShape(t *testing.T) {
	errs := []Error{
		{Kind: ErrorProbeNotMatched, TermID: stringPtr("t2"), Message: "m"},
		{Kind: ErrorInputUnreadable, Path: stringPtr("b.md"), Message: "m"},
		{Kind: ErrorIncludeSelectorNoMatch, Selector: stringPtr("z/**"), Message: "m"},
		{Kind: ErrorInvalidConfiguration, Message: "b"},
		{Kind: ErrorInputUnreadable, Path: stringPtr("a.md"), Message: "m"},
		{Kind: ErrorProbeNotMatched, TermID: stringPtr("t1"), Message: "m"},
		{Kind: ErrorInvalidConfiguration, Message: "a"},
		{Kind: ErrorIncludeSelectorNoMatch, Selector: stringPtr("a/**"), Message: "m"},
	}
	result := Result{
		Status:          StatusClean,
		Findings:        []Finding{{Kind: FindingRetiredTermFound, TermID: "x", Path: "a.md", Line: intPtr(1), Column: intPtr(1), Message: "m"}},
		Errors:          errs,
		ExcludedSources: []ExcludedSource{{Path: "a.md", Selectors: []string{"a/**"}}},
		Summary: Summary{
			ScanComplete:        true,
			SourceFilesScanned:  5,
			RetiredTermsChecked: 2,
			ProbesChecked:       3,
			FindingCount:        1,
		},
	}

	canonical := result.Canonical()
	if canonical.Status != StatusError || ExitCode(canonical) != 2 {
		t.Fatalf("status=%q exit=%d, want error/2", canonical.Status, ExitCode(canonical))
	}
	if canonical.Findings == nil || len(canonical.Findings) != 0 {
		t.Errorf("findings=%#v, want empty non-nil", canonical.Findings)
	}
	if canonical.ExcludedSources == nil || len(canonical.ExcludedSources) != 0 {
		t.Errorf("excluded_sources=%#v, want empty non-nil", canonical.ExcludedSources)
	}
	wantSummary := Summary{ScanComplete: false, ErrorCount: len(errs)}
	if canonical.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", canonical.Summary, wantSummary)
	}
	expected := []Error{
		{Kind: ErrorIncludeSelectorNoMatch, Selector: stringPtr("a/**"), Message: "m"},
		{Kind: ErrorIncludeSelectorNoMatch, Selector: stringPtr("z/**"), Message: "m"},
		{Kind: ErrorInputUnreadable, Path: stringPtr("a.md"), Message: "m"},
		{Kind: ErrorInputUnreadable, Path: stringPtr("b.md"), Message: "m"},
		{Kind: ErrorInvalidConfiguration, Message: "a"},
		{Kind: ErrorInvalidConfiguration, Message: "b"},
		{Kind: ErrorProbeNotMatched, TermID: stringPtr("t1"), Message: "m"},
		{Kind: ErrorProbeNotMatched, TermID: stringPtr("t2"), Message: "m"},
	}
	if !reflect.DeepEqual(canonical.Errors, expected) {
		t.Errorf("errors order:\n got=%+v\nwant=%+v", canonical.Errors, expected)
	}

	encoded, err := EncodeJSON(canonical, false)
	if err != nil {
		t.Fatalf("EncodeJSON error: %v", err)
	}
	object := decodeJSONObject(t, encoded)
	assertJSONKeys(t, "result", object, "schema_version", "status", "findings", "errors", "excluded_sources", "summary")
	if raw := strings.TrimSpace(string(object["findings"])); raw != "[]" {
		t.Errorf("findings raw=%s, want []", raw)
	}
	if raw := strings.TrimSpace(string(object["excluded_sources"])); raw != "[]" {
		t.Errorf("excluded_sources raw=%s, want []", raw)
	}
	if got := decodeJSONString(t, object["status"]); got != "error" {
		t.Errorf("status=%q, want error", got)
	}
	if got := decodeJSONString(t, object["schema_version"]); got != ResultSchemaVersion {
		t.Errorf("schema_version=%q, want %q", got, ResultSchemaVersion)
	}

	var errorObjects []map[string]json.RawMessage
	if err := json.Unmarshal(object["errors"], &errorObjects); err != nil {
		t.Fatalf("decode errors: %v", err)
	}
	if len(errorObjects) != len(expected) {
		t.Fatalf("errors length=%d, want %d", len(errorObjects), len(expected))
	}
	for index, item := range errorObjects {
		assertJSONKeys(t, "error", item, "kind", "path", "selector", "term_id", "message")
		if got := decodeJSONString(t, item["kind"]); got != string(expected[index].Kind) {
			t.Errorf("errors[%d].kind=%q, want %q", index, got, expected[index].Kind)
		}
		if got := strings.TrimSpace(string(item["message"])); got == "" || got == "null" {
			t.Errorf("errors[%d].message=%s, want non-empty string", index, got)
		}
	}
	if raw := strings.TrimSpace(string(errorObjects[0]["path"])); raw != "null" {
		t.Errorf("selector error path=%s, want null", raw)
	}
	if raw := strings.TrimSpace(string(errorObjects[0]["term_id"])); raw != "null" {
		t.Errorf("selector error term_id=%s, want null", raw)
	}
	if raw := strings.TrimSpace(string(errorObjects[2]["selector"])); raw != "null" {
		t.Errorf("input error selector=%s, want null", raw)
	}

	var summary Summary
	if err := json.Unmarshal(object["summary"], &summary); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if summary != wantSummary {
		t.Errorf("decoded summary=%+v, want %+v", summary, wantSummary)
	}
}

func TestEncodeJSONShapeAndPretty(t *testing.T) {
	result := Result{
		Status: StatusFindings,
		Findings: []Finding{
			{Kind: FindingUnusedException, TermID: "legacy-name", Path: "docs/a.md", Line: nil, Column: nil, Message: "unused"},
			{Kind: FindingRetiredTermFound, TermID: "legacy-name", Path: "docs/a.md", Line: intPtr(2), Column: intPtr(3), Message: "found"},
		},
		ExcludedSources: []ExcludedSource{{Path: "docs/archive/old.md", Selectors: []string{"docs/archive/**"}}},
		Summary:         Summary{ScanComplete: true},
	}

	compact, err := EncodeJSON(result, false)
	if err != nil {
		t.Fatalf("EncodeJSON(compact) error: %v", err)
	}
	if !bytes.HasSuffix(compact, []byte("\n")) {
		t.Error("compact JSON does not end with a newline")
	}
	body := compact[:len(compact)-1]
	if bytes.ContainsAny(body, "\n\r\t") {
		t.Errorf("compact JSON contains newlines/tabs:\n%s", compact)
	}
	if !bytes.HasPrefix(body, []byte(`{"schema_version":"groundwork-docs-consistency-result-v1",`)) {
		t.Errorf("compact JSON prefix unexpected:\n%s", compact)
	}
	if bytes.Contains(body, []byte(`"findings":null`)) || bytes.Contains(body, []byte(`"errors":null`)) ||
		bytes.Contains(body, []byte(`"excluded_sources":null`)) {
		t.Errorf("compact JSON contains null arrays:\n%s", compact)
	}

	marshaled, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("json.Marshal error: %v", err)
	}
	if !bytes.Equal(marshaled, body) {
		t.Errorf("json.Marshal body differs from compact EncodeJSON:\nmarshal=%s\nencode=%s", marshaled, body)
	}

	pretty, err := EncodeJSON(result, true)
	if err != nil {
		t.Fatalf("EncodeJSON(pretty) error: %v", err)
	}
	if !bytes.HasSuffix(pretty, []byte("\n")) {
		t.Error("pretty JSON does not end with a newline")
	}
	if !bytes.HasPrefix(pretty, []byte("{\n  \"schema_version\": \"groundwork-docs-consistency-result-v1\",\n")) {
		t.Errorf("pretty JSON prefix unexpected:\n%s", pretty)
	}
	if !bytes.Contains(pretty, []byte("\n  \"status\": \"findings\",\n")) {
		t.Errorf("pretty JSON missing two-space status line:\n%s", pretty)
	}
	if !bytes.Contains(pretty, []byte("\n      \"kind\": \"unused_exception\",\n")) {
		t.Errorf("pretty JSON missing six-space nested field:\n%s", pretty)
	}
	if bytes.ContainsRune(pretty, '\t') {
		t.Error("pretty JSON contains tabs")
	}
	if !bytes.HasSuffix(pretty, []byte("\n}\n")) {
		t.Errorf("pretty JSON suffix unexpected:\n%s", pretty)
	}

	var compactValue, prettyValue any
	if err := json.Unmarshal(compact, &compactValue); err != nil {
		t.Fatalf("unmarshal compact: %v", err)
	}
	if err := json.Unmarshal(pretty, &prettyValue); err != nil {
		t.Fatalf("unmarshal pretty: %v", err)
	}
	if !reflect.DeepEqual(compactValue, prettyValue) {
		t.Error("compact and pretty JSON decode to different values")
	}

	object := decodeJSONObject(t, compact)
	assertJSONKeys(t, "result", object, "schema_version", "status", "findings", "errors", "excluded_sources", "summary")
	if got := strings.TrimSpace(string(object["errors"])); got != "[]" {
		t.Errorf("errors raw=%s, want []", got)
	}

	var findingObjects []map[string]json.RawMessage
	if err := json.Unmarshal(object["findings"], &findingObjects); err != nil {
		t.Fatalf("decode findings: %v", err)
	}
	if len(findingObjects) != 2 {
		t.Fatalf("findings length=%d, want 2", len(findingObjects))
	}
	for index, item := range findingObjects {
		assertJSONKeys(t, "finding", item, "kind", "term_id", "path", "line", "column", "message")
		if got := decodeJSONString(t, item["kind"]); got != string(result.Findings[index].Kind) && index == 0 {
			t.Errorf("findings[0].kind=%q, want unused_exception", got)
		}
	}
	if got := decodeJSONString(t, findingObjects[0]["kind"]); got != string(FindingUnusedException) {
		t.Errorf("findings[0].kind=%q, want unused_exception (null line sorts first)", got)
	}
	if raw := strings.TrimSpace(string(findingObjects[0]["line"])); raw != "null" {
		t.Errorf("unused_exception line=%s, want null", raw)
	}
	if raw := strings.TrimSpace(string(findingObjects[0]["column"])); raw != "null" {
		t.Errorf("unused_exception column=%s, want null", raw)
	}
	if got := decodeJSONString(t, findingObjects[1]["kind"]); got != string(FindingRetiredTermFound) {
		t.Errorf("findings[1].kind=%q, want retired_term_found", got)
	}
	if raw := strings.TrimSpace(string(findingObjects[1]["line"])); raw != "2" {
		t.Errorf("retired_term_found line=%s, want 2", raw)
	}
	if raw := strings.TrimSpace(string(findingObjects[1]["column"])); raw != "3" {
		t.Errorf("retired_term_found column=%s, want 3", raw)
	}

	var excludedObjects []map[string]json.RawMessage
	if err := json.Unmarshal(object["excluded_sources"], &excludedObjects); err != nil {
		t.Fatalf("decode excluded_sources: %v", err)
	}
	if len(excludedObjects) != 1 {
		t.Fatalf("excluded_sources length=%d, want 1", len(excludedObjects))
	}
	assertJSONKeys(t, "excluded_source", excludedObjects[0], "path", "selectors")

	var summaryObject map[string]json.RawMessage
	if err := json.Unmarshal(object["summary"], &summaryObject); err != nil {
		t.Fatalf("decode summary object: %v", err)
	}
	assertJSONKeys(t, "summary", summaryObject,
		"scan_complete", "source_files_scanned", "source_files_excluded", "retired_terms_checked",
		"probes_checked", "matches_detected", "matches_excepted", "exceptions_total",
		"exceptions_used", "finding_count", "error_count")
	var summary Summary
	if err := json.Unmarshal(object["summary"], &summary); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	wantSummary := Summary{
		ScanComplete:        true,
		SourceFilesExcluded: 1,
		FindingCount:        2,
	}
	if summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", summary, wantSummary)
	}
}

func decodeJSONObject(t *testing.T, data []byte) map[string]json.RawMessage {
	t.Helper()
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatalf("decode JSON object: %v\n%s", err, data)
	}
	return object
}

func decodeJSONString(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("decode JSON string from %s: %v", raw, err)
	}
	return value
}

func assertJSONKeys(t *testing.T, label string, object map[string]json.RawMessage, want ...string) {
	t.Helper()
	got := make([]string, 0, len(object))
	for key := range object {
		got = append(got, key)
	}
	sort.Strings(got)
	expected := append([]string(nil), want...)
	sort.Strings(expected)
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("%s keys=%v, want exactly %v", label, got, expected)
	}
}
