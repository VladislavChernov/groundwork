package docslinks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"archkit/internal/contract"
	linkspkg "archkit/internal/links"
	profilepkg "archkit/internal/profile"
	scopepkg "archkit/internal/scope"
)

type fixtureSyntaxPayload struct {
	Pattern struct {
		Expression string `json:"expression"`
	} `json:"pattern"`
}

type fixtureTargetCatalogPayload struct {
	Source string `json:"source"`
}

type fixtureCatalogDocument struct {
	Records []fixtureCatalogRecord `json:"records"`
}

type fixtureCatalogRecord struct {
	ID string `json:"id"`
}

func runPipelineCase(profileRel string) (contract.Result, error) {
	profilePath := Path(profileRel)
	data, err := os.ReadFile(profilePath)
	if err != nil {
		return contract.Result{}, fmt.Errorf("read profile %s: %w", profileRel, err)
	}

	prof, errs := profilepkg.Preflight(data)
	if len(errs) > 0 {
		res := profilepkg.PreflightResult(errs)
		return *res, nil
	}
	if prof == nil {
		return contract.Result{}, fmt.Errorf("profile preflight returned no profile and no errors for %s", profileRel)
	}

	profileDir := filepath.Dir(profilePath)
	decision, rootErrs := prof.SelectRoot(profilepkg.RootInput{
		ConfigBase: profileDir,
		CheckRoot: func(path string) error {
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			if !info.IsDir() {
				return fmt.Errorf("root is not a directory: %s", path)
			}
			return nil
		},
	})
	if len(rootErrs) > 0 {
		return *profilepkg.PreflightResult(rootErrs), nil
	}

	rootDir := decision.Path
	candidates, err := enumerateRegularFiles(rootDir)
	if err != nil {
		// Treat enumeration failure as an input/config error result.
		res := contract.NewResult()
		res.Errors = append(res.Errors, contract.NewError(contract.ErrorKindInputUnreadable, err.Error()))
		res.Summary.ScanComplete = false
		res.Finalize()
		return *res, nil
	}

	selection, selectionErrs := scopepkg.Select(scopepkg.SelectRequest{
		IncludeSelectors: prof.Contract.SourceScope.IncludeSelectors,
		ExcludeSelectors: prof.Contract.SourceScope.ExcludeSelectors,
		Candidates:       candidates,
	})
	if len(selectionErrs) > 0 {
		res := contract.NewResult()
		res.Errors = append(res.Errors, selectionErrs...)
		res.ExcludedSources = append(res.ExcludedSources, selection.Excluded...)
		res.Summary.ScanComplete = false
		res.Finalize()
		return *res, nil
	}

	families, err := compileFamilies(rootDir, prof.Families)
	if err != nil {
		return contract.Result{}, err
	}

	engine, engineErrs := linkspkg.NewEngine(families)
	if len(engineErrs) > 0 {
		// Should not happen for valid fixture profiles; surface as adapter error.
		return contract.Result{}, fmt.Errorf("engine construction errors: %v", engineErrs)
	}

	sources, err := readSources(rootDir, selection.Files)
	if err != nil {
		return contract.Result{}, err
	}

	scan := engine.Scan(sources)

	res := contract.NewResult()
	res.Families = append(res.Families, scan.Families...)
	res.Findings = append(res.Findings, scan.Findings...)
	res.Errors = append(res.Errors, scan.Errors...)
	res.ExcludedSources = append(res.ExcludedSources, selection.Excluded...)
	res.Summary.ScanComplete = scan.ScanComplete
	res.Summary.SourceFilesScanned = scan.SourceFilesScanned
	res.Summary.SourceFilesExcluded = len(selection.Excluded)
	res.Summary.ReferencesDetected = scan.ReferencesDetected
	res.Summary.ReferencesResolved = scan.ReferencesResolved
	res.Summary.ReferencesUnresolved = scan.ReferencesUnresolved
	res.Summary.ReferencesAmbiguous = scan.ReferencesAmbiguous
	res.Summary.ReferencesUnscanned = scan.ReferencesUnscanned
	res.Finalize()
	return *res, nil
}

func enumerateRegularFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func compileFamilies(rootDir string, families []profilepkg.Family) ([]linkspkg.Family, error) {
	out := make([]linkspkg.Family, 0, len(families))
	for _, fam := range families {
		var syntax fixtureSyntaxPayload
		if err := json.Unmarshal(fam.Syntax, &syntax); err != nil {
			return nil, fmt.Errorf("family %q: decode syntax: %w", fam.ID, err)
		}
		expression := syntax.Pattern.Expression
		re, err := fixtureExpressionRegexp(expression)
		if err != nil {
			return nil, fmt.Errorf("family %q: %w", fam.ID, err)
		}

		// Decode resolution payload when present (required for enabled families).
		if fam.Mode.IsEnabled() {
			var resolution any
			if err := json.Unmarshal(fam.Resolution, &resolution); err != nil {
				return nil, fmt.Errorf("family %q: decode resolution: %w", fam.ID, err)
			}
		}

		detector := linkspkg.DetectorFunc(func(source linkspkg.Source) []linkspkg.Candidate {
			text := string(source.Content)
			lines := strings.Split(text, "\n")
			var candidates []linkspkg.Candidate
			for i, line := range lines {
				// Trim trailing CR for matching stability; Raw is the full matched text.
				line = strings.TrimSuffix(line, "\r")
				matches := re.FindAllString(line, -1)
				for _, m := range matches {
					candidates = append(candidates, linkspkg.Candidate{
						Raw: m,
						Source: contract.SourceLocation{
							Line: i + 1,
						},
					})
				}
			}
			return candidates
		})

		compiled := linkspkg.Family{
			ID:       fam.ID,
			Mode:     fam.Mode,
			Detector: detector,
		}

		if fam.Mode.IsEnabled() {
			var tc fixtureTargetCatalogPayload
			if err := json.Unmarshal(fam.TargetCatalog, &tc); err != nil {
				return nil, fmt.Errorf("family %q: decode target_catalog: %w", fam.ID, err)
			}
			if strings.TrimSpace(tc.Source) == "" {
				return nil, fmt.Errorf("family %q: enabled target_catalog.source is empty", fam.ID)
			}
			resolver, err := compileCatalogResolver(rootDir, tc.Source, re)
			if err != nil {
				return nil, fmt.Errorf("family %q: %w", fam.ID, err)
			}
			compiled.Resolver = resolver
		}

		out = append(out, compiled)
	}
	return out, nil
}

func fixtureExpressionRegexp(expression string) (*regexp.Regexp, error) {
	switch expression {
	case "REQ-{digits}":
		return regexp.MustCompile(`REQ-(\d+)`), nil
	case "RFC-{digits}":
		return regexp.MustCompile(`RFC-(\d+)`), nil
	case "APP-{digits}":
		return regexp.MustCompile(`APP-(\d+)`), nil
	case "TERM-{slug}":
		return regexp.MustCompile(`TERM-([a-z0-9]+(?:-[a-z0-9]+)*)`), nil
	default:
		return nil, fmt.Errorf("unsupported fixture syntax expression %q", expression)
	}
}

func compileCatalogResolver(rootDir, catalogSource string, re *regexp.Regexp) (linkspkg.Resolver, error) {
	records, err := loadCatalogRecords(rootDir, catalogSource)
	if err != nil {
		return nil, err
	}
	catalogPath := catalogSource
	return linkspkg.ResolverFunc(func(candidate linkspkg.Candidate) (linkspkg.Resolution, error) {
		m := re.FindStringSubmatch(candidate.Raw)
		if len(m) < 2 {
			return linkspkg.Resolution{}, fmt.Errorf("candidate %q does not match family pattern", candidate.Raw)
		}
		value := m[1]
		var targets []linkspkg.Target
		for i, rec := range records {
			if rec.ID == value {
				targets = append(targets, linkspkg.Target{
					Path: fmt.Sprintf("%s#records[%d]", catalogPath, i),
					ID:   rec.ID,
				})
			}
		}
		return linkspkg.Resolution{Targets: targets}, nil
	}), nil
}

func loadCatalogRecords(rootDir, catalogSource string) ([]fixtureCatalogRecord, error) {
	path := filepath.Join(rootDir, filepath.FromSlash(catalogSource))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read catalog %s: %w", catalogSource, err)
	}
	var doc fixtureCatalogDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("decode catalog %s: %w", catalogSource, err)
	}
	return doc.Records, nil
}

func readSources(rootDir string, files []string) ([]linkspkg.Source, error) {
	sources := make([]linkspkg.Source, 0, len(files))
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(rootDir, filepath.FromSlash(rel)))
		if err != nil {
			return nil, fmt.Errorf("read source %s: %w", rel, err)
		}
		sources = append(sources, linkspkg.Source{
			Path:    rel,
			Content: data,
		})
	}
	return sources, nil
}