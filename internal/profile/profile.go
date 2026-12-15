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

	sourceTypesPresent bool
	sourceTypesError   error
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
	SourceScope   json.RawMessage          `json:"source_scope"`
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

	sourceScope, sourceTypesPresent, sourceTypesError, err := decodeSourceScope(doc.SourceScope)
	if err != nil {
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
			SourceScope:   sourceScope,
			Families:      declarations,
		},
		Families:           families,
		sourceTypesPresent: sourceTypesPresent,
		sourceTypesError:   sourceTypesError,
	}, nil
}

type sourceScopeDocument struct {
	IncludeSelectors []string                   `json:"include_selectors"`
	ExcludeSelectors []contract.ExcludeSelector `json:"exclude_selectors"`
	SourceTypes      json.RawMessage            `json:"source_types"`
}

func decodeSourceScope(raw json.RawMessage) (contract.SourceScope, bool, error, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return contract.SourceScope{}, false, nil, nil
	}
	var doc sourceScopeDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return contract.SourceScope{}, false, nil, fmt.Errorf("decode source_scope: %w", err)
	}
	present := doc.SourceTypes != nil
	scope := contract.SourceScope{IncludeSelectors: doc.IncludeSelectors, ExcludeSelectors: doc.ExcludeSelectors}
	if !present {
		return scope, false, nil, nil
	}
	if bytes.Equal(bytes.TrimSpace(doc.SourceTypes), []byte("null")) {
		return scope, true, fmt.Errorf("source_scope.source_types must be an array"), nil
	}
	var values []json.RawMessage
	if err := json.Unmarshal(doc.SourceTypes, &values); err != nil {
		return scope, true, fmt.Errorf("source_scope.source_types must be an array: %w", err), nil
	}
	scope.SourceTypes = make([]contract.SourceType, len(values))
	for i, value := range values {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(value, &fields); err != nil || fields == nil {
			return scope, true, fmt.Errorf("source_scope.source_types[%d] must be an object", i), nil
		}
		for key := range fields {
			if key != "selector" && key != "type" {
				return scope, true, fmt.Errorf("source_scope.source_types[%d] has unknown member %q", i, key), nil
			}
		}
		selector, selectorOK := fields["selector"]
		typeValue, typeOK := fields["type"]
		if !selectorOK || bytes.Equal(bytes.TrimSpace(selector), []byte("null")) {
			return scope, true, fmt.Errorf("source_scope.source_types[%d].selector is required", i), nil
		}
		if !typeOK || bytes.Equal(bytes.TrimSpace(typeValue), []byte("null")) {
			return scope, true, fmt.Errorf("source_scope.source_types[%d].type is required", i), nil
		}
		if err := json.Unmarshal(selector, &scope.SourceTypes[i].Selector); err != nil {
			return scope, true, fmt.Errorf("source_scope.source_types[%d].selector must be a string", i), nil
		}
		if err := json.Unmarshal(typeValue, &scope.SourceTypes[i].Type); err != nil {
			return scope, true, fmt.Errorf("source_scope.source_types[%d].type must be a string", i), nil
		}
	}
	return scope, true, nil, nil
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
