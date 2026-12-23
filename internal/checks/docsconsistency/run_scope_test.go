package docsconsistency

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunConfigRootResolvedFromConfigDirectory(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "project/docs/guide.md", "clean\n")
	config := defaultRunConfig()
	config["root"] = "../project"
	writeRunJSON(t, filepath.Join(base, "configs", "docs.json"), config)

	result, err := Run(Options{ConfigPath: "configs/docs.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusClean || result.Summary.SourceFilesScanned != 1 || len(result.Errors) != 0 {
		t.Fatalf("result=%+v, want clean scan of one file", result)
	}
}

func TestRunConfigRootDotResolvesFromConfigDirectory(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/guide.md", "clean\n")
	config := defaultRunConfig()
	config["root"] = "."
	writeRunJSON(t, filepath.Join(base, "config.json"), config)

	result, err := Run(Options{ConfigPath: "config.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusClean || result.Summary.SourceFilesScanned != 1 {
		t.Fatalf("result=%+v, want clean scan of one file", result)
	}
}

func TestRunRootFlagOverridesMissingConfigRoot(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "project/docs/guide.md", "clean\n")
	config := defaultRunConfig()
	config["root"] = "missing-configured-root"
	writeRunJSON(t, filepath.Join(base, "configs", "docs.json"), config)

	for _, rootArg := range []string{"project", filepath.Join(base, "project")} {
		result, err := Run(Options{
			ConfigPath: "configs/docs.json",
			RootPath:   rootArg,
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run(root=%q) error: %v", rootArg, err)
		}
		if result.Status != StatusClean || len(result.Errors) != 0 || result.Summary.SourceFilesScanned != 1 {
			t.Errorf("root=%q result=%+v, want clean scan of one file", rootArg, result)
		}
	}
}

func TestRunRootFlagStillValidatesConfigRootSyntax(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "project/docs/guide.md", "clean\n")
	config := defaultRunConfig()
	config["root"] = "/absolute"
	writeRunJSON(t, filepath.Join(base, "configs", "docs.json"), config)

	result, err := Run(Options{
		ConfigPath: "configs/docs.json",
		RootPath:   "project",
		WorkingDir: base,
	})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInvalidConfiguration {
		t.Fatalf("errors=%+v, want invalid_configuration", result.Errors)
	}
}

func TestRunRootInvalid(t *testing.T) {
	t.Run("missing root", func(t *testing.T) {
		base := t.TempDir()
		config := defaultRunConfig()
		config["root"] = "missing-root"
		setScope(config, []string{"never-matches/**"})
		writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)

		result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertErrorSummaryShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one root_invalid", result.Errors)
		}
		item := result.Errors[0]
		if item.Kind != ErrorRootInvalid || item.Path != nil || item.Selector != nil || item.TermID != nil {
			t.Errorf("error=%+v, want root_invalid with null details", item)
		}
		if item.Message == "" {
			t.Error("error message is empty")
		}
		assertNoMachinePath(t, item.Message, base)
	})

	t.Run("root is a file", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "not-a-directory", "content\n")
		config := defaultRunConfig()
		config["root"] = "not-a-directory"
		writeRunJSON(t, filepath.Join(base, "config.json"), config)

		result, err := Run(Options{ConfigPath: "config.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertErrorSummaryShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorRootInvalid {
			t.Fatalf("errors=%+v, want root_invalid", result.Errors)
		}
	})
}

func TestRunScopeUnionExclusionsAndExcludedSources(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "clean\n")
	writeRunFile(t, base, "docs/sub/b.md", "clean\n")
	writeRunFile(t, base, "docs/archive/old.md", "legacy-name\n")
	writeRunFile(t, base, "docs/old.md", "legacy-name\n")
	writeRunFile(t, base, "other/x.md", "legacy-name\n")
	config := defaultRunConfig()
	setScope(config,
		[]string{"docs/**", "docs/*.md"},
		excludeRule("docs/archive/**", "Archived snapshots are outside the live scope."),
		excludeRule("docs/**/old.md", "Old snapshots are outside the live scope."),
	)

	result := runDefaultProject(t, base, config)
	if result.Status != StatusClean || ExitCode(result) != 0 {
		t.Fatalf("status=%q exit=%d errors=%+v, want clean/0", result.Status, ExitCode(result), result.Errors)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings=%+v, want none", result.Findings)
	}
	if len(result.ExcludedSources) != 2 {
		t.Fatalf("excluded_sources=%+v, want two", result.ExcludedSources)
	}
	first := result.ExcludedSources[0]
	second := result.ExcludedSources[1]
	if first.Path != "docs/archive/old.md" || len(first.Selectors) != 2 ||
		first.Selectors[0] != "docs/**/old.md" || first.Selectors[1] != "docs/archive/**" {
		t.Errorf("excluded_sources[0]=%+v, want docs/archive/old.md with sorted selectors", first)
	}
	if second.Path != "docs/old.md" || len(second.Selectors) != 1 || second.Selectors[0] != "docs/**/old.md" {
		t.Errorf("excluded_sources[1]=%+v, want docs/old.md with docs/**/old.md", second)
	}
	want := Summary{
		ScanComplete:        true,
		SourceFilesScanned:  2,
		SourceFilesExcluded: 2,
		RetiredTermsChecked: 1,
		ProbesChecked:       1,
	}
	if result.Summary != want {
		t.Errorf("summary=%+v, want %+v", result.Summary, want)
	}
}

func TestRunExcludedFileIsNeverScanned(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/guide.md", "clean\n")
	writeRunFile(t, base, "docs/archive/old.md", "legacy-name on line one\n")
	config := defaultRunConfig()
	setScope(config,
		[]string{"docs/**"},
		excludeRule("docs/archive/**", "Archived snapshots are outside the live scope."),
	)

	result := runDefaultProject(t, base, config)
	if result.Status != StatusClean || len(result.Findings) != 0 || len(result.ExcludedSources) != 1 {
		t.Fatalf("result=%+v, want clean with one excluded source", result)
	}
	if result.Summary.MatchesDetected != 0 || result.Summary.SourceFilesScanned != 1 {
		t.Errorf("summary=%+v, want excluded file not scanned", result.Summary)
	}
}

func TestRunScopeSelectorErrors(t *testing.T) {
	cases := []struct {
		name        string
		files       map[string]string
		include     []string
		exclude     []map[string]any
		wantErrors  []errorExpectation
		wantEmpty   bool
		description string
	}{
		{
			name:    "one include selector unmatched while another matched",
			files:   map[string]string{"docs/a.md": "clean\n"},
			include: []string{"docs/**", "missing/**"},
			wantErrors: []errorExpectation{
				{kind: ErrorIncludeSelectorNoMatch, selector: "missing/**"},
			},
			description: "must not add empty_scope when scope is not empty",
		},
		{
			name:    "all include selectors unmatched",
			files:   map[string]string{"docs/a.md": "clean\n"},
			include: []string{"missing-two/**", "missing-one/**"},
			wantErrors: []errorExpectation{
				{kind: ErrorIncludeSelectorNoMatch, selector: "missing-one/**"},
				{kind: ErrorIncludeSelectorNoMatch, selector: "missing-two/**"},
			},
			description: "must list each unmatched include selector without empty_scope",
		},
		{
			name:    "exclude selector matches only non-included file",
			files:   map[string]string{"docs/a.md": "clean\n", "other/x.md": "clean\n"},
			include: []string{"docs/**"},
			exclude: []map[string]any{excludeRule("other/**", "Not included.")},
			wantErrors: []errorExpectation{
				{kind: ErrorExcludeSelectorNoMatch, selector: "other/**"},
			},
			description: "exclude selectors apply after include union",
		},
		{
			name:    "exclude selector unmatched",
			files:   map[string]string{"docs/a.md": "clean\n"},
			include: []string{"docs/**"},
			exclude: []map[string]any{excludeRule("docs/archive/**", "Archived.")},
			wantErrors: []errorExpectation{
				{kind: ErrorExcludeSelectorNoMatch, selector: "docs/archive/**"},
			},
			description: "unmatched exclude selector is an error",
		},
		{
			name:    "empty scope after exclusions",
			files:   map[string]string{"docs/a.md": "clean\n"},
			include: []string{"docs/**"},
			exclude: []map[string]any{excludeRule("docs/**", "Everything.")},
			wantErrors: []errorExpectation{
				{kind: ErrorEmptyScope},
			},
			wantEmpty:   true,
			description: "empty scope must not be clean",
		},
		{
			name:    "selector error wins over empty scope",
			files:   map[string]string{"docs/a.md": "clean\n"},
			include: []string{"docs/**", "missing/**"},
			exclude: []map[string]any{excludeRule("docs/**", "Everything.")},
			wantErrors: []errorExpectation{
				{kind: ErrorIncludeSelectorNoMatch, selector: "missing/**"},
			},
			wantEmpty:   true,
			description: "must not duplicate empty_scope when a selector error exists",
		},
		{
			name:    "include selectors are case-sensitive",
			files:   map[string]string{"docs/a.md": "clean\n"},
			include: []string{"DOCS/**"},
			wantErrors: []errorExpectation{
				{kind: ErrorIncludeSelectorNoMatch, selector: "DOCS/**"},
			},
			description: "selector matching is case-sensitive",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			base := t.TempDir()
			for relativePath, content := range test.files {
				writeRunFile(t, base, relativePath, content)
			}
			config := defaultRunConfig()
			setScope(config, test.include, test.exclude...)
			writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)

			result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
			if err != nil {
				t.Fatalf("Run error: %v", err)
			}
			assertErrorSummaryShape(t, result)
			if len(result.Errors) != len(test.wantErrors) {
				t.Fatalf("errors=%+v, want %d errors (%s)", result.Errors, len(test.wantErrors), test.description)
			}
			for index, want := range test.wantErrors {
				item := result.Errors[index]
				if item.Kind != want.kind {
					t.Errorf("errors[%d].kind=%q, want %q", index, item.Kind, want.kind)
				}
				if item.Path != nil || item.TermID != nil {
					t.Errorf("errors[%d] path/term_id=%v/%v, want null/null", index, item.Path, item.TermID)
				}
				if want.selector == "" {
					if item.Selector != nil {
						t.Errorf("errors[%d].selector=%v, want null", index, *item.Selector)
					}
				} else if item.Selector == nil || *item.Selector != want.selector {
					t.Errorf("errors[%d].selector=%v, want %q", index, item.Selector, want.selector)
				}
				if item.Message == "" {
					t.Errorf("errors[%d].message is empty", index)
				}
				assertNoMachinePath(t, item.Message, base)
			}
		})
	}
}

type errorExpectation struct {
	kind     ErrorKind
	selector string
}

func TestRunSelectorsQuestionMarkAndLiteralCharacters(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "clean\n")
	writeRunFile(t, base, "docs/plus+[x].md", "clean\n")
	config := defaultRunConfig()
	setScope(config, []string{"docs/?.md", "docs/plus+[x].md"})

	result := runDefaultProject(t, base, config)
	if result.Status != StatusClean || len(result.Errors) != 0 {
		t.Fatalf("result=%+v, want clean", result)
	}
	if result.Summary.SourceFilesScanned != 2 {
		t.Errorf("source_files_scanned=%d, want 2", result.Summary.SourceFilesScanned)
	}
}

func TestRunDenormalizedSelectorsPreservedAsRaw(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "clean\n")
	writeRunFile(t, base, "docs/archive/old.md", "legacy-name\n")
	config := defaultRunConfig()
	setScope(config,
		[]string{"./docs//**"},
		excludeRule("./docs//archive/**", "Archived snapshots are outside the live scope."),
	)

	result := runDefaultProject(t, base, config)
	if result.Status != StatusClean || len(result.Errors) != 0 {
		t.Fatalf("result=%+v, want clean", result)
	}
	if len(result.ExcludedSources) != 1 || result.ExcludedSources[0].Path != "docs/archive/old.md" ||
		len(result.ExcludedSources[0].Selectors) != 1 || result.ExcludedSources[0].Selectors[0] != "./docs//archive/**" {
		t.Fatalf("excluded_sources=%+v, want raw selector preserved and normalized path", result.ExcludedSources)
	}
}

func TestRunUnreadableSelectedInputUnit(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "good.md", "ok")
	writeRunFile(t, base, "sub/nested.md", "nested")
	if err := os.MkdirAll(filepath.Join(base, "emptydir"), 0o755); err != nil {
		t.Fatalf("mkdir emptydir: %v", err)
	}

	selected := []string{"good.md", "missing.md", "emptydir"}
	linkCreated := false
	if err := os.Symlink(filepath.Join(base, "good.md"), filepath.Join(base, "link.md")); err == nil {
		linkCreated = true
		selected = append(selected, "link.md")
	}

	values, inputErrors := readSelectedInputs(base, selected)
	if string(values["good.md"]) != "ok" {
		t.Errorf("values[good.md]=%q, want ok", string(values["good.md"]))
	}
	if _, ok := values["missing.md"]; ok {
		t.Error("missing.md was loaded")
	}
	if _, ok := values["emptydir"]; ok {
		t.Error("emptydir was loaded")
	}
	wantPaths := []string{"missing.md", "emptydir"}
	if linkCreated {
		wantPaths = append(wantPaths, "link.md")
	}
	if len(inputErrors) != len(wantPaths) {
		t.Fatalf("inputErrors=%+v, want paths %v", inputErrors, wantPaths)
	}
	for index, item := range inputErrors {
		if item.Kind != ErrorInputUnreadable || item.Path == nil || *item.Path != wantPaths[index] {
			t.Errorf("inputErrors[%d]=%+v, want input_unreadable path %q", index, item, wantPaths[index])
		}
		if item.Selector != nil || item.TermID != nil || item.Message == "" {
			t.Errorf("inputErrors[%d]=%+v, want null selector/term_id and non-empty message", index, item)
		}
	}
}

func TestRunUnreadableSelectedInputPreflight(t *testing.T) {
	skipOnWindows(t)

	base := t.TempDir()
	writeRunFile(t, base, "docs/good.md", "legacy-name\n")
	lockedA := writeRunFile(t, base, "docs/a-locked.md", "clean\n")
	lockedZ := writeRunFile(t, base, "docs/z-locked.md", "clean\n")
	if err := os.Chmod(lockedA, 0); err != nil {
		t.Skipf("chmod unsupported: %v", err)
	}
	if err := os.Chmod(lockedZ, 0); err != nil {
		_ = os.Chmod(lockedA, 0o644)
		t.Skipf("chmod unsupported: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(lockedA, 0o644)
		_ = os.Chmod(lockedZ, 0o644)
	})
	// If the test process can still read the locked files (for example root),
	// the precondition cannot be established.
	if _, err := os.ReadFile(lockedA); err == nil {
		t.Skip("process can read chmod-0 files; skipping unreadable-input check")
	}

	result := runDefaultProject(t, base, defaultRunConfig())
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 2 {
		t.Fatalf("errors=%+v, want two input_unreadable errors", result.Errors)
	}
	wantPaths := []string{"docs/a-locked.md", "docs/z-locked.md"}
	for index, item := range result.Errors {
		if item.Kind != ErrorInputUnreadable || item.Path == nil || *item.Path != wantPaths[index] {
			t.Errorf("errors[%d]=%+v, want input_unreadable path %q", index, item, wantPaths[index])
		}
		if item.Selector != nil || item.TermID != nil {
			t.Errorf("errors[%d]=%+v, want null selector/term_id", index, item)
		}
	}
	if len(result.Findings) != 0 {
		t.Errorf("findings=%+v, want must not scan before all inputs read", result.Findings)
	}
}

func skipOnWindows(t *testing.T) {
	t.Helper()
	if filepath.Separator == '\\' {
		t.Skip("permission-based test is POSIX-only")
	}
}
