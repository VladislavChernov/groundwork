package docsfreshness

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Options describes one docs.freshness run.
//
// ConfigPath is required by the caller; the CLI supplies the default
// ".groundwork/docs-freshness.json". RootPath is an optional request root
// that takes precedence over the configured root. OutputPath is optional and
// is only checked against declared inputs and extracted targets so an output
// write can never overwrite one of them; writing itself is done by the CLI.
type Options struct {
	ConfigPath string
	RootPath   string
	WorkingDir string
	OutputPath string
}

// ErrOutputOverwritesInput reports that --output aliases an input file or an
// extracted navigation target.
var ErrOutputOverwritesInput = errors.New("output path must not overwrite an input file")

const (
	msgConfigUnreadable     = "config file is missing or unreadable"
	msgConfigPathRequired   = "config path is required"
	msgInvalidConfiguration = "invalid config: "
	msgRootInvalid          = "effective root is missing, not a directory, or inaccessible"
	msgInputUnreadable      = "input file is missing, not a regular file, or unreadable"
)

// Run executes the docs.freshness pipeline and returns the stable result.
//
// Expected config, root, input, source and table problems become result
// errors; a Go error is returned only for an internal invariant or for an
// --output path that aliases the config, a declared input or an extracted
// navigation target.
func Run(options Options) (Result, error) {
	if strings.TrimSpace(options.ConfigPath) == "" {
		return errorResult(newError(ErrorInvalidConfiguration, nil, nil, msgConfigPathRequired)), nil
	}

	workingDir := options.WorkingDir
	if strings.TrimSpace(workingDir) == "" {
		current, err := os.Getwd()
		if err != nil {
			return Result{}, fmt.Errorf("docs.freshness: resolve working directory: %w", err)
		}
		workingDir = current
	}
	workingDir, err := filepath.Abs(workingDir)
	if err != nil {
		return Result{}, fmt.Errorf("docs.freshness: resolve working directory: %w", err)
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
		return errorResult(newError(ErrorConfigUnreadable, nil, nil, msgConfigUnreadable)), nil
	}
	config, configErr := parseConfig(configData)
	if configErr != nil {
		return errorResult(newError(ErrorInvalidConfiguration, nil, nil, msgInvalidConfiguration+configErr.Error())), nil
	}

	var rootDir string
	if options.RootPath != "" {
		rootDir = resolvePath(workingDir, options.RootPath)
	} else {
		rootDir = resolvePath(filepath.Dir(configPath), config.Root)
	}

	declared := declaredInputPaths(config)
	if outputAbs != "" {
		for _, relative := range declared {
			if samePath(outputAbs, resolvePath(rootDir, relative)) {
				return Result{}, ErrOutputOverwritesInput
			}
		}
	}

	if err := validateEffectiveRoot(rootDir); err != nil {
		return errorResult(newError(ErrorRootInvalid, nil, nil, msgRootInvalid)), nil
	}

	inputs, inputErrors := readDeclaredInputs(rootDir, declared)
	if len(inputErrors) > 0 {
		return errorResult(inputErrors...), nil
	}

	sourceValues := make(map[string]string, len(config.Sources))
	var sourceErrors []Error
	for _, source := range config.Sources {
		value, valueErr := computeSourceValue(source, inputs[source.Path])
		if valueErr != nil {
			sourceErrors = append(sourceErrors, newError(
				ErrorSourceValueUnavailable,
				stringPtr(source.Path),
				stringPtr(source.ID),
				valueErr.Error(),
			))
			continue
		}
		sourceValues[source.ID] = value
	}
	if len(sourceErrors) > 0 {
		return errorResult(sourceErrors...), nil
	}

	parsedTables := make([][]navigationRow, len(config.NavigationTables))
	var tableErrors []Error
	for index, table := range config.NavigationTables {
		rows, tableErr := parseNavigationTable(inputs[table.Path], table.Section, table.Column)
		if tableErr != nil {
			tableErrors = append(tableErrors, newError(
				ErrorNavigationTableInvalid,
				stringPtr(table.Path),
				nil,
				tableErr.Error(),
			))
			continue
		}
		parsedTables[index] = rows
	}
	if len(tableErrors) > 0 {
		return errorResult(tableErrors...), nil
	}

	findings := []Finding{}
	for _, claim := range config.HeaderClaims {
		rendered := strings.Replace(claim.Template, "{value}", sourceValues[claim.Source], 1)
		if headerClaimMatches(inputs[claim.Path], rendered) {
			continue
		}
		findings = append(findings, Finding{
			Kind:    FindingStaleHeaderClaim,
			Path:    claim.Path,
			Source:  stringPtr(claim.Source),
			Message: fmt.Sprintf("header claim for source %q is missing or stale in %s", claim.Source, claim.Path),
		})
	}

	navigationTargetsChecked := 0
	normalizedTargets := []string{}
	for index, table := range config.NavigationTables {
		for _, row := range parsedTables[index] {
			navigationTargetsChecked++
			cell := row.cells[table.Column-1]
			target, ok := extractNavigationTarget(cell)
			if !ok {
				findings = append(findings, Finding{
					Kind:    FindingInvalidNavigationTarget,
					Path:    table.Path,
					Line:    intPtr(row.line),
					Column:  intPtr(table.Column),
					Message: fmt.Sprintf("navigation target in %s:%d column %d is not a valid local path", table.Path, row.line, table.Column),
				})
				continue
			}
			normalizedTargets = append(normalizedTargets, target)
			if targetExists(rootDir, target) {
				continue
			}
			findings = append(findings, Finding{
				Kind:    FindingMissingNavigationTarget,
				Path:    table.Path,
				Line:    intPtr(row.line),
				Column:  intPtr(table.Column),
				Target:  stringPtr(target),
				Message: fmt.Sprintf("navigation target %q does not exist", target),
			})
		}
	}

	if outputAbs != "" {
		for _, target := range normalizedTargets {
			if samePath(outputAbs, resolvePath(rootDir, target)) {
				return Result{}, ErrOutputOverwritesInput
			}
		}
	}

	result := Result{
		SchemaVersion: ResultSchemaVersion,
		Findings:      findings,
		Errors:        []Error{},
		Summary: Summary{
			ScanComplete:             true,
			SourcesChecked:           len(config.Sources),
			HeaderClaimsChecked:      len(config.HeaderClaims),
			NavigationTablesChecked:  len(config.NavigationTables),
			NavigationTargetsChecked: navigationTargetsChecked,
			FindingCount:             len(findings),
			ErrorCount:               0,
		},
	}
	return result.Canonical(), nil
}

func declaredInputPaths(config Config) []string {
	seen := map[string]struct{}{}
	paths := []string{}
	add := func(path string) {
		if _, ok := seen[path]; ok {
			return
		}
		seen[path] = struct{}{}
		paths = append(paths, path)
	}
	for _, source := range config.Sources {
		add(source.Path)
	}
	for _, claim := range config.HeaderClaims {
		add(claim.Path)
	}
	for _, table := range config.NavigationTables {
		add(table.Path)
	}
	sort.Strings(paths)
	return paths
}

func readDeclaredInputs(rootDir string, declared []string) (map[string][]byte, []Error) {
	values := make(map[string][]byte, len(declared))
	var inputErrors []Error
	for _, relative := range declared {
		data, err := readRegularFile(rootDir, relative)
		if err != nil {
			inputErrors = append(inputErrors, newError(ErrorInputUnreadable, stringPtr(relative), nil, msgInputUnreadable))
			continue
		}
		values[relative] = data
	}
	return values, inputErrors
}

func readRegularFile(rootDir, relative string) ([]byte, error) {
	segments := strings.Split(relative, "/")
	current := rootDir
	for index, segment := range segments {
		current = filepath.Join(current, segment)
		info, err := os.Lstat(current)
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, errors.New("path component is a symbolic link")
		}
		if index == len(segments)-1 {
			if !info.Mode().IsRegular() {
				return nil, errors.New("path is not a regular file")
			}
			return os.ReadFile(current)
		}
		if !info.IsDir() {
			return nil, errors.New("path component is not a directory")
		}
	}
	return nil, errors.New("empty relative path")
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
