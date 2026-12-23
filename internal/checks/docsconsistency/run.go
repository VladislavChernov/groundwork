package docsconsistency

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/contract"
	"github.com/VladislavChernov/groundwork/internal/scope"
)

// Options describes one docs.consistency run.
//
// ConfigPath is required by the caller; the CLI supplies the default
// ".groundwork/docs-consistency.json". RootPath is an optional request root
// that takes precedence over the configured root. OutputPath is optional and
// is only checked against declared inputs so an output write can never
// overwrite one of them; writing itself is done by the CLI.
type Options struct {
	ConfigPath string
	RootPath   string
	WorkingDir string
	OutputPath string
}

// ErrOutputOverwritesInput reports that --output aliases an input file.
var ErrOutputOverwritesInput = errors.New("output path must not overwrite an input file")

const (
	msgConfigUnreadable     = "config file is missing or unreadable"
	msgConfigPathRequired   = "config path is required"
	msgInvalidConfiguration = "invalid config: "
	msgRootInvalid          = "effective root is missing, not a directory, or inaccessible"
	msgInputUnreadable      = "input file is missing, not a regular file, or unreadable"
	msgDirectoryUnreadable  = "directory under root is unreadable"
)

// Run executes the docs.consistency pipeline and returns the stable result.
//
// Expected config, probe, root, scope and input problems become result
// errors; a Go error is returned only for an internal invariant, an
// unreadable effective root during traversal, or for an --output path that
// aliases an input file.
func Run(options Options) (Result, error) {
	if strings.TrimSpace(options.ConfigPath) == "" {
		return errorResult(newError(ErrorInvalidConfiguration, nil, nil, nil, msgConfigPathRequired)), nil
	}

	workingDir := options.WorkingDir
	if strings.TrimSpace(workingDir) == "" {
		current, err := os.Getwd()
		if err != nil {
			return Result{}, fmt.Errorf("docs.consistency: resolve working directory: %w", err)
		}
		workingDir = current
	}
	workingDir, err := filepath.Abs(workingDir)
	if err != nil {
		return Result{}, fmt.Errorf("docs.consistency: resolve working directory: %w", err)
	}

	configPath := resolvePath(workingDir, options.ConfigPath)
	outputAbs := ""
	if options.OutputPath != "" {
		outputAbs = resolvePath(workingDir, options.OutputPath)
		if samePath(outputAbs, configPath) {
			return Result{}, ErrOutputOverwritesInput
		}
	}

	configData, err := os.ReadFile(configPath)
	if err != nil {
		return errorResult(newError(ErrorConfigUnreadable, nil, nil, nil, msgConfigUnreadable)), nil
	}
	config, configErr := parseConfig(configData)
	if configErr != nil {
		return errorResult(newError(ErrorInvalidConfiguration, nil, configErr.selector, nil, msgInvalidConfiguration+configErr.Error())), nil
	}

	rules := make([]compiledRule, len(config.Retired))
	totalProbes := 0
	var probeErrors []Error
	for index, entry := range config.Retired {
		rules[index] = compileRule(entry)
		totalProbes += len(entry.Probes)
		matched := true
		for _, probe := range entry.Probes {
			if !rules[index].matchesAny([]byte(probe)) {
				matched = false
				break
			}
		}
		if !matched {
			probeErrors = append(probeErrors, newError(
				ErrorProbeNotMatched,
				nil,
				nil,
				stringPtr(entry.ID),
				fmt.Sprintf("probe did not match retired term %q", entry.ID),
			))
		}
	}
	if len(probeErrors) > 0 {
		return errorResult(probeErrors...), nil
	}

	var rootDir string
	if options.RootPath != "" {
		rootDir = resolvePath(workingDir, options.RootPath)
	} else {
		rootDir = resolvePath(filepath.Dir(configPath), config.Root)
	}
	if err := validateEffectiveRoot(rootDir); err != nil {
		return errorResult(newError(ErrorRootInvalid, nil, nil, nil, msgRootInvalid)), nil
	}

	candidates, unreadableDirs, walkErr := walkRegularFiles(rootDir)
	if walkErr != nil {
		return errorResult(newError(ErrorRootInvalid, nil, nil, nil, msgRootInvalid)), nil
	}
	if len(unreadableDirs) > 0 {
		dirErrors := make([]Error, 0, len(unreadableDirs))
		for _, relative := range unreadableDirs {
			dirErrors = append(dirErrors, newError(ErrorInputUnreadable, stringPtr(relative), nil, nil, msgDirectoryUnreadable))
		}
		return errorResult(dirErrors...), nil
	}

	excludeSelectors := make([]contract.ExcludeSelector, 0, len(config.SourceScope.ExcludeSelectors))
	for _, exclude := range config.SourceScope.ExcludeSelectors {
		excludeSelectors = append(excludeSelectors, contract.ExcludeSelector{
			Selector: exclude.Selector,
			Reason:   exclude.Reason,
		})
	}
	selection, contractErrors := scope.Select(scope.SelectRequest{
		IncludeSelectors: config.SourceScope.IncludeSelectors,
		ExcludeSelectors: excludeSelectors,
		Candidates:       candidates,
	})

	if outputAbs != "" {
		protected := make([]string, 0, len(selection.Files)+len(selection.Excluded))
		protected = append(protected, selection.Files...)
		for _, excluded := range selection.Excluded {
			protected = append(protected, excluded.Path)
		}
		for _, relative := range protected {
			if samePath(outputAbs, resolvePath(rootDir, relative)) {
				return Result{}, ErrOutputOverwritesInput
			}
		}
	}

	if len(contractErrors) > 0 {
		converted := make([]Error, 0, len(contractErrors))
		for _, item := range contractErrors {
			converted = append(converted, mapScopeError(item))
		}
		return errorResult(converted...), nil
	}

	inputs, inputErrors := readSelectedInputs(rootDir, selection.Files)
	if len(inputErrors) > 0 {
		return errorResult(inputErrors...), nil
	}

	exceptionIndex := make(map[exceptionKey]int, len(config.Exceptions))
	for index, exception := range config.Exceptions {
		exceptionIndex[exceptionKey{termID: exception.TermID, path: exception.Path}] = index
	}
	exceptionsUsedFlags := make([]bool, len(config.Exceptions))
	findings := []Finding{}
	matchesDetected := 0
	matchesExcepted := 0

	for _, relative := range selection.Files {
		data := inputs[relative]
		lines := newLineIndex(data)
		for entryIndex, entry := range config.Retired {
			offsets := rules[entryIndex].matchOffsets(data)
			for _, offset := range offsets {
				matchesDetected++
				if exIndex, ok := exceptionIndex[exceptionKey{termID: entry.ID, path: relative}]; ok {
					exceptionsUsedFlags[exIndex] = true
					matchesExcepted++
					continue
				}
				line, column := lines.position(offset)
				findings = append(findings, Finding{
					Kind:    FindingRetiredTermFound,
					TermID:  entry.ID,
					Path:    relative,
					Line:    intPtr(line),
					Column:  intPtr(column),
					Message: fmt.Sprintf("retired term %q found in %s", entry.Term, relative),
				})
			}
		}
	}

	exceptionsUsed := 0
	for index, exception := range config.Exceptions {
		if exceptionsUsedFlags[index] {
			exceptionsUsed++
			continue
		}
		findings = append(findings, Finding{
			Kind:    FindingUnusedException,
			TermID:  exception.TermID,
			Path:    exception.Path,
			Line:    nil,
			Column:  nil,
			Message: fmt.Sprintf("unused exception for retired term %q in %s", exception.TermID, exception.Path),
		})
	}

	result := Result{
		SchemaVersion:   ResultSchemaVersion,
		Findings:        findings,
		Errors:          []Error{},
		ExcludedSources: convertExcluded(selection.Excluded),
		Summary: Summary{
			ScanComplete:        true,
			SourceFilesScanned:  len(selection.Files),
			SourceFilesExcluded: len(selection.Excluded),
			RetiredTermsChecked: len(config.Retired),
			ProbesChecked:       totalProbes,
			MatchesDetected:     matchesDetected,
			MatchesExcepted:     matchesExcepted,
			ExceptionsTotal:     len(config.Exceptions),
			ExceptionsUsed:      exceptionsUsed,
		},
	}
	return result.Canonical(), nil
}

type exceptionKey struct {
	termID string
	path   string
}

func mapScopeError(item contract.Error) Error {
	var kind ErrorKind
	switch item.Kind {
	case contract.ErrorKindIncludeSelectorNoMatch:
		kind = ErrorIncludeSelectorNoMatch
	case contract.ErrorKindExcludeSelectorNoMatch:
		kind = ErrorExcludeSelectorNoMatch
	case contract.ErrorKindEmptyScope:
		kind = ErrorEmptyScope
	default:
		kind = ErrorInvalidConfiguration
	}
	return newError(kind, nil, copyStringPtr(item.Selector), nil, item.Message)
}

func convertExcluded(items []contract.ExcludedSource) []ExcludedSource {
	out := make([]ExcludedSource, 0, len(items))
	for _, item := range items {
		selectors := append([]string{}, item.Selectors...)
		out = append(out, ExcludedSource{Path: item.Path, Selectors: selectors})
	}
	return out
}

func newInputError(relativePath string) Error {
	return newError(ErrorInputUnreadable, stringPtr(relativePath), nil, nil, msgInputUnreadable)
}

func readSelectedInputs(rootDir string, files []string) (map[string][]byte, []Error) {
	values := make(map[string][]byte, len(files))
	var inputErrors []Error
	for _, relative := range files {
		fullPath := resolvePath(rootDir, relative)
		info, err := os.Lstat(fullPath)
		if err != nil || !info.Mode().IsRegular() {
			inputErrors = append(inputErrors, newInputError(relative))
			continue
		}
		data, err := os.ReadFile(fullPath)
		if err != nil {
			inputErrors = append(inputErrors, newInputError(relative))
			continue
		}
		values[relative] = data
	}
	return values, inputErrors
}

// walkRegularFiles enumerates regular files under rootDir without following
// symlinks. Unreadable descendant directories are returned as root-relative
// logical paths; an unreadable root is returned as an error.
func walkRegularFiles(rootDir string) ([]string, []string, error) {
	var files []string
	var unreadableDirs []string

	var walk func(dirPath, relPrefix string) error
	walk = func(dirPath, relPrefix string) error {
		entries, err := os.ReadDir(dirPath)
		if err != nil {
			if relPrefix == "" {
				return err
			}
			unreadableDirs = append(unreadableDirs, relPrefix)
			return nil
		}
		for _, entry := range entries {
			name := entry.Name()
			relative := name
			if relPrefix != "" {
				relative = relPrefix + "/" + name
			}
			info, err := entry.Info()
			if err != nil {
				continue
			}
			mode := info.Mode()
			if mode&os.ModeSymlink != 0 {
				continue
			}
			if mode.IsDir() {
				if err := walk(filepath.Join(dirPath, name), relative); err != nil {
					return err
				}
				continue
			}
			if mode.IsRegular() {
				files = append(files, relative)
			}
		}
		return nil
	}

	if err := walk(rootDir, ""); err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	sort.Strings(unreadableDirs)
	return files, unreadableDirs, nil
}

func validateEffectiveRoot(rootDir string) error {
	info, err := os.Stat(rootDir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("root is not a directory")
	}
	if _, err := os.ReadDir(rootDir); err != nil {
		return err
	}
	return nil
}

func resolvePath(base, value string) string {
	converted := filepath.FromSlash(value)
	if filepath.IsAbs(converted) {
		return filepath.Clean(converted)
	}
	return filepath.Clean(filepath.Join(base, converted))
}

func samePath(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	if a == b {
		return true
	}
	if runtime.GOOS == "windows" && strings.EqualFold(a, b) {
		return true
	}
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	if errA == nil && errB == nil {
		return os.SameFile(infoA, infoB)
	}
	return false
}

func copyStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}
