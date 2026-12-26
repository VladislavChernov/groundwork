package adrstatus

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Options describes one adr.status run.
//
// ConfigPath is required by the caller; the CLI supplies the default
// ".groundwork/adr-status.json". RootPath is an optional request root that
// takes precedence over the configured root. OutputPath is optional and is
// only checked against the config, declared inputs and normalized registry
// link targets so an output write can never overwrite one of them; writing
// itself is done by the CLI.
type Options struct {
	ConfigPath string
	RootPath   string
	WorkingDir string
	OutputPath string
}

// ErrOutputOverwritesInput reports that --output aliases the config, a
// declared input file or a normalized local registry link target.
var ErrOutputOverwritesInput = errors.New("output path must not overwrite an input file")

const (
	msgConfigUnreadable     = "config file is missing or unreadable"
	msgConfigPathRequired   = "config path is required"
	msgInvalidConfiguration = "invalid config: "
	msgRootInvalid          = "effective root is missing, not a directory, or inaccessible"
	msgInputUnreadable      = "input file is missing, not a regular file, or unreadable"
)

type parsedADR struct {
	ID            string
	Path          string
	Class         ADRClass
	RawStatus     string
	Successors    []string
	SuccessorLine int
}

type registryEntry struct {
	Line   int
	ADRID  string
	Target string
}

// Run executes the adr.status pipeline and returns the stable result.
//
// Expected config, root, input, ADR and registry problems become result
// errors; a Go error is returned only for an internal invariant or for an
// --output path that aliases the config, a declared input or a normalized
// local registry link target.
func Run(options Options) (Result, error) {
	if strings.TrimSpace(options.ConfigPath) == "" {
		return errorResult(newError(ErrorInvalidConfiguration, nil, nil, nil, msgConfigPathRequired)), nil
	}

	workingDir := options.WorkingDir
	if strings.TrimSpace(workingDir) == "" {
		current, err := os.Getwd()
		if err != nil {
			return Result{}, fmt.Errorf("adr.status: resolve working directory: %w", err)
		}
		workingDir = current
	}
	workingDir, err := filepath.Abs(workingDir)
	if err != nil {
		return Result{}, fmt.Errorf("adr.status: resolve working directory: %w", err)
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
		return errorResult(newError(ErrorInvalidConfiguration, nil, nil, nil, msgInvalidConfiguration+configErr.Error())), nil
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
		return errorResult(newError(ErrorRootInvalid, nil, nil, nil, msgRootInvalid)), nil
	}

	inputs, inputErrors := readDeclaredInputs(rootDir, declared)
	if len(inputErrors) > 0 {
		return errorResult(inputErrors...), nil
	}

	adrs := make([]parsedADR, len(config.ADRs))
	var adrErrors []Error
	for index, document := range config.ADRs {
		parsed, parseErrors := parsedADRFromDocument(document, inputs[document.Path], config)
		adrs[index] = parsed
		adrErrors = append(adrErrors, parseErrors...)
	}
	if len(adrErrors) > 0 {
		return errorResult(adrErrors...), nil
	}

	parsedRegistries := make([][]registryEntry, len(config.Registries))
	var registryErrors []Error
	for index, registry := range config.Registries {
		entries, parseErrors := parseRegistryDocument(registry, inputs[registry.Path])
		parsedRegistries[index] = entries
		registryErrors = append(registryErrors, parseErrors...)
	}
	adrIndexByID := make(map[string]int, len(adrs))
	for index, adr := range adrs {
		adrIndexByID[adr.ID] = index
	}

	if outputOverwritesRegistryTarget(outputAbs, rootDir, config.Registries, parsedRegistries, adrIndexByID) {
		return Result{}, ErrOutputOverwritesInput
	}
	if len(registryErrors) > 0 {
		return errorResult(registryErrors...), nil
	}

	findings := []Finding{}

	for _, claim := range config.StatusClaims {
		adr := adrs[adrIndexByID[claim.ADRID]]
		rendered := strings.Replace(claim.Template, "{status}", adr.RawStatus, 1)
		if claimSatisfied(inputs[claim.Path], rendered) {
			continue
		}
		findings = append(findings, newFinding(
			FindingStaleADRStatusClaim,
			claim.Path,
			nil,
			stringPtr(claim.ADRID),
			nil,
			nil,
			fmt.Sprintf("status claim for %s is missing or stale in %s", claim.ADRID, claim.Path),
		))
	}

	supersededCount := 0
	supersessionLinksChecked := 0
	adjacency := map[string][]string{}
	for _, adr := range adrs {
		if adr.Class == ClassSuperseded {
			supersededCount++
		}
		supersessionLinksChecked += len(adr.Successors)
		if adr.Class == ClassSuperseded && len(adr.Successors) == 0 {
			findings = append(findings, newFinding(
				FindingSupersededADRMissingSuccessor,
				adr.Path,
				nil,
				stringPtr(adr.ID),
				nil,
				nil,
				fmt.Sprintf("superseded ADR %s does not name a successor", adr.ID),
			))
		}
		for _, successor := range adr.Successors {
			if adr.Class != ClassSuperseded {
				findings = append(findings, newFinding(
					FindingUnexpectedSuccessor,
					adr.Path,
					intPtr(adr.SuccessorLine),
					stringPtr(adr.ID),
					stringPtr(successor),
					nil,
					fmt.Sprintf("ADR %s is %s and must not name successor %q", adr.ID, adr.Class, successor),
				))
			}
			if successor == adr.ID {
				findings = append(findings, newFinding(
					FindingSelfSuccessor,
					adr.Path,
					intPtr(adr.SuccessorLine),
					stringPtr(adr.ID),
					stringPtr(successor),
					nil,
					fmt.Sprintf("successor %q of %s is the ADR itself", successor, adr.ID),
				))
				continue
			}
			targetIndex, declaredSuccessor := adrIndexByID[successor]
			if !declaredSuccessor {
				findings = append(findings, newFinding(
					FindingDanglingSuccessor,
					adr.Path,
					intPtr(adr.SuccessorLine),
					stringPtr(adr.ID),
					stringPtr(successor),
					nil,
					fmt.Sprintf("successor %q of %s is not declared", successor, adr.ID),
				))
				continue
			}
			if adr.Class == ClassSuperseded {
				adjacency[adr.ID] = append(adjacency[adr.ID], successor)
			}
			if adrs[targetIndex].Class == ClassDraft {
				findings = append(findings, newFinding(
					FindingIncompleteSupersededChain,
					adr.Path,
					intPtr(adr.SuccessorLine),
					stringPtr(adr.ID),
					stringPtr(successor),
					nil,
					fmt.Sprintf("successor %q of %s is still draft", successor, adr.ID),
				))
			}
		}
	}
	for _, adr := range adrs {
		if !nodeOnCycle(adr.ID, adjacency) {
			continue
		}
		findings = append(findings, newFinding(
			FindingSupersededChainCycle,
			adr.Path,
			intPtr(adr.SuccessorLine),
			stringPtr(adr.ID),
			nil,
			nil,
			fmt.Sprintf("supersession chain cycle includes %s", adr.ID),
		))
	}

	registryEntriesChecked := 0
	for index, registry := range config.Registries {
		entries := parsedRegistries[index]
		registryEntriesChecked += len(entries)
		seen := map[string]bool{}
		for _, entry := range entries {
			targetIndex, declaredEntry := adrIndexByID[entry.ADRID]
			if !declaredEntry {
				findings = append(findings, newFinding(
					FindingUnexpectedRegistryEntry,
					registry.Path,
					intPtr(entry.Line),
					stringPtr(entry.ADRID),
					nil,
					nil,
					fmt.Sprintf("registry entry %s in %s is not declared", entry.ADRID, registry.Path),
				))
				continue
			}
			adr := adrs[targetIndex]
			if seen[entry.ADRID] {
				findings = append(findings, newFinding(
					FindingDuplicateRegistryEntry,
					registry.Path,
					intPtr(entry.Line),
					stringPtr(entry.ADRID),
					nil,
					nil,
					fmt.Sprintf("registry %s has duplicate entry for %s", registry.Path, adr.ID),
				))
			} else {
				seen[entry.ADRID] = true
			}
			normalized, ok := normalizeRegistryTarget(registry.Path, entry.Target)
			switch {
			case !ok:
				findings = append(findings, newFinding(
					FindingRegistryEntryTargetMismatch,
					registry.Path,
					intPtr(entry.Line),
					stringPtr(adr.ID),
					nil,
					nil,
					fmt.Sprintf("registry entry for %s in %s has an invalid target", adr.ID, registry.Path),
				))
			case normalized != adr.Path:
				findings = append(findings, newFinding(
					FindingRegistryEntryTargetMismatch,
					registry.Path,
					intPtr(entry.Line),
					stringPtr(adr.ID),
					nil,
					stringPtr(normalized),
					fmt.Sprintf("registry entry for %s targets %q, want %q", adr.ID, normalized, adr.Path),
				))
			}
		}
		for _, adr := range adrs {
			if seen[adr.ID] {
				continue
			}
			findings = append(findings, newFinding(
				FindingMissingRegistryEntry,
				registry.Path,
				nil,
				stringPtr(adr.ID),
				nil,
				nil,
				fmt.Sprintf("registry %s is missing entry for %s", registry.Path, adr.ID),
			))
		}
	}

	result := Result{
		SchemaVersion: ResultSchemaVersion,
		Findings:      findings,
		Errors:        []Error{},
		Summary: Summary{
			ScanComplete:             true,
			ADRsChecked:              len(config.ADRs),
			SupersededADRsChecked:    supersededCount,
			SupersessionLinksChecked: supersessionLinksChecked,
			RegistriesChecked:        len(config.Registries),
			RegistryEntriesChecked:   registryEntriesChecked,
			StatusClaimsChecked:      len(config.StatusClaims),
			FindingCount:             len(findings),
			ErrorCount:               0,
		},
	}
	return result.Canonical(), nil
}

func outputOverwritesRegistryTarget(outputAbs, rootDir string, registries []Registry, parsedRegistries [][]registryEntry, adrIndexByID map[string]int) bool {
	if outputAbs == "" {
		return false
	}
	for index, registry := range registries {
		for _, entry := range parsedRegistries[index] {
			if _, declaredADR := adrIndexByID[entry.ADRID]; !declaredADR {
				continue
			}
			normalized, ok := normalizeRegistryTarget(registry.Path, entry.Target)
			if !ok {
				continue
			}
			if samePath(outputAbs, resolvePath(rootDir, normalized)) {
				return true
			}
		}
	}
	return false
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
	for _, adr := range config.ADRs {
		add(adr.Path)
	}
	for _, registry := range config.Registries {
		add(registry.Path)
	}
	for _, claim := range config.StatusClaims {
		add(claim.Path)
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
			inputErrors = append(inputErrors, newError(ErrorInputUnreadable, stringPtr(relative), nil, nil, msgInputUnreadable))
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
