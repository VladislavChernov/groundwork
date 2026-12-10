package scope

import (
	"fmt"
	"sort"
	"strings"

	"archkit/internal/contract"
)

// SelectRequest describes the configured source scope and the candidate
// documents offered by the caller.
//
// Candidates are root-relative logical paths. They are normalized and
// deduplicated before selectors are applied, so repeated or differently
// normalized paths never produce duplicate source files.
type SelectRequest struct {
	IncludeSelectors []string
	ExcludeSelectors []contract.ExcludeSelector
	Candidates       []string
}

// Selection is the resolved source scope.
//
// Files contains the remaining normalized root-relative paths in sorted order.
// Excluded contains every document removed by at least one exclude selector,
// together with the configured selectors that matched it. Values are computed
// even when errors are returned; any error is a preflight failure and the
// caller must not scan the partial selection.
type Selection struct {
	Files    []string
	Excluded []contract.ExcludedSource
}

// Select applies include union and exclude precedence to the candidate
// documents.
//
// Each configured include selector must match at least one candidate and each
// exclude selector must remove at least one included candidate. Selector
// failures are reported as preflight errors. An empty effective scope is
// reported as empty_scope unless a more specific selector error already
// explains the failure.
func Select(request SelectRequest) (Selection, []contract.Error) {
	var errors []contract.Error

	candidates := normalizeCandidates(request.Candidates, &errors)

	includes := make([]Selector, 0, len(request.IncludeSelectors))
	for _, raw := range request.IncludeSelectors {
		selector, err := CompileSelector(raw)
		if err != nil {
			errors = append(errors, selectorConfigurationError(raw, err.Error()))
			continue
		}
		includes = append(includes, selector)
	}

	excludes := make([]Selector, 0, len(request.ExcludeSelectors))
	for _, declaration := range request.ExcludeSelectors {
		selector, err := CompileSelector(declaration.Selector)
		if err != nil {
			errors = append(errors, selectorConfigurationError(declaration.Selector, err.Error()))
			continue
		}
		excludes = append(excludes, selector)
	}

	selected := make(map[string]struct{})
	for _, selector := range includes {
		matched := false
		for _, candidate := range candidates {
			if selector.MatchNormalized(candidate) {
				matched = true
				selected[candidate] = struct{}{}
			}
		}
		if !matched {
			raw := selector.Raw()
			errors = append(errors, contract.Error{
				Kind:       contract.ErrorKindIncludeSelectorNoMatch,
				Selector:   contract.StringPtr(raw),
				Candidates: []string{},
				Message:    fmt.Sprintf("include selector %q matched no source document", raw),
			})
		}
	}

	selectedPaths := sortedKeys(selected)

	matchedByExclude := make(map[string][]string)
	excludeMatched := make([]bool, len(excludes))
	for _, candidate := range selectedPaths {
		for index, selector := range excludes {
			if selector.MatchNormalized(candidate) {
				excludeMatched[index] = true
				matchedByExclude[candidate] = append(matchedByExclude[candidate], selector.Raw())
			}
		}
	}

	// Exclude no-match diagnostics only make sense once include selectors have
	// produced at least one file. When includes already failed, reporting every
	// exclude as unmatched adds noise without explaining the actual failure.
	if len(selectedPaths) > 0 {
		for index, selector := range excludes {
			if excludeMatched[index] {
				continue
			}
			raw := selector.Raw()
			errors = append(errors, contract.Error{
				Kind:       contract.ErrorKindExcludeSelectorNoMatch,
				Selector:   contract.StringPtr(raw),
				Candidates: []string{},
				Message:    fmt.Sprintf("exclude selector %q matched no included source document", raw),
			})
		}
	}

	remaining := make([]string, 0, len(selectedPaths))
	excluded := make([]contract.ExcludedSource, 0)
	for _, candidate := range selectedPaths {
		selectors, isExcluded := matchedByExclude[candidate]
		if !isExcluded {
			remaining = append(remaining, candidate)
			continue
		}
		excluded = append(excluded, contract.ExcludedSource{
			Path:      candidate,
			Selectors: uniqueSorted(selectors),
		})
	}

	if len(request.IncludeSelectors) == 0 {
		errors = append(errors, emptyScopeError())
	} else if len(errors) == 0 && len(remaining) == 0 {
		// A selector-specific error already explains why no usable scope exists.
		errors = append(errors, emptyScopeError())
	}

	return Selection{
		Files:    remaining,
		Excluded: excluded,
	}, errors
}

func normalizeCandidates(values []string, errors *[]contract.Error) []string {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		normalized, err := NormalizePath(value)
		if err != nil {
			// Candidate paths come from the source lister, not from the
			// profile. Keep the diagnostic free of machine-specific paths.
			*errors = append(*errors, contract.Error{
				Kind:       contract.ErrorKindInvalidConfiguration,
				Candidates: []string{},
				Message:    "source scope candidate is not a valid root-relative path",
			})
			continue
		}
		seen[normalized] = struct{}{}
	}
	return sortedKeys(seen)
}

func selectorConfigurationError(raw, reason string) contract.Error {
	item := contract.Error{
		Kind:       contract.ErrorKindInvalidConfiguration,
		Candidates: []string{},
		Message:    fmt.Sprintf("invalid selector %q: %s", raw, reason),
	}
	if strings.TrimSpace(raw) != "" {
		item.Selector = contract.StringPtr(raw)
	}
	return item
}

func emptyScopeError() contract.Error {
	return contract.Error{
		Kind:       contract.ErrorKindEmptyScope,
		Candidates: []string{},
		Message:    "source scope is empty",
	}
}

func sortedKeys(values map[string]struct{}) []string {
	out := make([]string, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func uniqueSorted(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}
