package docslinks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/VladislavChernov/groundwork/internal/contract"
	"github.com/VladislavChernov/groundwork/internal/links"
	"github.com/VladislavChernov/groundwork/internal/scope"
)

// referenceExtractor extracts the configured reference value from a detected
// raw reference.
//
// The compiled template-v1 syntax satisfies it; compileResolver depends only on
// this narrow surface so the catalog rule can be compiled and tested without a
// detector.
type referenceExtractor interface {
	value(raw string) (string, bool)
}

// Supported v1 target catalog and resolution declarations.
const (
	recordsFormat          = "records"
	recordsIdentifierField = "id"
	recordsReferenceValue  = "syntax.pattern.captures.reference_value"
	recordsTargetValue     = "target_catalog.identifier_field"
	recordsExactMatch      = "exact"
	recordsExactlyOne      = "exactly_one"
)

// catalogDeclaration is the target_catalog payload of an enabled family.
type catalogDeclaration struct {
	Source          string `json:"source"`
	Format          string `json:"format"`
	IdentifierField string `json:"identifier_field"`
}

// resolutionDeclaration is the resolution payload of an enabled family.
type resolutionDeclaration struct {
	ReferenceValue string `json:"reference_value"`
	TargetValue    string `json:"target_value"`
	Match          string `json:"match"`
	Cardinality    string `json:"cardinality"`
}

// catalogDocument is the on-disk records catalog.
type catalogDocument struct {
	Records []json.RawMessage `json:"records"`
}

// compileResolver validates the v1 records catalog declaration, reads the
// catalog once and returns an exact-match resolver over its identifiers.
//
// The catalog file is read at compile time so a missing or malformed catalog
// stops the pipeline before any source is scanned. Every matching record
// becomes a separate target in catalog order; duplicates are preserved.
func compileResolver(rootDir string, catalogRaw, resolutionRaw json.RawMessage, syntax referenceExtractor) (links.Resolver, error) {
	var declaration catalogDeclaration
	if err := json.Unmarshal(catalogRaw, &declaration); err != nil {
		return nil, &compileError{
			Kind:    contract.ErrorKindInvalidProfile,
			Message: fmt.Sprintf("decode target_catalog: %v", err),
		}
	}

	source, err := scope.NormalizePath(declaration.Source)
	if err != nil {
		return nil, &compileError{
			Kind:    contract.ErrorKindInvalidProfile,
			Message: fmt.Sprintf("target_catalog.source %q is not a root-relative path: %v", declaration.Source, err),
		}
	}
	if declaration.Format != recordsFormat {
		return nil, &compileError{
			Kind:    contract.ErrorKindInvalidProfile,
			Message: fmt.Sprintf("target_catalog.format must be %q, got %q", recordsFormat, declaration.Format),
		}
	}
	if declaration.IdentifierField != recordsIdentifierField {
		return nil, &compileError{
			Kind:    contract.ErrorKindInvalidProfile,
			Message: fmt.Sprintf("target_catalog.identifier_field must be %q, got %q", recordsIdentifierField, declaration.IdentifierField),
		}
	}
	if err := validateResolution(resolutionRaw); err != nil {
		return nil, err
	}

	ids, err := loadRecordIDs(rootDir, source)
	if err != nil {
		return nil, err
	}

	return links.ResolverFunc(func(candidate links.Candidate) (links.Resolution, error) {
		value, ok := syntax.value(candidate.Raw)
		if !ok {
			return links.Resolution{}, fmt.Errorf("cannot extract reference value from %q", candidate.Raw)
		}

		var targets []links.Target
		for i, id := range ids {
			if id == value {
				targets = append(targets, links.Target{
					Path: source + "#records[" + strconv.Itoa(i) + "]",
					ID:   id,
				})
			}
		}
		return links.Resolution{Targets: targets}, nil
	}), nil
}

// validateResolution accepts only the single supported v1 resolution
// declaration.
func validateResolution(raw json.RawMessage) error {
	var declaration resolutionDeclaration
	if err := json.Unmarshal(raw, &declaration); err != nil {
		return &compileError{
			Kind:    contract.ErrorKindInvalidProfile,
			Message: fmt.Sprintf("decode resolution: %v", err),
		}
	}

	supported := []struct {
		name string
		got  string
		want string
	}{
		{"reference_value", declaration.ReferenceValue, recordsReferenceValue},
		{"target_value", declaration.TargetValue, recordsTargetValue},
		{"match", declaration.Match, recordsExactMatch},
		{"cardinality", declaration.Cardinality, recordsExactlyOne},
	}
	for _, field := range supported {
		if field.got != field.want {
			message := fmt.Sprintf(
				"resolution.%s must be %q, got %q",
				field.name,
				field.want,
				field.got,
			)
			return &compileError{
				Kind:    contract.ErrorKindInvalidProfile,
				Message: message,
			}
		}
	}
	return nil
}

// loadRecordIDs reads and validates the records catalog once. Record order and
// duplicate identifiers are preserved.
func loadRecordIDs(rootDir, source string) ([]string, error) {
	path := filepath.Join(rootDir, filepath.FromSlash(source))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &compileError{
			Kind:    contract.ErrorKindMissingRegistry,
			Message: fmt.Sprintf("read target catalog %q: %v", source, err),
		}
	}

	var document catalogDocument
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, &compileError{
			Kind:    contract.ErrorKindInvalidRegistry,
			Message: fmt.Sprintf("decode target catalog %q: %v", source, err),
		}
	}
	if document.Records == nil {
		return nil, &compileError{
			Kind:    contract.ErrorKindInvalidRegistry,
			Message: fmt.Sprintf("target catalog %q must contain a records array", source),
		}
	}

	ids := make([]string, 0, len(document.Records))
	for i, raw := range document.Records {
		var record struct {
			ID *string `json:"id"`
		}
		if err := json.Unmarshal(raw, &record); err != nil {
			return nil, &compileError{
				Kind:    contract.ErrorKindInvalidRegistry,
				Message: fmt.Sprintf("target catalog %q records[%d] is not a record object: %v", source, i, err),
			}
		}
		if record.ID == nil || *record.ID == "" {
			return nil, &compileError{
				Kind:    contract.ErrorKindInvalidRegistry,
				Message: fmt.Sprintf("target catalog %q records[%d] requires a non-empty string id", source, i),
			}
		}
		ids = append(ids, *record.ID)
	}
	return ids, nil
}
