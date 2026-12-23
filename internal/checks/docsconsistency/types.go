// Package docsconsistency implements the read-only docs.consistency check.
package docsconsistency

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// ResultSchemaVersion is the stable machine-readable result schema version.
const ResultSchemaVersion = "groundwork-docs-consistency-result-v1"

// ConfigSchemaVersion is the accepted docs-consistency config schema version.
const ConfigSchemaVersion = "groundwork-docs-consistency-config-v1"

// Status is the top-level result status.
type Status string

const (
	StatusClean    Status = "clean"
	StatusFindings Status = "findings"
	StatusError    Status = "error"
)

// FindingKind is the closed set of finding kinds.
type FindingKind string

const (
	FindingRetiredTermFound FindingKind = "retired_term_found"
	FindingUnusedException  FindingKind = "unused_exception"
)

// ErrorKind is the closed set of preflight error kinds.
type ErrorKind string

const (
	ErrorConfigUnreadable       ErrorKind = "config_unreadable"
	ErrorInvalidConfiguration   ErrorKind = "invalid_configuration"
	ErrorProbeNotMatched        ErrorKind = "probe_not_matched"
	ErrorRootInvalid            ErrorKind = "root_invalid"
	ErrorIncludeSelectorNoMatch ErrorKind = "include_selector_no_match"
	ErrorExcludeSelectorNoMatch ErrorKind = "exclude_selector_no_match"
	ErrorEmptyScope             ErrorKind = "empty_scope"
	ErrorInputUnreadable        ErrorKind = "input_unreadable"
)

// Result is the machine-readable output of one docs.consistency run.
type Result struct {
	SchemaVersion   string           `json:"schema_version"`
	Status          Status           `json:"status"`
	Findings        []Finding        `json:"findings"`
	Errors          []Error          `json:"errors"`
	ExcludedSources []ExcludedSource `json:"excluded_sources"`
	Summary         Summary          `json:"summary"`
}

// Finding is one retired-term or unused-exception finding.
type Finding struct {
	Kind    FindingKind `json:"kind"`
	TermID  string      `json:"term_id"`
	Path    string      `json:"path"`
	Line    *int        `json:"line"`
	Column  *int        `json:"column"`
	Message string      `json:"message"`
}

// Error is one preflight error.
type Error struct {
	Kind     ErrorKind `json:"kind"`
	Path     *string   `json:"path"`
	Selector *string   `json:"selector"`
	TermID   *string   `json:"term_id"`
	Message  string    `json:"message"`
}

// ExcludedSource is one file removed by exclude selectors.
type ExcludedSource struct {
	Path      string   `json:"path"`
	Selectors []string `json:"selectors"`
}

// Summary contains the fixed result counters.
type Summary struct {
	ScanComplete        bool `json:"scan_complete"`
	SourceFilesScanned  int  `json:"source_files_scanned"`
	SourceFilesExcluded int  `json:"source_files_excluded"`
	RetiredTermsChecked int  `json:"retired_terms_checked"`
	ProbesChecked       int  `json:"probes_checked"`
	MatchesDetected     int  `json:"matches_detected"`
	MatchesExcepted     int  `json:"matches_excepted"`
	ExceptionsTotal     int  `json:"exceptions_total"`
	ExceptionsUsed      int  `json:"exceptions_used"`
	FindingCount        int  `json:"finding_count"`
	ErrorCount          int  `json:"error_count"`
}

// MarshalJSON emits the fixed result field set with empty arrays instead of
// null and canonical ordering for all collections.
func (r Result) MarshalJSON() ([]byte, error) {
	out := r.Canonical()
	type resultJSON Result
	return json.Marshal(resultJSON(out))
}

// Canonical returns a sorted copy of r with non-nil collections and derived
// counters and status.
func (r Result) Canonical() Result {
	out := r
	if out.SchemaVersion == "" {
		out.SchemaVersion = ResultSchemaVersion
	}

	out.Findings = cloneFindings(r.Findings)
	out.Errors = cloneErrors(r.Errors)
	out.ExcludedSources = cloneExcludedSources(r.ExcludedSources)
	for index := range out.ExcludedSources {
		sort.Strings(out.ExcludedSources[index].Selectors)
	}

	sort.SliceStable(out.Findings, func(i, j int) bool {
		return compareFindings(out.Findings[i], out.Findings[j]) < 0
	})
	sort.SliceStable(out.Errors, func(i, j int) bool {
		return compareErrors(out.Errors[i], out.Errors[j]) < 0
	})
	sort.SliceStable(out.ExcludedSources, func(i, j int) bool {
		return strings.Compare(out.ExcludedSources[i].Path, out.ExcludedSources[j].Path) < 0
	})

	if len(out.Errors) > 0 || !out.Summary.ScanComplete {
		out.Status = StatusError
		out.Findings = []Finding{}
		out.ExcludedSources = []ExcludedSource{}
		out.Summary = Summary{ScanComplete: false, ErrorCount: len(out.Errors)}
		return out
	}

	out.Summary.ScanComplete = true
	out.Summary.SourceFilesExcluded = len(out.ExcludedSources)
	out.Summary.FindingCount = len(out.Findings)
	out.Summary.ErrorCount = 0
	if len(out.Findings) > 0 {
		out.Status = StatusFindings
	} else {
		out.Status = StatusClean
	}
	return out
}

// ExitCode maps a result status to the process exit code.
func ExitCode(result Result) int {
	switch result.Canonical().Status {
	case StatusClean:
		return 0
	case StatusFindings:
		return 1
	default:
		return 2
	}
}

// EncodeJSON encodes result as compact JSON with a trailing newline, or as
// two-space indented JSON when pretty is true.
func EncodeJSON(result Result, pretty bool) ([]byte, error) {
	var builder strings.Builder
	encoder := json.NewEncoder(&builder)
	if pretty {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(result); err != nil {
		return nil, fmt.Errorf("docs.consistency: encode result: %w", err)
	}
	return []byte(builder.String()), nil
}

func cloneFindings(values []Finding) []Finding {
	out := make([]Finding, len(values))
	copy(out, values)
	if out == nil {
		out = []Finding{}
	}
	for index := range out {
		if out[index].Line != nil {
			line := *out[index].Line
			out[index].Line = &line
		}
		if out[index].Column != nil {
			column := *out[index].Column
			out[index].Column = &column
		}
	}
	return out
}

func cloneErrors(values []Error) []Error {
	out := make([]Error, len(values))
	copy(out, values)
	if out == nil {
		out = []Error{}
	}
	for index := range out {
		if out[index].Path != nil {
			path := *out[index].Path
			out[index].Path = &path
		}
		if out[index].Selector != nil {
			selector := *out[index].Selector
			out[index].Selector = &selector
		}
		if out[index].TermID != nil {
			termID := *out[index].TermID
			out[index].TermID = &termID
		}
	}
	return out
}

func cloneExcludedSources(values []ExcludedSource) []ExcludedSource {
	out := make([]ExcludedSource, len(values))
	copy(out, values)
	if out == nil {
		out = []ExcludedSource{}
	}
	for index := range out {
		selectors := append([]string(nil), out[index].Selectors...)
		if selectors == nil {
			selectors = []string{}
		}
		out[index].Selectors = selectors
	}
	return out
}

func compareFindings(a, b Finding) int {
	if c := strings.Compare(a.Path, b.Path); c != 0 {
		return c
	}
	if c := compareNullableInt(a.Line, b.Line); c != 0 {
		return c
	}
	if c := compareNullableInt(a.Column, b.Column); c != 0 {
		return c
	}
	if c := strings.Compare(a.TermID, b.TermID); c != 0 {
		return c
	}
	if c := strings.Compare(string(a.Kind), string(b.Kind)); c != 0 {
		return c
	}
	return strings.Compare(a.Message, b.Message)
}

func compareErrors(a, b Error) int {
	if c := strings.Compare(string(a.Kind), string(b.Kind)); c != 0 {
		return c
	}
	if c := compareNullableString(a.Path, b.Path); c != 0 {
		return c
	}
	if c := compareNullableString(a.Selector, b.Selector); c != 0 {
		return c
	}
	if c := compareNullableString(a.TermID, b.TermID); c != 0 {
		return c
	}
	return strings.Compare(a.Message, b.Message)
}

func compareNullableInt(a, b *int) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	case *a < *b:
		return -1
	case *a > *b:
		return 1
	default:
		return 0
	}
}

func compareNullableString(a, b *string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	default:
		return strings.Compare(*a, *b)
	}
}

func errorResult(errs ...Error) Result {
	return Result{
		SchemaVersion:   ResultSchemaVersion,
		Findings:        []Finding{},
		Errors:          errs,
		ExcludedSources: []ExcludedSource{},
		Summary:         Summary{ScanComplete: false},
	}.Canonical()
}

func newError(kind ErrorKind, path, selector, termID *string, message string) Error {
	return Error{
		Kind:     kind,
		Path:     path,
		Selector: selector,
		TermID:   termID,
		Message:  message,
	}
}

func stringPtr(value string) *string {
	return &value
}

func intPtr(value int) *int {
	return &value
}
