// Package adrstatus implements the read-only adr.status check.
package adrstatus

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// ResultSchemaVersion is the stable machine-readable result schema version.
const ResultSchemaVersion = "groundwork-adr-status-result-v1"

// ConfigSchemaVersion is the accepted adr-status config schema version.
const ConfigSchemaVersion = "groundwork-adr-status-config-v1"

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
	FindingStaleADRStatusClaim           FindingKind = "stale_adr_status_claim"
	FindingSupersededADRMissingSuccessor FindingKind = "superseded_adr_missing_successor"
	FindingUnexpectedSuccessor           FindingKind = "unexpected_adr_successor"
	FindingSelfSuccessor                 FindingKind = "self_adr_successor"
	FindingDanglingSuccessor             FindingKind = "dangling_adr_successor"
	FindingIncompleteSupersededChain     FindingKind = "incomplete_superseded_chain"
	FindingSupersededChainCycle          FindingKind = "superseded_chain_cycle"
	FindingMissingRegistryEntry          FindingKind = "missing_registry_entry"
	FindingDuplicateRegistryEntry        FindingKind = "duplicate_registry_entry"
	FindingUnexpectedRegistryEntry       FindingKind = "unexpected_registry_entry"
	FindingRegistryEntryTargetMismatch   FindingKind = "registry_entry_target_mismatch"
)

// ErrorKind is the closed set of preflight error kinds.
type ErrorKind string

const (
	ErrorConfigUnreadable     ErrorKind = "config_unreadable"
	ErrorInvalidConfiguration ErrorKind = "invalid_configuration"
	ErrorRootInvalid          ErrorKind = "root_invalid"
	ErrorInputUnreadable      ErrorKind = "input_unreadable"
	ErrorADRDocumentInvalid   ErrorKind = "adr_document_invalid"
	ErrorUnknownADRStatus     ErrorKind = "unknown_adr_status"
	ErrorRegistryInvalid      ErrorKind = "registry_invalid"
)

// Result is the machine-readable output of one adr.status run.
type Result struct {
	SchemaVersion string    `json:"schema_version"`
	Status        Status    `json:"status"`
	Findings      []Finding `json:"findings"`
	Errors        []Error   `json:"errors"`
	Summary       Summary   `json:"summary"`
}

// Finding is one ADR lifecycle, registry or status-claim problem.
type Finding struct {
	Kind         FindingKind `json:"kind"`
	Path         string      `json:"path"`
	Line         *int        `json:"line"`
	ADRID        *string     `json:"adr_id"`
	RelatedADRID *string     `json:"related_adr_id"`
	Target       *string     `json:"target"`
	Message      string      `json:"message"`
}

// Error is one preflight error.
type Error struct {
	Kind    ErrorKind `json:"kind"`
	Path    *string   `json:"path"`
	Line    *int      `json:"line"`
	ADRID   *string   `json:"adr_id"`
	Message string    `json:"message"`
}

// Summary contains the fixed result counters.
type Summary struct {
	ScanComplete             bool `json:"scan_complete"`
	ADRsChecked              int  `json:"adrs_checked"`
	SupersededADRsChecked    int  `json:"superseded_adrs_checked"`
	SupersessionLinksChecked int  `json:"supersession_links_checked"`
	RegistriesChecked        int  `json:"registries_checked"`
	RegistryEntriesChecked   int  `json:"registry_entries_checked"`
	StatusClaimsChecked      int  `json:"status_claims_checked"`
	FindingCount             int  `json:"finding_count"`
	ErrorCount               int  `json:"error_count"`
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

	sort.SliceStable(out.Findings, func(i, j int) bool {
		return compareFindings(out.Findings[i], out.Findings[j]) < 0
	})
	sort.SliceStable(out.Errors, func(i, j int) bool {
		return compareErrors(out.Errors[i], out.Errors[j]) < 0
	})

	if len(out.Errors) > 0 || !out.Summary.ScanComplete {
		out.Status = StatusError
		out.Findings = []Finding{}
		out.Summary = Summary{ScanComplete: false, ErrorCount: len(out.Errors)}
		return out
	}

	out.Summary.ScanComplete = true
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
		return nil, fmt.Errorf("adr.status: encode result: %w", err)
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
		if out[index].ADRID != nil {
			id := *out[index].ADRID
			out[index].ADRID = &id
		}
		if out[index].RelatedADRID != nil {
			id := *out[index].RelatedADRID
			out[index].RelatedADRID = &id
		}
		if out[index].Target != nil {
			target := *out[index].Target
			out[index].Target = &target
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
		if out[index].Line != nil {
			line := *out[index].Line
			out[index].Line = &line
		}
		if out[index].ADRID != nil {
			id := *out[index].ADRID
			out[index].ADRID = &id
		}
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
	if c := strings.Compare(string(a.Kind), string(b.Kind)); c != 0 {
		return c
	}
	if c := compareNullableString(a.ADRID, b.ADRID); c != 0 {
		return c
	}
	if c := compareNullableString(a.RelatedADRID, b.RelatedADRID); c != 0 {
		return c
	}
	if c := compareNullableString(a.Target, b.Target); c != 0 {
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
	if c := compareNullableInt(a.Line, b.Line); c != 0 {
		return c
	}
	if c := compareNullableString(a.ADRID, b.ADRID); c != 0 {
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
		SchemaVersion: ResultSchemaVersion,
		Findings:      []Finding{},
		Errors:        errs,
		Summary:       Summary{ScanComplete: false},
	}.Canonical()
}

func newError(kind ErrorKind, path *string, line *int, adrID *string, message string) Error {
	return Error{
		Kind:    kind,
		Path:    path,
		Line:    line,
		ADRID:   adrID,
		Message: message,
	}
}

func newFinding(kind FindingKind, path string, line *int, adrID, relatedADRID, target *string, message string) Finding {
	return Finding{
		Kind:         kind,
		Path:         path,
		Line:         line,
		ADRID:        adrID,
		RelatedADRID: relatedADRID,
		Target:       target,
		Message:      message,
	}
}

func stringPtr(value string) *string {
	return &value
}

func intPtr(value int) *int {
	return &value
}
