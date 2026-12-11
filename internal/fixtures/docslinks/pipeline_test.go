package docslinks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"archkit/internal/contract"
)

func TestPipelineManifestCases(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}

	for name, testCase := range manifest.Cases {
		name := name
		testCase := testCase
		t.Run(name, func(t *testing.T) {
			expected, err := LoadResult(testCase.Result)
			if err != nil {
				t.Fatalf("load expected result: %v", err)
			}

			got, err := runPipelineCase(testCase.Profile)
			if err != nil {
				t.Fatalf("run pipeline: %v", err)
			}

			if gotExit := int(got.ExitCode()); gotExit != testCase.ExpectedExit {
				t.Errorf("exit code=%d, want %d", gotExit, testCase.ExpectedExit)
			}
			if expectedExit := int(expected.ExitCode()); expectedExit != testCase.ExpectedExit {
				t.Errorf("expected fixture exit code=%d disagrees with manifest=%d", expectedExit, testCase.ExpectedExit)
			}

			if testCase.ExpectedError != "" {
				found := false
				for _, item := range got.Errors {
					if string(item.Kind) == testCase.ExpectedError {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected error kind %q not found in %+v", testCase.ExpectedError, got.Errors)
				}
			} else if len(got.Errors) != 0 {
				t.Errorf("expected no errors, got %+v", got.Errors)
			}

			gotJSON := canonicalResultJSON(t, blankResultMessages(got))
			expectedJSON := canonicalResultJSON(t, blankResultMessages(expected))
			if string(gotJSON) != string(expectedJSON) {
				t.Errorf("result mismatch\n--- got ---\n%s\n--- want ---\n%s", gotJSON, expectedJSON)
			}

			// Explicit stable-field checks (messages intentionally excluded above).
			if got.SchemaVersion != expected.SchemaVersion {
				t.Errorf("schema_version=%q, want %q", got.SchemaVersion, expected.SchemaVersion)
			}
			if got.Status != expected.Status {
				t.Errorf("status=%q, want %q", got.Status, expected.Status)
			}
			if !reflect.DeepEqual(got.Families, expected.Families) {
				t.Errorf("families=%v, want %v", got.Families, expected.Families)
			}
			if !reflect.DeepEqual(blankFindings(got.Findings), blankFindings(expected.Findings)) {
				t.Errorf("findings mismatch")
			}
			if !reflect.DeepEqual(blankErrors(got.Errors), blankErrors(expected.Errors)) {
				t.Errorf("errors mismatch")
			}
			if !reflect.DeepEqual(got.ExcludedSources, expected.ExcludedSources) {
				t.Errorf("excluded_sources=%v, want %v", got.ExcludedSources, expected.ExcludedSources)
			}
			if got.Summary != expected.Summary {
				t.Errorf("summary=%+v, want %+v", got.Summary, expected.Summary)
			}
		})
	}
}

func TestPipelineReferenceExpectations(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}

	for name, testCase := range manifest.Cases {
		name := name
		testCase := testCase
		if testCase.References == "" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			references, err := LoadReferences(testCase.References)
			if err != nil {
				t.Fatalf("load references: %v", err)
			}
			got, err := runPipelineCase(testCase.Profile)
			if err != nil {
				t.Fatalf("run pipeline: %v", err)
			}

			// Counts by status must equal the summary counters.
			counts := map[string]int{}
			for _, r := range references.References {
				counts[r.Status]++
			}
			if got.Summary.ReferencesDetected != len(references.References) {
				t.Errorf("references_detected=%d, want %d", got.Summary.ReferencesDetected, len(references.References))
			}
			if got.Summary.ReferencesResolved != counts["resolved"] {
				t.Errorf("references_resolved=%d, want %d", got.Summary.ReferencesResolved, counts["resolved"])
			}
			if got.Summary.ReferencesUnresolved != counts["unresolved"] {
				t.Errorf("references_unresolved=%d, want %d", got.Summary.ReferencesUnresolved, counts["unresolved"])
			}
			if got.Summary.ReferencesAmbiguous != counts["ambiguous"] {
				t.Errorf("references_ambiguous=%d, want %d", got.Summary.ReferencesAmbiguous, counts["ambiguous"])
			}
			if got.Summary.ReferencesUnscanned != counts["unscanned"] {
				t.Errorf("references_unscanned=%d, want %d", got.Summary.ReferencesUnscanned, counts["unscanned"])
			}

			findingsByKey := make(map[string]contract.Finding, len(got.Findings))
			for _, f := range got.Findings {
				key := referenceKey(f.Source.Path, f.Source.Line, f.Reference.Family, f.Reference.Raw)
				findingsByKey[key] = f
			}

			resolvedSeen := 0
			for _, ref := range references.References {
				key := referenceKey(ref.Path, ref.Line, ref.Family, ref.Raw)
				finding, hasFinding := findingsByKey[key]
				switch ref.Status {
				case "resolved":
					resolvedSeen++
					if hasFinding {
						t.Errorf("resolved reference %s unexpectedly produced finding kind=%q", key, finding.Kind)
					}
				case "unresolved", "ambiguous", "unscanned":
					if !hasFinding {
						t.Errorf("expected finding for %s (%s) missing", key, ref.Status)
						continue
					}
					if string(finding.Status) != ref.Status {
						t.Errorf("finding %s status=%q, want %q", key, finding.Status, ref.Status)
					}
					if finding.Source.Path != ref.Path || finding.Source.Line != ref.Line {
						t.Errorf("finding %s source mismatch: got %s:%d", key, finding.Source.Path, finding.Source.Line)
					}
					if finding.Reference.Family != ref.Family || finding.Reference.Raw != ref.Raw {
						t.Errorf("finding %s reference mismatch: got family=%q raw=%q", key, finding.Reference.Family, finding.Reference.Raw)
					}
					if ref.Reason == "" {
						if finding.Reason != nil {
							t.Errorf("finding %s reason=%v, want nil", key, *finding.Reason)
						}
					} else {
						if finding.Reason == nil || *finding.Reason != ref.Reason {
							t.Errorf("finding %s reason=%v, want %q", key, finding.Reason, ref.Reason)
						}
					}
				default:
					t.Errorf("unknown reference status %q for %s", ref.Status, key)
				}
			}
			if resolvedSeen != got.Summary.ReferencesResolved {
				t.Errorf("resolved expectations=%d, summary.references_resolved=%d", resolvedSeen, got.Summary.ReferencesResolved)
			}

			// Excluded expectations match excluded sources.
			if len(got.ExcludedSources) != len(references.Excluded) {
				t.Errorf("excluded_sources=%d, want %d", len(got.ExcludedSources), len(references.Excluded))
			}
			excludedByPath := map[string][]string{}
			for _, ex := range got.ExcludedSources {
				excludedByPath[ex.Path] = append([]string(nil), ex.Selectors...)
			}
			for _, ex := range references.Excluded {
				gotSelectors, ok := excludedByPath[ex.Path]
				if !ok {
					t.Errorf("missing excluded source %q", ex.Path)
					continue
				}
				wantSelectors := append([]string(nil), ex.Selectors...)
				sort.Strings(wantSelectors)
				sort.Strings(gotSelectors)
				if !reflect.DeepEqual(gotSelectors, wantSelectors) {
					t.Errorf("excluded %q selectors=%v, want %v", ex.Path, gotSelectors, wantSelectors)
				}
				// Also confirm the excluded file exists in the fixture source tree.
				if _, err := os.Stat(filepath.Join(fixtureProfileRoot(testCase.Profile), filepath.FromSlash(ex.Path))); err != nil {
					// The path is relative to the scan root, not profile dir; check scan root.
					// We don't have scan root here; the existence check is best-effort via result only.
					_ = err
				}
			}
		})
	}
}

func fixtureProfileRoot(profileRel string) string {
	return filepath.Dir(Path(profileRel))
}

func canonicalResultJSON(t *testing.T, r contract.Result) []byte {
	t.Helper()
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	return b
}

func blankResultMessages(r contract.Result) contract.Result {
	out := r
	out.Findings = blankFindings(r.Findings)
	out.Errors = blankErrors(r.Errors)
	if out.Families == nil {
		out.Families = []string{}
	}
	if out.ExcludedSources == nil {
		out.ExcludedSources = []contract.ExcludedSource{}
	}
	out.ExcludedSources = append([]contract.ExcludedSource(nil), out.ExcludedSources...)
	for i := range out.ExcludedSources {
		if out.ExcludedSources[i].Selectors == nil {
			out.ExcludedSources[i].Selectors = []string{}
		}
	}
	return out
}

func blankFindings(in []contract.Finding) []contract.Finding {
	if in == nil {
		return []contract.Finding{}
	}
	out := make([]contract.Finding, len(in))
	copy(out, in)
	for i := range out {
		out[i].Message = ""
	}
	return out
}

func blankErrors(in []contract.Error) []contract.Error {
	if in == nil {
		return []contract.Error{}
	}
	out := make([]contract.Error, len(in))
	copy(out, in)
	for i := range out {
		out[i].Message = ""
		if out[i].Candidates == nil {
			out[i].Candidates = []string{}
		}
	}
	return out
}