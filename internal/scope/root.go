package scope

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

// RootSource identifies which input selected the root.
type RootSource string

const (
	// RootSourceRequest means the request supplied the winning root.
	RootSourceRequest RootSource = "request"
	// RootSourceConfig means the profile supplied the winning root.
	RootSourceConfig RootSource = "config"
	// RootSourceDiscovery means configured markers selected the root.
	RootSourceDiscovery RootSource = "discovery"
)

// RootInput describes the three root inputs in priority order.
//
// RequestPath and Config.ConfiguredPath are explicit roots. RequestBase is the
// context of the current request; ConfigDir is the directory containing the
// profile file. Relative request roots resolve from RequestBase, while relative
// config roots, search bases and markers resolve from ConfigDir. An empty
// RequestPath or ConfiguredPath means that source is absent.
type RootInput struct {
	RequestPath string
	RequestBase string
	Config      contract.RootSelection
	ConfigDir   string
}

// RootResolution is the selected root.
type RootResolution struct {
	Path   string
	Source RootSource
}

// RootResolver selects a root without ever falling back from a higher-priority
// source to a lower-priority one.
type RootResolver struct {
	FS FileSystem
}

// NewRootResolver returns a resolver using fsys, or the operating-system
// filesystem when fsys is nil.
func NewRootResolver(fsys FileSystem) *RootResolver {
	if fsys == nil {
		fsys = NewOSFileSystem()
	}
	return &RootResolver{FS: fsys}
}

// Resolve applies the root priority request > config > discovery.
//
// An unavailable or invalid selected root is an error. Lower-priority inputs
// are not consulted in that case.
func (r *RootResolver) Resolve(input RootInput) (RootResolution, []contract.Error) {
	fsys := r.FS
	if fsys == nil {
		fsys = NewOSFileSystem()
	}

	if input.RequestPath != "" {
		return resolveExplicitRoot(fsys, RootSourceRequest, input.RequestPath, input.RequestBase)
	}
	if input.Config.ConfiguredPath != "" {
		return resolveExplicitRoot(fsys, RootSourceConfig, input.Config.ConfiguredPath, input.ConfigDir)
	}
	if input.Config.Discovery != nil {
		return resolveDiscoveryRoot(fsys, input.Config.Discovery, input.ConfigDir)
	}
	return RootResolution{}, []contract.Error{rootMissingError()}
}

func resolveExplicitRoot(
	fsys FileSystem,
	source RootSource,
	value string,
	base string,
) (RootResolution, []contract.Error) {
	path, err := resolveFilesystemPath(value, base)
	if err != nil {
		return RootResolution{}, []contract.Error{invalidConfigurationError(err.Error())}
	}

	info, err := fsys.Stat(path)
	if err != nil {
		return RootResolution{}, []contract.Error{rootInvalidError(
			fmt.Sprintf("%s root is not accessible", source),
		)}
	}
	if !info.IsDir() {
		return RootResolution{}, []contract.Error{rootInvalidError(
			fmt.Sprintf("%s root is not a directory", source),
		)}
	}

	return RootResolution{
		Path:   path,
		Source: source,
	}, nil
}

func resolveDiscoveryRoot(
	fsys FileSystem,
	discovery *contract.RootDiscovery,
	configDir string,
) (RootResolution, []contract.Error) {
	if discovery.SearchBase == "" {
		return RootResolution{}, []contract.Error{invalidConfigurationError(
			"discovery search base is required",
		)}
	}
	if len(discovery.Markers) == 0 {
		return RootResolution{}, []contract.Error{invalidConfigurationError(
			"discovery requires at least one marker",
		)}
	}
	for _, marker := range discovery.Markers {
		if err := validateMarker(marker); err != nil {
			return RootResolution{}, []contract.Error{invalidConfigurationError(
				fmt.Sprintf("invalid discovery marker %q: %s", marker, err),
			)}
		}
	}

	searchBase, err := resolveFilesystemPath(discovery.SearchBase, configDir)
	if err != nil {
		return RootResolution{}, []contract.Error{invalidConfigurationError(err.Error())}
	}

	info, err := fsys.Stat(searchBase)
	if err != nil {
		return RootResolution{}, []contract.Error{rootInvalidError(
			"discovery search base is not accessible",
		)}
	}
	if !info.IsDir() {
		return RootResolution{}, []contract.Error{rootInvalidError(
			"discovery search base is not a directory",
		)}
	}

	candidates, errors := discoverRoots(fsys, searchBase, discovery.Markers)
	if len(errors) > 0 {
		return RootResolution{}, errors
	}

	switch len(candidates) {
	case 0:
		return RootResolution{}, []contract.Error{rootMissingError()}
	case 1:
		absolute, err := filepath.Abs(candidates[0])
		if err != nil {
			return RootResolution{}, []contract.Error{rootInvalidError(
				"discovered root cannot be resolved to an absolute path",
			)}
		}
		return RootResolution{
			Path:   filepath.Clean(absolute),
			Source: RootSourceDiscovery,
		}, nil
	default:
		relative := make([]string, 0, len(candidates))
		for _, candidate := range candidates {
			value, err := filepath.Rel(searchBase, candidate)
			if err != nil {
				value = candidate
			}
			relative = append(relative, filepath.ToSlash(value))
		}
		sort.Strings(relative)
		return RootResolution{}, []contract.Error{{
			Kind:       contract.ErrorKindRootAmbiguous,
			Candidates: relative,
			Message:    "discovery found multiple matching roots",
		}}
	}
}

func discoverRoots(
	fsys FileSystem,
	searchBase string,
	markers []string,
) ([]string, []contract.Error) {
	var candidates []string
	var errors []contract.Error

	var walk func(directory string)
	walk = func(directory string) {
		matched, err := matchesMarkers(fsys, directory, markers)
		if err != nil {
			errors = append(errors, rootInvalidError(
				"cannot inspect a candidate directory while discovering the root",
			))
			return
		}
		if matched {
			candidates = append(candidates, directory)
		}

		entries, err := fsys.ReadDir(directory)
		if err != nil {
			errors = append(errors, rootInvalidError(
				"cannot read a directory while discovering the root",
			))
			return
		}
		sort.Slice(entries, func(left, right int) bool {
			return entries[left].Name() < entries[right].Name()
		})
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			walk(filepath.Join(directory, entry.Name()))
		}
	}

	walk(filepath.Clean(searchBase))
	return candidates, errors
}

func matchesMarkers(fsys FileSystem, directory string, markers []string) (bool, error) {
	for _, marker := range markers {
		path := filepath.Join(directory, filepath.FromSlash(marker))
		if _, err := fsys.Stat(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return false, nil
			}
			return false, err
		}
	}
	return true, nil
}

func validateMarker(marker string) error {
	if marker == "" {
		return fmt.Errorf("marker is empty")
	}
	if strings.ContainsRune(marker, '\\') {
		return fmt.Errorf("marker must use '/' as the separator")
	}
	if isAbsoluteLogicalPath(marker) {
		return fmt.Errorf("marker must be relative to the candidate directory")
	}
	for _, part := range strings.Split(marker, "/") {
		switch part {
		case "":
			return fmt.Errorf("marker contains an empty component")
		case ".", "..":
			return fmt.Errorf("marker must stay within the candidate directory")
		}
	}
	return nil
}

func resolveFilesystemPath(value, base string) (string, error) {
	var combined string
	if isRootedFilesystemPath(value) {
		combined = value
	} else {
		if base == "" {
			return "", fmt.Errorf("relative path %q requires an explicit base directory", value)
		}
		combined = filepath.Join(base, value)
	}

	absolute, err := filepath.Abs(combined)
	if err != nil {
		return "", err
	}
	return filepath.Clean(absolute), nil
}

func isRootedFilesystemPath(value string) bool {
	if value == "" {
		return false
	}
	if filepath.IsAbs(value) || filepath.VolumeName(value) != "" {
		return true
	}
	return os.IsPathSeparator(value[0])
}

func rootMissingError() contract.Error {
	return contract.Error{
		Kind:       contract.ErrorKindRootMissing,
		Candidates: []string{},
		Message:    "no root is configured and no discovery root was found",
	}
}

func rootInvalidError(message string) contract.Error {
	return contract.Error{
		Kind:       contract.ErrorKindRootInvalid,
		Candidates: []string{},
		Message:    message,
	}
}

func invalidConfigurationError(message string) contract.Error {
	return contract.Error{
		Kind:       contract.ErrorKindInvalidConfiguration,
		Candidates: []string{},
		Message:    message,
	}
}
