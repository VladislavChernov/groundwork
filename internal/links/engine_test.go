package links

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestEngineResolvesSingleTarget(t *testing.T) {
	engine := mustEngine(t, Family{
		ID:       "requirement",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(candidate(2, "REQ-1")),
		Resolver: resolverTargets(Target{Path: "registry/requirements.md", ID: "REQ-1"}),
	})

	result := engine.Scan([]Source{{Path: "docs/a.md", Content: []byte("REQ-1")}})
	if len(result.Errors) != 0 {
		t.Fatalf("Errors = %#v, want none", result.Errors)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("Findings = %#v, want none", result.Findings)
	}
	if !result.ScanComplete {
		t.Fatal("ScanComplete = false, want true")
	}
	if result.SourceFilesScanned != 1 {
		t.Fatalf("SourceFilesScanned = %d, want 1", result.SourceFilesScanned)
	}
	if result.ReferencesDetected != 1 || result.ReferencesResolved != 1 {
		t.Fatalf("counts = detected %d resolved %d, want 1/1",
			result.ReferencesDetected, result.ReferencesResolved)
	}
	if want := []string{"requirement"}; !slices.Equal(result.Families, want) {
		t.Fatalf("Families = %#v, want %#v", result.Families, want)
	}
}

func TestEngineUnresolvedFindingMapping(t *testing.T) {
	engine := mustEngine(t, Family{
		ID:       "requirement",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(Candidate{Raw: "REQ-42", Source: contract.SourceLocation{Path: "ignored.md", Line: 7}}),
		Resolver: resolverTargets(),
	})

	result := engine.Scan([]Source{{Path: "docs/a.md", Content: []byte("REQ-42")}})
	if len(result.Findings) != 1 {
		t.Fatalf("Findings = %#v, want one", result.Findings)
	}
	finding := result.Findings[0]
	if finding.Kind != contract.FindingKindUnresolvedReference {
		t.Fatalf("Kind = %q, want %q", finding.Kind, contract.FindingKindUnresolvedReference)
	}
	if finding.Status != contract.FindingStatusUnresolved {
		t.Fatalf("Status = %q, want %q", finding.Status, contract.FindingStatusUnresolved)
	}
	if finding.Reason != nil {
		t.Fatalf("Reason = %#v, want nil", finding.Reason)
	}
	if finding.Target != nil {
		t.Fatalf("Target = %#v, want nil", finding.Target)
	}
	if finding.Source.Path != "docs/a.md" || finding.Source.Line != 7 {
		t.Fatalf("Source = %#v, want docs/a.md:7", finding.Source)
	}
	if finding.Reference.Family != "requirement" || finding.Reference.Raw != "REQ-42" {
		t.Fatalf("Reference = %#v, want requirement/REQ-42", finding.Reference)
	}
	if result.ReferencesDetected != 1 || result.ReferencesUnresolved != 1 {
		t.Fatalf("counts = detected %d unresolved %d, want 1/1",
			result.ReferencesDetected, result.ReferencesUnresolved)
	}
}

func TestEngineAmbiguousFindingMapping(t *testing.T) {
	engine := mustEngine(t, Family{
		ID:       "decision",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(candidate(3, "RFC-42")),
		Resolver: resolverTargets(
			Target{Path: "decisions/a.md", ID: "RFC-42"},
			Target{Path: "decisions/b.md", ID: "RFC-42"},
		),
	})

	result := engine.Scan([]Source{{Path: "docs/a.md"}})
	if len(result.Findings) != 1 {
		t.Fatalf("Findings = %#v, want one", result.Findings)
	}
	finding := result.Findings[0]
	if finding.Kind != contract.FindingKindAmbiguousReference {
		t.Fatalf("Kind = %q, want %q", finding.Kind, contract.FindingKindAmbiguousReference)
	}
	if finding.Status != contract.FindingStatusAmbiguous {
		t.Fatalf("Status = %q, want %q", finding.Status, contract.FindingStatusAmbiguous)
	}
	if finding.Reason != nil || finding.Target != nil {
		t.Fatalf("Reason/Target = %#v/%#v, want nil/nil", finding.Reason, finding.Target)
	}
	if result.ReferencesAmbiguous != 1 {
		t.Fatalf("ReferencesAmbiguous = %d, want 1", result.ReferencesAmbiguous)
	}
}

func TestEngineDuplicateTargetsCountAsResolved(t *testing.T) {
	target := Target{Path: "registry.md", ID: "REQ-1"}
	engine := mustEngine(t, Family{
		ID:       "requirement",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(candidate(1, "REQ-1")),
		Resolver: resolverTargets(target, target),
	})

	result := engine.Scan([]Source{{Path: "docs/a.md"}})
	if len(result.Findings) != 0 {
		t.Fatalf("Findings = %#v, want none", result.Findings)
	}
	if result.ReferencesResolved != 1 {
		t.Fatalf("ReferencesResolved = %d, want 1", result.ReferencesResolved)
	}
}

func TestEngineDisabledFamilyDetectsButDoesNotResolve(t *testing.T) {
	resolved := false
	// A valid profile requires at least one enabled family; the disabled family
	// is declared alongside it and must still be detected.
	engine := mustEngine(t,
		Family{
			ID:       "requirement",
			Mode:     contract.FamilyModeEnabled,
			Detector: detectorCandidates(),
			Resolver: resolverTargets(),
		},
		Family{
			ID:       "decision",
			Mode:     contract.FamilyModeDisabled,
			Detector: detectorCandidates(candidate(4, "RFC-42")),
			Resolver: ResolverFunc(func(Candidate) (Resolution, error) {
				resolved = true
				return Resolution{Targets: []Target{{Path: "x", ID: "y"}}}, nil
			}),
		},
	)

	result := engine.Scan([]Source{{Path: "docs/a.md"}})
	if resolved {
		t.Fatal("disabled family resolver was called")
	}
	if len(result.Findings) != 1 {
		t.Fatalf("Findings = %#v, want one", result.Findings)
	}
	finding := result.Findings[0]
	if finding.Kind != contract.FindingKindUnscannedReference || finding.Status != contract.FindingStatusUnscanned {
		t.Fatalf("finding = %#v, want unscanned_reference/unscanned", finding)
	}
	if finding.Reason == nil || *finding.Reason != string(contract.ReasonFamilyDisabled) {
		t.Fatalf("Reason = %#v, want %q", finding.Reason, contract.ReasonFamilyDisabled)
	}
	if finding.Target != nil {
		t.Fatalf("Target = %#v, want nil", finding.Target)
	}
	if result.ReferencesUnscanned != 1 {
		t.Fatalf("ReferencesUnscanned = %d, want 1", result.ReferencesUnscanned)
	}
}

func TestEngineDetectionOnlyFamilyIsUnconfigured(t *testing.T) {
	resolved := false
	// As with disabled families, detection-only behavior is exercised inside a
	// profile that still has at least one enabled family.
	engine := mustEngine(t,
		Family{
			ID:       "requirement",
			Mode:     contract.FamilyModeEnabled,
			Detector: detectorCandidates(),
			Resolver: resolverTargets(),
		},
		Family{
			ID:       "anchor",
			Mode:     contract.FamilyModeDetectionOnly,
			Detector: detectorCandidates(candidate(5, "ANCHOR-1")),
			Resolver: ResolverFunc(func(Candidate) (Resolution, error) {
				resolved = true
				return Resolution{}, nil
			}),
		},
	)

	result := engine.Scan([]Source{{Path: "docs/a.md"}})
	if resolved {
		t.Fatal("detection-only family resolver was called")
	}
	if len(result.Findings) != 1 {
		t.Fatalf("Findings = %#v, want one", result.Findings)
	}
	finding := result.Findings[0]
	if finding.Reason == nil || *finding.Reason != string(contract.ReasonFamilyUnconfigured) {
		t.Fatalf("Reason = %#v, want %q", finding.Reason, contract.ReasonFamilyUnconfigured)
	}
}

func TestEngineMixedFamiliesUseOnlyEnabledFamiliesForResolution(t *testing.T) {
	engine := mustEngine(t,
		Family{
			ID:       "requirement",
			Mode:     contract.FamilyModeEnabled,
			Detector: detectorCandidates(candidate(1, "REQ-1")),
			Resolver: resolverTargets(Target{Path: "registry.md", ID: "REQ-1"}),
		},
		Family{
			ID:       "decision",
			Mode:     contract.FamilyModeDisabled,
			Detector: detectorCandidates(candidate(2, "RFC-42")),
		},
		Family{
			ID:       "anchor",
			Mode:     contract.FamilyModeDetectionOnly,
			Detector: detectorCandidates(candidate(3, "ANCHOR-1")),
		},
	)

	result := engine.Scan([]Source{{Path: "docs/a.md"}})
	if want := []string{"requirement"}; !slices.Equal(result.Families, want) {
		t.Fatalf("Families = %#v, want %#v", result.Families, want)
	}
	if result.ReferencesDetected != 3 || result.ReferencesResolved != 1 || result.ReferencesUnscanned != 2 {
		t.Fatalf("counts = detected %d resolved %d unscanned %d, want 3/1/2",
			result.ReferencesDetected, result.ReferencesResolved, result.ReferencesUnscanned)
	}
	gotFamilies := map[string]bool{}
	for _, finding := range result.Findings {
		gotFamilies[finding.Reference.Family] = true
	}
	if !gotFamilies["decision"] || !gotFamilies["anchor"] {
		t.Fatalf("finding families = %#v, want decision and anchor", gotFamilies)
	}
	if gotFamilies["requirement"] {
		t.Fatalf("finding families = %#v, resolved requirement must not appear", gotFamilies)
	}
}

func TestEngineUsesOpenProfileDefinedIdentifier(t *testing.T) {
	engine := mustEngine(t, Family{
		ID:       "glossary",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(candidate(1, "GL-7")),
		Resolver: resolverTargets(),
	})

	result := engine.Scan([]Source{{Path: "notes.md"}})
	if len(result.Findings) != 1 {
		t.Fatalf("Findings = %#v, want one", result.Findings)
	}
	if result.Findings[0].Reference.Family != "glossary" {
		t.Fatalf("family = %q, want glossary", result.Findings[0].Reference.Family)
	}
}

func TestEngineCustomUnscannedReason(t *testing.T) {
	reason := contract.Reason("anchor_unsupported")
	engine := mustEngine(t, Family{
		ID:       "anchor",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(candidate(1, "ANCHOR-1")),
		Resolver: ResolverFunc(func(Candidate) (Resolution, error) {
			return Resolution{UnscannedReason: reason}, nil
		}),
	})

	result := engine.Scan([]Source{{Path: "docs/a.md"}})
	if len(result.Findings) != 1 {
		t.Fatalf("Findings = %#v, want one", result.Findings)
	}
	finding := result.Findings[0]
	if finding.Kind != contract.FindingKindUnscannedReference {
		t.Fatalf("Kind = %q, want %q", finding.Kind, contract.FindingKindUnscannedReference)
	}
	if finding.Reason == nil || *finding.Reason != string(reason) {
		t.Fatalf("Reason = %#v, want %q", finding.Reason, reason)
	}
}

func TestEngineDiscardsFileWithInvalidTarget(t *testing.T) {
	engine := mustEngine(t, Family{
		ID:   "requirement",
		Mode: contract.FamilyModeEnabled,
		Detector: DetectorFunc(func(source Source) []Candidate {
			if source.Path == "b.md" {
				return []Candidate{candidate(1, "BAD")}
			}
			return []Candidate{candidate(1, "GOOD")}
		}),
		Resolver: ResolverFunc(func(value Candidate) (Resolution, error) {
			if value.Raw == "BAD" {
				return Resolution{Targets: []Target{{Path: "", ID: ""}}}, nil
			}
			return Resolution{}, nil
		}),
	})

	result := engine.Scan([]Source{{Path: "b.md"}, {Path: "a.md"}})
	if result.ScanComplete {
		t.Fatal("ScanComplete = true, want false")
	}
	if result.SourceFilesScanned != 1 {
		t.Fatalf("SourceFilesScanned = %d, want 1", result.SourceFilesScanned)
	}
	if result.ReferencesDetected != 1 || result.ReferencesUnresolved != 1 {
		t.Fatalf("counts = detected %d unresolved %d, want 1/1",
			result.ReferencesDetected, result.ReferencesUnresolved)
	}
	if len(result.Findings) != 1 || result.Findings[0].Source.Path != "a.md" {
		t.Fatalf("Findings = %#v, want only a.md", result.Findings)
	}
	if len(result.Errors) != 1 || result.Errors[0].Kind != contract.ErrorKindInvalidRegistry {
		t.Fatalf("Errors = %#v, want one invalid_registry", result.Errors)
	}
	if result.Errors[0].Path == nil || *result.Errors[0].Path != "b.md" {
		t.Fatalf("error path = %#v, want b.md", result.Errors[0].Path)
	}
}

func TestEngineDiscardsFileWithResolverError(t *testing.T) {
	engine := mustEngine(t, Family{
		ID:       "requirement",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(candidate(1, "REQ-1")),
		Resolver: ResolverFunc(func(Candidate) (Resolution, error) {
			return Resolution{}, errors.New("registry failure")
		}),
	})

	result := engine.Scan([]Source{{Path: "docs/a.md"}})
	if len(result.Findings) != 0 {
		t.Fatalf("Findings = %#v, want none", result.Findings)
	}
	if result.SourceFilesScanned != 0 || result.ReferencesDetected != 0 {
		t.Fatalf("counts = scanned %d detected %d, want 0/0",
			result.SourceFilesScanned, result.ReferencesDetected)
	}
	if len(result.Errors) != 1 || result.Errors[0].Kind != contract.ErrorKindInvalidRegistry {
		t.Fatalf("Errors = %#v, want one invalid_registry", result.Errors)
	}
}

func TestEngineDiscardsFileWithInvalidDetectorCandidate(t *testing.T) {
	tests := []struct {
		name      string
		candidate Candidate
	}{
		{name: "empty raw", candidate: candidate(1, "")},
		{name: "zero line", candidate: Candidate{Raw: "REQ-1", Source: contract.SourceLocation{Line: 0}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := mustEngine(t, Family{
				ID:       "requirement",
				Mode:     contract.FamilyModeEnabled,
				Detector: detectorCandidates(test.candidate),
				Resolver: resolverTargets(),
			})
			result := engine.Scan([]Source{{Path: "docs/a.md"}})
			if len(result.Findings) != 0 || result.SourceFilesScanned != 0 {
				t.Fatalf("result = %#v, want discarded file", result)
			}
			if len(result.Errors) != 1 || result.Errors[0].Kind != contract.ErrorKindInvalidConfiguration {
				t.Fatalf("Errors = %#v, want one invalid_configuration", result.Errors)
			}
		})
	}
}

func TestEngineDeduplicatesSourcePaths(t *testing.T) {
	engine := mustEngine(t, Family{
		ID:       "requirement",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(candidate(1, "REQ-1")),
		Resolver: resolverTargets(Target{Path: "registry.md", ID: "REQ-1"}),
	})

	result := engine.Scan([]Source{{Path: "docs/a.md"}, {Path: "docs/a.md"}})
	if result.SourceFilesScanned != 1 || result.ReferencesDetected != 1 {
		t.Fatalf("counts = scanned %d detected %d, want 1/1",
			result.SourceFilesScanned, result.ReferencesDetected)
	}
}

func TestEngineIsDeterministicAcrossInputOrder(t *testing.T) {
	engine := mustEngine(t,
		Family{
			ID:       "requirement",
			Mode:     contract.FamilyModeEnabled,
			Detector: detectorCandidates(candidate(1, "REQ-1")),
			Resolver: resolverTargets(),
		},
		Family{
			ID:       "decision",
			Mode:     contract.FamilyModeDisabled,
			Detector: detectorCandidates(candidate(2, "RFC-1")),
		},
	)
	sources := []Source{{Path: "b.md"}, {Path: "a.md"}}

	first := engine.Scan(sources)
	sources[0], sources[1] = sources[1], sources[0]
	second := engine.Scan(sources)

	if !reflect.DeepEqual(first, second) {
		t.Fatalf("results differ by input order:\nfirst=%#v\nsecond=%#v", first, second)
	}
}

func TestEngineEmptySourceListIsNotComplete(t *testing.T) {
	engine := mustEngine(t, Family{
		ID:       "requirement",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(candidate(1, "REQ-1")),
		Resolver: resolverTargets(),
	})
	result := engine.Scan(nil)
	if result.ScanComplete {
		t.Fatal("ScanComplete = true, want false")
	}
	if result.SourceFilesScanned != 0 || result.ReferencesDetected != 0 {
		t.Fatalf("result = %#v, want empty counters", result)
	}
}

func TestNewEngineRejectsNoEnabledFamily(t *testing.T) {
	for _, families := range [][]Family{
		nil,
		{{
			ID:       "decision",
			Mode:     contract.FamilyModeDisabled,
			Detector: detectorCandidates(),
		}},
		{{
			ID:       "anchor",
			Mode:     contract.FamilyModeDetectionOnly,
			Detector: detectorCandidates(),
		}},
	} {
		engine, errors := NewEngine(families)
		if engine != nil {
			t.Fatalf("NewEngine(%#v) returned engine, want nil", families)
		}
		if !hasErrorKind(errors, contract.ErrorKindNoFamilyEnabled) {
			t.Fatalf("errors = %#v, want no_family_enabled", errors)
		}
	}
}

func TestNewEngineRejectsDuplicateFamilyIDs(t *testing.T) {
	engine, errors := NewEngine([]Family{
		{ID: "requirement", Mode: contract.FamilyModeEnabled, Detector: detectorCandidates(), Resolver: resolverTargets()},
		{ID: "requirement", Mode: contract.FamilyModeDisabled, Detector: detectorCandidates()},
	})
	if engine != nil {
		t.Fatal("NewEngine returned engine, want nil")
	}
	got, ok := findError(errors, contract.ErrorKindInvalidProfile)
	if !ok {
		t.Fatalf("errors = %#v, want invalid_profile", errors)
	}
	if got.Family == nil || *got.Family != "requirement" {
		t.Fatalf("family = %#v, want requirement", got.Family)
	}
}

func TestNewEngineRejectsEnabledFamilyWithoutResolver(t *testing.T) {
	engine, errors := NewEngine([]Family{
		{ID: "requirement", Mode: contract.FamilyModeEnabled, Detector: detectorCandidates()},
	})
	if engine != nil {
		t.Fatal("NewEngine returned engine, want nil")
	}
	got, ok := findError(errors, contract.ErrorKindInvalidConfiguration)
	if !ok {
		t.Fatalf("errors = %#v, want invalid_configuration", errors)
	}
	if got.Family == nil || *got.Family != "requirement" {
		t.Fatalf("family = %#v, want requirement", got.Family)
	}
}

func TestNewEngineRejectsMissingDetectorAndInvalidMode(t *testing.T) {
	_, errors := NewEngine([]Family{
		{ID: "no-syntax", Mode: contract.FamilyModeEnabled, Resolver: resolverTargets()},
		{ID: "bad-mode", Mode: contract.FamilyMode("unknown"), Detector: detectorCandidates(), Resolver: resolverTargets()},
	})
	if countErrorKind(errors, contract.ErrorKindInvalidProfile) != 2 {
		t.Fatalf("errors = %#v, want two invalid_profile errors", errors)
	}
}

func TestValidateFamiliesReportsAllProblems(t *testing.T) {
	errors := ValidateFamilies([]Family{
		{ID: "", Mode: contract.FamilyModeEnabled},
		{ID: "requirement", Mode: contract.FamilyModeEnabled, Detector: detectorCandidates()},
	})
	if !hasErrorKind(errors, contract.ErrorKindInvalidProfile) {
		t.Fatalf("errors = %#v, want invalid_profile", errors)
	}
	if !hasErrorKind(errors, contract.ErrorKindInvalidConfiguration) {
		t.Fatalf("errors = %#v, want invalid_configuration", errors)
	}
}

func TestEngineSetsResolverCandidateContext(t *testing.T) {
	var received Candidate
	engine := mustEngine(t, Family{
		ID:       "requirement",
		Mode:     contract.FamilyModeEnabled,
		Detector: detectorCandidates(candidate(4, "REQ-1")),
		Resolver: ResolverFunc(func(value Candidate) (Resolution, error) {
			received = value
			return Resolution{Targets: []Target{{Path: "registry.md", ID: "REQ-1"}}}, nil
		}),
	})

	engine.Scan([]Source{{Path: "docs/a.md"}})
	if received.Family != "requirement" {
		t.Fatalf("Family = %q, want requirement", received.Family)
	}
	if received.Source.Path != "docs/a.md" || received.Source.Line != 4 {
		t.Fatalf("Source = %#v, want docs/a.md:4", received.Source)
	}
	if received.Raw != "REQ-1" {
		t.Fatalf("Raw = %q, want REQ-1", received.Raw)
	}
}

func TestEngineFindingsAndErrorsValidateAgainstContract(t *testing.T) {
	engine := mustEngine(t,
		Family{
			ID:   "requirement",
			Mode: contract.FamilyModeEnabled,
			Detector: DetectorFunc(func(source Source) []Candidate {
				if source.Path == "b.md" {
					return []Candidate{candidate(1, "BAD")}
				}
				return []Candidate{candidate(1, "UNRES"), candidate(2, "AMB")}
			}),
			Resolver: ResolverFunc(func(value Candidate) (Resolution, error) {
				switch value.Raw {
				case "AMB":
					return Resolution{Targets: []Target{
						{Path: "registry/a.md", ID: "AMB"},
						{Path: "registry/b.md", ID: "AMB"},
					}}, nil
				case "BAD":
					return Resolution{Targets: []Target{{Path: "", ID: ""}}}, nil
				default:
					return Resolution{}, nil
				}
			}),
		},
		Family{
			ID:       "decision",
			Mode:     contract.FamilyModeDisabled,
			Detector: detectorCandidates(candidate(3, "RFC-1")),
		},
	)

	result := engine.Scan([]Source{{Path: "a.md"}, {Path: "b.md"}})
	if len(result.Findings) != 3 {
		t.Fatalf("Findings = %#v, want three", result.Findings)
	}
	if len(result.Errors) != 1 {
		t.Fatalf("Errors = %#v, want one", result.Errors)
	}
	for index, finding := range result.Findings {
		if err := finding.Validate(); err != nil {
			t.Fatalf("findings[%d] invalid: %v", index, err)
		}
	}
	for index, item := range result.Errors {
		if err := item.Validate(); err != nil {
			t.Fatalf("errors[%d] invalid: %v", index, err)
		}
	}
	if accounted := result.ReferencesResolved + result.ReferencesUnresolved +
		result.ReferencesAmbiguous + result.ReferencesUnscanned; accounted != result.ReferencesDetected {
		t.Fatalf("accounted references = %d, detected = %d", accounted, result.ReferencesDetected)
	}
}

func mustEngine(t *testing.T, families ...Family) *Engine {
	t.Helper()
	engine, errors := NewEngine(families)
	if len(errors) != 0 {
		t.Fatalf("NewEngine errors = %#v, want none", errors)
	}
	if engine == nil {
		t.Fatal("NewEngine returned nil engine")
	}
	return engine
}

func candidate(line int, raw string) Candidate {
	return Candidate{
		Raw:    raw,
		Source: contract.SourceLocation{Line: line},
	}
}

func detectorCandidates(candidates ...Candidate) Detector {
	return DetectorFunc(func(Source) []Candidate {
		return append([]Candidate(nil), candidates...)
	})
}

func resolverTargets(targets ...Target) Resolver {
	return ResolverFunc(func(Candidate) (Resolution, error) {
		return Resolution{Targets: targets}, nil
	})
}

func findError(errors []contract.Error, kind contract.ErrorKind) (contract.Error, bool) {
	for _, item := range errors {
		if item.Kind == kind {
			return item, true
		}
	}
	return contract.Error{}, false
}

func hasErrorKind(errors []contract.Error, kind contract.ErrorKind) bool {
	return countErrorKind(errors, kind) > 0
}

func countErrorKind(errors []contract.Error, kind contract.ErrorKind) int {
	count := 0
	for _, item := range errors {
		if item.Kind == kind {
			count++
		}
	}
	return count
}
