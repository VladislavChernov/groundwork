package profile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

// Profile is a decoded machine-readable docs.links profile.
//
// Contract contains the stable domain fields shared with the rest of the core.
// Families contains the full declarations, including the syntax, target catalog
// and resolution payloads that the contract package deliberately leaves opaque.
type Profile struct {
	Contract contract.Profile
	Families []Family
}

// Family is one decoded profile-defined reference family.
//
// Syntax, TargetCatalog and Resolution are arbitrary JSON values. Their
// notation and serialization belong to the profile, not to the core. They are
// canonicalized only when a scan-affecting approval fingerprint is needed.
type Family struct {
	ID            string
	Mode          contract.FamilyMode
	Syntax        json.RawMessage
	TargetCatalog json.RawMessage
	Resolution    json.RawMessage
}

// document mirrors the profile file shape. Family payloads are kept as raw JSON
// because contract.FamilyDeclaration does not model them.
type document struct {
	SchemaVersion string                   `json:"schema_version"`
	Metadata      contract.ProfileMetadata `json:"metadata"`
	Status        contract.ProfileStatus   `json:"status"`
	Approval      *contract.Approval       `json:"approval"`
	Root          contract.RootSelection   `json:"root"`
	SourceScope   contract.SourceScope     `json:"source_scope"`
	Families      []familyDocument         `json:"families"`
}

type familyDocument struct {
	ID            string              `json:"id"`
	Mode          contract.FamilyMode `json:"mode"`
	Syntax        json.RawMessage     `json:"syntax"`
	TargetCatalog json.RawMessage     `json:"target_catalog"`
	Resolution    json.RawMessage     `json:"resolution"`
}

// Parse decodes a profile from JSON without validating it.
func Parse(data []byte) (*Profile, error) {
	return decode(bytes.NewReader(data))
}

// Decode decodes a profile from a JSON stream without validating it.
func Decode(r io.Reader) (*Profile, error) {
	return decode(r)
}

func decode(r io.Reader) (*Profile, error) {
	var doc document
	decoder := json.NewDecoder(r)
	if err := decoder.Decode(&doc); err != nil {
		return nil, err
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("profile: unexpected data after the top-level object")
		}
		return nil, err
	}

	families := make([]Family, len(doc.Families))
	declarations := make([]contract.FamilyDeclaration, len(doc.Families))
	for i, item := range doc.Families {
		families[i] = Family{
			ID:            item.ID,
			Mode:          item.Mode,
			Syntax:        item.Syntax,
			TargetCatalog: item.TargetCatalog,
			Resolution:    item.Resolution,
		}
		declarations[i] = contract.FamilyDeclaration{
			ID:   item.ID,
			Mode: item.Mode,
		}
	}

	return &Profile{
		Contract: contract.Profile{
			SchemaVersion: doc.SchemaVersion,
			Metadata:      doc.Metadata,
			Status:        doc.Status,
			Approval:      doc.Approval,
			Root:          doc.Root,
			SourceScope:   doc.SourceScope,
			Families:      declarations,
		},
		Families: families,
	}, nil
}

// Load decodes and validates a profile.
//
// It returns the decoded profile even when validation finds preflight errors,
// so callers can report every problem at once. Malformed JSON is reported as a
// single invalid_profile error.
func Load(data []byte) (*Profile, []contract.Error) {
	parsed, err := Parse(data)
	if err != nil {
		return nil, []contract.Error{invalidProfileError("profile: " + err.Error())}
	}
	return parsed, parsed.Validate()
}

// Preflight decodes and validates a profile, then adds scan-level
// preconditions. At least one enabled family is required; a profile without one
// must not be presented as a successful empty check.
func Preflight(data []byte) (*Profile, []contract.Error) {
	parsed, err := Parse(data)
	if err != nil {
		return nil, []contract.Error{invalidProfileError("profile: " + err.Error())}
	}
	return parsed, parsed.Preflight()
}

// PreflightResult constructs the error result for preflight failures.
//
// It never contains findings, never claims a complete scan and always resolves
// to status error / exit code 2 because the scan did not start.
func PreflightResult(errs []contract.Error) *contract.Result {
	result := contract.NewResult()
	result.Errors = append(result.Errors, errs...)
	result.Summary.ScanComplete = false
	result.Finalize()
	return result
}

func invalidProfileError(message string) contract.Error {
	return contract.NewError(contract.ErrorKindInvalidProfile, message)
}

func invalidConfigurationError(message string) contract.Error {
	return contract.NewError(contract.ErrorKindInvalidConfiguration, message)
}
