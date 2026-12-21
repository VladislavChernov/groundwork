package docslinks

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/contract"
	"github.com/VladislavChernov/groundwork/internal/links"
	"github.com/VladislavChernov/groundwork/internal/profile"
	"github.com/VladislavChernov/groundwork/internal/scope"
)

// Options describes one docs.links run.
//
// ProfilePath is required. RootPath is an optional request root that takes
// precedence over the configured root and discovery; a relative path is
// resolved from WorkingDir. An empty WorkingDir means the current directory.
type Options struct {
	ProfilePath string
	RootPath    string
	WorkingDir  string
}

// Run executes the production docs.links pipeline and returns the stable
// contract result.
//
// Expected input and configuration problems become contract errors in the
// result; a Go error is returned only for a broken internal invariant. The
// pipeline stops before scanning on profile, root, scope and family
// compilation errors. A source that cannot be read is reported as
// input_unreadable while the remaining sources are still scanned.
func Run(options Options) (contract.Result, error) {
	if strings.TrimSpace(options.ProfilePath) == "" {
		return resultFromErrors([]contract.Error{contract.NewError(
			contract.ErrorKindInvalidConfiguration,
			"profile path is required",
		)}, nil), nil
	}

	workingDir := options.WorkingDir
	if strings.TrimSpace(workingDir) == "" {
		current, err := os.Getwd()
		if err != nil {
			return contract.Result{}, fmt.Errorf("resolve working directory: %w", err)
		}
		workingDir = current
	}

	profilePath := options.ProfilePath
	if !filepath.IsAbs(profilePath) {
		profilePath = filepath.Join(workingDir, filepath.FromSlash(profilePath))
	}

	data, err := os.ReadFile(profilePath)
	if err != nil {
		readErr := contract.NewError(
			contract.ErrorKindInputUnreadable,
			fmt.Sprintf("read profile %q: %v", options.ProfilePath, err),
		)
		readErr.Path = contract.StringPtr(options.ProfilePath)
		return resultFromErrors([]contract.Error{readErr}, nil), nil
	}

	prof, preflightErrs := profile.Preflight(data)
	if len(preflightErrs) > 0 {
		return *profile.PreflightResult(preflightErrs), nil
	}
	if prof == nil {
		return resultFromErrors([]contract.Error{contract.NewError(
			contract.ErrorKindInvalidProfile,
			"docs.links: profile preflight returned neither a profile nor errors",
		)}, nil), nil
	}

	profileDir := filepath.Dir(profilePath)
	rootInput := profile.RootInput{
		RequestRoot: options.RootPath,
		RequestBase: workingDir,
		ConfigBase:  profileDir,
		CheckRoot:   checkDirectory,
	}
	if options.RootPath == "" && prof.Contract.Root.ConfiguredPath == "" && prof.Contract.Root.Discovery != nil {
		outcome, discoveryErrs := discoverRootCandidates(profileDir, prof.Contract.Root.Discovery)
		if len(discoveryErrs) > 0 {
			return *profile.PreflightResult(discoveryErrs), nil
		}
		rootInput.Discovery = &outcome
	}

	decision, rootErrs := prof.SelectRoot(rootInput)
	if len(rootErrs) > 0 {
		return *profile.PreflightResult(rootErrs), nil
	}
	rootDir := decision.Path

	candidates, err := enumerateRegularFiles(rootDir)
	if err != nil {
		kind := contract.ErrorKindInputUnreadable
		if errors.Is(err, errFileLimitExceeded) {
			kind = contract.ErrorKindInvalidConfiguration
		}
		readErr := contract.NewError(
			kind,
			fmt.Sprintf("enumerate root files: %v", err),
		)
		readErr.Path = contract.StringPtr(rootDir)
		return resultFromErrors([]contract.Error{readErr}, nil), nil
	}

	selection, selectionErrs := scope.Select(scope.SelectRequest{
		IncludeSelectors: prof.Contract.SourceScope.IncludeSelectors,
		ExcludeSelectors: prof.Contract.SourceScope.ExcludeSelectors,
		Candidates:       candidates,
	})
	if len(selectionErrs) > 0 {
		return resultFromErrors(selectionErrs, selection.Excluded), nil
	}

	sourceTypes, sourceTypeErrs := classifySources(selection.Files, prof.Contract.SourceScope.SourceTypes)
	if len(sourceTypeErrs) > 0 {
		return resultFromErrors(sourceTypeErrs, selection.Excluded), nil
	}

	families, compileErrs := compileFamilies(rootDir, prof.Families)
	if len(compileErrs) > 0 {
		return resultFromErrors(compileErrs, selection.Excluded), nil
	}

	engine, engineErrs := links.NewEngine(families)
	if len(engineErrs) > 0 {
		return resultFromErrors(engineErrs, selection.Excluded), nil
	}

	sources, readErrs := readSources(rootDir, selection.Files, sourceTypes)
	scan := engine.Scan(sources)

	result := contract.NewResult()
	result.Families = append(result.Families, scan.Families...)
	result.Findings = append(result.Findings, scan.Findings...)
	result.Errors = append(result.Errors, readErrs...)
	result.Errors = append(result.Errors, scan.Errors...)
	result.ExcludedSources = append(result.ExcludedSources, selection.Excluded...)
	result.Summary.ScanComplete = scan.ScanComplete && len(readErrs) == 0
	result.Summary.SourceFilesScanned = scan.SourceFilesScanned
	result.Summary.SourceFilesExcluded = len(selection.Excluded)
	result.Summary.ReferencesDetected = scan.ReferencesDetected
	result.Summary.ReferencesResolved = scan.ReferencesResolved
	result.Summary.ReferencesUnresolved = scan.ReferencesUnresolved
	result.Summary.ReferencesAmbiguous = scan.ReferencesAmbiguous
	result.Summary.ReferencesUnscanned = scan.ReferencesUnscanned
	result.Finalize()
	return *result, nil
}

// compileFamilies turns profile family declarations into engine families.
//
// Detection is compiled for every mode. Only an enabled family gets a catalog
// resolver; a disabled or detection-only family is reported as unscanned by the
// engine. All discovered compile errors are returned together.
func compileFamilies(rootDir string, families []profile.Family) ([]links.Family, []contract.Error) {
	compiled := make([]links.Family, 0, len(families))
	var errs []contract.Error

	for _, family := range families {
		syntax, err := compileSyntax(family.Syntax)
		if err != nil {
			errs = append(errs, compileErrorToContract(family.ID, err))
			continue
		}

		item := links.Family{
			ID:       family.ID,
			Mode:     family.Mode,
			Detector: links.DetectorFunc(syntax.detect),
		}

		if family.Mode.IsEnabled() {
			resolver, err := compileResolver(rootDir, family.TargetCatalog, family.Resolution, syntax)
			if err != nil {
				errs = append(errs, compileErrorToContract(family.ID, err))
				continue
			}
			item.Resolver = resolver
		}

		compiled = append(compiled, item)
	}

	return compiled, errs
}

func compileErrorToContract(familyID string, err error) contract.Error {
	kind := contract.ErrorKindInvalidProfile
	message := err.Error()

	var typed *compileError
	if errors.As(err, &typed) {
		kind = typed.Kind
		message = typed.Message
	}

	item := contract.NewError(kind, fmt.Sprintf("family %q: %s", familyID, message))
	if strings.TrimSpace(familyID) != "" {
		item.Family = contract.StringPtr(familyID)
	}
	return item
}

func classifySources(files []string, declarations []contract.SourceType) (map[string]string, []contract.Error) {
	types := make(map[string]string, len(files))
	for _, file := range files {
		types[file] = "plain"
	}
	for _, declaration := range declarations {
		selector, err := scope.CompileSelector(declaration.Selector)
		if err != nil {
			item := contract.NewError(contract.ErrorKindInvalidConfiguration, fmt.Sprintf("invalid source type selector %q: %v", declaration.Selector, err))
			item.Selector = contract.StringPtr(declaration.Selector)
			return nil, []contract.Error{item}
		}
		matched := false
		for _, file := range files {
			if selector.MatchNormalized(file) {
				matched = true
				types[file] = declaration.Type
			}
		}
		if !matched {
			item := contract.NewError(contract.ErrorKindInvalidConfiguration, fmt.Sprintf("source type selector %q matched no source document", declaration.Selector))
			item.Selector = contract.StringPtr(declaration.Selector)
			return nil, []contract.Error{item}
		}
	}
	return types, nil
}

func readSources(rootDir string, files []string, sourceTypes map[string]string) ([]links.Source, []contract.Error) {
	sources := make([]links.Source, 0, len(files))
	var errs []contract.Error

	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(rootDir, filepath.FromSlash(rel)))
		if err != nil {
			item := contract.NewError(
				contract.ErrorKindInputUnreadable,
				fmt.Sprintf("read source %q: %v", rel, err),
			)
			item.Path = contract.StringPtr(rel)
			errs = append(errs, item)
			continue
		}
		source := links.Source{Path: rel, Content: data}
		if sourceTypes[rel] == "markdown" {
			source.SkippedRanges = markdownSkippedRanges(data)
		}
		sources = append(sources, source)
	}

	return sources, errs
}

func discoverRootCandidates(configBase string, discovery *contract.RootDiscovery) (profile.DiscoveryOutcome, []contract.Error) {
	// A probe selection with no candidates validates the discovery
	// configuration without walking the filesystem. Only root_missing is
	// expected here; any other error is a configuration problem.
	_, probeErrs := profile.SelectRoot(profile.RootInput{
		ConfigBase: configBase,
		Discovery:  &profile.DiscoveryOutcome{},
	}, contract.RootSelection{Discovery: discovery})
	if len(probeErrs) > 0 && hasKindOtherThan(probeErrs, contract.ErrorKindRootMissing) {
		return profile.DiscoveryOutcome{}, probeErrs
	}

	searchBase := discovery.SearchBase
	if !filepath.IsAbs(filepath.FromSlash(searchBase)) {
		searchBase = filepath.Join(configBase, filepath.FromSlash(searchBase))
	}

	candidates, err := walkDiscovery(searchBase, discovery.Markers)
	if err != nil {
		return profile.DiscoveryOutcome{}, []contract.Error{contract.NewError(
			contract.ErrorKindRootInvalid,
			fmt.Sprintf("root discovery under %q failed: %v", discovery.SearchBase, err),
		)}
	}

	return profile.DiscoveryOutcome{Candidates: candidates}, nil
}

// walkDiscovery returns every directory at or below searchBase that contains
// all markers, expressed relative to searchBase with '/' separators.
func walkDiscovery(searchBase string, markers []string) ([]string, error) {
	var candidates []string

	err := filepath.WalkDir(searchBase, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() {
			return nil
		}
		if !hasMarkers(path, markers) {
			return nil
		}
		relative, err := filepath.Rel(searchBase, path)
		if err != nil {
			return err
		}
		candidates = append(candidates, filepath.ToSlash(relative))
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(candidates)
	return candidates, nil
}

func hasMarkers(dir string, markers []string) bool {
	for _, marker := range markers {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(marker))); err != nil {
			return false
		}
	}
	return true
}

// maxEnumeratedFiles bounds the regular files visited under the selected root
// so a huge tree cannot exhaust memory before scope selectors narrow it. The
// variable is a budget for tests and remains fixed in production.
var maxEnumeratedFiles = 100000

// errFileLimitExceeded marks a root whose regular-file count exceeds
// maxEnumeratedFiles; the run reports it as invalid_configuration.
var errFileLimitExceeded = errors.New("regular-file limit exceeded")

func enumerateRegularFiles(root string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if len(files) >= maxEnumeratedFiles {
			return fmt.Errorf("%w: more than %d regular files under root", errFileLimitExceeded, maxEnumeratedFiles)
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(relative))
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(files)
	return files, nil
}

func checkDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", path)
	}
	return nil
}

func hasKindOtherThan(errs []contract.Error, kind contract.ErrorKind) bool {
	for _, item := range errs {
		if item.Kind != kind {
			return true
		}
	}
	return false
}

func resultFromErrors(errs []contract.Error, excluded []contract.ExcludedSource) contract.Result {
	result := contract.NewResult()
	result.Errors = append(result.Errors, errs...)
	result.ExcludedSources = append(result.ExcludedSources, excluded...)
	result.Summary.ScanComplete = false
	result.Finalize()
	return *result
}
