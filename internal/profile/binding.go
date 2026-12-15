package profile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

// NormalizeSelector canonicalizes one root-relative source selector.
//
// Normalization removes redundant leading "./" segments, repeated "/" and
// trailing "/", and preserves case. Absolute paths, Windows drive paths,
// backslash separators and any ".." segment are rejected. Glob characters are
// literal data at this layer; selector matching belongs to the scanner.
func NormalizeSelector(selector string) (string, error) {
	if strings.ContainsRune(selector, '\x00') {
		return "", fmt.Errorf("selector contains a NUL byte")
	}
	if selector == "" {
		return "", fmt.Errorf("selector is empty")
	}
	if strings.Contains(selector, "\\") {
		return "", fmt.Errorf("selector must use '/' and must not contain backslashes")
	}
	if strings.HasPrefix(selector, "/") || isDriveAbsolute(selector) {
		return "", fmt.Errorf("selector must be root-relative")
	}

	parts := strings.Split(selector, "/")
	normalized := make([]string, 0, len(parts))
	for _, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			return "", fmt.Errorf("selector must not contain '..' segments")
		default:
			normalized = append(normalized, part)
		}
	}
	if len(normalized) == 0 {
		return "", fmt.Errorf("selector must identify a root-relative path")
	}
	return strings.Join(normalized, "/"), nil
}

// ScopeBinding returns the normalized approval fingerprint for the profile's
// root selection and source scope.
//
// Include selectors are sorted and deduplicated. Exclude selectors are reduced
// to their normalized selector values, sorted and deduplicated; their
// explanatory reasons do not affect the scan binding. Invalid paths produce
// invalid_configuration errors.
func (p *Profile) ScopeBinding() (contract.ScopeBinding, []contract.Error) {
	return NormalizeScopeBinding(p.Contract.Root, p.Contract.SourceScope)
}

// NormalizeScopeBinding builds the canonical scope binding for a root and
// source scope. It does not validate exclusion reasons; those are profile
// structure, not part of the scan fingerprint.
func NormalizeScopeBinding(root contract.RootSelection, scope contract.SourceScope) (contract.ScopeBinding, []contract.Error) {
	var errs []contract.Error

	normalizedRoot, rootErrs := normalizeRootSelection(root)
	errs = append(errs, rootErrs...)

	includes, includeErrs := normalizeIncludeSelectors(scope.IncludeSelectors)
	errs = append(errs, includeErrs...)

	excludes, excludeErrs := normalizeExcludeSelectors(scope.ExcludeSelectors)
	errs = append(errs, excludeErrs...)

	sourceTypes, sourceTypeErrs := normalizeSourceTypes(scope.SourceTypes)
	errs = append(errs, sourceTypeErrs...)

	return contract.ScopeBinding{
		Root:             normalizedRoot,
		IncludeSelectors: includes,
		ExcludeSelectors: excludes,
		SourceTypes:      sourceTypes,
	}, errs
}

func normalizeSourceTypes(values []contract.SourceType) ([]contract.SourceType, []contract.Error) {
	var errs []contract.Error
	result := make([]contract.SourceType, 0, len(values))
	seen := make(map[contract.SourceType]struct{}, len(values))
	for _, value := range values {
		normalized, err := NormalizeSelector(value.Selector)
		if err != nil {
			errs = append(errs, selectorError(value.Selector, err))
			continue
		}
		value.Selector = normalized
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result, errs
}

// FamilyBindings returns the scan-affecting fingerprints of every family,
// sorted by identifier. Syntax, target catalog and resolution payloads are
// canonical JSON so equivalent JSON values compare equal regardless of key
// order or whitespace.
func (p *Profile) FamilyBindings() ([]contract.FamilyBinding, []contract.Error) {
	bindings := make([]contract.FamilyBinding, 0, len(p.Families))
	var errs []contract.Error
	for _, family := range p.Families {
		binding, err := family.Binding()
		if err != nil {
			errs = append(errs, invalidProfileError(fmt.Sprintf("family %q: %v", family.ID, err)))
			continue
		}
		bindings = append(bindings, binding)
	}
	sort.SliceStable(bindings, func(i, j int) bool {
		return bindings[i].ID < bindings[j].ID
	})
	return bindings, errs
}

// Binding returns the scan-affecting fingerprint of one family.
func (f Family) Binding() (contract.FamilyBinding, error) {
	syntax, err := canonicalJSON(f.Syntax)
	if err != nil {
		return contract.FamilyBinding{}, fmt.Errorf("syntax: %w", err)
	}
	targetCatalog, err := canonicalJSON(f.TargetCatalog)
	if err != nil {
		return contract.FamilyBinding{}, fmt.Errorf("target_catalog: %w", err)
	}
	resolution, err := canonicalJSON(f.Resolution)
	if err != nil {
		return contract.FamilyBinding{}, fmt.Errorf("resolution: %w", err)
	}
	return contract.FamilyBinding{
		ID:            f.ID,
		Mode:          f.Mode,
		Syntax:        syntax,
		TargetCatalog: targetCatalog,
		Resolution:    resolution,
	}, nil
}

// canonicalJSON returns a compact, key-sorted representation of raw. Absent or
// JSON-null payloads normalize to the empty string, matching an absent
// scan-affecting declaration.
func canonicalJSON(raw json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", nil
	}

	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return "", fmt.Errorf("multiple JSON values")
		}
		return "", err
	}

	// encoding/json sorts object keys while marshaling maps, so re-encoding a
	// decoded value gives a stable structural fingerprint.
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func normalizeRootSelection(root contract.RootSelection) (contract.RootSelection, []contract.Error) {
	var errs []contract.Error
	normalized := contract.RootSelection{}

	if root.ConfiguredPath != "" {
		value, err := normalizeRootPath(root.ConfiguredPath)
		if err != nil {
			errs = append(errs, pathError("root.configured_path", root.ConfiguredPath, err))
		} else {
			normalized.ConfiguredPath = value
		}
	}

	if root.Discovery != nil {
		discovery, discoveryErrs := normalizeDiscovery(root.Discovery)
		errs = append(errs, discoveryErrs...)
		normalized.Discovery = discovery
	}

	return normalized, errs
}

func normalizeDiscovery(discovery *contract.RootDiscovery) (*contract.RootDiscovery, []contract.Error) {
	var errs []contract.Error
	normalized := &contract.RootDiscovery{Markers: []string{}}

	if strings.TrimSpace(discovery.SearchBase) == "" {
		errs = append(errs, invalidProfileError("root.discovery.search_base is required"))
	} else {
		value, err := normalizeRootPath(discovery.SearchBase)
		if err != nil {
			errs = append(errs, pathError("root.discovery.search_base", discovery.SearchBase, err))
		} else {
			normalized.SearchBase = value
		}
	}

	if len(discovery.Markers) == 0 {
		errs = append(errs, invalidProfileError("root.discovery.markers must contain at least one marker"))
	}
	seen := make(map[string]struct{}, len(discovery.Markers))
	for _, marker := range discovery.Markers {
		if strings.TrimSpace(marker) == "" {
			errs = append(errs, invalidProfileError("root.discovery.markers must not contain an empty marker"))
			continue
		}
		if strings.ContainsRune(marker, '\x00') {
			errs = append(errs, invalidProfileError("root.discovery.markers must not contain a NUL byte"))
			continue
		}
		if _, exists := seen[marker]; exists {
			continue
		}
		seen[marker] = struct{}{}
		normalized.Markers = append(normalized.Markers, marker)
	}
	sort.Strings(normalized.Markers)

	return normalized, errs
}

// normalizeRootPath normalizes a portable, relative root or search-base path.
//
// Approval bindings must not carry machine-specific absolute paths, so absolute
// paths, drive paths and backslash separators are rejected here. Parent ("..")
// segments are allowed: a configured root or search base is resolved relative to
// the configuration location, and a relative path that climbs to a sibling
// directory is still portable. The path is cleaned lexically, so redundant "./"
// and repeated "/" segments are removed. A path that reduces to the
// configuration directory normalizes to ".".
func normalizeRootPath(value string) (string, error) {
	if strings.ContainsRune(value, '\x00') {
		return "", fmt.Errorf("path contains a NUL byte")
	}
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("path is empty")
	}
	if strings.Contains(value, "\\") {
		return "", fmt.Errorf("path must use '/' and must not contain backslashes")
	}
	if strings.HasPrefix(value, "/") || isDriveAbsolute(value) {
		return "", fmt.Errorf("path must be relative for a portable approval binding")
	}

	return path.Clean(value), nil
}

func normalizeIncludeSelectors(selectors []string) ([]string, []contract.Error) {
	var errs []contract.Error
	result := make([]string, 0, len(selectors))
	seen := make(map[string]struct{}, len(selectors))
	for _, raw := range selectors {
		normalized, err := NormalizeSelector(raw)
		if err != nil {
			errs = append(errs, selectorError(raw, err))
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}
	sort.Strings(result)
	return result, errs
}

func normalizeExcludeSelectors(selectors []contract.ExcludeSelector) ([]string, []contract.Error) {
	var errs []contract.Error
	result := make([]string, 0, len(selectors))
	seen := make(map[string]struct{}, len(selectors))
	for _, exclude := range selectors {
		normalized, err := NormalizeSelector(exclude.Selector)
		if err != nil {
			errs = append(errs, selectorError(exclude.Selector, err))
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}
	sort.Strings(result)
	return result, errs
}

func selectorError(selector string, err error) contract.Error {
	result := invalidConfigurationError(fmt.Sprintf("selector %q: %v", selector, err))
	if strings.TrimSpace(selector) != "" {
		result.Selector = contract.StringPtr(selector)
	}
	return result
}

func pathError(field, value string, err error) contract.Error {
	return invalidConfigurationError(fmt.Sprintf("%s %q: %v", field, value, err))
}

func isDriveAbsolute(value string) bool {
	if len(value) < 2 || value[1] != ':' {
		return false
	}
	first := value[0]
	return (first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z')
}
