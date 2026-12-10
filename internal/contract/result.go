package contract

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// ResultSchemaVersion is the version of the stable machine-readable result
// contract.
const ResultSchemaVersion = "1"

// Result is the machine-readable output of one docs.links run.
//
// Every field is always present in JSON. Empty collections encode as [] rather
// than null, and absent optional values encode as explicit null. MarshalJSON
// sorts the collections into their canonical order so equivalent results
// produce equivalent JSON.
type Result struct {
	SchemaVersion   string           `json:"schema_version"`
	Status          Status           `json:"status"`
	Families        []string         `json:"families"`
	Findings        []Finding        `json:"findings"`
	Errors          []Error          `json:"errors"`
	ExcludedSources []ExcludedSource `json:"excluded_sources"`
	Summary         Summary          `json:"summary"`
}

// MarshalJSON emits the fixed result field set with empty arrays instead of
// null and canonical array ordering.
func (r Result) MarshalJSON() ([]byte, error) {
	out := r.clone()
	out.Sort()

	if out.Families == nil {
		out.Families = []string{}
	}
	if out.Findings == nil {
		out.Findings = []Finding{}
	}
	if out.Errors == nil {
		out.Errors = []Error{}
	}
	if out.ExcludedSources == nil {
		out.ExcludedSources = []ExcludedSource{}
	}

	type resultJSON Result
	return json.Marshal(resultJSON(out))
}

// clone copies the result collections so canonical sorting does not mutate a
// caller's slice backing arrays.
func (r Result) clone() Result {
	out := r
	if r.Families != nil {
		out.Families = append([]string(nil), r.Families...)
	}
	if r.Findings != nil {
		out.Findings = append([]Finding(nil), r.Findings...)
	}
	if r.Errors != nil {
		out.Errors = make([]Error, len(r.Errors))
		for i, item := range r.Errors {
			out.Errors[i] = item
			if item.Candidates != nil {
				out.Errors[i].Candidates = append([]string(nil), item.Candidates...)
			}
		}
	}
	if r.ExcludedSources != nil {
		out.ExcludedSources = make([]ExcludedSource, len(r.ExcludedSources))
		for i, item := range r.ExcludedSources {
			out.ExcludedSources[i] = item
			if item.Selectors != nil {
				out.ExcludedSources[i].Selectors = append([]string(nil), item.Selectors...)
			}
		}
	}
	return out
}

// Finding is one unresolved, ambiguous or unscanned reference.
//
// Source, Reference and Message are required domain values. Target and Reason
// are nullable; Reason is null for unresolved and ambiguous findings and is a
// non-empty stable identifier for unscanned findings.
type Finding struct {
	Kind      FindingKind    `json:"kind"`
	Source    SourceLocation `json:"source"`
	Reference Reference      `json:"reference"`
	Target    *Target        `json:"target"`
	Status    FindingStatus  `json:"status"`
	Reason    *string        `json:"reason"`
	Message   string         `json:"message"`
}

// SourceLocation is a root-relative source path and one-based line number.
type SourceLocation struct {
	Path string `json:"path"`
	Line int    `json:"line"`
}

// Reference is the exact profile-defined family identifier and the raw
// reference text extracted from the source.
type Reference struct {
	Family string `json:"family"`
	Raw    string `json:"raw"`
}

// Target identifies a resolved catalog/registry target. It is never invented;
// when a single target cannot be established the finding's Target is null.
type Target struct {
	Path string `json:"path"`
	ID   string `json:"id"`
}

// Error is one input or configuration error.
//
// Path, Selector and Family are nullable when not applicable. Candidates is
// always encoded as an array, sorted lexicographically.
type Error struct {
	Kind       ErrorKind `json:"kind"`
	Path       *string   `json:"path"`
	Selector   *string   `json:"selector"`
	Family     *string   `json:"family"`
	Candidates []string  `json:"candidates"`
	Message    string    `json:"message"`
}

// MarshalJSON emits the fixed error field set with candidates always as an
// array in canonical order.
func (e Error) MarshalJSON() ([]byte, error) {
	out := e
	out.Candidates = append([]string(nil), e.Candidates...)
	sort.Strings(out.Candidates)
	if out.Candidates == nil {
		out.Candidates = []string{}
	}

	type errorJSON Error
	return json.Marshal(errorJSON(out))
}

// ExcludedSource is a root-relative source excluded by the profile, together
// with the sorted exclude selectors that matched it.
type ExcludedSource struct {
	Path      string   `json:"path"`
	Selectors []string `json:"selectors"`
}

// MarshalJSON emits selectors as a sorted array, including when empty.
func (x ExcludedSource) MarshalJSON() ([]byte, error) {
	out := x
	out.Selectors = append([]string(nil), x.Selectors...)
	sort.Strings(out.Selectors)
	if out.Selectors == nil {
		out.Selectors = []string{}
	}

	type excludedSourceJSON ExcludedSource
	return json.Marshal(excludedSourceJSON(out))
}

// Summary is the fixed counter block of a result. All counters are present
// even when zero.
type Summary struct {
	ScanComplete         bool `json:"scan_complete"`
	SourceFilesScanned   int  `json:"source_files_scanned"`
	SourceFilesExcluded  int  `json:"source_files_excluded"`
	ReferencesDetected   int  `json:"references_detected"`
	ReferencesResolved   int  `json:"references_resolved"`
	ReferencesUnresolved int  `json:"references_unresolved"`
	ReferencesAmbiguous  int  `json:"references_ambiguous"`
	ReferencesUnscanned  int  `json:"references_unscanned"`
	FindingCount         int  `json:"finding_count"`
	ErrorCount           int  `json:"error_count"`
}

// NewResult returns an empty result with the current schema version and
// non-nil collections.
func NewResult() *Result {
	return &Result{
		SchemaVersion:   ResultSchemaVersion,
		Families:        []string{},
		Findings:        []Finding{},
		Errors:          []Error{},
		ExcludedSources: []ExcludedSource{},
	}
}

// NewUnresolvedFinding creates a finding for a reference whose enabled family
// rules found no target. Its reason is null by contract.
func NewUnresolvedFinding(source SourceLocation, reference Reference, message string) Finding {
	return Finding{
		Kind:      FindingKindUnresolvedReference,
		Source:    source,
		Reference: reference,
		Target:    nil,
		Status:    FindingStatusUnresolved,
		Reason:    nil,
		Message:   message,
	}
}

// NewAmbiguousFinding creates a finding for a reference whose enabled family
// rules matched more than one target. Its reason is null by contract and no
// first target is selected.
func NewAmbiguousFinding(source SourceLocation, reference Reference, message string) Finding {
	return Finding{
		Kind:      FindingKindAmbiguousReference,
		Source:    source,
		Reference: reference,
		Target:    nil,
		Status:    FindingStatusAmbiguous,
		Reason:    nil,
		Message:   message,
	}
}

// NewUnscannedFinding creates a finding for a detected reference that was not
// resolved because its family is disabled or unconfigured. The reason must be
// a non-empty stable identifier.
func NewUnscannedFinding(source SourceLocation, reference Reference, reason Reason, message string) Finding {
	reasonValue := string(reason)
	return Finding{
		Kind:      FindingKindUnscannedReference,
		Source:    source,
		Reference: reference,
		Target:    nil,
		Status:    FindingStatusUnscanned,
		Reason:    &reasonValue,
		Message:   message,
	}
}

// NewError returns an error value with an empty candidates array.
func NewError(kind ErrorKind, message string) Error {
	return Error{
		Kind:       kind,
		Candidates: []string{},
		Message:    message,
	}
}

// StringPtr returns a pointer to value. It is a convenience for nullable
// result fields.
func StringPtr(value string) *string {
	return &value
}

// StatusFor derives the top-level status from findings, errors and whether the
// effective source scope was fully processed.
//
// Any input/configuration error or incomplete scan maps to StatusError, so an
// incomplete run can never be presented as clean or as an ordinary findings
// result.
func StatusFor(findings []Finding, errs []Error, scanComplete bool) Status {
	switch {
	case len(errs) > 0 || !scanComplete:
		return StatusError
	case len(findings) > 0:
		return StatusFindings
	default:
		return StatusClean
	}
}

// ExitCode returns the process exit code for the result's status.
func (r Result) ExitCode() ExitCode {
	return ExitCodeForStatus(r.Status)
}

// Finalize fills derived counters and the top-level status, normalizes empty
// collections and sorts arrays into canonical order.
func (r *Result) Finalize() {
	if r.SchemaVersion == "" {
		r.SchemaVersion = ResultSchemaVersion
	}
	if r.Families == nil {
		r.Families = []string{}
	}
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	if r.Errors == nil {
		r.Errors = []Error{}
	}
	if r.ExcludedSources == nil {
		r.ExcludedSources = []ExcludedSource{}
	}

	r.Summary.FindingCount = len(r.Findings)
	r.Summary.ErrorCount = len(r.Errors)
	r.Summary.SourceFilesExcluded = len(r.ExcludedSources)
	r.Summary.ReferencesDetected = r.Summary.ReferencesResolved +
		r.Summary.ReferencesUnresolved +
		r.Summary.ReferencesAmbiguous +
		r.Summary.ReferencesUnscanned
	r.Status = StatusFor(r.Findings, r.Errors, r.Summary.ScanComplete)
	r.Sort()
}

// Sort orders arrays into the contract's deterministic order. Findings,
// selectors, family identifiers and error candidates are expected to be in
// their normalized form already.
func (r *Result) Sort() {
	sort.Strings(r.Families)

	sort.SliceStable(r.Findings, func(i, j int) bool {
		return compareFindings(r.Findings[i], r.Findings[j]) < 0
	})

	for i := range r.Errors {
		sort.Strings(r.Errors[i].Candidates)
	}
	sort.SliceStable(r.Errors, func(i, j int) bool {
		return compareErrors(r.Errors[i], r.Errors[j]) < 0
	})

	for i := range r.ExcludedSources {
		sort.Strings(r.ExcludedSources[i].Selectors)
	}
	sort.SliceStable(r.ExcludedSources, func(i, j int) bool {
		return compareExcludedSources(r.ExcludedSources[i], r.ExcludedSources[j]) < 0
	})
}

// Canonical returns a sorted copy of r. It does not reorder the receiver's
// slice backing arrays.
func (r Result) Canonical() Result {
	out := r.clone()
	out.Sort()
	return out
}

// Validate checks structural and cross-field result invariants. It does not
// require arrays to be sorted; use ValidateCanonical for that.
func (r Result) Validate() error {
	if r.SchemaVersion == "" {
		return fmt.Errorf("contract: schema_version is required")
	}
	if !r.Status.Valid() {
		return fmt.Errorf("contract: unknown result status %q", r.Status)
	}
	if r.Summary.FindingCount != len(r.Findings) {
		return fmt.Errorf("contract: summary.finding_count=%d, findings=%d", r.Summary.FindingCount, len(r.Findings))
	}
	if r.Summary.ErrorCount != len(r.Errors) {
		return fmt.Errorf("contract: summary.error_count=%d, errors=%d", r.Summary.ErrorCount, len(r.Errors))
	}
	if r.Summary.SourceFilesExcluded != len(r.ExcludedSources) {
		return fmt.Errorf("contract: summary.source_files_excluded=%d, excluded_sources=%d",
			r.Summary.SourceFilesExcluded, len(r.ExcludedSources))
	}
	if err := r.Summary.Validate(); err != nil {
		return err
	}

	switch {
	case !r.Summary.ScanComplete:
		if r.Status != StatusError {
			return fmt.Errorf("contract: incomplete result requires status %q, got %q", StatusError, r.Status)
		}
	case len(r.Errors) > 0:
		if r.Status != StatusError {
			return fmt.Errorf("contract: errors require status %q, got %q", StatusError, r.Status)
		}
	case len(r.Findings) > 0:
		if r.Status != StatusFindings {
			return fmt.Errorf("contract: findings without errors require status %q, got %q", StatusFindings, r.Status)
		}
	default:
		if r.Status != StatusClean {
			return fmt.Errorf("contract: complete result without findings or errors requires status %q, got %q", StatusClean, r.Status)
		}
	}
	if r.Status == StatusClean && r.Summary.SourceFilesScanned == 0 {
		return fmt.Errorf("contract: clean result requires at least one scanned source file")
	}
	if len(r.Findings) > 0 && r.Summary.SourceFilesScanned == 0 {
		return fmt.Errorf("contract: findings require at least one scanned source file")
	}

	seenFamilies := make(map[string]struct{}, len(r.Families))
	for i, id := range r.Families {
		if id == "" {
			return fmt.Errorf("contract: families[%d] is empty", i)
		}
		if _, exists := seenFamilies[id]; exists {
			return fmt.Errorf("contract: families contains duplicate identifier %q", id)
		}
		seenFamilies[id] = struct{}{}
	}

	kindCounts := make(map[FindingKind]int, 3)
	for i, finding := range r.Findings {
		if err := finding.Validate(); err != nil {
			return fmt.Errorf("contract: findings[%d]: %w", i, err)
		}
		kindCounts[finding.Kind]++
	}
	if kindCounts[FindingKindUnresolvedReference] != r.Summary.ReferencesUnresolved {
		return fmt.Errorf("contract: summary.references_unresolved=%d, unresolved findings=%d",
			r.Summary.ReferencesUnresolved, kindCounts[FindingKindUnresolvedReference])
	}
	if kindCounts[FindingKindAmbiguousReference] != r.Summary.ReferencesAmbiguous {
		return fmt.Errorf("contract: summary.references_ambiguous=%d, ambiguous findings=%d",
			r.Summary.ReferencesAmbiguous, kindCounts[FindingKindAmbiguousReference])
	}
	if kindCounts[FindingKindUnscannedReference] != r.Summary.ReferencesUnscanned {
		return fmt.Errorf("contract: summary.references_unscanned=%d, unscanned findings=%d",
			r.Summary.ReferencesUnscanned, kindCounts[FindingKindUnscannedReference])
	}

	for i, item := range r.Errors {
		if err := item.Validate(); err != nil {
			return fmt.Errorf("contract: errors[%d]: %w", i, err)
		}
	}
	for i, excluded := range r.ExcludedSources {
		if err := excluded.Validate(); err != nil {
			return fmt.Errorf("contract: excluded_sources[%d]: %w", i, err)
		}
	}

	return nil
}

// ValidateCanonical checks Validate plus the contract's deterministic array
// ordering.
func (r Result) ValidateCanonical() error {
	if err := r.Validate(); err != nil {
		return err
	}
	if !sort.StringsAreSorted(r.Families) {
		return fmt.Errorf("contract: families must be sorted by identifier")
	}
	for i := 1; i < len(r.Findings); i++ {
		if compareFindings(r.Findings[i-1], r.Findings[i]) > 0 {
			return fmt.Errorf("contract: findings must be sorted")
		}
	}
	for i := 1; i < len(r.Errors); i++ {
		if compareErrors(r.Errors[i-1], r.Errors[i]) > 0 {
			return fmt.Errorf("contract: errors must be sorted")
		}
	}
	for i := 1; i < len(r.ExcludedSources); i++ {
		if compareExcludedSources(r.ExcludedSources[i-1], r.ExcludedSources[i]) > 0 {
			return fmt.Errorf("contract: excluded_sources must be sorted")
		}
	}
	return nil
}

// Validate checks finding kind/status coupling, required source/reference
// values and reason/target nullability.
func (f Finding) Validate() error {
	if !f.Kind.Valid() {
		return fmt.Errorf("unknown finding kind %q", f.Kind)
	}
	expectedStatus, ok := f.Kind.ExpectedStatus()
	if !ok {
		return fmt.Errorf("finding kind %q has no status mapping", f.Kind)
	}
	if !f.Status.Valid() {
		return fmt.Errorf("unknown finding status %q", f.Status)
	}
	if f.Status != expectedStatus {
		return fmt.Errorf("kind %q requires status %q, got %q", f.Kind, expectedStatus, f.Status)
	}
	if f.Source.Path == "" {
		return fmt.Errorf("source.path is required")
	}
	if f.Source.Line < 1 {
		return fmt.Errorf("source.line must be at least 1, got %d", f.Source.Line)
	}
	if f.Reference.Family == "" {
		return fmt.Errorf("reference.family is required")
	}
	if f.Reference.Raw == "" {
		return fmt.Errorf("reference.raw is required")
	}

	switch f.Kind {
	case FindingKindUnresolvedReference, FindingKindAmbiguousReference:
		if f.Reason != nil {
			return fmt.Errorf("reason must be null for %q", f.Kind)
		}
	case FindingKindUnscannedReference:
		if f.Reason == nil || strings.TrimSpace(string(*f.Reason)) == "" {
			return fmt.Errorf("reason is required for %q", f.Kind)
		}
	}

	if f.Kind == FindingKindUnresolvedReference || f.Kind == FindingKindUnscannedReference {
		if f.Target != nil {
			return fmt.Errorf("target must be null for %q", f.Kind)
		}
	}
	if f.Target != nil {
		if f.Target.Path == "" {
			return fmt.Errorf("target.path is required when target is present")
		}
		if f.Target.ID == "" {
			return fmt.Errorf("target.id is required when target is present")
		}
	}

	return nil
}

// Validate checks the error kind, candidate ordering and fields that are
// mandatory for specific error kinds.
func (e Error) Validate() error {
	if !e.Kind.Valid() {
		return fmt.Errorf("unknown error kind %q", e.Kind)
	}
	nullable := []struct {
		name  string
		value *string
	}{
		{"path", e.Path},
		{"selector", e.Selector},
		{"family", e.Family},
	}
	for _, field := range nullable {
		if field.value != nil && strings.TrimSpace(*field.value) == "" {
			return fmt.Errorf("%s must be null or non-empty", field.name)
		}
	}
	for i, candidate := range e.Candidates {
		if candidate == "" {
			return fmt.Errorf("candidates[%d] is empty", i)
		}
	}
	if !sort.StringsAreSorted(e.Candidates) {
		return fmt.Errorf("candidates must be sorted")
	}

	switch e.Kind {
	case ErrorKindRootAmbiguous:
		if e.Path != nil {
			return fmt.Errorf("path must be null for %q", e.Kind)
		}
		if len(e.Candidates) == 0 {
			return fmt.Errorf("candidates must not be empty for %q", e.Kind)
		}
	case ErrorKindIncludeSelectorNoMatch, ErrorKindExcludeSelectorNoMatch:
		if e.Selector == nil {
			return fmt.Errorf("selector is required for %q", e.Kind)
		}
	case ErrorKindInputUnreadable:
		if e.Path == nil {
			return fmt.Errorf("path is required for %q", e.Kind)
		}
	}

	return nil
}

// Validate checks that an excluded source has a path and the selectors that
// matched it, in sorted order.
func (x ExcludedSource) Validate() error {
	if x.Path == "" {
		return fmt.Errorf("path is required")
	}
	if len(x.Selectors) == 0 {
		return fmt.Errorf("selectors must not be empty")
	}
	for i, selector := range x.Selectors {
		if selector == "" {
			return fmt.Errorf("selectors[%d] is empty", i)
		}
	}
	if !sort.StringsAreSorted(x.Selectors) {
		return fmt.Errorf("selectors must be sorted")
	}
	return nil
}

// Validate checks non-negative counters, the detected/resolved accounting sum
// and the scan_complete/error_count relationship.
func (s Summary) Validate() error {
	values := []struct {
		name  string
		value int
	}{
		{"source_files_scanned", s.SourceFilesScanned},
		{"source_files_excluded", s.SourceFilesExcluded},
		{"references_detected", s.ReferencesDetected},
		{"references_resolved", s.ReferencesResolved},
		{"references_unresolved", s.ReferencesUnresolved},
		{"references_ambiguous", s.ReferencesAmbiguous},
		{"references_unscanned", s.ReferencesUnscanned},
		{"finding_count", s.FindingCount},
		{"error_count", s.ErrorCount},
	}
	for _, value := range values {
		if value.value < 0 {
			return fmt.Errorf("contract: summary.%s must not be negative", value.name)
		}
	}

	accounted := s.ReferencesResolved +
		s.ReferencesUnresolved +
		s.ReferencesAmbiguous +
		s.ReferencesUnscanned
	if s.ReferencesDetected != accounted {
		return fmt.Errorf("contract: summary.references_detected=%d, accounted references=%d",
			s.ReferencesDetected, accounted)
	}
	if s.ScanComplete && s.ErrorCount > 0 {
		return fmt.Errorf("contract: scan_complete must be false when errors are present")
	}
	return nil
}

func compareFindings(a, b Finding) int {
	if c := strings.Compare(a.Source.Path, b.Source.Path); c != 0 {
		return c
	}
	if c := compareInt(a.Source.Line, b.Source.Line); c != 0 {
		return c
	}
	if c := strings.Compare(a.Reference.Family, b.Reference.Family); c != 0 {
		return c
	}
	if c := strings.Compare(a.Reference.Raw, b.Reference.Raw); c != 0 {
		return c
	}
	if c := strings.Compare(string(a.Kind), string(b.Kind)); c != 0 {
		return c
	}
	// Message is a final tie-breaker for otherwise identical references so the
	// output does not depend on input order.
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
	if c := compareNullableString(a.Family, b.Family); c != 0 {
		return c
	}
	if c := compareStringSlices(a.Candidates, b.Candidates); c != 0 {
		return c
	}
	return strings.Compare(a.Message, b.Message)
}

func compareExcludedSources(a, b ExcludedSource) int {
	if c := strings.Compare(a.Path, b.Path); c != 0 {
		return c
	}
	return compareStringSlices(a.Selectors, b.Selectors)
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

func compareStringSlices(a, b []string) int {
	limit := len(a)
	if len(b) < limit {
		limit = len(b)
	}
	for i := 0; i < limit; i++ {
		if c := strings.Compare(a[i], b[i]); c != 0 {
			return c
		}
	}
	return compareInt(len(a), len(b))
}

func compareInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}
