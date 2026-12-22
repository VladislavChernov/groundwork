// Package agentsstatic implements the read-only agents.static check.
package agentsstatic

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// ResultSchemaVersion is the stable machine-readable result schema version.
const ResultSchemaVersion = "groundwork-agents-static-result-v1"

// ConfigSchemaVersion is the accepted agents-static config schema version.
const ConfigSchemaVersion = "groundwork-agents-static-config-v1"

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
	FindingMissingBlock     FindingKind = "missing_block"
	FindingDuplicateBlock   FindingKind = "duplicate_block"
	FindingMalformedBlock   FindingKind = "malformed_block"
	FindingBlockDrift       FindingKind = "block_drift"
	FindingMissingReference FindingKind = "missing_reference"
)

// ErrorKind is the closed set of preflight error kinds.
type ErrorKind string

const (
	ErrorConfigUnreadable     ErrorKind = "config_unreadable"
	ErrorInvalidConfiguration ErrorKind = "invalid_configuration"
	ErrorRootInvalid          ErrorKind = "root_invalid"
	ErrorInputUnreadable      ErrorKind = "input_unreadable"
)

// Result is the machine-readable output of one agents.static run.
type Result struct {
	SchemaVersion string    `json:"schema_version"`
	Status        Status    `json:"status"`
	Findings      []Finding `json:"findings"`
	Errors        []Error   `json:"errors"`
	Summary       Summary   `json:"summary"`
}

// Finding is one managed-block or declared-reference finding.
type Finding struct {
	Kind    FindingKind `json:"kind"`
	Path    string      `json:"path"`
	Line    *int        `json:"line"`
	Message string      `json:"message"`
}

// Error is one preflight error.
type Error struct {
	Kind    ErrorKind `json:"kind"`
	Path    *string   `json:"path"`
	Message string    `json:"message"`
}

// Summary contains the fixed result counters.
type Summary struct {
	ScanComplete      bool `json:"scan_complete"`
	TargetsChecked    int  `json:"targets_checked"`
	BlocksChecked     int  `json:"blocks_checked"`
	ReferencesChecked int  `json:"references_checked"`
	FindingCount      int  `json:"finding_count"`
	ErrorCount        int  `json:"error_count"`
}

// MarshalJSON emits the fixed result field set with empty arrays instead of
// null and canonical ordering for findings and errors.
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
	out.Findings = append([]Finding(nil), r.Findings...)
	if out.Findings == nil {
		out.Findings = []Finding{}
	}
	out.Errors = append([]Error(nil), r.Errors...)
	if out.Errors == nil {
		out.Errors = []Error{}
	}
	// Clone nullable pointers so sorting never mutates a caller's backing
	// values.
	for i := range out.Findings {
		if out.Findings[i].Line != nil {
			line := *out.Findings[i].Line
			out.Findings[i].Line = &line
		}
	}
	for i := range out.Errors {
		if out.Errors[i].Path != nil {
			path := *out.Errors[i].Path
			out.Errors[i].Path = &path
		}
	}

	out.Summary.FindingCount = len(out.Findings)
	out.Summary.ErrorCount = len(out.Errors)
	out.Status = statusFor(out.Findings, out.Errors, out.Summary.ScanComplete)
	sort.SliceStable(out.Findings, func(i, j int) bool {
		return compareFindings(out.Findings[i], out.Findings[j]) < 0
	})
	sort.SliceStable(out.Errors, func(i, j int) bool {
		return compareErrors(out.Errors[i], out.Errors[j]) < 0
	})
	return out
}

func statusFor(findings []Finding, errs []Error, scanComplete bool) Status {
	switch {
	case len(errs) > 0 || !scanComplete:
		return StatusError
	case len(findings) > 0:
		return StatusFindings
	default:
		return StatusClean
	}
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
		return nil, fmt.Errorf("agents.static: encode result: %w", err)
	}
	return []byte(builder.String()), nil
}

func compareFindings(a, b Finding) int {
	if c := strings.Compare(a.Path, b.Path); c != 0 {
		return c
	}
	if c := compareNullableInt(a.Line, b.Line); c != 0 {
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
	result := Result{
		SchemaVersion: ResultSchemaVersion,
		Status:        StatusError,
		Findings:      []Finding{},
		Errors:        errs,
		Summary:       Summary{ScanComplete: false},
	}
	return result.Canonical()
}

func newError(kind ErrorKind, path *string, message string) Error {
	return Error{Kind: kind, Path: path, Message: message}
}

func stringPtr(value string) *string {
	return &value
}

func intPtr(value int) *int {
	return &value
}
