package contract

import (
	"bytes"
	"encoding/json"
	"slices"
	"sort"
	"testing"
)

func TestResultJSONShapeForUnscannedFinding(t *testing.T) {
	result := Result{
		SchemaVersion: ResultSchemaVersion,
		Status:        StatusFindings,
		Families:      []string{"custom-family"},
		Findings: []Finding{NewUnscannedFinding(
			SourceLocation{Path: "docs/guide.md", Line: 8},
			Reference{Family: "custom-family", Raw: "X-1"},
			ReasonFamilyDisabled,
			"Family validation is disabled in this profile.",
		)},
		Summary: Summary{
			ScanComplete:         true,
			SourceFilesScanned:   1,
			ReferencesDetected:   1,
			ReferencesUnscanned:  1,
			FindingCount:         1,
		},
	}

	doc := marshalObject(t, result)
	requireKeys(t, doc,
		"schema_version", "status", "families", "findings", "errors", "excluded_sources", "summary")
	if doc["schema_version"] != ResultSchemaVersion {
		t.Fatalf("schema_version=%v, want %q", doc["schema_version"], ResultSchemaVersion)
	}
	if doc["status"] != string(StatusFindings) {
		t.Fatalf("status=%v, want %q", doc["status"], StatusFindings)
	}
	if families := decodeStringArray(t, doc["families"], "families"); !slices.Equal(families, []string{"custom-family"}) {
		t.Fatalf("families=%v", families)
	}
	if errorsValue := decodeArray(t, doc["errors"], "errors"); len(errorsValue) != 0 {
		t.Fatalf("errors=%v, want empty array", errorsValue)
	}
	if excluded := decodeArray(t, doc["excluded_sources"], "excluded_sources"); len(excluded) != 0 {
		t.Fatalf("excluded_sources=%v, want empty array", excluded)
	}

	findings := decodeArray(t, doc["findings"], "findings")
	if len(findings) != 1 {
		t.Fatalf("findings length=%d, want 1", len(findings))
	}
	finding := decodeObject(t, findings[0], "findings[0]")
	requireKeys(t, finding,
		"kind", "source", "reference", "target", "status", "reason", "message")
	if finding["kind"] != string(FindingKindUnscannedReference) {
		t.Fatalf("kind=%v", finding["kind"])
	}
	if finding["status"] != string(FindingStatusUnscanned) {
		t.Fatalf("status=%v", finding["status"])
	}
	if finding["target"] != nil {
		t.Fatalf("target=%v, want null", finding["target"])
	}
	if finding["reason"] != string(ReasonFamilyDisabled) {
		t.Fatalf("reason=%v, want %q", finding["reason"], ReasonFamilyDisabled)
	}

	source := decodeObject(t, finding["source"], "finding.source")
	requireKeys(t, source, "path", "line")
	if source["path"] != "docs/guide.md" {
		t.Fatalf("source.path=%v", source["path"])
	}
	if line, ok := source["line"].(float64); !ok || line != 8 {
		t.Fatalf("source.line=%v, want 8", source["line"])
	}

	reference := decodeObject(t, finding["reference"], "finding.reference")
	requireKeys(t, reference, "family", "raw")
	if reference["family"] != "custom-family" || reference["raw"] != "X-1" {
		t.Fatalf("reference=%v", reference)
	}

	summary := decodeObject(t, doc["summary"], "summary")
	requireKeys(t, summary,
		"scan_complete", "source_files_scanned", "source_files_excluded",
		"references_detected", "references_resolved", "references_unresolved",
		"references_ambiguous", "references_unscanned", "finding_count", "error_count")
	if summary["scan_complete"] != true {
		t.Fatalf("summary.scan_complete=%v", summary["scan_complete"])
	}
}

func TestResultJSONUsesNullReasonForUnresolvedFinding(t *testing.T) {
	result := NewResult()
	result.Status = StatusFindings
	result.Summary = Summary{
		ScanComplete:         true,
		SourceFilesScanned:   1,
		ReferencesDetected:   1,
		ReferencesUnresolved: 1,
		FindingCount:         1,
	}
	result.Findings = []Finding{NewUnresolvedFinding(
		SourceLocation{Path: "docs/a.md", Line: 3},
		Reference{Family: "requirement", Raw: "REQ-9"},
		"No matching target.",
	)}

	doc := marshalObject(t, result)
	findings := decodeArray(t, doc["findings"], "findings")
	finding := decodeObject(t, findings[0], "findings[0]")
	if finding["reason"] != nil {
		t.Fatalf("reason=%v, want null", finding["reason"])
	}
	if finding["target"] != nil {
		t.Fatalf("target=%v, want null", finding["target"])
	}
	if finding["status"] != string(FindingStatusUnresolved) {
		t.Fatalf("status=%v, want %q", finding["status"], FindingStatusUnresolved)
	}
}

func TestErrorJSONHasFixedFieldsAndSortedCandidates(t *testing.T) {
	value := Error{
		Kind:       ErrorKindRootAmbiguous,
		Path:       nil,
		Selector:   nil,
		Family:     nil,
		Candidates: []string{"candidate-b", "candidate-a"},
		Message:    "More than one root matched.",
	}

	doc := marshalObject(t, value)
	requireKeys(t, doc, "kind", "path", "selector", "family", "candidates", "message")
	if doc["path"] != nil || doc["selector"] != nil || doc["family"] != nil {
		t.Fatalf("nullable error fields=%v/%v/%v, want nulls", doc["path"], doc["selector"], doc["family"])
	}
	candidates := decodeStringArray(t, doc["candidates"], "candidates")
	if !slices.Equal(candidates, []string{"candidate-a", "candidate-b"}) {
		t.Fatalf("candidates=%v, want sorted", candidates)
	}

	empty := marshalObject(t, Error{Kind: ErrorKindEmptyScope})
	if got := decodeArray(t, empty["candidates"], "candidates"); len(got) != 0 {
		t.Fatalf("zero-value candidates=%v, want empty array", got)
	}
}

func TestExcludedSourceJSONHasSortedSelectors(t *testing.T) {
	value := ExcludedSource{
		Path:      "docs/history.md",
		Selectors: []string{"docs/archive/**", "**/history.md"},
	}

	doc := marshalObject(t, value)
	requireKeys(t, doc, "path", "selectors")
	selectors := decodeStringArray(t, doc["selectors"], "selectors")
	if !slices.Equal(selectors, []string{"**/history.md", "docs/archive/**"}) {
		t.Fatalf("selectors=%v, want sorted", selectors)
	}

	empty := marshalObject(t, ExcludedSource{Path: "docs/empty.md"})
	if got := decodeArray(t, empty["selectors"], "selectors"); len(got) != 0 {
		t.Fatalf("zero-value selectors=%v, want empty array", got)
	}
}

func TestResultJSONEmitsEmptyArraysForZeroValue(t *testing.T) {
	doc := marshalObject(t, Result{})
	requireKeys(t, doc,
		"schema_version", "status", "families", "findings", "errors", "excluded_sources", "summary")
	for _, field := range []string{"families", "findings", "errors", "excluded_sources"} {
		if got := decodeArray(t, doc[field], field); len(got) != 0 {
			t.Fatalf("%s=%v, want empty array", field, got)
		}
	}
}

func TestResultMarshalIsDeterministic(t *testing.T) {
	findingOne := NewUnresolvedFinding(
		SourceLocation{Path: "docs/a.md", Line: 2},
		Reference{Family: "alpha", Raw: "A-2"},
		"missing target",
	)
	findingTwo := NewUnresolvedFinding(
		SourceLocation{Path: "docs/a.md", Line: 1},
		Reference{Family: "alpha", Raw: "A-1"},
		"missing target",
	)
	ambiguousError := NewError(ErrorKindRootAmbiguous, "More than one root matched.")
	ambiguousError.Candidates = []string{"candidate-b", "candidate-a"}
	profileError := Error{
		Kind:       ErrorKindInvalidProfile,
		Path:       StringPtr("docs/profile.json"),
		Candidates: []string{},
		Message:    "Profile is invalid.",
	}
	excludedOne := ExcludedSource{
		Path:      "docs/b.md",
		Selectors: []string{"docs/b/**", "**/b.md"},
	}
	excludedTwo := ExcludedSource{
		Path:      "docs/a.md",
		Selectors: []string{"docs/archive/**", "**/a.md"},
	}
	summary := Summary{
		ScanComplete:         false,
		SourceFilesScanned:   2,
		SourceFilesExcluded:  2,
		ReferencesDetected:   2,
		ReferencesUnresolved: 2,
		FindingCount:         2,
		ErrorCount:           2,
	}

	first := Result{
		SchemaVersion:   ResultSchemaVersion,
		Status:          StatusError,
		Families:        []string{"zeta", "alpha"},
		Findings:        []Finding{findingOne, findingTwo},
		Errors:          []Error{ambiguousError, profileError},
		ExcludedSources: []ExcludedSource{excludedOne, excludedTwo},
		Summary:         summary,
	}
	second := Result{
		SchemaVersion:   ResultSchemaVersion,
		Status:          StatusError,
		Families:        []string{"alpha", "zeta"},
		Findings:        []Finding{findingTwo, findingOne},
		Errors:          []Error{profileError, ambiguousError},
		ExcludedSources: []ExcludedSource{excludedTwo, excludedOne},
		Summary:         summary,
	}

	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal first: %v", err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatalf("marshal second: %v", err)
	}
	if !bytes.Equal(firstJSON, secondJSON) {
		t.Fatalf("equivalent results produced different JSON:\n%s\n%s", firstJSON, secondJSON)
	}
}

func TestMarshalDoesNotReorderReceiver(t *testing.T) {
	result := Result{
		Families: []string{"zeta", "alpha"},
		Errors: []Error{{
			Kind:       ErrorKindInvalidConfiguration,
			Candidates: []string{"candidate-b", "candidate-a"},
			Message:    "Invalid configuration.",
		}},
		ExcludedSources: []ExcludedSource{{
			Path:      "docs/b.md",
			Selectors: []string{"docs/z/**", "docs/a/**"},
		}},
	}

	if _, err := json.Marshal(result); err != nil {
		t.Fatalf("marshal: %v", err)
	}

	if result.Families[0] != "zeta" {
		t.Fatalf("families mutated: %v", result.Families)
	}
	if result.Errors[0].Candidates[0] != "candidate-b" {
		t.Fatalf("error candidates mutated: %v", result.Errors[0].Candidates)
	}
	if result.ExcludedSources[0].Selectors[0] != "docs/z/**" {
		t.Fatalf("excluded selectors mutated: %v", result.ExcludedSources[0].Selectors)
	}
}

func TestFinalizeDerivesCountersAndStatus(t *testing.T) {
	result := &Result{
		Findings: []Finding{NewUnresolvedFinding(
			SourceLocation{Path: "docs/a.md", Line: 1},
			Reference{Family: "custom-family", Raw: "X-1"},
			"missing target",
		)},
		Errors: []Error{{
			Kind:       ErrorKindInputUnreadable,
			Path:       StringPtr("docs/broken.md"),
			Candidates: []string{},
			Message:    "Cannot read source file.",
		}},
		Summary: Summary{
			ScanComplete:         false,
			SourceFilesScanned:   1,
			ReferencesResolved:   1,
			ReferencesUnresolved: 1,
		},
	}

	result.Finalize()

	if result.SchemaVersion != ResultSchemaVersion {
		t.Fatalf("schema_version=%q, want %q", result.SchemaVersion, ResultSchemaVersion)
	}
	if result.Status != StatusError {
		t.Fatalf("status=%q, want %q", result.Status, StatusError)
	}
	if result.Summary.FindingCount != 1 {
		t.Fatalf("finding_count=%d, want 1", result.Summary.FindingCount)
	}
	if result.Summary.ErrorCount != 1 {
		t.Fatalf("error_count=%d, want 1", result.Summary.ErrorCount)
	}
	if result.Summary.ReferencesDetected != 2 {
		t.Fatalf("references_detected=%d, want 2", result.Summary.ReferencesDetected)
	}
	if result.ExitCode() != ExitError {
		t.Fatalf("exit code=%d, want %d", result.ExitCode(), ExitError)
	}
	if err := result.ValidateCanonical(); err != nil {
		t.Fatalf("finalized result invalid: %v", err)
	}
}

func TestStatusForAndExitCodes(t *testing.T) {
	findings := []Finding{NewUnresolvedFinding(
		SourceLocation{Path: "docs/a.md", Line: 1},
		Reference{Family: "custom-family", Raw: "X-1"},
		"missing target",
	)}
	errorsValue := []Error{NewError(ErrorKindInvalidProfile, "Profile is invalid.")}

	tests := []struct {
		name       string
		findings   []Finding
		errors     []Error
		complete   bool
		wantStatus Status
		wantExit   ExitCode
	}{
		{"clean", nil, nil, true, StatusClean, ExitClean},
		{"findings", findings, nil, true, StatusFindings, ExitFindings},
		{"errors", nil, errorsValue, false, StatusError, ExitError},
		{"findings and errors", findings, errorsValue, false, StatusError, ExitError},
		{"incomplete without explicit error", nil, nil, false, StatusError, ExitError},
		{"findings with incomplete scan", findings, nil, false, StatusError, ExitError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status := StatusFor(test.findings, test.errors, test.complete)
			if status != test.wantStatus {
				t.Fatalf("status=%q, want %q", status, test.wantStatus)
			}
			if exit := ExitCodeForStatus(status); exit != test.wantExit {
				t.Fatalf("exit=%d, want %d", exit, test.wantExit)
			}
		})
	}
}

func TestResultValidateAcceptsContractShapes(t *testing.T) {
	clean := cleanResult()
	if err := clean.ValidateCanonical(); err != nil {
		t.Fatalf("clean result invalid: %v", err)
	}
	if clean.ExitCode() != ExitClean {
		t.Fatalf("clean exit=%d, want %d", clean.ExitCode(), ExitClean)
	}

	findings := unscannedResult()
	if err := findings.ValidateCanonical(); err != nil {
		t.Fatalf("findings result invalid: %v", err)
	}
	if findings.ExitCode() != ExitFindings {
		t.Fatalf("findings exit=%d, want %d", findings.ExitCode(), ExitFindings)
	}

	partial := &Result{
		Findings: []Finding{NewUnresolvedFinding(
			SourceLocation{Path: "docs/a.md", Line: 1},
			Reference{Family: "custom-family", Raw: "X-1"},
			"missing target",
		)},
		Errors: []Error{{
			Kind:       ErrorKindInputUnreadable,
			Path:       StringPtr("docs/broken.md"),
			Candidates: []string{},
			Message:    "Cannot read source file.",
		}},
		Summary: Summary{
			ScanComplete:         false,
			SourceFilesScanned:   1,
			ReferencesResolved:   1,
			ReferencesUnresolved: 1,
		},
	}
	partial.Finalize()
	if err := partial.ValidateCanonical(); err != nil {
		t.Fatalf("partial error result invalid: %v", err)
	}
	if partial.ExitCode() != ExitError {
		t.Fatalf("partial exit=%d, want %d", partial.ExitCode(), ExitError)
	}
}

func TestResultValidateRejectsInvalidResults(t *testing.T) {
	tests := []struct {
		name  string
		build func() *Result
	}{
		{
			name: "missing schema version",
			build: func() *Result {
				result := cleanResult()
				result.SchemaVersion = ""
				return result
			},
		},
		{
			name: "unknown status",
			build: func() *Result {
				result := cleanResult()
				result.Status = Status("other")
				return result
			},
		},
		{
			name: "clean with findings",
			build: func() *Result {
				result := unscannedResult()
				result.Status = StatusClean
				return result
			},
		},
		{
			name: "clean with incomplete scan",
			build: func() *Result {
				result := cleanResult()
				result.Summary.ScanComplete = false
				return result
			},
		},
		{
			name: "clean without scanned sources",
			build: func() *Result {
				result := cleanResult()
				result.Summary.SourceFilesScanned = 0
				return result
			},
		},
		{
			name: "findings status without findings",
			build: func() *Result {
				result := cleanResult()
				result.Status = StatusFindings
				return result
			},
		},
		{
			name: "finding count mismatch",
			build: func() *Result {
				result := cleanResult()
				result.Summary.FindingCount = 1
				return result
			},
		},
		{
			name: "error count mismatch",
			build: func() *Result {
				result := cleanResult()
				result.Summary.ErrorCount = 1
				return result
			},
		},
		{
			name: "summary reference accounting mismatch",
			build: func() *Result {
				result := cleanResult()
				result.Summary.ReferencesDetected = 1
				return result
			},
		},
		{
			name: "duplicate family identifiers",
			build: func() *Result {
				result := cleanResult()
				result.Families = []string{"custom-family", "custom-family"}
				return result
			},
		},
		{
			name: "finding status does not match kind",
			build: func() *Result {
				result := unscannedResult()
				result.Findings[0].Status = FindingStatusAmbiguous
				return result
			},
		},
		{
			name: "unscanned finding without reason",
			build: func() *Result {
				result := unscannedResult()
				result.Findings[0].Reason = nil
				return result
			},
		},
		{
			name: "unresolved finding with reason",
			build: func() *Result {
				result := NewResult()
				result.Status = StatusFindings
				result.Findings = []Finding{NewUnresolvedFinding(
					SourceLocation{Path: "docs/a.md", Line: 1},
					Reference{Family: "custom-family", Raw: "X-1"},
					"missing target",
				)}
				result.Findings[0].Reason = StringPtr("not allowed")
				result.Summary = Summary{
					ScanComplete:         true,
					SourceFilesScanned:   1,
					ReferencesDetected:   1,
					ReferencesUnresolved: 1,
					FindingCount:         1,
				}
				return result
			},
		},
		{
			name: "unscanned finding with target",
			build: func() *Result {
				result := unscannedResult()
				result.Findings[0].Target = &Target{Path: "docs/target.md", ID: "T-1"}
				return result
			},
		},
		{
			name: "root ambiguous with path",
			build: func() *Result {
				result := NewResult()
				result.Status = StatusError
				result.Errors = []Error{{
					Kind:       ErrorKindRootAmbiguous,
					Path:       StringPtr("should-be-null"),
					Candidates: []string{"candidate-a"},
					Message:    "More than one root matched.",
				}}
				result.Summary = Summary{ScanComplete: false, ErrorCount: 1}
				return result
			},
		},
		{
			name: "root ambiguous without candidates",
			build: func() *Result {
				result := NewResult()
				result.Status = StatusError
				result.Errors = []Error{{
					Kind:       ErrorKindRootAmbiguous,
					Candidates: []string{},
					Message:    "More than one root matched.",
				}}
				result.Summary = Summary{ScanComplete: false, ErrorCount: 1}
				return result
			},
		},
		{
			name: "selector error without selector",
			build: func() *Result {
				result := NewResult()
				result.Status = StatusError
				result.Errors = []Error{{
					Kind:       ErrorKindIncludeSelectorNoMatch,
					Candidates: []string{},
					Message:    "Include selector matched no source file.",
				}}
				result.Summary = Summary{ScanComplete: false, ErrorCount: 1}
				return result
			},
		},
		{
			name: "input unreadable without path",
			build: func() *Result {
				result := NewResult()
				result.Status = StatusError
				result.Errors = []Error{{
					Kind:       ErrorKindInputUnreadable,
					Candidates: []string{},
					Message:    "Cannot read source file.",
				}}
				result.Summary = Summary{ScanComplete: false, ErrorCount: 1}
				return result
			},
		},
		{
			name: "unsorted error candidates",
			build: func() *Result {
				result := NewResult()
				result.Status = StatusError
				result.Errors = []Error{{
					Kind:       ErrorKindInvalidConfiguration,
					Candidates: []string{"candidate-b", "candidate-a"},
					Message:    "Invalid configuration.",
				}}
				result.Summary = Summary{ScanComplete: false, ErrorCount: 1}
				return result
			},
		},
		{
			name: "excluded source count mismatch",
			build: func() *Result {
				result := cleanResult()
				result.ExcludedSources = []ExcludedSource{{
					Path:      "docs/a.md",
					Selectors: []string{"docs/a.md"},
				}}
				return result
			},
		},
		{
			name: "excluded source without selectors",
			build: func() *Result {
				result := cleanResult()
				result.Summary.SourceFilesExcluded = 1
				result.ExcludedSources = []ExcludedSource{{Path: "docs/a.md"}}
				return result
			},
		},
		{
			name: "excluded source with unsorted selectors",
			build: func() *Result {
				result := cleanResult()
				result.Summary.SourceFilesExcluded = 1
				result.ExcludedSources = []ExcludedSource{{
					Path:      "docs/a.md",
					Selectors: []string{"docs/z/**", "docs/a/**"},
				}}
				return result
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.build().Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestValidateCanonicalRequiresSortedArrays(t *testing.T) {
	result := NewResult()
	result.Status = StatusFindings
	result.Families = []string{"zeta", "alpha"}
	result.Findings = []Finding{
		NewUnresolvedFinding(
			SourceLocation{Path: "docs/b.md", Line: 1},
			Reference{Family: "zeta", Raw: "Z-1"},
			"missing target",
		),
		NewUnresolvedFinding(
			SourceLocation{Path: "docs/a.md", Line: 2},
			Reference{Family: "alpha", Raw: "A-1"},
			"missing target",
		),
	}
	result.Summary = Summary{
		ScanComplete:         true,
		SourceFilesScanned:   2,
		ReferencesDetected:   2,
		ReferencesUnresolved: 2,
		FindingCount:         2,
	}

	if err := result.Validate(); err != nil {
		t.Fatalf("structural validation failed: %v", err)
	}
	if err := result.ValidateCanonical(); err == nil {
		t.Fatal("expected canonical ordering error")
	}

	result.Sort()
	if err := result.ValidateCanonical(); err != nil {
		t.Fatalf("sorted result failed canonical validation: %v", err)
	}
	if !slices.Equal(result.Families, []string{"alpha", "zeta"}) {
		t.Fatalf("families=%v, want sorted", result.Families)
	}
	if result.Findings[0].Source.Path != "docs/a.md" {
		t.Fatalf("first finding path=%q, want docs/a.md", result.Findings[0].Source.Path)
	}
}

func TestErrorSortPlacesNullBeforeString(t *testing.T) {
	result := Result{
		Errors: []Error{
			{
				Kind:       ErrorKindInvalidConfiguration,
				Path:       StringPtr("docs/a.md"),
				Candidates: []string{},
				Message:    "path present",
			},
			{
				Kind:       ErrorKindInvalidConfiguration,
				Candidates: []string{},
				Message:    "path absent",
			},
		},
	}

	result.Sort()

	if result.Errors[0].Path != nil {
		t.Fatalf("first error path=%v, want null before string", result.Errors[0].Path)
	}
	if result.Errors[1].Path == nil {
		t.Fatal("second error path is nil, want string")
	}
}

func TestUnscannedFindingAllowsProfileDefinedFamilyAndReason(t *testing.T) {
	finding := NewUnscannedFinding(
		SourceLocation{Path: "docs/a.md", Line: 1},
		Reference{Family: "br", Raw: "BR-42"},
		Reason("profile_specific_reason"),
		"Profile chose not to resolve this family.",
	)

	if err := finding.Validate(); err != nil {
		t.Fatalf("profile-defined family/reason rejected: %v", err)
	}
	if finding.Reference.Family != "br" {
		t.Fatalf("family=%q, want exact profile identifier", finding.Reference.Family)
	}
	if finding.Reason == nil || *finding.Reason != "profile_specific_reason" {
		t.Fatalf("reason=%v, want profile-defined reason", finding.Reason)
	}
}

func cleanResult() *Result {
	result := NewResult()
	result.Status = StatusClean
	result.Summary.ScanComplete = true
	result.Summary.SourceFilesScanned = 1
	return result
}

func unscannedResult() *Result {
	result := NewResult()
	result.Status = StatusFindings
	result.Families = []string{"custom-family"}
	result.Findings = []Finding{NewUnscannedFinding(
		SourceLocation{Path: "docs/guide.md", Line: 8},
		Reference{Family: "custom-family", Raw: "X-1"},
		ReasonFamilyDisabled,
		"Family validation is disabled in this profile.",
	)}
	result.Summary = Summary{
		ScanComplete:        true,
		SourceFilesScanned:  1,
		ReferencesDetected:  1,
		ReferencesUnscanned: 1,
		FindingCount:        1,
	}
	return result
}

func marshalObject(t *testing.T, value any) map[string]any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var object map[string]any
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return object
}

func decodeObject(t *testing.T, value any, field string) map[string]any {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%s is not an object: %T", field, value)
	}
	return object
}

func decodeArray(t *testing.T, value any, field string) []any {
	t.Helper()
	array, ok := value.([]any)
	if !ok {
		t.Fatalf("%s is not an array: %T", field, value)
	}
	return array
}

func decodeStringArray(t *testing.T, value any, field string) []string {
	t.Helper()
	array := decodeArray(t, value, field)
	out := make([]string, 0, len(array))
	for i, item := range array {
		text, ok := item.(string)
		if !ok {
			t.Fatalf("%s[%d] is not a string: %T", field, i, item)
		}
		out = append(out, text)
	}
	return out
}

func requireKeys(t *testing.T, object map[string]any, want ...string) {
	t.Helper()
	got := make([]string, 0, len(object))
	for key := range object {
		got = append(got, key)
	}
	sort.Strings(got)
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Fatalf("keys=%v, want %v", got, want)
	}
}
