package links

import (
	"fmt"
	"sort"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

// Engine applies a validated set of profile-defined families to source
// documents.
type Engine struct {
	families []Family
	enabled  []string
}

// NewEngine validates families and returns an immutable engine.
//
// Validation rejects empty, duplicate or invalid family declarations, a
// missing detector, an enabled family without a resolver, and a profile with
// no enabled family. All detected problems are returned together so a
// preflight can report them before scanning.
func NewEngine(families []Family) (*Engine, []contract.Error) {
	if errors := ValidateFamilies(families); len(errors) > 0 {
		return nil, errors
	}

	ordered := append([]Family(nil), families...)
	sort.Slice(ordered, func(left, right int) bool {
		return ordered[left].ID < ordered[right].ID
	})

	enabled := make([]string, 0, len(ordered))
	for _, family := range ordered {
		if family.Mode.IsEnabled() {
			enabled = append(enabled, family.ID)
		}
	}

	return &Engine{
		families: ordered,
		enabled:  enabled,
	}, nil
}

// ValidateFamilies checks profile-compiled family declarations without
// constructing an engine.
func ValidateFamilies(families []Family) []contract.Error {
	var errors []contract.Error
	seen := make(map[string]struct{}, len(families))
	enabled := 0

	for _, family := range families {
		if strings.TrimSpace(family.ID) == "" {
			errors = append(errors, familyError(
				contract.ErrorKindInvalidProfile,
				nil,
				"family identifier is required",
			))
			continue
		}

		familyID := contract.StringPtr(family.ID)
		if _, exists := seen[family.ID]; exists {
			errors = append(errors, familyError(
				contract.ErrorKindInvalidProfile,
				familyID,
				fmt.Sprintf("family %q is declared more than once", family.ID),
			))
			continue
		}
		seen[family.ID] = struct{}{}

		if !family.Mode.Valid() {
			errors = append(errors, familyError(
				contract.ErrorKindInvalidProfile,
				familyID,
				fmt.Sprintf("family %q has invalid mode %q", family.ID, family.Mode),
			))
		} else if family.Mode.IsEnabled() {
			enabled++
		}

		if family.Detector == nil {
			errors = append(errors, familyError(
				contract.ErrorKindInvalidProfile,
				familyID,
				fmt.Sprintf("family %q declares no syntax detector", family.ID),
			))
		}
		if family.Mode.IsEnabled() && family.Resolver == nil {
			errors = append(errors, familyError(
				contract.ErrorKindInvalidConfiguration,
				familyID,
				fmt.Sprintf("enabled family %q requires a resolver", family.ID),
			))
		}
	}

	if enabled == 0 {
		errors = append(errors, contract.Error{
			Kind:       contract.ErrorKindNoFamilyEnabled,
			Candidates: []string{},
			Message:    "no enabled reference family is configured",
		})
	}

	return errors
}

// EnabledFamilies returns the sorted identifiers of enabled families. It is the
// value an assembled result uses for its top-level families field.
func (e *Engine) EnabledFamilies() []string {
	return append([]string(nil), e.enabled...)
}

// Result is the engine's contribution to one docs.links result.
//
// Findings and Errors use the stable contract vocabulary. Excluded sources and
// the final status/exit code are assembled by the caller from scope selection.
// Findings are emitted in a deterministic engine order but final canonical
// contract ordering is applied by contract.Result.Finalize. ScanComplete is
// true only when at least one source file was fully processed and no engine
// error occurred.
type Result struct {
	Families             []string
	Findings             []contract.Finding
	Errors               []contract.Error
	SourceFilesScanned   int
	ReferencesDetected   int
	ReferencesResolved   int
	ReferencesUnresolved int
	ReferencesAmbiguous  int
	ReferencesUnscanned  int
	ScanComplete         bool
}

type fileOutcome struct {
	findings   []contract.Finding
	detected   int
	resolved   int
	unresolved int
	ambiguous  int
	unscanned  int
}

// Scan detects and resolves candidates in sources.
//
// Sources are processed in path order and duplicate paths are collapsed. A
// source file with an engine error is excluded from the partial counters and
// findings, matching the contract rule that only fully processed files are
// counted. Files without errors continue to contribute findings.
func (e *Engine) Scan(sources []Source) Result {
	result := Result{
		Families: e.EnabledFamilies(),
		Findings: []contract.Finding{},
		Errors:   []contract.Error{},
	}

	ordered := append([]Source(nil), sources...)
	sort.SliceStable(ordered, func(left, right int) bool {
		return ordered[left].Path < ordered[right].Path
	})

	seen := make(map[string]struct{}, len(ordered))
	for _, source := range ordered {
		if strings.TrimSpace(source.Path) == "" {
			result.Errors = append(result.Errors, contract.Error{
				Kind:       contract.ErrorKindInvalidConfiguration,
				Candidates: []string{},
				Message:    "source document path is required",
			})
			continue
		}
		if _, exists := seen[source.Path]; exists {
			continue
		}
		seen[source.Path] = struct{}{}

		outcome, errors := e.scanSource(source)
		if len(errors) > 0 {
			result.Errors = append(result.Errors, errors...)
			continue
		}

		result.Findings = append(result.Findings, outcome.findings...)
		result.SourceFilesScanned++
		result.ReferencesDetected += outcome.detected
		result.ReferencesResolved += outcome.resolved
		result.ReferencesUnresolved += outcome.unresolved
		result.ReferencesAmbiguous += outcome.ambiguous
		result.ReferencesUnscanned += outcome.unscanned
	}

	result.ScanComplete = len(result.Errors) == 0 && result.SourceFilesScanned > 0
	return result
}

func (e *Engine) scanSource(source Source) (fileOutcome, []contract.Error) {
	var outcome fileOutcome
	var errors []contract.Error

	for _, family := range e.families {
		candidates := append([]Candidate(nil), family.Detector.Detect(source)...)
		sort.SliceStable(candidates, func(left, right int) bool {
			if candidates[left].Source.Line != candidates[right].Source.Line {
				return candidates[left].Source.Line < candidates[right].Source.Line
			}
			return candidates[left].Raw < candidates[right].Raw
		})

		for _, candidate := range candidates {
			candidate.Family = family.ID
			candidate.Source.Path = source.Path

			if candidate.Raw == "" {
				errors = append(errors, familyLocationError(
					contract.ErrorKindInvalidConfiguration,
					source.Path,
					family.ID,
					fmt.Sprintf("family %q produced a candidate with an empty raw reference", family.ID),
				))
				continue
			}
			if candidate.Source.Line < 1 {
				errors = append(errors, familyLocationError(
					contract.ErrorKindInvalidConfiguration,
					source.Path,
					family.ID,
					fmt.Sprintf("family %q produced a candidate with an invalid source line", family.ID),
				))
				continue
			}

			outcome.detected++

			if reason, unscanned := family.Mode.UnscannedReason(); unscanned {
				outcome.unscanned++
				outcome.findings = append(outcome.findings, contract.NewUnscannedFinding(
					candidate.Source,
					referenceFor(candidate),
					reason,
					unscannedMessage(candidate, reason),
				))
				continue
			}

			resolution, err := family.Resolver.Resolve(candidate)
			if err != nil {
				errors = append(errors, familyLocationError(
					contract.ErrorKindInvalidRegistry,
					source.Path,
					family.ID,
					fmt.Sprintf("family %q failed to resolve reference %q", family.ID, candidate.Raw),
				))
				continue
			}

			if reason := resolution.UnscannedReason; strings.TrimSpace(string(reason)) != "" {
				outcome.unscanned++
				outcome.findings = append(outcome.findings, contract.NewUnscannedFinding(
					candidate.Source,
					referenceFor(candidate),
					reason,
					unscannedMessage(candidate, reason),
				))
				continue
			}

			targets, valid := canonicalTargets(resolution.Targets)
			if !valid {
				errors = append(errors, familyLocationError(
					contract.ErrorKindInvalidRegistry,
					source.Path,
					family.ID,
					fmt.Sprintf("family %q produced an invalid target for reference %q", family.ID, candidate.Raw),
				))
				continue
			}

			switch len(targets) {
			case 0:
				outcome.unresolved++
				outcome.findings = append(outcome.findings, contract.NewUnresolvedFinding(
					candidate.Source,
					referenceFor(candidate),
					fmt.Sprintf("reference %q in family %q has no matching target", candidate.Raw, family.ID),
				))
			case 1:
				outcome.resolved++
			default:
				outcome.ambiguous++
				outcome.findings = append(outcome.findings, contract.NewAmbiguousFinding(
					candidate.Source,
					referenceFor(candidate),
					fmt.Sprintf("reference %q in family %q matches multiple targets", candidate.Raw, family.ID),
				))
			}
		}
	}

	if len(errors) > 0 {
		// The file was not fully processed, so its partial findings and counts
		// must not be published.
		return fileOutcome{}, errors
	}
	return outcome, nil
}

func referenceFor(candidate Candidate) contract.Reference {
	return contract.Reference{
		Family: candidate.Family,
		Raw:    candidate.Raw,
	}
}

func canonicalTargets(targets []Target) ([]Target, bool) {
	seen := make(map[Target]struct{}, len(targets))
	out := make([]Target, 0, len(targets))
	for _, target := range targets {
		if target.Path == "" || target.ID == "" {
			return nil, false
		}
		if _, exists := seen[target]; exists {
			continue
		}
		seen[target] = struct{}{}
		out = append(out, target)
	}
	sort.Slice(out, func(left, right int) bool {
		if out[left].Path != out[right].Path {
			return out[left].Path < out[right].Path
		}
		return out[left].ID < out[right].ID
	})
	return out, true
}

func unscannedMessage(candidate Candidate, reason contract.Reason) string {
	switch reason {
	case contract.ReasonFamilyDisabled:
		return fmt.Sprintf(
			"reference %q in family %q was not checked because the family is disabled",
			candidate.Raw,
			candidate.Family,
		)
	case contract.ReasonFamilyUnconfigured:
		return fmt.Sprintf(
			"reference %q in family %q was not checked because the family has no configured resolver",
			candidate.Raw,
			candidate.Family,
		)
	default:
		return fmt.Sprintf(
			"reference %q in family %q was not checked: %s",
			candidate.Raw,
			candidate.Family,
			reason,
		)
	}
}

func familyError(kind contract.ErrorKind, family *string, message string) contract.Error {
	return contract.Error{
		Kind:       kind,
		Family:     family,
		Candidates: []string{},
		Message:    message,
	}
}

func familyLocationError(kind contract.ErrorKind, path, family, message string) contract.Error {
	return contract.Error{
		Kind:       kind,
		Path:       contract.StringPtr(path),
		Family:     contract.StringPtr(family),
		Candidates: []string{},
		Message:    message,
	}
}
