package docsasbuilt

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Options describes one docs.asbuilt run.
//
// ConfigPath is required by the caller; the CLI supplies the effective
// default config path. RootPath is an optional request root that takes
// precedence over the configured root. OutputPath is optional and is only
// checked against the config, declared documents and normalized target paths
// so an output write can never overwrite one of them; writing itself is done
// by the CLI.
type Options struct {
	ConfigPath string
	RootPath   string
	WorkingDir string
	OutputPath string
}

// ErrOutputOverwritesInput reports that --output aliases the config, a
// declared document or a normalized target path.
var ErrOutputOverwritesInput = errors.New("output path must not overwrite an input file")

const (
	msgConfigUnreadable     = "config file is missing or unreadable"
	msgConfigPathRequired   = "config path is required"
	msgInvalidConfiguration = "invalid config: "
	msgRootInvalid          = "effective root is missing, not a directory, or inaccessible"
	msgInputUnreadable      = "input file is missing, not a regular file, or unreadable"
	msgInvalidReference     = "as-built reference path is invalid or escapes the effective root"
)

type extractedReference struct {
	DocumentPath string
	Candidate    candidate
	Normalized   string
	TargetValid  bool
}

type targetState int

const (
	targetReadable targetState = iota
	targetMissing
	targetUnreadable
)

type targetInfo struct {
	state     targetState
	lineCount int
}

// Run executes the docs.asbuilt pipeline and returns the stable result.
//
// Expected config, root, input and target problems become result findings or
// errors; a Go error is returned only for an internal invariant or for an
// --output path that aliases the config, a declared document or a normalized
// target path.
func Run(options Options) (Result, error) {
	if strings.TrimSpace(options.ConfigPath) == "" {
		return errorResult(newError(ErrorInvalidConfiguration, nil, msgConfigPathRequired)), nil
	}

	workingDir := options.WorkingDir
	if strings.TrimSpace(workingDir) == "" {
		current, err := os.Getwd()
		if err != nil {
			return Result{}, fmt.Errorf("docs.asbuilt: resolve working directory: %w", err)
		}
		workingDir = current
	}
	workingDir, err := filepath.Abs(workingDir)
	if err != nil {
		return Result{}, fmt.Errorf("docs.asbuilt: resolve working directory: %w", err)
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
		return errorResult(newError(ErrorConfigUnreadable, nil, msgConfigUnreadable)), nil
	}
	config, configErr := parseConfig(configData)
	if configErr != nil {
		return errorResult(newError(ErrorInvalidConfiguration, nil, msgInvalidConfiguration+configErr.Error())), nil
	}

	var rootDir string
	if options.RootPath != "" {
		rootDir = resolvePath(workingDir, options.RootPath)
	} else {
		rootDir = resolvePath(filepath.Dir(configPath), config.Root)
	}

	if outputAbs != "" {
		for _, document := range config.Documents {
			if samePath(outputAbs, resolvePath(rootDir, document)) {
				return Result{}, ErrOutputOverwritesInput
			}
		}
	}

	if err := validateEffectiveRoot(rootDir); err != nil {
		return errorResult(newError(ErrorRootInvalid, nil, msgRootInvalid)), nil
	}

	inputs, inputErrors := readDeclaredInputs(rootDir, config.Documents)
	if len(inputErrors) > 0 {
		return errorResult(inputErrors...), nil
	}

	references := []extractedReference{}
	referencesChecked := 0
	for _, document := range config.Documents {
		candidates := extractCandidates(inputs[document], config.SourceSuffixes)
		referencesChecked += len(candidates)
		for _, ref := range candidates {
			normalized, ok := normalizeTarget(ref.Path)
			references = append(references, extractedReference{
				DocumentPath: document,
				Candidate:    ref,
				Normalized:   normalized,
				TargetValid:  ok,
			})
		}
	}

	if outputAbs != "" {
		for _, ref := range references {
			if !ref.TargetValid {
				continue
			}
			if samePath(outputAbs, resolvePath(rootDir, ref.Normalized)) {
				return Result{}, ErrOutputOverwritesInput
			}
		}
	}

	findings := []Finding{}
	cache := map[string]targetInfo{}
	for _, ref := range references {
		ref := ref
		if !ref.TargetValid {
			findings = append(findings, newFinding(
				FindingInvalidReference,
				ref.DocumentPath,
				ref.Candidate.Line,
				ref.Candidate.Column,
				nil,
				ref.Candidate.RangeRaw,
				msgInvalidReference,
			))
			continue
		}
		info, ok := cache[ref.Normalized]
		if !ok {
			info = inspectTarget(rootDir, ref.Normalized)
			cache[ref.Normalized] = info
		}
		switch info.state {
		case targetMissing:
			findings = append(findings, newFinding(
				FindingMissingTarget,
				ref.DocumentPath,
				ref.Candidate.Line,
				ref.Candidate.Column,
				stringPtr(ref.Normalized),
				ref.Candidate.RangeRaw,
				fmt.Sprintf("as-built target %q is missing or not an ordinary file", ref.Normalized),
			))
		case targetUnreadable:
			findings = append(findings, newFinding(
				FindingUnreadableTarget,
				ref.DocumentPath,
				ref.Candidate.Line,
				ref.Candidate.Column,
				stringPtr(ref.Normalized),
				ref.Candidate.RangeRaw,
				fmt.Sprintf("as-built target %q cannot be read", ref.Normalized),
			))
		default:
			if !rangeValid(ref.Candidate.StartDigits, ref.Candidate.EndDigits, info.lineCount) {
				findings = append(findings, newFinding(
					FindingInvalidRange,
					ref.DocumentPath,
					ref.Candidate.Line,
					ref.Candidate.Column,
					stringPtr(ref.Normalized),
					ref.Candidate.RangeRaw,
					fmt.Sprintf("as-built range %q does not exist in target %q", ref.Candidate.RangeRaw, ref.Normalized),
				))
			}
		}
	}

	result := Result{
		SchemaVersion: ResultSchemaVersion,
		Findings:      findings,
		Errors:        []Error{},
		Summary: Summary{
			ScanComplete:      true,
			DocumentsChecked:  len(config.Documents),
			ReferencesChecked: referencesChecked,
			FindingCount:      len(findings),
			ErrorCount:        0,
		},
	}
	return result.Canonical(), nil
}

func readDeclaredInputs(rootDir string, declared []string) (map[string][]byte, []Error) {
	values := make(map[string][]byte, len(declared))
	var inputErrors []Error
	for _, relative := range declared {
		data, err := readRegularFile(rootDir, relative)
		if err != nil {
			inputErrors = append(inputErrors, newError(ErrorInputUnreadable, stringPtr(relative), msgInputUnreadable))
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

func inspectTarget(rootDir, normalized string) targetInfo {
	segments := strings.Split(normalized, "/")
	current := rootDir
	for index, segment := range segments {
		current = filepath.Join(current, segment)
		info, err := os.Lstat(current)
		if err != nil {
			return targetInfo{state: targetMissing}
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return targetInfo{state: targetMissing}
		}
		if index == len(segments)-1 {
			if !info.Mode().IsRegular() {
				return targetInfo{state: targetMissing}
			}
			data, err := os.ReadFile(current)
			if err != nil {
				return targetInfo{state: targetUnreadable}
			}
			return targetInfo{state: targetReadable, lineCount: countLines(data)}
		}
		if !info.IsDir() {
			return targetInfo{state: targetMissing}
		}
	}
	return targetInfo{state: targetMissing}
}

func countLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	lines := bytes.Count(data, []byte{'\n'})
	if data[len(data)-1] != '\n' {
		lines++
	}
	return lines
}

func rangeValid(startDigits, endDigits string, lineCount int) bool {
	start, startErr := strconv.ParseUint(startDigits, 10, 64)
	end, endErr := strconv.ParseUint(endDigits, 10, 64)
	if startErr != nil || endErr != nil {
		return false
	}
	if start < 1 || end < start {
		return false
	}
	return end <= uint64(lineCount)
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
	if sameCleanPath(a, b) {
		return true
	}
	canonicalA := canonicalComparePath(a)
	canonicalB := canonicalComparePath(b)
	if sameCleanPath(canonicalA, canonicalB) {
		return true
	}
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	if errA == nil && errB == nil {
		return os.SameFile(infoA, infoB)
	}
	return false
}

func sameCleanPath(a, b string) bool {
	if a == b {
		return true
	}
	return runtime.GOOS == "windows" && strings.EqualFold(a, b)
}

// canonicalComparePath resolves symbolic links in the deepest existing
// ancestor of path and re-appends the remaining components. This keeps the
// comparison meaningful for paths that do not exist yet.
func canonicalComparePath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return filepath.Clean(resolved)
	}
	current := path
	var missing []string
	for {
		parent := filepath.Dir(current)
		if parent == current {
			return filepath.Clean(path)
		}
		missing = append([]string{filepath.Base(current)}, missing...)
		current = parent
		resolved, err := filepath.EvalSymlinks(current)
		if err != nil {
			continue
		}
		parts := append([]string{resolved}, missing...)
		return filepath.Clean(filepath.Join(parts...))
	}
}
