package scope

import (
	"reflect"
	"slices"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestSelectIncludeUnionDeduplicates(t *testing.T) {
	selection, errors := Select(SelectRequest{
		IncludeSelectors: []string{"docs/*.md", "docs/a.md"},
		Candidates:       []string{"docs/b.md", "docs/a.md", "docs/sub/c.md"},
	})
	if len(errors) != 0 {
		t.Fatalf("Select errors = %#v, want none", errors)
	}
	want := []string{"docs/a.md", "docs/b.md"}
	if !slices.Equal(selection.Files, want) {
		t.Fatalf("Files = %#v, want %#v", selection.Files, want)
	}
}

func TestSelectExcludePrecedenceAndSelectors(t *testing.T) {
	selection, errors := Select(SelectRequest{
		IncludeSelectors: []string{"docs/**"},
		ExcludeSelectors: []contract.ExcludeSelector{
			{Selector: "docs/archive/**"},
			{Selector: "docs/**/*.md"},
		},
		Candidates: []string{"docs/a.md", "docs/archive/a.md", "docs/keep.txt"},
	})
	if len(errors) != 0 {
		t.Fatalf("Select errors = %#v, want none", errors)
	}
	if want := []string{"docs/keep.txt"}; !slices.Equal(selection.Files, want) {
		t.Fatalf("Files = %#v, want %#v", selection.Files, want)
	}
	wantExcluded := []contract.ExcludedSource{
		{Path: "docs/a.md", Selectors: []string{"docs/**/*.md"}},
		{Path: "docs/archive/a.md", Selectors: []string{"docs/**/*.md", "docs/archive/**"}},
	}
	if !reflect.DeepEqual(selection.Excluded, wantExcluded) {
		t.Fatalf("Excluded = %#v, want %#v", selection.Excluded, wantExcluded)
	}
}

func TestSelectIncludeSelectorNoMatchEvenWhenOthersMatch(t *testing.T) {
	selection, errors := Select(SelectRequest{
		IncludeSelectors: []string{"docs/*.md", "other/*.md"},
		Candidates:       []string{"docs/a.md"},
	})
	if want := []string{"docs/a.md"}; !slices.Equal(selection.Files, want) {
		t.Fatalf("Files = %#v, want %#v", selection.Files, want)
	}
	got, ok := findError(errors, contract.ErrorKindIncludeSelectorNoMatch)
	if !ok {
		t.Fatalf("errors = %#v, want include_selector_no_match", errors)
	}
	if got.Selector == nil || *got.Selector != "other/*.md" {
		t.Fatalf("selector = %#v, want other/*.md", got.Selector)
	}
	if hasErrorKind(errors, contract.ErrorKindEmptyScope) {
		t.Fatalf("errors = %#v, must not duplicate empty_scope", errors)
	}
}

func TestSelectExcludeSelectorNoMatch(t *testing.T) {
	selection, errors := Select(SelectRequest{
		IncludeSelectors: []string{"docs/**"},
		ExcludeSelectors: []contract.ExcludeSelector{
			{Selector: "docs/archive/**"},
		},
		Candidates: []string{"docs/a.md"},
	})
	if want := []string{"docs/a.md"}; !slices.Equal(selection.Files, want) {
		t.Fatalf("Files = %#v, want %#v", selection.Files, want)
	}
	got, ok := findError(errors, contract.ErrorKindExcludeSelectorNoMatch)
	if !ok {
		t.Fatalf("errors = %#v, want exclude_selector_no_match", errors)
	}
	if got.Selector == nil || *got.Selector != "docs/archive/**" {
		t.Fatalf("selector = %#v, want docs/archive/**", got.Selector)
	}
	if hasErrorKind(errors, contract.ErrorKindEmptyScope) {
		t.Fatalf("errors = %#v, must not duplicate empty_scope", errors)
	}
}

func TestSelectReportsUnmatchedExcludeWhenIncludeMatchesNothing(t *testing.T) {
	selection, errors := Select(SelectRequest{
		IncludeSelectors: []string{"docs/**"},
		ExcludeSelectors: []contract.ExcludeSelector{
			{Selector: "archive/**"},
		},
		Candidates: []string{"other/a.md"},
	})
	if len(selection.Files) != 0 {
		t.Fatalf("Files = %#v, want empty", selection.Files)
	}

	includeErr, ok := findError(errors, contract.ErrorKindIncludeSelectorNoMatch)
	if !ok {
		t.Fatalf("errors = %#v, want include_selector_no_match", errors)
	}
	if includeErr.Selector == nil || *includeErr.Selector != "docs/**" {
		t.Fatalf("include selector = %#v, want docs/**", includeErr.Selector)
	}

	excludeErr, ok := findError(errors, contract.ErrorKindExcludeSelectorNoMatch)
	if !ok {
		t.Fatalf("errors = %#v, want exclude_selector_no_match", errors)
	}
	if excludeErr.Selector == nil || *excludeErr.Selector != "archive/**" {
		t.Fatalf("exclude selector = %#v, want archive/**", excludeErr.Selector)
	}

	if hasErrorKind(errors, contract.ErrorKindEmptyScope) {
		t.Fatalf("errors = %#v, must not add empty_scope", errors)
	}
}

func TestSelectExcludeNoMatchIgnoresFilesOutsideIncludeScope(t *testing.T) {
	_, errors := Select(SelectRequest{
		IncludeSelectors: []string{"docs/**"},
		ExcludeSelectors: []contract.ExcludeSelector{
			{Selector: "other/**"},
		},
		Candidates: []string{"docs/a.md", "other/x.md"},
	})
	if !hasErrorKind(errors, contract.ErrorKindExcludeSelectorNoMatch) {
		t.Fatalf("errors = %#v, want exclude_selector_no_match", errors)
	}
}

func TestSelectEmptyScopeWithoutIncludeSelectors(t *testing.T) {
	selection, errors := Select(SelectRequest{
		Candidates: []string{"docs/a.md"},
	})
	if len(selection.Files) != 0 {
		t.Fatalf("Files = %#v, want empty", selection.Files)
	}
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindEmptyScope {
		t.Fatalf("errors = %#v, want only empty_scope", errors)
	}
}

func TestSelectEmptyScopeAfterExclusions(t *testing.T) {
	selection, errors := Select(SelectRequest{
		IncludeSelectors: []string{"docs/**"},
		ExcludeSelectors: []contract.ExcludeSelector{
			{Selector: "docs/**"},
		},
		Candidates: []string{"docs/a.md", "docs/b.md"},
	})
	if len(selection.Files) != 0 {
		t.Fatalf("Files = %#v, want empty", selection.Files)
	}
	if len(selection.Excluded) != 2 {
		t.Fatalf("Excluded = %#v, want two entries", selection.Excluded)
	}
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindEmptyScope {
		t.Fatalf("errors = %#v, want only empty_scope", errors)
	}
}

func TestSelectInvalidSelectorDoesNotDuplicateEmptyScope(t *testing.T) {
	_, errors := Select(SelectRequest{
		IncludeSelectors: []string{"../docs/*.md"},
		Candidates:       []string{"docs/a.md"},
	})
	got, ok := findError(errors, contract.ErrorKindInvalidConfiguration)
	if !ok {
		t.Fatalf("errors = %#v, want invalid_configuration", errors)
	}
	if got.Selector == nil || *got.Selector != "../docs/*.md" {
		t.Fatalf("selector = %#v, want ../docs/*.md", got.Selector)
	}
	if hasErrorKind(errors, contract.ErrorKindEmptyScope) {
		t.Fatalf("errors = %#v, must not duplicate empty_scope", errors)
	}
}

func TestSelectDuplicateAndDenormalizedCandidatePathsCollapse(t *testing.T) {
	selection, errors := Select(SelectRequest{
		IncludeSelectors: []string{"docs/*.md"},
		Candidates:       []string{"docs/a.md", "./docs/a.md", "docs//a.md", "docs/a.md"},
	})
	if len(errors) != 0 {
		t.Fatalf("Select errors = %#v, want none", errors)
	}
	if want := []string{"docs/a.md"}; !slices.Equal(selection.Files, want) {
		t.Fatalf("Files = %#v, want %#v", selection.Files, want)
	}
}

func TestSelectMatchingIsCaseSensitive(t *testing.T) {
	selection, errors := Select(SelectRequest{
		IncludeSelectors: []string{"Docs/*.md"},
		Candidates:       []string{"docs/a.md"},
	})
	if len(selection.Files) != 0 {
		t.Fatalf("Files = %#v, want empty", selection.Files)
	}
	if !hasErrorKind(errors, contract.ErrorKindIncludeSelectorNoMatch) {
		t.Fatalf("errors = %#v, want include_selector_no_match", errors)
	}
}

func TestSelectEmptySelectorProducesValidContractError(t *testing.T) {
	_, errors := Select(SelectRequest{
		IncludeSelectors: []string{""},
		Candidates:       []string{"docs/a.md"},
	})
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindInvalidConfiguration {
		t.Fatalf("errors = %#v, want one invalid_configuration", errors)
	}
	if errors[0].Selector != nil {
		t.Fatalf("Selector = %#v, want nil for an empty selector", errors[0].Selector)
	}
	if err := errors[0].Validate(); err != nil {
		t.Fatalf("error does not validate: %v", err)
	}
}

func TestSelectInvalidCandidatePath(t *testing.T) {
	selection, errors := Select(SelectRequest{
		IncludeSelectors: []string{"docs/**"},
		Candidates:       []string{"/absolute.md", "docs/a.md"},
	})
	if want := []string{"docs/a.md"}; !slices.Equal(selection.Files, want) {
		t.Fatalf("Files = %#v, want %#v", selection.Files, want)
	}
	if !hasErrorKind(errors, contract.ErrorKindInvalidConfiguration) {
		t.Fatalf("errors = %#v, want invalid_configuration", errors)
	}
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
	_, ok := findError(errors, kind)
	return ok
}
