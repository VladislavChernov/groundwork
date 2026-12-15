package links

import "github.com/VladislavChernov/groundwork/internal/contract"

// Source is one root-relative source document supplied to the engine.
//
// Path is the normalized root-relative logical path. Content is the complete
// document content; line numbers in candidates are one-based.
type Source struct {
	Path          string
	Content       []byte
	SkippedRanges []ByteRange
}

// ByteRange is a half-open byte interval in Source.Content.
type ByteRange struct {
	Start int
	End   int
}

// Candidate is one reference occurrence detected in a source document.
//
// Family is assigned by the engine from the owning profile family declaration,
// so detectors do not need to know the identifier. Source.Path is likewise
// assigned from the source document; detectors fill in the one-based Line.
type Candidate struct {
	Family string
	Raw    string
	Source contract.SourceLocation
}

// Target is one catalog/registry target matched by a family resolver.
type Target struct {
	Path string
	ID   string
}

// Resolution is the outcome of applying a family resolver to one candidate.
//
// Targets identifies zero, one or several matching targets. When
// UnscannedReason is non-empty the candidate is reported as unscanned with that
// stable profile-defined reason instead of being resolved. An enabled family's
// resolver is never called for disabled or detection-only families.
type Resolution struct {
	Targets         []Target
	UnscannedReason contract.Reason
}

// Detector is the compiled profile-defined syntax of one family.
//
// Detect returns every reference occurrence in source. The detector owns the
// pattern notation and extraction rule; the engine does not interpret raw
// syntax declarations.
type Detector interface {
	Detect(Source) []Candidate
}

// DetectorFunc adapts a function to Detector.
type DetectorFunc func(Source) []Candidate

// Detect implements Detector.
func (f DetectorFunc) Detect(source Source) []Candidate {
	return f(source)
}

// Resolver is the compiled resolution rule of one enabled family.
//
// Resolve receives a candidate whose Family and Source fields are already set
// by the engine. It must not perform syntax detection; it only maps Raw to the
// family's configured catalog/registry targets.
type Resolver interface {
	Resolve(Candidate) (Resolution, error)
}

// ResolverFunc adapts a function to Resolver.
type ResolverFunc func(Candidate) (Resolution, error)

// Resolve implements Resolver.
func (f ResolverFunc) Resolve(candidate Candidate) (Resolution, error) {
	return f(candidate)
}

// Family is one profile-defined reference family.
//
// ID is the exact identifier emitted as reference.family; the set of accepted
// identifiers is open and entirely profile-defined. Detector is the compiled
// syntax and is required for every mode. Resolver is required only for an
// enabled family. Disabled and detection-only families may omit it.
type Family struct {
	ID       string
	Mode     contract.FamilyMode
	Detector Detector
	Resolver Resolver
}
