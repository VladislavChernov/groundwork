package adrstatus

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestExitCode(t *testing.T) {
	cases := []struct {
		name   string
		result Result
		want   int
	}{
		{"clean", Result{Status: StatusClean, Summary: Summary{ScanComplete: true}}, 0},
		{"findings", Result{Status: StatusFindings, Findings: []Finding{{Kind: FindingMissingRegistryEntry, Path: "r", Message: "m"}}, Summary: Summary{ScanComplete: true}}, 1},
		{"error", Result{Status: StatusError, Errors: []Error{{Kind: ErrorConfigUnreadable, Message: "m"}}}, 2},
		{"zero value is error", Result{}, 2},
		{"clean without scan_complete is error", Result{Status: StatusClean}, 2},
		{"findings with errors is error", Result{
			Status:   StatusFindings,
			Findings: []Finding{{Kind: FindingMissingRegistryEntry, Path: "r", Message: "m"}},
			Errors:   []Error{{Kind: ErrorRootInvalid, Message: "m"}},
		}, 2},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := ExitCode(test.result); got != test.want {
				t.Errorf("ExitCode(%+v) = %d, want %d", test.result, got, test.want)
			}
		})
	}
}

func TestCanonicalErrorPriorityAndCounters(t *testing.T) {
	result := Result{
		Status: StatusClean,
		Findings: []Finding{{
			Kind:    FindingMissingRegistryEntry,
			Path:    "docs/decisions/README.md",
			ADRID:   stringPtr("ADR-0001"),
			Message: "missing",
		}},
		Errors: []Error{{
			Kind:    ErrorRootInvalid,
			Message: "bad root",
		}},
		Summary: Summary{
			ScanComplete:             true,
			ADRsChecked:              5,
			SupersededADRsChecked:    2,
			SupersessionLinksChecked: 3,
			RegistriesChecked:        1,
			RegistryEntriesChecked:   4,
			StatusClaimsChecked:      2,
			FindingCount:             1,
		},
	}
	got := result.Canonical()
	if got.SchemaVersion != ResultSchemaVersion || got.Status != StatusError {
		t.Errorf("header=(%q, %q), want (%q, %q)", got.SchemaVersion, got.Status, ResultSchemaVersion, StatusError)
	}
	if got.Findings == nil || len(got.Findings) != 0 {
		t.Errorf("findings=%#v, want empty non-nil", got.Findings)
	}
	if len(got.Errors) != 1 || got.Errors[0].Kind != ErrorRootInvalid {
		t.Errorf("errors=%#v, want one root_invalid", got.Errors)
	}
	wantSummary := Summary{ScanComplete: false, ErrorCount: 1}
	if got.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", got.Summary, wantSummary)
	}
}

func TestCanonicalIncompleteScanWithoutErrorsIsError(t *testing.T) {
	got := Result{Summary: Summary{ScanComplete: false, ADRsChecked: 3}}.Canonical()
	if got.Status != StatusError || got.Findings == nil || got.Errors == nil || len(got.Errors) != 0 {
		t.Errorf("result=%+v, want error with empty arrays", got)
	}
	if want := (Summary{}); got.Summary != want {
		t.Errorf("summary=%+v, want %+v", got.Summary, want)
	}
}

func TestCanonicalCountersForCleanAndFindings(t *testing.T) {
	clean := Result{
		Summary: Summary{
			ScanComplete:             true,
			ADRsChecked:              2,
			SupersededADRsChecked:    1,
			SupersessionLinksChecked: 1,
			RegistriesChecked:        1,
			RegistryEntriesChecked:   2,
			StatusClaimsChecked:      1,
		},
	}
	gotClean := clean.Canonical()
	if gotClean.Status != StatusClean || gotClean.Summary.FindingCount != 0 || gotClean.Summary.ErrorCount != 0 {
		t.Errorf("clean result=%+v", gotClean)
	}

	findings := Result{
		Status: StatusClean,
		Findings: []Finding{
			{Kind: FindingMissingRegistryEntry, Path: "r", ADRID: stringPtr("ADR-0002"), Message: "b"},
			{Kind: FindingMissingRegistryEntry, Path: "r", ADRID: stringPtr("ADR-0001"), Message: "a"},
		},
		Summary: Summary{ScanComplete: true},
	}
	gotFindings := findings.Canonical()
	if gotFindings.Status != StatusFindings || gotFindings.Summary.FindingCount != 2 || gotFindings.Summary.ErrorCount != 0 {
		t.Errorf("findings result=%+v", gotFindings)
	}
}

func TestCanonicalSortsFindings(t *testing.T) {
	input := []Finding{
		{Kind: FindingRegistryEntryTargetMismatch, Path: "b.md", Line: intPtr(1), ADRID: stringPtr("ADR-0001"), Message: "b1"},
		{Kind: FindingMissingRegistryEntry, Path: "a.md", Line: intPtr(5), ADRID: stringPtr("ADR-0002"), Message: "a5"},
		{Kind: FindingSupersededChainCycle, Path: "a.md", Line: nil, ADRID: stringPtr("ADR-0009"), Message: "nil"},
		{Kind: FindingDanglingSuccessor, Path: "a.md", Line: intPtr(5), ADRID: stringPtr("ADR-0001"), RelatedADRID: stringPtr("ADR-0009"), Message: "rel"},
		{Kind: FindingIncompleteSupersededChain, Path: "a.md", Line: intPtr(5), ADRID: stringPtr("ADR-0001"), RelatedADRID: stringPtr("ADR-0003"), Message: "rel"},
		{Kind: FindingDanglingSuccessor, Path: "a.md", Line: intPtr(5), ADRID: stringPtr("ADR-0001"), RelatedADRID: stringPtr("ADR-0002"), Message: "rel"},
		{Kind: FindingDanglingSuccessor, Path: "a.md", Line: intPtr(5), ADRID: stringPtr("ADR-0001"), RelatedADRID: nil, Message: "rel"},
		{Kind: FindingDanglingSuccessor, Path: "a.md", Line: intPtr(5), ADRID: nil, Message: "rel"},
		{Kind: FindingDanglingSuccessor, Path: "a.md", Line: intPtr(5), ADRID: stringPtr("ADR-0001"), RelatedADRID: stringPtr("ADR-0002"), Target: stringPtr("x"), Message: "rel"},
		{Kind: FindingDanglingSuccessor, Path: "a.md", Line: intPtr(5), ADRID: stringPtr("ADR-0001"), RelatedADRID: stringPtr("ADR-0002"), Message: "a-rel"},
		{Kind: FindingDanglingSuccessor, Path: "a.md", Line: intPtr(2), ADRID: stringPtr("ADR-0009"), Message: "a2"},
	}
	got := Result{Findings: input, Summary: Summary{ScanComplete: true}}.Canonical().Findings
	wantHashes := []string{
		"superseded_chain_cycle|ADR-0009|null|null|nil",
		"dangling_adr_successor|ADR-0009|null|null|a2",
		"dangling_adr_successor|null|null|null|rel",
		"dangling_adr_successor|ADR-0001|null|null|rel",
		"dangling_adr_successor|ADR-0001|ADR-0002|null|a-rel",
		"dangling_adr_successor|ADR-0001|ADR-0002|null|rel",
		"dangling_adr_successor|ADR-0001|ADR-0002|x|rel",
		"dangling_adr_successor|ADR-0001|ADR-0009|null|rel",
		"incomplete_superseded_chain|ADR-0001|ADR-0003|null|rel",
		"missing_registry_entry|ADR-0002|null|null|a5",
		"registry_entry_target_mismatch|ADR-0001|null|null|b1",
	}
	if len(got) != len(wantHashes) {
		t.Fatalf("len(findings)=%d, want %d", len(got), len(wantHashes))
	}
	for index, want := range wantHashes {
		gotHash := string(got[index].Kind) + "|" + nullableString(got[index].ADRID) + "|" +
			nullableString(got[index].RelatedADRID) + "|" + nullableString(got[index].Target) + "|" + got[index].Message
		if gotHash != want {
			t.Errorf("findings[%d]=%s, want %s", index, gotHash, want)
		}
	}
	if got[0].Path != "a.md" || got[0].Line != nil || got[1].Path != "a.md" || got[1].Line == nil || *got[1].Line != 2 {
		t.Errorf("path/line ordering unexpected: %+v %+v", got[0], got[1])
	}
	if got[3].Line == nil || *got[3].Line != 5 || got[10].Path != "b.md" || got[10].Line == nil || *got[10].Line != 1 {
		t.Errorf("path/line ordering unexpected: %+v %+v", got[3], got[10])
	}
}

func TestCanonicalSortsErrors(t *testing.T) {
	input := []Error{
		{Kind: ErrorRootInvalid, Path: nil, Line: nil, ADRID: nil, Message: "root"},
		{Kind: ErrorRegistryInvalid, Path: stringPtr("b.md"), Line: intPtr(3), ADRID: nil, Message: "b3"},
		{Kind: ErrorRegistryInvalid, Path: stringPtr("a.md"), Line: intPtr(9), ADRID: nil, Message: "a9"},
		{Kind: ErrorRegistryInvalid, Path: stringPtr("a.md"), Line: nil, ADRID: nil, Message: "a-nil"},
		{Kind: ErrorADRDocumentInvalid, Path: stringPtr("c.md"), Line: nil, ADRID: stringPtr("ADR-0002"), Message: "c2"},
		{Kind: ErrorADRDocumentInvalid, Path: stringPtr("c.md"), Line: nil, ADRID: stringPtr("ADR-0001"), Message: "c1"},
		{Kind: ErrorADRDocumentInvalid, Path: stringPtr("c.md"), Line: nil, ADRID: stringPtr("ADR-0001"), Message: "a"},
	}
	got := Result{Errors: input}.Canonical().Errors
	wantHashes := []string{
		"adr_document_invalid|c.md|null|ADR-0001|a",
		"adr_document_invalid|c.md|null|ADR-0001|c1",
		"adr_document_invalid|c.md|null|ADR-0002|c2",
		"registry_invalid|a.md|null|null|a-nil",
		"registry_invalid|a.md|9|null|a9",
		"registry_invalid|b.md|3|null|b3",
		"root_invalid|null|null|null|root",
	}
	if len(got) != len(wantHashes) {
		t.Fatalf("len(errors)=%d, want %d", len(got), len(wantHashes))
	}
	for index, want := range wantHashes {
		gotHash := string(got[index].Kind) + "|" + nullableString(got[index].Path) + "|" +
			nullableInt(got[index].Line) + "|" + nullableString(got[index].ADRID) + "|" + got[index].Message
		if gotHash != want {
			t.Errorf("errors[%d]=%s, want %s", index, gotHash, want)
		}
	}
}

func nullableString(value *string) string {
	if value == nil {
		return "null"
	}
	return *value
}

func nullableInt(value *int) string {
	if value == nil {
		return "null"
	}
	return strconv.Itoa(*value)
}

func TestResultJSONShapeAndOrder(t *testing.T) {
	t.Run("findings result", func(t *testing.T) {
		result := Result{
			Findings: []Finding{{
				Kind:    FindingStaleADRStatusClaim,
				Path:    "README.md",
				ADRID:   stringPtr("ADR-0001"),
				Message: "msg",
			}},
			Summary: Summary{ScanComplete: true},
		}
		encoded, err := EncodeJSON(result, false)
		if err != nil {
			t.Fatalf("EncodeJSON error: %v", err)
		}
		want := `{"schema_version":"groundwork-adr-status-result-v1","status":"findings","findings":[{"kind":"stale_adr_status_claim","path":"README.md","line":null,"adr_id":"ADR-0001","related_adr_id":null,"target":null,"message":"msg"}],"errors":[],"summary":{"scan_complete":true,"adrs_checked":0,"superseded_adrs_checked":0,"supersession_links_checked":0,"registries_checked":0,"registry_entries_checked":0,"status_claims_checked":0,"finding_count":1,"error_count":0}}` + "\n"
		if string(encoded) != want {
			t.Errorf("JSON mismatch:\n got=%s\nwant=%s", encoded, want)
		}
		if strings.Contains(strings.TrimSuffix(string(encoded), "\n"), "\n") {
			t.Error("compact JSON contains inner newline")
		}
		var decoded map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &decoded); err != nil {
			t.Fatalf("unmarshal result: %v", err)
		}
		if len(decoded) != 5 {
			t.Errorf("top-level fields=%v, want exactly 5", decoded)
		}
		for _, name := range []string{"schema_version", "status", "findings", "errors", "summary"} {
			if _, ok := decoded[name]; !ok {
				t.Errorf("missing top-level field %q", name)
			}
		}
	})

	t.Run("error result", func(t *testing.T) {
		result := errorResult(Error{Kind: ErrorConfigUnreadable, Message: "x"})
		encoded, err := EncodeJSON(result, false)
		if err != nil {
			t.Fatalf("EncodeJSON error: %v", err)
		}
		want := `{"schema_version":"groundwork-adr-status-result-v1","status":"error","findings":[],"errors":[{"kind":"config_unreadable","path":null,"line":null,"adr_id":null,"message":"x"}],"summary":{"scan_complete":false,"adrs_checked":0,"superseded_adrs_checked":0,"supersession_links_checked":0,"registries_checked":0,"registry_entries_checked":0,"status_claims_checked":0,"finding_count":0,"error_count":1}}` + "\n"
		if string(encoded) != want {
			t.Errorf("JSON mismatch:\n got=%s\nwant=%s", encoded, want)
		}
	})

	t.Run("clean result has empty arrays", func(t *testing.T) {
		encoded, err := EncodeJSON(Result{Summary: Summary{ScanComplete: true}}, false)
		if err != nil {
			t.Fatalf("EncodeJSON error: %v", err)
		}
		text := string(encoded)
		if !strings.Contains(text, `"findings":[],"errors":[]`) {
			t.Errorf("clean JSON must contain empty arrays, got:\n%s", text)
		}
		if !strings.Contains(text, `"status":"clean"`) {
			t.Errorf("clean JSON status missing:\n%s", text)
		}
	})
}

func TestEncodeJSONPretty(t *testing.T) {
	result := Result{
		Findings: []Finding{{
			Kind:    FindingMissingRegistryEntry,
			Path:    "docs/decisions/README.md",
			ADRID:   stringPtr("ADR-0001"),
			Message: "m",
		}},
		Summary: Summary{ScanComplete: true, ADRsChecked: 1, RegistriesChecked: 1},
	}
	compact, err := EncodeJSON(result, false)
	if err != nil {
		t.Fatalf("EncodeJSON compact error: %v", err)
	}
	pretty, err := EncodeJSON(result, true)
	if err != nil {
		t.Fatalf("EncodeJSON pretty error: %v", err)
	}
	if !strings.HasPrefix(string(pretty), "{\n  \"schema_version\": \"groundwork-adr-status-result-v1\",\n") {
		t.Errorf("pretty prefix unexpected:\n%s", pretty)
	}
	if !strings.HasSuffix(string(pretty), "}\n") {
		t.Errorf("pretty output must end with newline:\n%s", pretty)
	}
	if strings.ContainsRune(string(pretty), '\t') {
		t.Error("pretty output contains tabs")
	}
	if !strings.HasSuffix(string(compact), "\n") {
		t.Error("compact output must end with newline")
	}
	var compactValue, prettyValue any
	if err := json.Unmarshal(compact, &compactValue); err != nil {
		t.Fatalf("unmarshal compact: %v", err)
	}
	if err := json.Unmarshal(pretty, &prettyValue); err != nil {
		t.Fatalf("unmarshal pretty: %v", err)
	}
	if !reflect.DeepEqual(compactValue, prettyValue) {
		t.Error("compact and pretty JSON values differ")
	}
}

func TestCanonicalClonesAndDoesNotMutateInput(t *testing.T) {
	line := 7
	adrID := "ADR-0001"
	related := "ADR-0002"
	target := "docs/a.md"
	path := "docs/decisions/README.md"
	findings := []Finding{{
		Kind:         FindingRegistryEntryTargetMismatch,
		Path:         "docs/decisions/README.md",
		Line:         &line,
		ADRID:        &adrID,
		RelatedADRID: &related,
		Target:       &target,
		Message:      "m",
	}}
	errorsList := []Error{{
		Kind:    ErrorInputUnreadable,
		Path:    &path,
		Line:    &line,
		ADRID:   &adrID,
		Message: "e",
	}}

	canonicalFindings := Result{Findings: findings, Summary: Summary{ScanComplete: true}}.Canonical()
	canonicalErrors := Result{Errors: errorsList}.Canonical()
	line = 99
	adrID = "CHANGED"
	related = "CHANGED"
	target = "CHANGED"
	path = "CHANGED"
	findings[0].Message = "CHANGED"
	errorsList[0].Message = "CHANGED"

	if canonicalFindings.Findings[0].Line == nil || *canonicalFindings.Findings[0].Line != 7 ||
		canonicalFindings.Findings[0].ADRID == nil || *canonicalFindings.Findings[0].ADRID != "ADR-0001" ||
		canonicalFindings.Findings[0].RelatedADRID == nil || *canonicalFindings.Findings[0].RelatedADRID != "ADR-0002" ||
		canonicalFindings.Findings[0].Target == nil || *canonicalFindings.Findings[0].Target != "docs/a.md" ||
		canonicalFindings.Findings[0].Message != "m" {
		t.Errorf("canonical findings aliased input: %+v", canonicalFindings.Findings[0])
	}
	if canonicalErrors.Errors[0].Path == nil || *canonicalErrors.Errors[0].Path != "docs/decisions/README.md" ||
		canonicalErrors.Errors[0].Line == nil || *canonicalErrors.Errors[0].Line != 7 ||
		canonicalErrors.Errors[0].ADRID == nil || *canonicalErrors.Errors[0].ADRID != "ADR-0001" ||
		canonicalErrors.Errors[0].Message != "e" {
		t.Errorf("canonical errors aliased input: %+v", canonicalErrors.Errors[0])
	}

	empty := Result{}.Canonical()
	if empty.Findings == nil || empty.Errors == nil {
		t.Errorf("canonical zero result has nil collections: %+v", empty)
	}
}

func TestCloneHelpersHandleNil(t *testing.T) {
	if got := cloneFindings(nil); got == nil || len(got) != 0 {
		t.Errorf("cloneFindings(nil)=%#v, want empty non-nil", got)
	}
	if got := cloneErrors(nil); got == nil || len(got) != 0 {
		t.Errorf("cloneErrors(nil)=%#v, want empty non-nil", got)
	}
}
