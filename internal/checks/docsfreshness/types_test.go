package docsfreshness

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
		{Kind: FindingStaleHeaderClaim, Path: "b.md", Source: stringPtr("s0"), Message: "m"},
		{Kind: FindingMissingNavigationTarget, Path: "a.md", Line: intPtr(2), Column: intPtr(1), Target: stringPtr("x.md"), Message: "m"},
		{Kind: FindingInvalidNavigationTarget, Path: "a.md", Line: intPtr(2), Column: intPtr(1), Message: "m"},
		{Kind: FindingMissingNavigationTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("z.md"), Message: "m"},
		{Kind: FindingMissingNavigationTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("a.md"), Message: "m"},
		{Kind: FindingStaleHeaderClaim, Path: "a.md", Source: stringPtr("s1"), Message: "m"},
		{Kind: FindingStaleHeaderClaim, Path: "a.md", Source: stringPtr("s0"), Message: "m"},
		{Kind: FindingInvalidNavigationTarget, Path: "a.md", Line: intPtr(2), Column: intPtr(2), Message: "m"},
		{Kind: FindingInvalidNavigationTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "m"},
		{Kind: FindingMissingNavigationTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("a.md"), Message: "a"},
	}
	original := append([]Finding(nil), findings...)
	result := Result{
		Status:   StatusClean,
		Findings: findings,
		Errors:   nil,
		Summary: Summary{
			ScanComplete:             true,
			SourcesChecked:           3,
			HeaderClaimsChecked:      4,
			NavigationTablesChecked:  2,
			NavigationTargetsChecked: 5,
			FindingCount:             99,
			ErrorCount:               7,
		},
	}

	canonical := result.Canonical()
	if canonical.Status != StatusFindings || ExitCode(canonical) != 1 {
		t.Fatalf("status=%q exit=%d, want findings/1", canonical.Status, ExitCode(canonical))
	}
	wantOrder := []Finding{
		{Kind: FindingStaleHeaderClaim, Path: "a.md", Source: stringPtr("s0"), Message: "m"},
		{Kind: FindingStaleHeaderClaim, Path: "a.md", Source: stringPtr("s1"), Message: "m"},
		{Kind: FindingMissingNavigationTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("a.md"), Message: "a"},
		{Kind: FindingMissingNavigationTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("a.md"), Message: "m"},
		{Kind: FindingMissingNavigationTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(1), Target: stringPtr("z.md"), Message: "m"},
		{Kind: FindingInvalidNavigationTarget, Path: "a.md", Line: intPtr(1), Column: intPtr(2), Message: "m"},
		{Kind: FindingInvalidNavigationTarget, Path: "a.md", Line: intPtr(2), Column: intPtr(1), Message: "m"},
		{Kind: FindingMissingNavigationTarget, Path: "a.md", Line: intPtr(2), Column: intPtr(1), Target: stringPtr("x.md"), Message: "m"},
		{Kind: FindingInvalidNavigationTarget, Path: "a.md", Line: intPtr(2), Column: intPtr(2), Message: "m"},
		{Kind: FindingStaleHeaderClaim, Path: "b.md", Source: stringPtr("s0"), Message: "m"},
	}
	if !reflect.DeepEqual(canonical.Findings, wantOrder) {
		t.Errorf("findings order:\n got=%+v\nwant=%+v", canonical.Findings, wantOrder)
	}
	if !reflect.DeepEqual(result.Findings, original) {
		t.Error("Canonical mutated the original findings slice")
	}
	if canonical.Errors == nil {
		t.Error("Canonical errors is nil, want empty slice")
	}
	wantSummary := Summary{
		ScanComplete:             true,
		SourcesChecked:           3,
		HeaderClaimsChecked:      4,
		NavigationTablesChecked:  2,
		NavigationTargetsChecked: 5,
		FindingCount:             10,
		ErrorCount:               0,
	}
	if canonical.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", canonical.Summary, wantSummary)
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
		{Kind: ErrorSourceValueUnavailable, Path: stringPtr("b.md"), Source: stringPtr("s1"), Message: "m"},
		{Kind: ErrorInputUnreadable, Path: stringPtr("b.md"), Message: "m"},
		{Kind: ErrorInputUnreadable, Path: stringPtr("a.md"), Message: "m"},
		{Kind: ErrorSourceValueUnavailable, Path: stringPtr("a.md"), Source: stringPtr("s2"), Message: "m"},
		{Kind: ErrorSourceValueUnavailable, Path: stringPtr("a.md"), Source: stringPtr("s1"), Message: "z"},
		{Kind: ErrorNavigationTableInvalid, Path: stringPtr("t.md"), Message: "b"},
		{Kind: ErrorInvalidConfiguration, Message: "b"},
		{Kind: ErrorInvalidConfiguration, Message: "a"},
		{Kind: ErrorRootInvalid, Message: "r"},
		{Kind: ErrorNavigationTableInvalid, Path: stringPtr("t.md"), Message: "a"},
	}
	result := Result{
		Status:   StatusClean,
		Findings: []Finding{{Kind: FindingStaleHeaderClaim, Path: "a.md", Source: stringPtr("s"), Message: "m"}},
		Errors:   errs,
		Summary: Summary{
			ScanComplete:        true,
			SourcesChecked:      5,
			HeaderClaimsChecked: 2,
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
	wantSummary := Summary{ScanComplete: false, ErrorCount: len(errs)}
	if canonical.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", canonical.Summary, wantSummary)
	}
	wantOrder := []Error{
		{Kind: ErrorInputUnreadable, Path: stringPtr("a.md"), Message: "m"},
		{Kind: ErrorInputUnreadable, Path: stringPtr("b.md"), Message: "m"},
		{Kind: ErrorInvalidConfiguration, Message: "a"},
		{Kind: ErrorInvalidConfiguration, Message: "b"},
		{Kind: ErrorNavigationTableInvalid, Path: stringPtr("t.md"), Message: "a"},
		{Kind: ErrorNavigationTableInvalid, Path: stringPtr("t.md"), Message: "b"},
		{Kind: ErrorRootInvalid, Message: "r"},
		{Kind: ErrorSourceValueUnavailable, Path: stringPtr("a.md"), Source: stringPtr("s1"), Message: "z"},
		{Kind: ErrorSourceValueUnavailable, Path: stringPtr("a.md"), Source: stringPtr("s2"), Message: "m"},
		{Kind: ErrorSourceValueUnavailable, Path: stringPtr("b.md"), Source: stringPtr("s1"), Message: "m"},
	}
	if !reflect.DeepEqual(canonical.Errors, wantOrder) {
		t.Errorf("errors order:\n got=%+v\nwant=%+v", canonical.Errors, wantOrder)
	}

	encoded, err := EncodeJSON(canonical, false)
	if err != nil {
		t.Fatalf("EncodeJSON error: %v", err)
	}
	object := decodeJSONObject(t, encoded)
	assertJSONKeys(t, "result", object, "schema_version", "status", "findings", "errors", "summary")
	if raw := strings.TrimSpace(string(object["findings"])); raw != "[]" {
		t.Errorf("findings raw=%s, want []", raw)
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
	if len(errorObjects) != len(wantOrder) {
		t.Fatalf("errors length=%d, want %d", len(errorObjects), len(wantOrder))
	}
	for index, item := range errorObjects {
		assertJSONKeys(t, "error", item, "kind", "path", "source", "message")
		if got := decodeJSONString(t, item["kind"]); got != string(wantOrder[index].Kind) {
			t.Errorf("errors[%d].kind=%q, want %q", index, got, wantOrder[index].Kind)
		}
		if got := strings.TrimSpace(string(item["message"])); got == "" || got == "null" {
			t.Errorf("errors[%d].message=%s, want non-empty string", index, got)
		}
	}
	if raw := strings.TrimSpace(string(errorObjects[2]["path"])); raw != "null" {
		t.Errorf("invalid_configuration path=%s, want null", raw)
	}
	if raw := strings.TrimSpace(string(errorObjects[2]["source"])); raw != "null" {
		t.Errorf("invalid_configuration source=%s, want null", raw)
	}
	if raw := strings.TrimSpace(string(errorObjects[3]["source"])); raw != "null" {
		t.Errorf("input_unreadable source=%s, want null", raw)
	}
	if raw := strings.TrimSpace(string(errorObjects[7]["source"])); raw != `"s1"` {
		t.Errorf("source_value_unavailable source=%s, want \"s1\"", raw)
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
			{Kind: FindingStaleHeaderClaim, Path: "docs/a.md", Source: stringPtr("release-version"), Message: "stale"},
			{Kind: FindingMissingNavigationTarget, Path: "docs/a.md", Line: intPtr(2), Column: intPtr(3), Target: stringPtr("docs/missing.md"), Message: "missing"},
		},
		Summary: Summary{ScanComplete: true},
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
	if !bytes.HasPrefix(body, []byte(`{"schema_version":"groundwork-docs-freshness-result-v1",`)) {
		t.Errorf("compact JSON prefix unexpected:\n%s", compact)
	}
	if bytes.Contains(body, []byte(`"findings":null`)) || bytes.Contains(body, []byte(`"errors":null`)) {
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
	if !bytes.HasPrefix(pretty, []byte("{\n  \"schema_version\": \"groundwork-docs-freshness-result-v1\",\n")) {
		t.Errorf("pretty JSON prefix unexpected:\n%s", pretty)
	}
	if !bytes.Contains(pretty, []byte("\n  \"status\": \"findings\",\n")) {
		t.Errorf("pretty JSON missing two-space status line:\n%s", pretty)
	}
	if !bytes.Contains(pretty, []byte("\n      \"kind\": \"stale_header_claim\",\n")) {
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
	assertJSONKeys(t, "result", object, "schema_version", "status", "findings", "errors", "summary")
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
	assertJSONKeys(t, "stale finding", findingObjects[0], "kind", "path", "line", "column", "source", "target", "message")
	for _, key := range []string{"line", "column", "target"} {
		if raw := strings.TrimSpace(string(findingObjects[0][key])); raw != "null" {
			t.Errorf("stale finding %s=%s, want null", key, raw)
		}
	}
	if got := decodeJSONString(t, findingObjects[0]["source"]); got != "release-version" {
		t.Errorf("stale finding source=%q, want release-version", got)
	}
	assertJSONKeys(t, "navigation finding", findingObjects[1], "kind", "path", "line", "column", "source", "target", "message")
	if raw := strings.TrimSpace(string(findingObjects[1]["line"])); raw != "2" {
		t.Errorf("navigation finding line=%s, want 2", raw)
	}
	if raw := strings.TrimSpace(string(findingObjects[1]["column"])); raw != "3" {
		t.Errorf("navigation finding column=%s, want 3", raw)
	}
	if raw := strings.TrimSpace(string(findingObjects[1]["source"])); raw != "null" {
		t.Errorf("navigation finding source=%s, want null", raw)
	}
	if got := decodeJSONString(t, findingObjects[1]["target"]); got != "docs/missing.md" {
		t.Errorf("navigation finding target=%q, want docs/missing.md", got)
	}

	var summaryObject map[string]json.RawMessage
	if err := json.Unmarshal(object["summary"], &summaryObject); err != nil {
		t.Fatalf("decode summary object: %v", err)
	}
	assertJSONKeys(t, "summary", summaryObject,
		"scan_complete", "sources_checked", "header_claims_checked", "navigation_tables_checked",
		"navigation_targets_checked", "finding_count", "error_count")
	var summary Summary
	if err := json.Unmarshal(object["summary"], &summary); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	wantSummary := Summary{ScanComplete: true, FindingCount: 2}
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
