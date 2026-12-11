// Package docslinks provides read-only access to the synthetic docs.links
// fixture tree in internal/testdata/docslinks.
//
// It deliberately models no profile-loader, scope or scanner API. The helpers
// only read fixture files and decode the frozen contract surface, so future
// implementation packages can reuse them without inheriting a proposed API
// shape.
package docslinks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

// ManifestFile is the fixture case index, relative to Root.
const ManifestFile = "manifest.json"

// Root returns the absolute fixture root. It is derived from this source file,
// so callers do not depend on the test process working directory.
func Root() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("docslinks fixture: cannot resolve package source path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "testdata", "docslinks"))
}

// Path resolves a slash-separated fixture-relative path.
func Path(rel string) string {
	return filepath.Join(Root(), filepath.FromSlash(rel))
}

// ReadFile reads a fixture file identified by a slash-separated relative path.
func ReadFile(rel string) ([]byte, error) {
	data, err := os.ReadFile(Path(rel))
	if err != nil {
		return nil, fmt.Errorf("docslinks fixture: read %s: %w", rel, err)
	}
	return data, nil
}

// LoadJSON decodes a fixture JSON file into target.
func LoadJSON(rel string, target any) error {
	data, err := ReadFile(rel)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("docslinks fixture: decode %s: %w", rel, err)
	}
	return nil
}

// LoadManifest reads the case index.
func LoadManifest() (Manifest, error) {
	var manifest Manifest
	err := LoadJSON(ManifestFile, &manifest)
	return manifest, err
}

// LoadResult reads an expected result document into the frozen result contract.
func LoadResult(rel string) (contract.Result, error) {
	var result contract.Result
	err := LoadJSON(rel, &result)
	return result, err
}

// LoadProfileSurface reads only the contract-modeled profile surface: metadata,
// status, approval bindings, root, source scope and family identifiers/modes.
//
// Syntax, target-catalog and resolution serialization is intentionally not
// modeled by contract.Profile. Use LoadProfileDocument for those fields.
func LoadProfileSurface(rel string) (contract.Profile, error) {
	var profile contract.Profile
	err := LoadJSON(rel, &profile)
	return profile, err
}

// LoadProfileDocument reads a profile as a generic document. It preserves
// fixture-local syntax/catalog/resolution fields that the frozen contract does
// not model.
func LoadProfileDocument(rel string) (map[string]any, error) {
	var document map[string]any
	err := LoadJSON(rel, &document)
	return document, err
}

// LoadReferences reads a fixture reference-expectation document.
func LoadReferences(rel string) (ReferenceManifest, error) {
	var references ReferenceManifest
	err := LoadJSON(rel, &references)
	return references, err
}

// Manifest indexes fixture cases by stable case name.
type Manifest struct {
	SchemaVersion string                  `json:"schema_version"`
	Cases         map[string]ManifestCase `json:"cases"`
}

// ManifestCase names one profile and its expected result.
type ManifestCase struct {
	Profile       string `json:"profile"`
	Result        string `json:"result"`
	References    string `json:"references,omitempty"`
	ExpectedExit  int    `json:"expected_exit"`
	ExpectedError string `json:"expected_error,omitempty"`
	Description   string `json:"description"`
}

// ReferenceManifest lists the fixture's intended per-reference outcomes.
//
// It is fixture data for a future scanner test, not a claim that a scanner
// exists or that its API is frozen.
type ReferenceManifest struct {
	SchemaVersion string                 `json:"schema_version"`
	References    []ReferenceExpectation `json:"references"`
	Excluded      []ExcludedExpectation  `json:"excluded"`
}

// ReferenceExpectation describes one detected reference in a fixture source.
type ReferenceExpectation struct {
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Family   string `json:"family"`
	Raw      string `json:"raw"`
	Status   string `json:"status"`
	Reason   string `json:"reason,omitempty"`
	TargetID string `json:"target_id,omitempty"`
}

// ExcludedExpectation describes one source excluded from the fixture scope.
type ExcludedExpectation struct {
	Path      string   `json:"path"`
	Selectors []string `json:"selectors"`
}
