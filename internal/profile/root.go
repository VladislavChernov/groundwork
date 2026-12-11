package profile

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

// RootSource identifies which precedence level supplied the effective root.
type RootSource string

const (
	// RootSourceRequest is an explicit root supplied with the current check
	// request. It has the highest precedence.
	RootSourceRequest RootSource = "request"
	// RootSourceConfig is an explicit root configured by the profile. It is
	// used only when the request supplies no root.
	RootSourceConfig RootSource = "config"
	// RootSourceDiscovery is the single root found by configured marker
	// discovery. It is used only when neither a request nor a config root
	// exists.
	RootSourceDiscovery RootSource = "discovery"
)

// DiscoveryOutcome is the already-computed result of configured root
// discovery. Candidate paths are relative to the configured discovery search
// base and use '/'.
//
// Discovery itself is intentionally outside this package: the caller performs
// any filesystem walk and supplies the candidates here.
type DiscoveryOutcome struct {
	Candidates []string
}

// RootInput is the preflight input for choosing an effective root.
type RootInput struct {
	// RequestRoot is the explicit root from the current check request. An empty
	// value means the request supplied none.
	RequestRoot string
	// RequestBase is the context directory against which a relative
	// RequestRoot is resolved.
	RequestBase string
	// ConfigBase is the directory against which a relative configured root or
	// discovery search base is resolved. It is normally the directory
	// containing the profile file.
	ConfigBase string
	// Discovery carries the discovery outcome. It is consulted only when both
	// RequestRoot and the configured root are absent.
	Discovery *DiscoveryOutcome
	// CheckRoot verifies that the selected root is accessible and is a
	// directory. A nil function skips the accessibility check; it never causes
	// a fallback.
	CheckRoot func(path string) error
}

// RootDecision is the selected root and the precedence level that supplied it.
//
// Path is a filesystem path suitable for reading source documents. Contract
// output paths remain root-relative and are produced by the scanner.
type RootDecision struct {
	Source RootSource
	Path   string
}

// SelectRoot chooses the effective root using the contract's strict precedence:
// request root, then configured root, then discovery. A selected source is
// final; an unusable root produces an error instead of falling back.
func (p *Profile) SelectRoot(input RootInput) (RootDecision, []contract.Error) {
	return SelectRoot(input, p.Contract.Root)
}

// SelectRoot chooses the effective root from explicit inputs. It does not walk
// the filesystem; discovery candidates are supplied through input.Discovery and
// root usability through input.CheckRoot.
func SelectRoot(input RootInput, configured contract.RootSelection) (RootDecision, []contract.Error) {
	if input.RequestRoot != "" {
		path, err := resolveRootPath(input.RequestRoot, input.RequestBase)
		if err != nil {
			return RootDecision{}, []contract.Error{rootInvalidError("request root: " + err.Error())}
		}
		if err := checkRoot(input.CheckRoot, path); err != nil {
			return RootDecision{}, []contract.Error{rootInvalidError("request root is not an accessible directory")}
		}
		return RootDecision{Source: RootSourceRequest, Path: path}, nil
	}

	if configured.ConfiguredPath != "" {
		path, err := resolveRootPath(configured.ConfiguredPath, input.ConfigBase)
		if err != nil {
			return RootDecision{}, []contract.Error{rootInvalidError("configured root: " + err.Error())}
		}
		if err := checkRoot(input.CheckRoot, path); err != nil {
			return RootDecision{}, []contract.Error{rootInvalidError("configured root is not an accessible directory")}
		}
		return RootDecision{Source: RootSourceConfig, Path: path}, nil
	}

	if configured.Discovery != nil {
		return selectDiscoveredRoot(input, configured.Discovery)
	}

	return RootDecision{}, []contract.Error{contract.NewError(
		contract.ErrorKindRootMissing,
		"no request root, configured root or discovery configuration is available",
	)}
}

func selectDiscoveredRoot(input RootInput, discovery *contract.RootDiscovery) (RootDecision, []contract.Error) {
	if strings.TrimSpace(discovery.SearchBase) == "" {
		return RootDecision{}, []contract.Error{invalidConfigurationError(
			"root.discovery.search_base is required",
		)}
	}
	if len(discovery.Markers) == 0 {
		return RootDecision{}, []contract.Error{invalidConfigurationError(
			"root.discovery.markers must contain at least one marker",
		)}
	}
	for _, marker := range discovery.Markers {
		if strings.TrimSpace(marker) == "" {
			return RootDecision{}, []contract.Error{invalidConfigurationError(
				"root.discovery.markers must not contain an empty marker",
			)}
		}
		if strings.ContainsRune(marker, '\x00') {
			return RootDecision{}, []contract.Error{invalidConfigurationError(
				"root.discovery.markers must not contain a NUL byte",
			)}
		}
	}

	searchBase, err := resolveRootPath(discovery.SearchBase, input.ConfigBase)
	if err != nil {
		return RootDecision{}, []contract.Error{rootInvalidError("discovery search base: " + err.Error())}
	}

	if input.Discovery == nil || len(input.Discovery.Candidates) == 0 {
		return RootDecision{}, []contract.Error{contract.NewError(
			contract.ErrorKindRootMissing,
			"configured discovery found no root",
		)}
	}

	candidates, err := normalizeDiscoveryCandidates(input.Discovery.Candidates)
	if err != nil {
		return RootDecision{}, []contract.Error{invalidConfigurationError(err.Error())}
	}
	if len(candidates) > 1 {
		result := contract.NewError(
			contract.ErrorKindRootAmbiguous,
			"configured discovery found more than one root",
		)
		result.Candidates = candidates
		return RootDecision{}, []contract.Error{result}
	}

	path := filepath.Join(searchBase, filepath.FromSlash(candidates[0]))
	if err := checkRoot(input.CheckRoot, path); err != nil {
		return RootDecision{}, []contract.Error{rootInvalidError("discovered root is not an accessible directory")}
	}
	return RootDecision{Source: RootSourceDiscovery, Path: path}, nil
}

func resolveRootPath(raw, base string) (string, error) {
	if strings.ContainsRune(raw, '\x00') {
		return "", fmt.Errorf("path contains a NUL byte")
	}
	if raw == "" {
		return "", fmt.Errorf("path is empty")
	}

	path := filepath.FromSlash(raw)
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	if base == "" {
		return "", fmt.Errorf("relative path %q requires a base directory", raw)
	}
	return filepath.Clean(filepath.Join(base, path)), nil
}

func checkRoot(check func(string) error, path string) error {
	if check == nil {
		return nil
	}
	return check(path)
}

func normalizeDiscoveryCandidates(candidates []string) ([]string, error) {
	result := make([]string, 0, len(candidates))
	seen := make(map[string]struct{}, len(candidates))
	for _, candidate := range candidates {
		normalized, err := normalizeRootPath(candidate)
		if err != nil {
			return nil, fmt.Errorf("discovery candidates must be relative root paths: %v", err)
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}
	sort.Strings(result)
	return result, nil
}

func rootInvalidError(message string) contract.Error {
	return contract.NewError(contract.ErrorKindRootInvalid, message)
}
