package profile

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

type recordingRootChecker struct {
	checked []string
	err     error
}

func (c *recordingRootChecker) check(path string) error {
	c.checked = append(c.checked, path)
	return c.err
}

func TestSelectRootRequestPrecedence(t *testing.T) {
	checker := &recordingRootChecker{}
	configured := contract.RootSelection{
		ConfiguredPath: "config-root",
		Discovery: &contract.RootDiscovery{
			SearchBase: "search-base",
			Markers:    []string{"marker"},
		},
	}
	input := RootInput{
		RequestRoot: "request-root",
		RequestBase: filepath.Join("request", "base"),
		ConfigBase:  filepath.Join("config", "base"),
		Discovery:   &DiscoveryOutcome{Candidates: []string{"discovered-root"}},
		CheckRoot:   checker.check,
	}

	decision, errs := SelectRoot(input, configured)
	assertNoErrors(t, errs)
	if decision.Source != RootSourceRequest {
		t.Fatalf("source=%q, want %q", decision.Source, RootSourceRequest)
	}
	wantPath := filepath.Clean(filepath.Join(input.RequestBase, input.RequestRoot))
	if decision.Path != wantPath {
		t.Fatalf("path=%q, want %q", decision.Path, wantPath)
	}
	if !slices.Equal(checker.checked, []string{wantPath}) {
		t.Fatalf("checked roots=%v, want only the request root", checker.checked)
	}
}

func TestSelectRootRequestFailureDoesNotFallBack(t *testing.T) {
	checker := &recordingRootChecker{err: fmt.Errorf("not a directory")}
	configured := contract.RootSelection{
		ConfiguredPath: "config-root",
		Discovery: &contract.RootDiscovery{
			SearchBase: "search-base",
			Markers:    []string{"marker"},
		},
	}
	input := RootInput{
		RequestRoot: "request-root",
		RequestBase: "request-base",
		ConfigBase:  "config-base",
		Discovery:   &DiscoveryOutcome{Candidates: []string{"discovered-root"}},
		CheckRoot:   checker.check,
	}

	decision, errs := SelectRoot(input, configured)
	assertErrorKind(t, errs, contract.ErrorKindRootInvalid)
	if decision != (RootDecision{}) {
		t.Fatalf("decision=%+v, want zero value", decision)
	}
	if len(checker.checked) != 1 {
		t.Fatalf("checked roots=%v, want only the request root", checker.checked)
	}
}

func TestSelectRootConfigPrecedence(t *testing.T) {
	checker := &recordingRootChecker{}
	configured := contract.RootSelection{
		ConfiguredPath: "config-root",
		Discovery: &contract.RootDiscovery{
			SearchBase: "search-base",
			Markers:    []string{"marker"},
		},
	}
	input := RootInput{
		ConfigBase: "config-base",
		Discovery:  &DiscoveryOutcome{Candidates: []string{"discovered-root"}},
		CheckRoot:  checker.check,
	}

	decision, errs := SelectRoot(input, configured)
	assertNoErrors(t, errs)
	if decision.Source != RootSourceConfig {
		t.Fatalf("source=%q, want %q", decision.Source, RootSourceConfig)
	}
	wantPath := filepath.Clean(filepath.Join(input.ConfigBase, configured.ConfiguredPath))
	if decision.Path != wantPath {
		t.Fatalf("path=%q, want %q", decision.Path, wantPath)
	}
	if !slices.Equal(checker.checked, []string{wantPath}) {
		t.Fatalf("checked roots=%v, want only the configured root", checker.checked)
	}
}

func TestSelectRootConfigFailureDoesNotFallBack(t *testing.T) {
	checker := &recordingRootChecker{err: fmt.Errorf("not a directory")}
	configured := contract.RootSelection{
		ConfiguredPath: "config-root",
		Discovery: &contract.RootDiscovery{
			SearchBase: "search-base",
			Markers:    []string{"marker"},
		},
	}
	input := RootInput{
		ConfigBase: "config-base",
		Discovery:  &DiscoveryOutcome{Candidates: []string{"discovered-root"}},
		CheckRoot:  checker.check,
	}

	_, errs := SelectRoot(input, configured)
	assertErrorKind(t, errs, contract.ErrorKindRootInvalid)
	if len(checker.checked) != 1 {
		t.Fatalf("checked roots=%v, want only the configured root", checker.checked)
	}
}

func TestSelectRootDiscovery(t *testing.T) {
	checker := &recordingRootChecker{}
	configured := contract.RootSelection{
		Discovery: &contract.RootDiscovery{
			SearchBase: "search-base",
			Markers:    []string{"marker-a", "marker-b"},
		},
	}
	input := RootInput{
		ConfigBase: "config-base",
		Discovery:  &DiscoveryOutcome{Candidates: []string{"./candidate-a"}},
		CheckRoot:  checker.check,
	}

	decision, errs := SelectRoot(input, configured)
	assertNoErrors(t, errs)
	if decision.Source != RootSourceDiscovery {
		t.Fatalf("source=%q, want %q", decision.Source, RootSourceDiscovery)
	}
	wantPath := filepath.Clean(filepath.Join(input.ConfigBase, "search-base", "candidate-a"))
	if decision.Path != wantPath {
		t.Fatalf("path=%q, want %q", decision.Path, wantPath)
	}
}

func TestSelectRootDiscoveryAmbiguous(t *testing.T) {
	checker := &recordingRootChecker{}
	configured := contract.RootSelection{
		Discovery: &contract.RootDiscovery{
			SearchBase: "search-base",
			Markers:    []string{"marker"},
		},
	}
	input := RootInput{
		ConfigBase: "config-base",
		Discovery:  &DiscoveryOutcome{Candidates: []string{"candidate-b", "candidate-a", "candidate-b"}},
		CheckRoot:  checker.check,
	}

	decision, errs := SelectRoot(input, configured)
	item := assertErrorKind(t, errs, contract.ErrorKindRootAmbiguous)
	if item.Path != nil {
		t.Fatalf("ambiguous path=%v, want nil", item.Path)
	}
	if want := []string{"candidate-a", "candidate-b"}; !slices.Equal(item.Candidates, want) {
		t.Fatalf("candidates=%v, want %v", item.Candidates, want)
	}
	if decision != (RootDecision{}) {
		t.Fatalf("decision=%+v, want zero value", decision)
	}
	if len(checker.checked) != 0 {
		t.Fatalf("ambiguous discovery checked roots: %v", checker.checked)
	}
}

func TestSelectRootMissing(t *testing.T) {
	tests := []struct {
		name       string
		input      RootInput
		configured contract.RootSelection
	}{
		{
			name:       "no source",
			input:      RootInput{},
			configured: contract.RootSelection{},
		},
		{
			name:  "discovery not run",
			input: RootInput{ConfigBase: "config-base"},
			configured: contract.RootSelection{Discovery: &contract.RootDiscovery{
				SearchBase: "search-base",
				Markers:    []string{"marker"},
			}},
		},
		{
			name:  "discovery found nothing",
			input: RootInput{ConfigBase: "config-base", Discovery: &DiscoveryOutcome{}},
			configured: contract.RootSelection{Discovery: &contract.RootDiscovery{
				SearchBase: "search-base",
				Markers:    []string{"marker"},
			}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, errs := SelectRoot(test.input, test.configured)
			assertErrorKind(t, errs, contract.ErrorKindRootMissing)
		})
	}
}

func TestSelectRootRelativePathRequiresBase(t *testing.T) {
	t.Run("request root", func(t *testing.T) {
		_, errs := SelectRoot(RootInput{RequestRoot: "request-root"}, contract.RootSelection{})
		assertErrorKind(t, errs, contract.ErrorKindRootInvalid)
	})

	t.Run("configured root", func(t *testing.T) {
		_, errs := SelectRoot(RootInput{}, contract.RootSelection{ConfiguredPath: "config-root"})
		assertErrorKind(t, errs, contract.ErrorKindRootInvalid)
	})

	t.Run("discovery search base", func(t *testing.T) {
		_, errs := SelectRoot(RootInput{
			Discovery: &DiscoveryOutcome{Candidates: []string{"candidate"}},
		}, contract.RootSelection{Discovery: &contract.RootDiscovery{
			SearchBase: "search-base",
			Markers:    []string{"marker"},
		}})
		assertErrorKind(t, errs, contract.ErrorKindRootInvalid)
	})
}

func TestSelectRootDiscoveryConfigurationInvalid(t *testing.T) {
	tests := []struct {
		name       string
		configured contract.RootSelection
	}{
		{
			name: "missing search base",
			configured: contract.RootSelection{Discovery: &contract.RootDiscovery{
				Markers: []string{"marker"},
			}},
		},
		{
			name: "missing markers",
			configured: contract.RootSelection{Discovery: &contract.RootDiscovery{
				SearchBase: "search-base",
			}},
		},
		{
			name: "empty marker",
			configured: contract.RootSelection{Discovery: &contract.RootDiscovery{
				SearchBase: "search-base",
				Markers:    []string{""},
			}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, errs := SelectRoot(RootInput{
				ConfigBase: "config-base",
				Discovery:  &DiscoveryOutcome{Candidates: []string{"candidate"}},
			}, test.configured)
			assertErrorKind(t, errs, contract.ErrorKindInvalidConfiguration)
		})
	}
}

func TestSelectRootRejectsInvalidDiscoveryCandidate(t *testing.T) {
	_, errs := SelectRoot(RootInput{
		ConfigBase: "config-base",
		Discovery:  &DiscoveryOutcome{Candidates: []string{"/absolute"}},
	}, contract.RootSelection{Discovery: &contract.RootDiscovery{
		SearchBase: "search-base",
		Markers:    []string{"marker"},
	}})
	assertErrorKind(t, errs, contract.ErrorKindInvalidConfiguration)
}

func TestSelectRootChecksDiscoveredRoot(t *testing.T) {
	checker := &recordingRootChecker{err: fmt.Errorf("not a directory")}
	_, errs := SelectRoot(RootInput{
		ConfigBase: "config-base",
		Discovery:  &DiscoveryOutcome{Candidates: []string{"candidate"}},
		CheckRoot:  checker.check,
	}, contract.RootSelection{Discovery: &contract.RootDiscovery{
		SearchBase: "search-base",
		Markers:    []string{"marker"},
	}})
	assertErrorKind(t, errs, contract.ErrorKindRootInvalid)
	if len(checker.checked) != 1 {
		t.Fatalf("checked roots=%v, want one", checker.checked)
	}
}

func TestProfileSelectRootUsesConfiguredRoot(t *testing.T) {
	loaded, errs := Load(mustJSON(t, approvedProfileDocument()))
	assertNoErrors(t, errs)

	decision, rootErrs := loaded.SelectRoot(RootInput{
		RequestRoot: "request-root",
		RequestBase: "request-base",
		CheckRoot:   func(string) error { return nil },
	})
	assertNoErrors(t, rootErrs)
	if decision.Source != RootSourceRequest {
		t.Fatalf("source=%q, want %q", decision.Source, RootSourceRequest)
	}
}
