package docsconsistency

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeRunFile(t *testing.T, root, relativePath, content string) string {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", relativePath, err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", relativePath, err)
	}
	return fullPath
}

func writeRunJSON(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for config: %v", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func runTerm(id, term, match string, caseSensitive bool, probes ...string) map[string]any {
	if len(probes) == 0 {
		probes = []string{term}
	}
	return map[string]any{
		"id":             id,
		"term":           term,
		"reason":         "Removed from the live project vocabulary.",
		"match":          match,
		"case_sensitive": caseSensitive,
		"probes":         probes,
	}
}

func runException(termID, path string) map[string]any {
	return map[string]any{
		"term_id": termID,
		"path":    path,
		"reason":  "Historical mention that must stay.",
	}
}

func defaultRunConfig() map[string]any {
	return map[string]any{
		"schema_version": ConfigSchemaVersion,
		"root":           "..",
		"source_scope": map[string]any{
			"include_selectors": []string{"docs/**"},
			"exclude_selectors": []any{},
		},
		"retired":    []any{runTerm("legacy-name", "legacy-name", "word", true, "legacy-name")},
		"exceptions": []any{},
	}
}

func setScope(config map[string]any, include []string, exclude ...map[string]any) {
	items := make([]any, 0, len(exclude))
	for _, item := range exclude {
		items = append(items, item)
	}
	config["source_scope"] = map[string]any{
		"include_selectors": include,
		"exclude_selectors": items,
	}
}

func excludeRule(selector, reason string) map[string]any {
	return map[string]any{"selector": selector, "reason": reason}
}

func runDefaultProject(t *testing.T, project string, config map[string]any) Result {
	t.Helper()
	writeRunJSON(t, filepath.Join(project, ".groundwork", "docs-consistency.json"), config)
	result, err := Run(Options{
		ConfigPath: ".groundwork/docs-consistency.json",
		WorkingDir: project,
	})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	return result
}

func assertErrorSummaryShape(t *testing.T, result Result) {
	t.Helper()
	if result.Status != StatusError {
		t.Errorf("status=%q, want error", result.Status)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Errorf("findings=%#v, want empty non-nil", result.Findings)
	}
	if result.ExcludedSources == nil || len(result.ExcludedSources) != 0 {
		t.Errorf("excluded_sources=%#v, want empty non-nil", result.ExcludedSources)
	}
	want := Summary{ScanComplete: false, ErrorCount: len(result.Errors)}
	if result.Summary != want {
		t.Errorf("summary=%+v, want %+v", result.Summary, want)
	}
	if ExitCode(result) != 2 {
		t.Errorf("exit code=%d, want 2", ExitCode(result))
	}
}

func assertFinding(t *testing.T, finding Finding, kind FindingKind, termID, path string, line, column *int) {
	t.Helper()
	if finding.Kind != kind || finding.TermID != termID || finding.Path != path {
		t.Errorf("finding identity = (%q, %q, %q), want (%q, %q, %q)",
			finding.Kind, finding.TermID, finding.Path, kind, termID, path)
	}
	if !equalIntPtr(finding.Line, line) || !equalIntPtr(finding.Column, column) {
		t.Errorf("finding position = (%v, %v), want (%v, %v)",
			intPtrText(finding.Line), intPtrText(finding.Column), intPtrText(line), intPtrText(column))
	}
	if finding.Message == "" {
		t.Error("finding message is empty")
	}
}

func equalIntPtr(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func intPtrText(value *int) string {
	if value == nil {
		return "null"
	}
	data, _ := json.Marshal(*value)
	return string(data)
}

func TestRunFixtures(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		dir := filepath.Join("testdata", "clean")
		result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: dir})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.SchemaVersion != ResultSchemaVersion || result.Status != StatusClean || ExitCode(result) != 0 {
			t.Fatalf("result header = (%q, %q, exit %d), want clean", result.SchemaVersion, result.Status, ExitCode(result))
		}
		if len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("findings=%+v errors=%+v, want none", result.Findings, result.Errors)
		}
		wantExcluded := []ExcludedSource{{
			Path:      "docs/archive/old.md",
			Selectors: []string{"docs/archive/**"},
		}}
		if len(result.ExcludedSources) != 1 || result.ExcludedSources[0].Path != wantExcluded[0].Path ||
			len(result.ExcludedSources[0].Selectors) != 1 || result.ExcludedSources[0].Selectors[0] != wantExcluded[0].Selectors[0] {
			t.Fatalf("excluded_sources=%+v, want %+v", result.ExcludedSources, wantExcluded)
		}
		wantSummary := Summary{
			ScanComplete:        true,
			SourceFilesScanned:  1,
			SourceFilesExcluded: 1,
			RetiredTermsChecked: 1,
			ProbesChecked:       2,
			FindingCount:        0,
			ErrorCount:          0,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("retired", func(t *testing.T) {
		dir := filepath.Join("testdata", "retired")
		result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: dir})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || ExitCode(result) != 1 {
			t.Fatalf("status=%q exit=%d, want findings/1", result.Status, ExitCode(result))
		}
		if len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one finding", result.Findings, result.Errors)
		}
		assertFinding(t, result.Findings[0], FindingRetiredTermFound, "legacy-name", "docs/guide.md", intPtr(3), intPtr(20))
		wantSummary := Summary{
			ScanComplete:        true,
			SourceFilesScanned:  1,
			RetiredTermsChecked: 1,
			ProbesChecked:       1,
			MatchesDetected:     1,
			FindingCount:        1,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("unused-exception", func(t *testing.T) {
		dir := filepath.Join("testdata", "unused-exception")
		result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: dir})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || ExitCode(result) != 1 {
			t.Fatalf("status=%q exit=%d, want findings/1", result.Status, ExitCode(result))
		}
		if len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one finding", result.Findings, result.Errors)
		}
		assertFinding(t, result.Findings[0], FindingUnusedException, "legacy-name", "docs/guide.md", nil, nil)
		wantSummary := Summary{
			ScanComplete:        true,
			SourceFilesScanned:  1,
			RetiredTermsChecked: 1,
			ProbesChecked:       1,
			ExceptionsTotal:     1,
			FindingCount:        1,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})
}

func TestRunConfigUnreadable(t *testing.T) {
	base := t.TempDir()
	result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 1 {
		t.Fatalf("errors=%+v, want one config_unreadable", result.Errors)
	}
	item := result.Errors[0]
	if item.Kind != ErrorConfigUnreadable || item.Path != nil || item.Selector != nil || item.TermID != nil {
		t.Errorf("error=%+v, want config_unreadable with null path/selector/term_id", item)
	}
	if item.Message == "" {
		t.Error("error message is empty")
	}
	assertNoMachinePath(t, item.Message, base)

	directoryConfig := filepath.Join(base, "config-dir")
	if err := os.MkdirAll(directoryConfig, 0o755); err != nil {
		t.Fatalf("mkdir config-dir: %v", err)
	}
	result, err = Run(Options{ConfigPath: "config-dir", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run(directory config) error: %v", err)
	}
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorConfigUnreadable {
		t.Fatalf("errors=%+v, want config_unreadable", result.Errors)
	}
}

func TestRunInvalidConfigurationStopsBeforeProbesAndRoot(t *testing.T) {
	base := t.TempDir()
	config := defaultRunConfig()
	config["schema_version"] = "wrong-version"
	config["root"] = "missing-configured-root"
	setScope(config, []string{"missing/**"})
	config["retired"] = []any{runTerm("legacy-name", "legacy-name", "word", true, "does-not-match")}
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)

	result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 1 {
		t.Fatalf("errors=%+v, want only invalid_configuration", result.Errors)
	}
	item := result.Errors[0]
	if item.Kind != ErrorInvalidConfiguration || item.Path != nil || item.Selector != nil || item.TermID != nil {
		t.Errorf("error=%+v, want invalid_configuration with null details", item)
	}
	if item.Message == "" {
		t.Error("error message is empty")
	}
	assertNoMachinePath(t, item.Message, base)
}

func TestRunInvalidSelectorCarriesOriginalSelector(t *testing.T) {
	tests := []struct {
		name     string
		config   map[string]any
		selector string
	}{
		{
			name: "invalid include selector",
			config: func() map[string]any {
				config := defaultRunConfig()
				setScope(config, []string{"../docs/**"})
				return config
			}(),
			selector: "../docs/**",
		},
		{
			name: "invalid exclude selector",
			config: func() map[string]any {
				config := defaultRunConfig()
				setScope(config, []string{"docs/**"}, excludeRule("../archive/**", "invalid selector"))
				return config
			}(),
			selector: "../archive/**",
		},
		{
			name: "NUL include selector",
			config: func() map[string]any {
				config := defaultRunConfig()
				setScope(config, []string{"docs/\x00/**"})
				return config
			}(),
			selector: "docs/\x00/**",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			base := t.TempDir()
			writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), test.config)
			writeRunFile(t, base, "docs/guide.md", "clean\n")

			result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
			if err != nil {
				t.Fatalf("Run error: %v", err)
			}
			assertErrorSummaryShape(t, result)
			if len(result.Errors) != 1 {
				t.Fatalf("errors=%+v, want one", result.Errors)
			}
			item := result.Errors[0]
			if item.Kind != ErrorInvalidConfiguration {
				t.Errorf("kind=%q, want invalid_configuration", item.Kind)
			}
			if item.Path != nil || item.TermID != nil {
				t.Errorf("path/term_id=%v/%v, want null/null", item.Path, item.TermID)
			}
			if item.Selector == nil || *item.Selector != test.selector {
				t.Fatalf("selector=%v, want %q", item.Selector, test.selector)
			}
			assertNoMachinePath(t, item.Message, base)
		})
	}
}

func TestRunInvalidJSONConfig(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, ".groundwork/docs-consistency.json", `{"schema_version": "groundwork-docs-consistency-config-v1",`)
	result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInvalidConfiguration {
		t.Fatalf("errors=%+v, want invalid_configuration", result.Errors)
	}
	if result.Errors[0].Selector != nil || result.Errors[0].Path != nil || result.Errors[0].TermID != nil {
		t.Errorf("error=%+v, want null details", result.Errors[0])
	}
}

func TestRunProbeMetaGuardFailures(t *testing.T) {
	base := t.TempDir()
	config := defaultRunConfig()
	config["root"] = "missing-configured-root"
	setScope(config, []string{"missing/**"})
	config["retired"] = []any{
		runTerm("good-entry", "good-term", "word", false, "good-term", "GOOD-TERM"),
		runTerm("bad-one", "bad-one", "word", true, "bad-one", "bad-onex"),
		runTerm("bad-two", "bad-two", "word", true, "bad-two", "xbad-two"),
		runTerm("case-term", "CaseTerm", "word", true, "caseterm"),
	}
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)

	result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 3 {
		t.Fatalf("errors=%+v, want one per failing retired entry", result.Errors)
	}
	wantTermIDs := []string{"bad-one", "bad-two", "case-term"}
	for index, item := range result.Errors {
		if item.Kind != ErrorProbeNotMatched {
			t.Errorf("errors[%d].kind=%q, want probe_not_matched", index, item.Kind)
		}
		if item.Path != nil || item.Selector != nil {
			t.Errorf("errors[%d] path/selector=%v/%v, want null/null", index, item.Path, item.Selector)
		}
		if item.TermID == nil || *item.TermID != wantTermIDs[index] {
			t.Errorf("errors[%d].term_id=%v, want %q", index, item.TermID, wantTermIDs[index])
		}
		if item.Message == "" {
			t.Errorf("errors[%d].message is empty", index)
		}
	}
}

func TestRunProbeWordBoundaryFailure(t *testing.T) {
	base := t.TempDir()
	config := defaultRunConfig()
	config["retired"] = []any{runTerm("cat-term", "cat", "word", true, "scatter")}
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)
	writeRunFile(t, base, "docs/guide.md", "cat\n")

	result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorProbeNotMatched ||
		result.Errors[0].TermID == nil || *result.Errors[0].TermID != "cat-term" {
		t.Fatalf("errors=%+v, want probe_not_matched for cat-term", result.Errors)
	}
}

func TestRunProbeSuccessCountsAndDoesNotScanProbes(t *testing.T) {
	base := t.TempDir()
	config := defaultRunConfig()
	config["retired"] = []any{
		runTerm("legacy-name", "legacy-name", "word", false, "legacy-name", "LEGACY-NAME"),
		runTerm("old-term", "old-term", "substring", true, "prefix old-term suffix"),
	}
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)
	writeRunFile(t, base, "docs/guide.md", "nothing relevant here\n")

	result := runDefaultProject(t, base, config)
	if result.Status != StatusClean || ExitCode(result) != 0 {
		t.Fatalf("status=%q exit=%d, want clean/0", result.Status, ExitCode(result))
	}
	if len(result.Findings) != 0 || len(result.Errors) != 0 {
		t.Fatalf("findings=%+v errors=%+v, want none", result.Findings, result.Errors)
	}
	want := Summary{
		ScanComplete:        true,
		SourceFilesScanned:  1,
		RetiredTermsChecked: 2,
		ProbesChecked:       3,
	}
	if result.Summary != want {
		t.Errorf("summary=%+v, want %+v", result.Summary, want)
	}
}
