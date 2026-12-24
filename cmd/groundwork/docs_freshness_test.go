package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type docsFreshnessCLIResult struct {
	SchemaVersion string `json:"schema_version"`
	Status        string `json:"status"`
	Findings      []struct {
		Kind    string  `json:"kind"`
		Path    string  `json:"path"`
		Line    *int    `json:"line"`
		Column  *int    `json:"column"`
		Source  *string `json:"source"`
		Target  *string `json:"target"`
		Message string  `json:"message"`
	} `json:"findings"`
	Errors []struct {
		Kind    string  `json:"kind"`
		Path    *string `json:"path"`
		Source  *string `json:"source"`
		Message string  `json:"message"`
	} `json:"errors"`
	Summary docsFreshnessSummary `json:"summary"`
}

type docsFreshnessSummary struct {
	ScanComplete             bool `json:"scan_complete"`
	SourcesChecked           int  `json:"sources_checked"`
	HeaderClaimsChecked      int  `json:"header_claims_checked"`
	NavigationTablesChecked  int  `json:"navigation_tables_checked"`
	NavigationTargetsChecked int  `json:"navigation_targets_checked"`
	FindingCount             int  `json:"finding_count"`
	ErrorCount               int  `json:"error_count"`
}

func docsFreshnessCLIConfig() map[string]any {
	return map[string]any{
		"schema_version": "groundwork-docs-freshness-config-v1",
		"root":           "..",
		"sources": []any{
			map[string]any{"id": "release-version", "kind": "trimmed_file", "path": "VERSION"},
		},
		"header_claims": []any{
			map[string]any{"path": "docs/guide.md", "template": "**Версия:** {value}", "source": "release-version"},
		},
		"navigation_tables": []any{},
	}
}

func decodeDocsFreshnessCLIResult(t *testing.T, stdout string) docsFreshnessCLIResult {
	t.Helper()
	var result docsFreshnessCLIResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("stdout is not valid docs.freshness JSON: %v\n%s", err, stdout)
	}
	return result
}

func docsFreshnessFixtureConfig(name string) string {
	return filepath.Join("..", "..", "internal", "checks", "docsfreshness", "testdata", name, ".groundwork", "docs-freshness.json")
}

func assertDocsFreshnessNoMachinePath(t *testing.T, text string, directories ...string) {
	t.Helper()
	for _, directory := range directories {
		if directory == "" {
			continue
		}
		for _, variant := range []string{directory, filepath.ToSlash(directory), strings.ReplaceAll(directory, `\`, `\\`)} {
			if variant != "" && strings.Contains(text, variant) {
				t.Errorf("output contains machine-specific path %q:\n%s", variant, text)
			}
		}
	}
}

func assertDocsFreshnessErrorResult(t *testing.T, result docsFreshnessCLIResult, wantKind string, wantErrors int) {
	t.Helper()
	if result.SchemaVersion != "groundwork-docs-freshness-result-v1" || result.Status != "error" {
		t.Errorf("header=(%q, %q), want error result", result.SchemaVersion, result.Status)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Errorf("findings=%+v, want empty non-nil", result.Findings)
	}
	if result.Errors == nil || len(result.Errors) != wantErrors {
		t.Fatalf("errors=%+v, want %d errors", result.Errors, wantErrors)
	}
	for index, item := range result.Errors {
		if item.Kind != wantKind || item.Message == "" {
			t.Errorf("errors[%d]=%+v, want kind %q with non-empty message", index, item, wantKind)
		}
	}
	wantSummary := docsFreshnessSummary{ScanComplete: false, ErrorCount: wantErrors}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}
}

func TestDocsFreshnessRootHelpAndUsage(t *testing.T) {
	code, stdout, stderr := runCLI(t, "help")
	if code != 0 || stderr != "" {
		t.Fatalf("help code=%d stderr=%q, want 0/empty", code, stderr)
	}
	for _, want := range []string{"groundwork docs.freshness", "Check declared header claims and navigation targets."} {
		if !strings.Contains(stdout, want) {
			t.Errorf("root help missing %q:\n%s", want, stdout)
		}
	}

	for _, helpArg := range []string{"--help", "-h"} {
		code, stdout, stderr = runCLI(t, "docs.freshness", helpArg)
		if code != 0 || stderr != "" {
			t.Fatalf("docs.freshness %s code=%d stderr=%q, want 0/empty", helpArg, code, stderr)
		}
		for _, want := range []string{"groundwork docs.freshness", "--config", "--root", "--output", "--pretty", "Exit codes:"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("docs.freshness %s help missing %q:\n%s", helpArg, want, stdout)
			}
		}
	}
}

func TestDocsFreshnessUsageErrors(t *testing.T) {
	cases := [][]string{
		{"docs.freshness", "--nope"},
		{"docs.freshness", "--config"},
		{"docs.freshness", "--root"},
		{"docs.freshness", "--output"},
		{"docs.freshness", "extra"},
		{"docs.freshness", "--pretty", "extra"},
	}
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			base := t.TempDir()
			t.Chdir(base)
			code, stdout, stderr := runCLI(t, args...)
			if code != 2 {
				t.Errorf("code=%d, want 2", code)
			}
			if stdout != "" {
				t.Errorf("stdout=%q, want empty", stdout)
			}
			if !strings.Contains(stderr, "groundwork docs.freshness") {
				t.Errorf("stderr=%q, want docs.freshness diagnostic", stderr)
			}
		})
	}
}

func TestDocsFreshnessDefaultConfigAndExplicitOverride(t *testing.T) {
	base := t.TempDir()
	writeDocsCLIFile(t, base, "VERSION", "0.4.0\n")
	writeDocsCLIFile(t, base, "docs/guide.md", "**Версия:** 0.4.0\n")
	writeDocsCLIJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), docsFreshnessCLIConfig())
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "docs.freshness")
	if code != 0 || stderr != "" {
		t.Fatalf("code=%d stderr=%q stdout=%q, want 0/empty", code, stderr, stdout)
	}
	if !strings.HasSuffix(stdout, "\n") {
		t.Error("compact output does not end with newline")
	}
	body := strings.TrimSuffix(stdout, "\n")
	if strings.ContainsAny(body, "\r\n") {
		t.Errorf("compact output contains inner newlines:\n%s", stdout)
	}
	if !strings.HasPrefix(body, `{"schema_version":"groundwork-docs-freshness-result-v1",`) {
		t.Errorf("unexpected compact prefix:\n%s", stdout)
	}
	result := decodeDocsFreshnessCLIResult(t, stdout)
	if result.SchemaVersion != "groundwork-docs-freshness-result-v1" || result.Status != "clean" {
		t.Errorf("header=(%q, %q), want result v1 clean", result.SchemaVersion, result.Status)
	}
	if result.Findings == nil || result.Errors == nil {
		t.Errorf("arrays must decode as empty slices, not missing: %+v", result)
	}
	if len(result.Findings) != 0 || len(result.Errors) != 0 {
		t.Errorf("result=%+v, want empty findings and errors", result)
	}
	wantSummary := docsFreshnessSummary{
		ScanComplete:        true,
		SourcesChecked:      1,
		HeaderClaimsChecked: 1,
	}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}

	// Explicit --config takes priority over a broken default config.
	writeDocsCLIFile(t, base, ".groundwork/docs-freshness.json", "{broken")
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "clean.json"), docsFreshnessCLIConfig())
	code, stdout, stderr = runCLI(t, "docs.freshness", "--config", "configs/clean.json")
	if code != 0 || stderr != "" {
		t.Fatalf("explicit config code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}
	if decodeDocsFreshnessCLIResult(t, stdout).Status != "clean" {
		t.Errorf("explicit config status not clean:\n%s", stdout)
	}
	code, stdout, stderr = runCLI(t, "docs.freshness")
	if code != 2 || stderr != "" {
		t.Fatalf("broken default code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	broken := decodeDocsFreshnessCLIResult(t, stdout)
	assertDocsFreshnessErrorResult(t, broken, "invalid_configuration", 1)
	if broken.Errors[0].Path != nil || broken.Errors[0].Source != nil {
		t.Errorf("invalid_configuration error=%+v, want null path/source", broken.Errors[0])
	}

	// No upward search: the default config in the parent directory is not
	// discovered from a child directory.
	subdir := filepath.Join(base, "child")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatalf("mkdir child: %v", err)
	}
	t.Chdir(subdir)
	code, stdout, stderr = runCLI(t, "docs.freshness")
	if code != 2 || stderr != "" {
		t.Fatalf("missing default code=%d stderr=%q stdout=%q, want config error/2", code, stderr, stdout)
	}
	missing := decodeDocsFreshnessCLIResult(t, stdout)
	assertDocsFreshnessErrorResult(t, missing, "config_unreadable", 1)
}

func TestDocsFreshnessRootResolutionAndFlagPrecedence(t *testing.T) {
	base := t.TempDir()
	writeDocsCLIFile(t, base, "project/VERSION", "0.4.0\n")
	writeDocsCLIFile(t, base, "project/docs/guide.md", "**Версия:** 0.4.0\n")
	writeDocsCLIFile(t, base, "plain.txt", "not a directory\n")

	config := docsFreshnessCLIConfig()
	config["root"] = "../project"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "docs.json"), config)

	missingRoot := docsFreshnessCLIConfig()
	missingRoot["root"] = "missing-configured-root"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "missing-root.json"), missingRoot)

	fileRoot := docsFreshnessCLIConfig()
	fileRoot["root"] = "../plain.txt"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "file-root.json"), fileRoot)

	invalidRoot := docsFreshnessCLIConfig()
	invalidRoot["root"] = "/absolute"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "invalid-root.json"), invalidRoot)
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "docs.freshness", "--config", "configs/docs.json")
	if code != 0 || stderr != "" {
		t.Fatalf("config root code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}
	if result := decodeDocsFreshnessCLIResult(t, stdout); result.Status != "clean" || result.Summary.SourcesChecked != 1 {
		t.Errorf("config root result=%+v, want clean sources=1", result)
	}

	code, stdout, stderr = runCLI(t, "docs.freshness", "--config", filepath.Join(base, "configs", "docs.json"))
	if code != 0 || stderr != "" {
		t.Fatalf("absolute config path code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}

	for _, rootArg := range []string{"project", filepath.Join(base, "project")} {
		code, stdout, stderr = runCLI(t, "docs.freshness", "--config", "configs/missing-root.json", "--root", rootArg)
		if code != 0 || stderr != "" {
			t.Fatalf("--root %q code=%d stderr=%q stdout=%q, want clean/0", rootArg, code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		if result.Status != "clean" || result.Summary.SourcesChecked != 1 || result.Summary.HeaderClaimsChecked != 1 {
			t.Errorf("--root %q result=%+v, want clean sources=1 claims=1", rootArg, result)
		}
	}

	code, stdout, stderr = runCLI(t, "docs.freshness", "--config", "configs/invalid-root.json", "--root", "project")
	if code != 2 || stderr != "" {
		t.Fatalf("invalid config root with --root code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	result := decodeDocsFreshnessCLIResult(t, stdout)
	assertDocsFreshnessErrorResult(t, result, "invalid_configuration", 1)

	for _, args := range [][]string{
		{"docs.freshness", "--config", "configs/file-root.json"},
		{"docs.freshness", "--config", "configs/missing-root.json", "--root", "plain.txt"},
	} {
		code, stdout, stderr = runCLI(t, args...)
		if code != 2 || stderr != "" {
			t.Fatalf("%v code=%d stderr=%q stdout=%q, want error result/2", args, code, stderr, stdout)
		}
		result = decodeDocsFreshnessCLIResult(t, stdout)
		assertDocsFreshnessErrorResult(t, result, "root_invalid", 1)
		assertDocsFreshnessNoMachinePath(t, stdout, base)
	}
}

func TestDocsFreshnessExitCodesAndFixtures(t *testing.T) {
	t.Run("clean fixture exits 0", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", docsFreshnessFixtureConfig("clean"))
		if code != 0 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 0/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		if result.SchemaVersion != "groundwork-docs-freshness-result-v1" || result.Status != "clean" ||
			len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Errorf("result=%+v, want clean result", result)
		}
		wantSummary := docsFreshnessSummary{
			ScanComplete:             true,
			SourcesChecked:           3,
			HeaderClaimsChecked:      3,
			NavigationTablesChecked:  1,
			NavigationTargetsChecked: 2,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("stale-claim fixture exits 1", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", docsFreshnessFixtureConfig("stale-claim"))
		if code != 1 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		if result.Status != "findings" || len(result.Findings) != 1 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want one finding", result)
		}
		finding := result.Findings[0]
		if finding.Kind != "stale_header_claim" || finding.Path != "PROJECT.md" || finding.Line != nil ||
			finding.Column != nil || finding.Source == nil || *finding.Source != "release-version" ||
			finding.Target != nil || finding.Message == "" {
			t.Errorf("finding=%+v, want stale_header_claim for PROJECT.md from release-version", finding)
		}
		wantSummary := docsFreshnessSummary{
			ScanComplete:        true,
			SourcesChecked:      1,
			HeaderClaimsChecked: 2,
			FindingCount:        1,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("navigation fixture exits 1", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", docsFreshnessFixtureConfig("navigation"))
		if code != 1 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		if result.Status != "findings" || len(result.Errors) != 0 || len(result.Findings) != 3 {
			t.Fatalf("result=%+v, want three findings", result)
		}
		want := []struct {
			kind   string
			line   int
			column int
			target string
		}{
			{"missing_navigation_target", 8, 2, "docs/missing.md"},
			{"invalid_navigation_target", 9, 2, ""},
			{"invalid_navigation_target", 10, 2, ""},
		}
		for index, expected := range want {
			finding := result.Findings[index]
			if finding.Kind != expected.kind || finding.Path != "docs/guide.md" ||
				finding.Line == nil || *finding.Line != expected.line ||
				finding.Column == nil || *finding.Column != expected.column ||
				finding.Source != nil || finding.Message == "" {
				t.Errorf("findings[%d]=%+v, want kind=%q path=docs/guide.md line=%d column=%d source=null",
					index, finding, expected.kind, expected.line, expected.column)
			}
			if expected.target == "" {
				if finding.Target != nil {
					t.Errorf("findings[%d].target=%q, want null", index, *finding.Target)
				}
			} else if finding.Target == nil || *finding.Target != expected.target {
				t.Errorf("findings[%d].target=%v, want %q", index, finding.Target, expected.target)
			}
		}
		wantSummary := docsFreshnessSummary{
			ScanComplete:             true,
			NavigationTablesChecked:  1,
			NavigationTargetsChecked: 6,
			FindingCount:             3,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("sources fixture exits 0", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", docsFreshnessFixtureConfig("sources"))
		if code != 0 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 0/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		if result.Status != "clean" || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Errorf("result=%+v, want clean", result)
		}
		wantSummary := docsFreshnessSummary{ScanComplete: true, SourcesChecked: 3, HeaderClaimsChecked: 3}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("missing-input fixture exits 2", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", docsFreshnessFixtureConfig("missing-input"))
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		assertDocsFreshnessErrorResult(t, result, "input_unreadable", 3)
		wantPaths := []string{"PROJECT.md", "VERSION", "docs/guide.md"}
		for index, wantPath := range wantPaths {
			item := result.Errors[index]
			if item.Path == nil || *item.Path != wantPath || item.Source != nil {
				t.Errorf("errors[%d]=%+v, want path %q source null", index, item, wantPath)
			}
		}
	})

	t.Run("source-unavailable fixture exits 2", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", docsFreshnessFixtureConfig("source-unavailable"))
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		assertDocsFreshnessErrorResult(t, result, "source_value_unavailable", 2)
		want := []struct{ path, source string }{{"EMPTY.txt", "empty-trim"}, {"NOTES.md", "no-date"}}
		for index, expected := range want {
			item := result.Errors[index]
			if item.Path == nil || *item.Path != expected.path || item.Source == nil || *item.Source != expected.source {
				t.Errorf("errors[%d]=%+v, want path %q source %q", index, item, expected.path, expected.source)
			}
		}
	})

	t.Run("bad-table fixture exits 2", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", docsFreshnessFixtureConfig("bad-table"))
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		assertDocsFreshnessErrorResult(t, result, "navigation_table_invalid", 2)
		wantPaths := []string{"docs/guide.md", "docs/other.md"}
		for index, wantPath := range wantPaths {
			item := result.Errors[index]
			if item.Path == nil || *item.Path != wantPath || item.Source != nil {
				t.Errorf("errors[%d]=%+v, want path %q source null", index, item, wantPath)
			}
		}
	})

	t.Run("missing config exits 2 with JSON result", func(t *testing.T) {
		base := t.TempDir()
		t.Chdir(base)
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", "missing.json")
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		assertDocsFreshnessErrorResult(t, result, "config_unreadable", 1)
		assertDocsFreshnessNoMachinePath(t, stdout, base)
	})

	t.Run("invalid config exits 2 with JSON result", func(t *testing.T) {
		base := t.TempDir()
		writeDocsCLIFile(t, base, "config.json", "{invalid")
		t.Chdir(base)
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", "config.json")
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		assertDocsFreshnessErrorResult(t, result, "invalid_configuration", 1)
		assertDocsFreshnessNoMachinePath(t, stdout, base)
	})

	t.Run("root invalid exits 2 with JSON result", func(t *testing.T) {
		base := t.TempDir()
		config := docsFreshnessCLIConfig()
		config["root"] = "missing-root"
		writeDocsCLIJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), config)
		t.Chdir(base)
		code, stdout, stderr := runCLI(t, "docs.freshness")
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsFreshnessCLIResult(t, stdout)
		assertDocsFreshnessErrorResult(t, result, "root_invalid", 1)
		assertDocsFreshnessNoMachinePath(t, stdout, base)
	})
}

func TestDocsFreshnessPrettyAndOutputFile(t *testing.T) {
	claimConfig := docsFreshnessFixtureConfig("stale-claim")
	compactCode, compactStdout, compactStderr := runCLI(t, "docs.freshness", "--config", claimConfig)
	if compactCode != 1 || compactStderr != "" {
		t.Fatalf("compact run code=%d stderr=%q, want 1/empty", compactCode, compactStderr)
	}

	code, prettyStdout, stderr := runCLI(t, "docs.freshness", "--config", claimConfig, "--pretty")
	if code != 1 || stderr != "" {
		t.Fatalf("pretty run code=%d stderr=%q, want 1/empty", code, stderr)
	}
	if !strings.HasPrefix(prettyStdout, "{\n  \"schema_version\": \"groundwork-docs-freshness-result-v1\",\n") {
		t.Errorf("pretty prefix unexpected:\n%s", prettyStdout)
	}
	if !strings.Contains(prettyStdout, "\n  \"status\": \"findings\",\n") {
		t.Errorf("pretty output missing two-space status:\n%s", prettyStdout)
	}
	if strings.ContainsRune(prettyStdout, '\t') {
		t.Error("pretty output contains tabs")
	}
	var compactValue, prettyValue any
	if err := json.Unmarshal([]byte(compactStdout), &compactValue); err != nil {
		t.Fatalf("unmarshal compact: %v", err)
	}
	if err := json.Unmarshal([]byte(prettyStdout), &prettyValue); err != nil {
		t.Fatalf("unmarshal pretty: %v", err)
	}
	if !reflect.DeepEqual(compactValue, prettyValue) {
		t.Error("pretty and compact JSON values differ")
	}

	t.Run("output file for findings", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "result.json")
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", claimConfig, "--output", outPath)
		if code != 1 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 1/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read output file: %v", err)
		}
		if string(data) != compactStdout {
			t.Errorf("output file differs from compact stdout:\nfile=%s\nstdout=%s", data, compactStdout)
		}
	})

	t.Run("pretty output file", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "result.json")
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", claimConfig, "--pretty", "--output", outPath)
		if code != 1 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 1/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read output file: %v", err)
		}
		if string(data) != prettyStdout {
			t.Errorf("pretty output file differs from pretty stdout:\nfile=%s\nstdout=%s", data, prettyStdout)
		}
	})

	t.Run("output file for clean result", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "clean.json")
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", docsFreshnessFixtureConfig("clean"), "--output", outPath)
		if code != 0 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 0/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read output file: %v", err)
		}
		result := decodeDocsFreshnessCLIResult(t, string(data))
		if result.Status != "clean" {
			t.Errorf("output file status=%q, want clean", result.Status)
		}
	})

	t.Run("output file for error result", func(t *testing.T) {
		base := t.TempDir()
		outPath := filepath.Join(base, "error.json")
		t.Chdir(base)
		code, stdout, stderr := runCLI(t, "docs.freshness", "--config", "missing.json", "--output", outPath)
		if code != 2 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read error output file: %v", err)
		}
		result := decodeDocsFreshnessCLIResult(t, string(data))
		assertDocsFreshnessErrorResult(t, result, "config_unreadable", 1)
		assertDocsFreshnessNoMachinePath(t, string(data), base)
	})
}

func TestDocsFreshnessOutputWriteFailure(t *testing.T) {
	base := t.TempDir()
	writeDocsCLIFile(t, base, "VERSION", "0.4.0\n")
	writeDocsCLIFile(t, base, "docs/guide.md", "**Версия:** 0.4.0\n")
	writeDocsCLIJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), docsFreshnessCLIConfig())
	t.Chdir(base)

	assertNoFreshnessTempFiles := func(t *testing.T) {
		t.Helper()
		err := filepath.WalkDir(base, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !entry.IsDir() && strings.HasPrefix(entry.Name(), ".groundwork-tmp-") {
				t.Errorf("leftover temporary file %q after failed output write", path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk base dir: %v", err)
		}
	}

	missingDir := filepath.Join(base, "missing-dir", "result.json")
	code, stdout, stderr := runCLI(t, "docs.freshness", "--output", missingDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("missing output dir code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "docs.freshness") {
		t.Errorf("stderr=%q, want docs.freshness diagnostic", stderr)
	}
	if _, err := os.Stat(missingDir); !os.IsNotExist(err) {
		t.Errorf("missing output path unexpectedly exists after failure (err=%v)", err)
	}
	assertNoFreshnessTempFiles(t)

	outDir := filepath.Join(base, "outdir")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir outdir: %v", err)
	}
	code, stdout, stderr = runCLI(t, "docs.freshness", "--output", outDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("output is directory code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	assertNoFreshnessTempFiles(t)

	// A finding run must still report exit 2 when the output cannot be written.
	code, stdout, stderr = runCLI(t, "docs.freshness", "--config", docsFreshnessFixtureConfig("stale-claim"), "--output", missingDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("findings with write failure code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	assertNoFreshnessTempFiles(t)
}

func TestDocsFreshnessOutputCollisionDoesNotOverwriteInputs(t *testing.T) {
	base := t.TempDir()
	versionContent := "0.4.0\n"
	guideContent := "# Guide\n\n**Версия:** 0.4.0\n\n## Links\n\n| A | B |\n|---|---|\n| Other | docs/other.md |\n| Missing | docs/missing.md |\n"
	otherContent := "other\n"
	writeDocsCLIFile(t, base, "VERSION", versionContent)
	writeDocsCLIFile(t, base, "docs/guide.md", guideContent)
	writeDocsCLIFile(t, base, "docs/other.md", otherContent)
	config := docsFreshnessCLIConfig()
	config["header_claims"] = []any{
		map[string]any{"path": "docs/guide.md", "template": "**Версия:** {value}", "source": "release-version"},
	}
	config["navigation_tables"] = []any{
		map[string]any{"path": "docs/guide.md", "section": "Links", "column": 2},
	}
	configPath := filepath.Join(base, ".groundwork", "docs-freshness.json")
	writeDocsCLIJSON(t, configPath, config)
	configData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	t.Chdir(base)

	collisions := []struct {
		name      string
		output    string
		protected string
		original  string
	}{
		{"config path", ".groundwork/docs-freshness.json", configPath, string(configData)},
		{"absolute config path", configPath, configPath, string(configData)},
		{"source", "VERSION", filepath.Join(base, "VERSION"), versionContent},
		{"source alias", "./VERSION", filepath.Join(base, "VERSION"), versionContent},
		{"source denormalized", "docs/../VERSION", filepath.Join(base, "VERSION"), versionContent},
		{"claim and table input", "docs/guide.md", filepath.Join(base, "docs", "guide.md"), guideContent},
		{"input alias", "./docs//guide.md", filepath.Join(base, "docs", "guide.md"), guideContent},
		{"input absolute", filepath.Join(base, "docs", "guide.md"), filepath.Join(base, "docs", "guide.md"), guideContent},
		{"normalized target", "docs/other.md", filepath.Join(base, "docs", "other.md"), otherContent},
		{"normalized target alias", "./docs//other.md", filepath.Join(base, "docs", "other.md"), otherContent},
	}
	for _, test := range collisions {
		t.Run(test.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, "docs.freshness", "--output", test.output)
			if code != 2 || stdout != "" || stderr == "" {
				t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
			}
			data, err := os.ReadFile(test.protected)
			if err != nil {
				t.Fatalf("read protected file: %v", err)
			}
			if string(data) != test.original {
				t.Errorf("protected file changed:\n got=%q\nwant=%q", string(data), test.original)
			}
		})
	}

	t.Run("missing normalized target", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.freshness", "--output", "docs/missing.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		if _, err := os.Stat(filepath.Join(base, "docs", "missing.md")); !os.IsNotExist(err) {
			t.Errorf("missing target was created by --output (err=%v)", err)
		}
	})

	t.Run("hard link alias to source", func(t *testing.T) {
		alias := filepath.Join(base, "version-alias.txt")
		if err := os.Link(filepath.Join(base, "VERSION"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "docs.freshness", "--output", "version-alias.txt")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(alias)
		if err != nil {
			t.Fatalf("read alias: %v", err)
		}
		if string(data) != versionContent {
			t.Errorf("source hard-link alias overwritten: %q", string(data))
		}
	})

	t.Run("hard link alias to navigation target", func(t *testing.T) {
		alias := filepath.Join(base, "target-alias.md")
		if err := os.Link(filepath.Join(base, "docs", "other.md"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "docs.freshness", "--output", "target-alias.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(alias)
		if err != nil {
			t.Fatalf("read alias: %v", err)
		}
		if string(data) != otherContent {
			t.Errorf("target hard-link alias overwritten: %q", string(data))
		}
	})

	t.Run("symlink alias to declared input", func(t *testing.T) {
		alias := filepath.Join(base, "guide-alias.md")
		if err := os.Symlink(filepath.Join(base, "docs", "guide.md"), alias); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "docs.freshness", "--output", "guide-alias.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(alias)
		if err != nil {
			t.Fatalf("read alias: %v", err)
		}
		if string(data) != guideContent {
			t.Errorf("input symlink alias overwritten: %q", string(data))
		}
	})

	t.Run("collision with invalid config preserves config", func(t *testing.T) {
		invalidBase := t.TempDir()
		invalidPath := filepath.Join(invalidBase, ".groundwork", "docs-freshness.json")
		writeDocsCLIFile(t, invalidBase, ".groundwork/docs-freshness.json", "{invalid")
		t.Chdir(invalidBase)
		code, stdout, stderr := runCLI(t, "docs.freshness", "--output", ".groundwork/docs-freshness.json")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(invalidPath)
		if err != nil {
			t.Fatalf("read invalid config: %v", err)
		}
		if string(data) != "{invalid" {
			t.Errorf("invalid config overwritten: %q", string(data))
		}
	})

	t.Run("declared input collision wins over root_invalid", func(t *testing.T) {
		rootBase := t.TempDir()
		rootConfig := docsFreshnessCLIConfig()
		rootConfig["root"] = "../missing-root"
		writeDocsCLIJSON(t, filepath.Join(rootBase, ".groundwork", "docs-freshness.json"), rootConfig)
		t.Chdir(rootBase)
		code, stdout, stderr := runCLI(t, "docs.freshness", "--output", "missing-root/VERSION")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
	})

	t.Run("collision wins over root_invalid via --root", func(t *testing.T) {
		rootBase := t.TempDir()
		writeDocsCLIJSON(t, filepath.Join(rootBase, ".groundwork", "docs-freshness.json"), docsFreshnessCLIConfig())
		t.Chdir(rootBase)
		code, stdout, stderr := runCLI(t, "docs.freshness", "--root", "missing-root", "--output", "missing-root/VERSION")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
	})
}

func TestDocsFreshnessDogfoodConfig(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	t.Chdir(repoRoot)

	code, stdout, stderr := runCLI(t, "docs.freshness")
	if code != 0 || stderr != "" {
		t.Fatalf("dogfood code=%d stderr=%q stdout=%s", code, stderr, stdout)
	}
	result := decodeDocsFreshnessCLIResult(t, stdout)
	if result.SchemaVersion != "groundwork-docs-freshness-result-v1" || result.Status != "clean" {
		t.Fatalf("dogfood result header=(%q, %q), want clean result", result.SchemaVersion, result.Status)
	}
	if len(result.Findings) != 0 || len(result.Errors) != 0 {
		t.Fatalf("dogfood findings=%+v errors=%+v, want none", result.Findings, result.Errors)
	}
	wantSummary := docsFreshnessSummary{
		ScanComplete:             true,
		SourcesChecked:           3,
		HeaderClaimsChecked:      3,
		NavigationTablesChecked:  2,
		NavigationTargetsChecked: 4,
		FindingCount:             0,
		ErrorCount:               0,
	}
	if result.Summary != wantSummary {
		t.Errorf("dogfood summary=%+v, want %+v", result.Summary, wantSummary)
	}
	assertDocsFreshnessNoMachinePath(t, stdout, repoRoot)
}
