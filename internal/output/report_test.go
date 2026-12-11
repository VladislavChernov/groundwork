package output

import (
	"slices"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestPreflightResultHasErrorStatusAndNoFindings(t *testing.T) {
	families := []string{"zeta", "alpha"}
	candidates := []string{"candidate-b", "candidate-a"}
	errs := []contract.Error{
		{
			Kind:       contract.ErrorKindRootAmbiguous,
			Candidates: candidates,
			Message:    "More than one root matched.",
		},
		contract.NewError(contract.ErrorKindNoFamilyEnabled, "No family is enabled."),
	}

	result := PreflightResult(families, errs)

	if result.Status != contract.StatusError {
		t.Fatalf("status=%q, want %q", result.Status, contract.StatusError)
	}
	if result.Summary.ScanComplete {
		t.Fatal("scan_complete=true for a preflight failure")
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings=%v, want non-nil empty array", result.Findings)
	}
	if result.Summary.FindingCount != 0 {
		t.Fatalf("finding_count=%d, want 0", result.Summary.FindingCount)
	}
	if result.Summary.ErrorCount != 2 {
		t.Fatalf("error_count=%d, want 2", result.Summary.ErrorCount)
	}
	if !slices.Equal(result.Families, []string{"alpha", "zeta"}) {
		t.Fatalf("families=%v, want sorted identifiers", result.Families)
	}
	if ExitCodeForResult(*result) != contract.ExitError {
		t.Fatalf("exit=%d, want %d", ExitCodeForResult(*result), contract.ExitError)
	}
	if err := result.ValidateCanonical(); err != nil {
		t.Fatalf("preflight result is invalid: %v", err)
	}

	if families[0] != "zeta" {
		t.Fatalf("caller families mutated: %v", families)
	}
	if candidates[0] != "candidate-b" {
		t.Fatalf("caller candidates mutated: %v", candidates)
	}
	if result.Errors[0].Kind != contract.ErrorKindNoFamilyEnabled {
		t.Fatalf("first error kind=%q, want sorted error order", result.Errors[0].Kind)
	}
	if got := result.Errors[1].Candidates; !slices.Equal(got, []string{"candidate-a", "candidate-b"}) {
		t.Fatalf("candidates=%v, want sorted", got)
	}
}

func TestPartialResultPreservesFindingsAndForcesError(t *testing.T) {
	finding := contract.NewUnresolvedFinding(
		contract.SourceLocation{Path: "docs/a.md", Line: 4},
		contract.Reference{Family: "requirement", Raw: "REQ-7"},
		"No matching target.",
	)
	scanError := contract.Error{
		Kind:       contract.ErrorKindInputUnreadable,
		Path:       contract.StringPtr("docs/broken.md"),
		Candidates: []string{},
		Message:    "Source file could not be read.",
	}
	excluded := contract.ExcludedSource{
		Path:      "docs/history.md",
		Selectors: []string{"docs/history.md"},
	}

	result := PartialResult(PartialInput{
		Families: []string{"requirement"},
		Summary: contract.Summary{
			ScanComplete:         true,
			SourceFilesScanned:   1,
			ReferencesResolved:   2,
			ReferencesUnresolved: 1,
		},
		Findings:        []contract.Finding{finding},
		Errors:          []contract.Error{scanError},
		ExcludedSources: []contract.ExcludedSource{excluded},
	})

	if result.Status != contract.StatusError {
		t.Fatalf("status=%q, want %q", result.Status, contract.StatusError)
	}
	if result.Summary.ScanComplete {
		t.Fatal("partial result must force scan_complete=false")
	}
	if len(result.Findings) != 1 {
		t.Fatalf("partial findings lost: %v", result.Findings)
	}
	if result.Findings[0].Reference.Raw != "REQ-7" {
		t.Fatalf("finding=%+v, want preserved finding", result.Findings[0])
	}
	if len(result.Errors) != 1 || result.Errors[0].Kind != contract.ErrorKindInputUnreadable {
		t.Fatalf("errors=%v, want input_unreadable", result.Errors)
	}
	if result.Summary.FindingCount != 1 {
		t.Fatalf("finding_count=%d, want 1", result.Summary.FindingCount)
	}
	if result.Summary.ErrorCount != 1 {
		t.Fatalf("error_count=%d, want 1", result.Summary.ErrorCount)
	}
	if result.Summary.ReferencesDetected != 3 {
		t.Fatalf("references_detected=%d, want 3", result.Summary.ReferencesDetected)
	}
	if result.Summary.SourceFilesExcluded != 1 {
		t.Fatalf("source_files_excluded=%d, want 1", result.Summary.SourceFilesExcluded)
	}
	if ExitCodeForResult(*result) != contract.ExitError {
		t.Fatalf("exit=%d, want %d", ExitCodeForResult(*result), contract.ExitError)
	}
	if err := result.ValidateCanonical(); err != nil {
		t.Fatalf("partial result is invalid: %v", err)
	}
}

func TestPartialResultNormalizesEmptyCollections(t *testing.T) {
	result := PartialResult(PartialInput{
		Errors: []contract.Error{{
			Kind:       contract.ErrorKindInvalidProfile,
			Candidates: []string{},
			Message:    "Profile is invalid.",
		}},
	})

	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings=%v, want non-nil empty array", result.Findings)
	}
	if result.ExcludedSources == nil || len(result.ExcludedSources) != 0 {
		t.Fatalf("excluded_sources=%v, want non-nil empty array", result.ExcludedSources)
	}
	if result.Families == nil || len(result.Families) != 0 {
		t.Fatalf("families=%v, want non-nil empty array", result.Families)
	}
	if result.Status != contract.StatusError || result.Summary.ScanComplete {
		t.Fatalf("status=%q scan_complete=%v, want error/incomplete", result.Status, result.Summary.ScanComplete)
	}
}
