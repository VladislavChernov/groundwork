package agentsstatic

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Options describes one agents.static run.
//
// ConfigPath is required by the caller; the CLI supplies the default
// ".groundwork/agents-static.json". RootPath is an optional request root that
// takes precedence over the configured root. OutputPath is optional and is
// only checked against declared inputs so an output write can never overwrite
// one of them; writing itself is done by the CLI.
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
	msgRootInvalid          = "effective root is missing, not a directory, or inaccessible"
	msgInputUnreadable      = "input file is missing, not a regular file, or unreadable"
	msgMissingBlock         = "target has no managed block"
	msgDuplicateBlock       = "target has more than one managed block"
	msgMalformedBlock       = "managed block markers are malformed"
	msgBlockDrift           = "managed block differs from canonical source"
	msgMissingReference     = "declared reference is missing or not a regular file"
	msgConfigPathRequired   = "config path is required"
	msgInvalidConfiguration = "invalid config: "
)

// Run executes the agents.static pipeline and returns the stable result.
//
// Expected config, root and input problems become result errors; a Go error
// is returned only for an internal invariant or for an --output path that
// aliases an input file.
func Run(options Options) (Result, error) {
	if strings.TrimSpace(options.ConfigPath) == "" {
		return errorResult(newError(ErrorInvalidConfiguration, nil, msgConfigPathRequired)), nil
	}

	workingDir := options.WorkingDir
	if strings.TrimSpace(workingDir) == "" {
		current, err := os.Getwd()
		if err != nil {
			return Result{}, fmt.Errorf("agents.static: resolve working directory: %w", err)
		}
		workingDir = current
	}
	workingDir, err := filepath.Abs(workingDir)
	if err != nil {
		return Result{}, fmt.Errorf("agents.static: resolve working directory: %w", err)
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
	config, err := parseConfig(configData)
	if err != nil {
		return errorResult(newError(ErrorInvalidConfiguration, nil, msgInvalidConfiguration+err.Error())), nil
	}

	var rootDir string
	if options.RootPath != "" {
		rootDir = resolvePath(workingDir, options.RootPath)
	} else {
		rootDir = resolvePath(filepath.Dir(configPath), config.Root)
	}
	if err := validateEffectiveRoot(rootDir); err != nil {
		return errorResult(newError(ErrorRootInvalid, nil, msgRootInvalid)), nil
	}

	if outputAbs != "" {
		declared := make([]string, 0, 1+1+len(config.Targets)+len(config.References))
		declared = append(declared, configPath, resolvePath(rootDir, config.CanonicalSource))
		for _, target := range config.Targets {
			declared = append(declared, resolvePath(rootDir, target))
		}
		for _, reference := range config.References {
			declared = append(declared, resolvePath(rootDir, reference))
		}
		for _, inputPath := range declared {
			if samePath(outputAbs, inputPath) {
				return Result{}, ErrOutputOverwritesInput
			}
		}
	}

	inputs, err := newInputCache(rootDir)
	if err != nil {
		return errorResult(newError(ErrorRootInvalid, nil, msgRootInvalid)), nil
	}
	defer inputs.close()
	canonicalData, canonicalOK := inputs.readRegular(config.CanonicalSource)
	targetData := make(map[string][]byte, len(config.Targets))
	var inputErrs []Error
	if !canonicalOK {
		inputErrs = append(inputErrs, newInputError(config.CanonicalSource))
	}
	for _, target := range config.Targets {
		data, ok := inputs.readRegular(target)
		if !ok {
			if canonicalOK || target != config.CanonicalSource {
				inputErrs = append(inputErrs, newInputError(target))
			}
			continue
		}
		targetData[target] = data
	}
	if len(inputErrs) > 0 {
		// Deduplicate by path when canonical_source is also declared as a
		// target; the result has one input_unreadable error per bad path.
		seen := map[string]struct{}{}
		unique := make([]Error, 0, len(inputErrs))
		for _, item := range inputErrs {
			key := ""
			if item.Path != nil {
				key = *item.Path
			}
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			unique = append(unique, item)
		}
		return errorResult(unique...), nil
	}

	canonicalContent := normalizeCanonical(canonicalData)
	findings := []Finding{}
	blocksChecked := 0
	for _, target := range config.Targets {
		content := string(targetData[target])
		targetFindings, checked := scanTarget(target, content, config.Markers, canonicalContent)
		findings = append(findings, targetFindings...)
		if checked {
			blocksChecked++
		}
	}

	for _, reference := range config.References {
		if !inputs.isRegularFile(reference) {
			findings = append(findings, Finding{
				Kind:    FindingMissingReference,
				Path:    reference,
				Line:    nil,
				Message: msgMissingReference,
			})
		}
	}

	result := Result{
		SchemaVersion: ResultSchemaVersion,
		Findings:      findings,
		Errors:        []Error{},
		Summary: Summary{
			ScanComplete:      true,
			TargetsChecked:    len(config.Targets),
			BlocksChecked:     blocksChecked,
			ReferencesChecked: len(config.References),
		},
	}
	return result.Canonical(), nil
}

func newInputError(path string) Error {
	return newError(ErrorInputUnreadable, stringPtr(path), msgInputUnreadable)
}

func resolvePath(base, value string) string {
	converted := filepath.FromSlash(value)
	if filepath.IsAbs(converted) {
		return filepath.Clean(converted)
	}
	return filepath.Clean(filepath.Join(base, converted))
}

func validateEffectiveRoot(rootDir string) error {
	info, err := os.Stat(rootDir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("root is not a directory")
	}
	dir, err := os.Open(rootDir)
	if err != nil {
		return err
	}
	return dir.Close()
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

// inputCache reads each declared input at most once.
type inputCache struct {
	root   *os.Root
	values map[string]cachedInput
}

type cachedInput struct {
	data []byte
	ok   bool
}

func newInputCache(rootDir string) (*inputCache, error) {
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return nil, err
	}
	return &inputCache{root: root, values: map[string]cachedInput{}}, nil
}

func (c *inputCache) close() {
	_ = c.root.Close()
}

func (c *inputCache) readRegular(relativePath string) ([]byte, bool) {
	if cached, exists := c.values[relativePath]; exists {
		return cached.data, cached.ok
	}
	parent, name, closeParent, ok := c.parentRoot(relativePath)
	if !ok {
		c.values[relativePath] = cachedInput{}
		return nil, false
	}
	defer closeParent()
	info, err := parent.Lstat(name)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		c.values[relativePath] = cachedInput{}
		return nil, false
	}
	file, err := parent.Open(name)
	if err != nil {
		c.values[relativePath] = cachedInput{}
		return nil, false
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		c.values[relativePath] = cachedInput{}
		return nil, false
	}
	data, err := io.ReadAll(file)
	if err != nil {
		c.values[relativePath] = cachedInput{}
		return nil, false
	}
	c.values[relativePath] = cachedInput{data: data, ok: true}
	return data, true
}

func (c *inputCache) isRegularFile(relativePath string) bool {
	parent, name, closeParent, ok := c.parentRoot(relativePath)
	if !ok {
		return false
	}
	defer closeParent()
	info, err := parent.Lstat(name)
	return err == nil && info.Mode()&os.ModeSymlink == 0 && info.Mode().IsRegular()
}

// parentRoot rejects symlinks observed in each directory component. os.Root
// keeps traversal anchored to the effective root if a path changes between the
// component checks and the eventual open.
func (c *inputCache) parentRoot(relativePath string) (*os.Root, string, func(), bool) {
	converted := filepath.FromSlash(relativePath)
	if filepath.IsAbs(converted) || filepath.VolumeName(converted) != "" {
		return nil, "", func() {}, false
	}
	clean := filepath.Clean(converted)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return nil, "", func() {}, false
	}
	parts := strings.Split(filepath.ToSlash(clean), "/")
	if len(parts) == 0 {
		return nil, "", func() {}, false
	}

	current := c.root
	owned := false
	for _, part := range parts[:len(parts)-1] {
		info, err := current.Lstat(part)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			if owned {
				_ = current.Close()
			}
			return nil, "", func() {}, false
		}
		next, err := current.OpenRoot(part)
		if err != nil {
			if owned {
				_ = current.Close()
			}
			return nil, "", func() {}, false
		}
		if owned {
			_ = current.Close()
		}
		current = next
		owned = true
	}
	closeParent := func() {}
	if owned {
		closeParent = func() { _ = current.Close() }
	}
	return current, parts[len(parts)-1], closeParent, true
}

func normalizeLineEndings(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	return strings.ReplaceAll(value, "\r", "\n")
}

func splitNormalizedLines(value string) []string {
	return strings.Split(normalizeLineEndings(value), "\n")
}

func joinTrimmedEmptyLines(lines []string) string {
	start := 0
	end := len(lines)
	for start < end && lines[start] == "" {
		start++
	}
	for end > start && lines[end-1] == "" {
		end--
	}
	return strings.Join(lines[start:end], "\n")
}

func normalizeCanonical(data []byte) string {
	return joinTrimmedEmptyLines(splitNormalizedLines(string(data)))
}

func markerMatch(line, marker string) bool {
	return strings.Trim(line, " \t") == marker
}

type blockParse struct {
	malformed     bool
	malformedLine int
	pairs         int
	firstStart    int
	firstEnd      int
	secondStart   int
}

func parseBlockLines(lines []string, markers Markers) blockParse {
	var outcome blockParse
	inside := false
	startLine := 0
	for index, line := range lines {
		lineNumber := index + 1
		isStart := markerMatch(line, markers.Start)
		isEnd := markerMatch(line, markers.End)
		if !inside {
			if isStart {
				inside = true
				startLine = lineNumber
				continue
			}
			if isEnd {
				return blockParse{malformed: true, malformedLine: lineNumber}
			}
			continue
		}
		if isEnd {
			outcome.pairs++
			switch outcome.pairs {
			case 1:
				outcome.firstStart = startLine
				outcome.firstEnd = lineNumber
			case 2:
				outcome.secondStart = startLine
			}
			inside = false
			startLine = 0
			continue
		}
		if isStart {
			return blockParse{malformed: true, malformedLine: lineNumber}
		}
	}
	if inside {
		return blockParse{malformed: true, malformedLine: startLine}
	}
	return outcome
}

func scanTarget(path, content string, markers Markers, canonicalContent string) ([]Finding, bool) {
	lines := splitNormalizedLines(content)
	parsed := parseBlockLines(lines, markers)
	switch {
	case parsed.malformed:
		return []Finding{{
			Kind:    FindingMalformedBlock,
			Path:    path,
			Line:    intPtr(parsed.malformedLine),
			Message: msgMalformedBlock,
		}}, false
	case parsed.pairs == 0:
		return []Finding{{
			Kind:    FindingMissingBlock,
			Path:    path,
			Line:    nil,
			Message: msgMissingBlock,
		}}, false
	case parsed.pairs > 1:
		return []Finding{{
			Kind:    FindingDuplicateBlock,
			Path:    path,
			Line:    intPtr(parsed.secondStart),
			Message: msgDuplicateBlock,
		}}, false
	}

	start := parsed.firstStart
	end := parsed.firstEnd
	blockContent := joinTrimmedEmptyLines(lines[start : end-1])
	if blockContent != canonicalContent {
		return []Finding{{
			Kind:    FindingBlockDrift,
			Path:    path,
			Line:    intPtr(start),
			Message: msgBlockDrift,
		}}, true
	}
	return nil, true
}
