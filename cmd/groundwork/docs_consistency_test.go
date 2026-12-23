package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type docsCLIResult struct {
	SchemaVersion string `json:"schema_version"`
	Status        string `json:"status"`
	Findings      []struct {
		Kind    string `json:"kind"`
		TermID  string `json:"term_id"`
		Path    string `json:"path"`
		Line    *int   `json:"line"`
		Column  *int   `json:"column"`
		Message string `json:"message"`
	} `json:"findings"`
	Errors []struct {
		Kind     string  `json:"kind"`
		Path     *string `json:"path"`
		Selector *string `json:"selector"`
		TermID   *string `json:"term_id"`
		Message  string  `json:"message"`
	} `json:"errors"`
	ExcludedSources []struct {
		Path      string   `json:"path"`
		Selectors []string `json:"selectors"`
	} `json:"excluded_sources"`
	Summary struct {
		ScanComplete        bool `json:"scan_complete"`
		SourceFilesScanned  int  `json:"source_files_scanned"`
		SourceFilesExcluded int  `json:"source_files_excluded"`
		RetiredTermsChecked int  `json:"retired_terms_checked"`
		ProbesChecked       int  `json:"probes_checked"`
		MatchesDetected     int  `json:"matches_detected"`
		MatchesExcepted     int  `json:"matches_excepted"`
		ExceptionsTotal     int  `json:"exceptions_total"`
		ExceptionsUsed      int  `json:"exceptions_used"`
		FindingCount        int  `json:"finding_count"`
		ErrorCount          int  `json:"error_count"`
	} `json:"summary"`
}

func writeDocsCLIFile(t *testing.T, root, relativePath, content string) string {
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

func writeDocsCLIJSON(t *testing.T, path string, value any) {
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

func docsCLIConfig() map[string]any {
	return map[string]any{
		"schema_version": "groundwork-docs-consistency-config-v1",
		"root":           "..",
		"source_scope": map[string]any{
			"include_selectors": []string{"docs/**"},
			"exclude_selectors": []any{},
		},
		"retired": []any{
			map[string]any{
				"id":             "legacy-name",
				"term":           "legacy-name",
				"reason":         "Removed from the live project vocabulary.",
				"match":          "word",
				"case_sensitive": true,
				"probes":         []string{"legacy-name"},
			},
		},
		"exceptions": []any{},
	}
}

func decodeDocsCLIResult(t *testing.T, stdout string) docsCLIResult {
	t.Helper()
	var result docsCLIResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("stdout is not valid docs.consistency JSON: %v\n%s", err, stdout)
	}
	return result
}

func docsFixtureConfig(name string) string {
	return filepath.Join("..", "..", "internal", "checks", "docsconsistency", "testdata", name, ".groundwork", "docs-consistency.json")
}

func assertDocsCLINoMachinePath(t *testing.T, text string, directories ...string) {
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

func TestDocsConsistencyRootHelpAndUsage(t *testing.T) {
	code, stdout, stderr := runCLI(t, "help")
	if code != 0 || stderr != "" {
		t.Fatalf("help code=%d stderr=%q, want 0/empty", code, stderr)
	}
	if !strings.Contains(stdout, "groundwork docs.consistency") {
		t.Errorf("root help missing docs.consistency command:\n%s", stdout)
	}

	for _, helpArg := range []string{"--help", "-h"} {
		code, stdout, stderr = runCLI(t, "docs.consistency", helpArg)
		if code != 0 || stderr != "" {
			t.Fatalf("docs.consistency %s code=%d stderr=%q, want 0/empty", helpArg, code, stderr)
		}
		for _, want := range []string{"groundwork docs.consistency", "--config", "--root", "--output", "--pretty", "Exit codes:"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("docs.consistency %s help missing %q:\n%s", helpArg, want, stdout)
			}
		}
	}
}

func TestDocsConsistencyUsageErrors(t *testing.T) {
	cases := [][]string{
		{"docs.consistency", "--nope"},
		{"docs.consistency", "--config"},
		{"docs.consistency", "--root"},
		{"docs.consistency", "--output"},
		{"docs.consistency", "extra"},
		{"docs.consistency", "--pretty", "extra"},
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
			if !strings.Contains(stderr, "groundwork docs.consistency") {
				t.Errorf("stderr=%q, want docs.consistency diagnostic", stderr)
			}
		})
	}
}

func TestDocsConsistencyDefaultConfigAndExplicitOverride(t *testing.T) {
	base := t.TempDir()
	writeDocsCLIFile(t, base, "docs/guide.md", "clean\n")
	writeDocsCLIJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), docsCLIConfig())
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "docs.consistency")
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
	if !strings.HasPrefix(body, `{"schema_version":"groundwork-docs-consistency-result-v1",`) {
		t.Errorf("unexpected compact prefix:\n%s", stdout)
	}
	result := decodeDocsCLIResult(t, stdout)
	if result.SchemaVersion != "groundwork-docs-consistency-result-v1" || result.Status != "clean" {
		t.Errorf("header=(%q, %q), want result v1 clean", result.SchemaVersion, result.Status)
	}
	if result.Findings == nil || result.Errors == nil || result.ExcludedSources == nil {
		t.Errorf("arrays must decode as empty slices, not missing: %+v", result)
	}
	if len(result.Findings) != 0 || len(result.Errors) != 0 || len(result.ExcludedSources) != 0 {
		t.Errorf("result=%+v, want empty collections", result)
	}
	if !result.Summary.ScanComplete || result.Summary.SourceFilesScanned != 1 || result.Summary.RetiredTermsChecked != 1 ||
		result.Summary.ProbesChecked != 1 || result.Summary.FindingCount != 0 || result.Summary.ErrorCount != 0 {
		t.Errorf("summary=%+v, want clean scan of one file", result.Summary)
	}

	// Explicit --config takes priority over a broken default config.
	writeDocsCLIFile(t, base, ".groundwork/docs-consistency.json", "{broken")
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "clean.json"), docsCLIConfig())
	code, stdout, stderr = runCLI(t, "docs.consistency", "--config", "configs/clean.json")
	if code != 0 || stderr != "" {
		t.Fatalf("explicit config code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}
	if decodeDocsCLIResult(t, stdout).Status != "clean" {
		t.Errorf("explicit config status not clean:\n%s", stdout)
	}
	code, stdout, stderr = runCLI(t, "docs.consistency")
	if code != 2 || stderr != "" {
		t.Fatalf("broken default code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	broken := decodeDocsCLIResult(t, stdout)
	if broken.Status != "error" || len(broken.Errors) != 1 || broken.Errors[0].Kind != "invalid_configuration" {
		t.Errorf("broken default result=%+v, want invalid_configuration", broken)
	}

	// No upward search: default config in the parent directory is not found
	// from a child directory.
	subdir := filepath.Join(base, "child")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatalf("mkdir child: %v", err)
	}
	t.Chdir(subdir)
	code, stdout, stderr = runCLI(t, "docs.consistency")
	if code != 2 || stderr != "" {
		t.Fatalf("missing default code=%d stderr=%q stdout=%q, want config error/2", code, stderr, stdout)
	}
	missing := decodeDocsCLIResult(t, stdout)
	if missing.Status != "error" || len(missing.Errors) != 1 || missing.Errors[0].Kind != "config_unreadable" {
		t.Errorf("missing default result=%+v, want config_unreadable", missing)
	}
}

func TestDocsConsistencyRootResolutionAndFlagPrecedence(t *testing.T) {
	base := t.TempDir()
	writeDocsCLIFile(t, base, "project/docs/guide.md", "clean\n")
	config := docsCLIConfig()
	config["root"] = "../project"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "docs.json"), config)
	missingRoot := docsCLIConfig()
	missingRoot["root"] = "missing-configured-root"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "missing-root.json"), missingRoot)
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "docs.consistency", "--config", "configs/docs.json")
	if code != 0 || stderr != "" || decodeDocsCLIResult(t, stdout).Summary.SourceFilesScanned != 1 {
		t.Fatalf("config root code=%d stderr=%q stdout=%q, want clean/0 scanned=1", code, stderr, stdout)
	}
	code, stdout, stderr = runCLI(t, "docs.consistency", "--config", filepath.Join(base, "configs", "docs.json"))
	if code != 0 || stderr != "" {
		t.Fatalf("absolute config path code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}

	for _, rootArg := range []string{"project", filepath.Join(base, "project")} {
		code, stdout, stderr = runCLI(t, "docs.consistency", "--config", "configs/missing-root.json", "--root", rootArg)
		if code != 0 || stderr != "" {
			t.Fatalf("--root %q code=%d stderr=%q stdout=%q, want clean/0", rootArg, code, stderr, stdout)
		}
		result := decodeDocsCLIResult(t, stdout)
		if result.Status != "clean" || result.Summary.SourceFilesScanned != 1 {
			t.Errorf("--root %q result=%+v, want clean scanned=1", rootArg, result)
		}
	}

	invalidRoot := docsCLIConfig()
	invalidRoot["root"] = "/absolute"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "invalid-root.json"), invalidRoot)
	code, stdout, stderr = runCLI(t, "docs.consistency", "--config", "configs/invalid-root.json", "--root", "project")
	if code != 2 || stderr != "" {
		t.Fatalf("invalid config root with --root code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	result := decodeDocsCLIResult(t, stdout)
	if result.Status != "error" || len(result.Errors) != 1 || result.Errors[0].Kind != "invalid_configuration" {
		t.Errorf("result=%+v, want invalid_configuration", result)
	}
}

func TestDocsConsistencyExitCodesAndFixtures(t *testing.T) {
	t.Run("clean fixture", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.consistency", "--config", docsFixtureConfig("clean"))
		if code != 0 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 0/empty", code, stderr, stdout)
		}
		result := decodeDocsCLIResult(t, stdout)
		if result.Status != "clean" || len(result.Findings) != 0 || len(result.Errors) != 0 ||
			result.Summary.SourceFilesScanned != 1 || result.Summary.SourceFilesExcluded != 1 ||
			result.Summary.ProbesChecked != 2 || !result.Summary.ScanComplete {
			t.Errorf("result=%+v, want clean fixture summary", result)
		}
		if len(result.ExcludedSources) != 1 || result.ExcludedSources[0].Path != "docs/archive/old.md" {
			t.Errorf("excluded_sources=%+v, want archived file", result.ExcludedSources)
		}
	})

	t.Run("retired fixture exits 1", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.consistency", "--config", docsFixtureConfig("retired"))
		if code != 1 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, stdout)
		}
		result := decodeDocsCLIResult(t, stdout)
		if result.Status != "findings" || len(result.Findings) != 1 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want one finding", result)
		}
		finding := result.Findings[0]
		if finding.Kind != "retired_term_found" || finding.TermID != "legacy-name" || finding.Path != "docs/guide.md" ||
			finding.Line == nil || *finding.Line != 3 || finding.Column == nil || *finding.Column != 20 || finding.Message == "" {
			t.Errorf("finding=%+v, want retired_term_found at 3:20", finding)
		}
		if result.Summary.MatchesDetected != 1 || result.Summary.FindingCount != 1 {
			t.Errorf("summary=%+v, want one detected finding", result.Summary)
		}
	})

	t.Run("unused-exception fixture exits 1", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.consistency", "--config", docsFixtureConfig("unused-exception"))
		if code != 1 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, stdout)
		}
		result := decodeDocsCLIResult(t, stdout)
		if result.Status != "findings" || len(result.Findings) != 1 {
			t.Fatalf("result=%+v, want one finding", result)
		}
		finding := result.Findings[0]
		if finding.Kind != "unused_exception" || finding.TermID != "legacy-name" || finding.Path != "docs/guide.md" ||
			finding.Line != nil || finding.Column != nil || finding.Message == "" {
			t.Errorf("finding=%+v, want unused_exception with null line/column", finding)
		}
		if result.Summary.ExceptionsTotal != 1 || result.Summary.ExceptionsUsed != 0 || result.Summary.FindingCount != 1 {
			t.Errorf("summary=%+v, want unused exception counters", result.Summary)
		}
	})

	t.Run("missing config exits 2 with JSON result", func(t *testing.T) {
		base := t.TempDir()
		t.Chdir(base)
		code, stdout, stderr := runCLI(t, "docs.consistency", "--config", "missing.json")
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsCLIResult(t, stdout)
		if result.Status != "error" || len(result.Errors) != 1 || result.Errors[0].Kind != "config_unreadable" ||
			result.Summary.ScanComplete || result.Summary.ErrorCount != 1 || len(result.Findings) != 0 {
			t.Errorf("result=%+v, want config_unreadable error result", result)
		}
		assertDocsCLINoMachinePath(t, stdout, base)
	})

	t.Run("invalid config exits 2 with JSON result", func(t *testing.T) {
		base := t.TempDir()
		writeDocsCLIFile(t, base, "config.json", "{invalid")
		t.Chdir(base)
		code, stdout, stderr := runCLI(t, "docs.consistency", "--config", "config.json")
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsCLIResult(t, stdout)
		if result.Status != "error" || len(result.Errors) != 1 || result.Errors[0].Kind != "invalid_configuration" {
			t.Errorf("result=%+v, want invalid_configuration", result)
		}
		assertDocsCLINoMachinePath(t, stdout, base)
	})

	t.Run("root invalid exits 2 with JSON result", func(t *testing.T) {
		base := t.TempDir()
		config := docsCLIConfig()
		config["root"] = "missing-root"
		writeDocsCLIJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)
		t.Chdir(base)
		code, stdout, stderr := runCLI(t, "docs.consistency")
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsCLIResult(t, stdout)
		if result.Status != "error" || len(result.Errors) != 1 || result.Errors[0].Kind != "root_invalid" {
			t.Errorf("result=%+v, want root_invalid", result)
		}
		assertDocsCLINoMachinePath(t, stdout, base)
	})
}

func TestDocsConsistencyPrettyAndOutputFile(t *testing.T) {
	retiredConfig := docsFixtureConfig("retired")
	compactCode, compactStdout, compactStderr := runCLI(t, "docs.consistency", "--config", retiredConfig)
	if compactCode != 1 || compactStderr != "" {
		t.Fatalf("compact run code=%d stderr=%q, want 1/empty", compactCode, compactStderr)
	}

	code, prettyStdout, stderr := runCLI(t, "docs.consistency", "--config", retiredConfig, "--pretty")
	if code != 1 || stderr != "" {
		t.Fatalf("pretty run code=%d stderr=%q, want 1/empty", code, stderr)
	}
	if !strings.HasPrefix(prettyStdout, "{\n  \"schema_version\": \"groundwork-docs-consistency-result-v1\",\n") {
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
		code, stdout, stderr := runCLI(t, "docs.consistency", "--config", retiredConfig, "--output", outPath)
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
		code, stdout, stderr := runCLI(t, "docs.consistency", "--config", retiredConfig, "--pretty", "--output", outPath)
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
		code, stdout, stderr := runCLI(t, "docs.consistency", "--config", docsFixtureConfig("clean"), "--output", outPath)
		if code != 0 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 0/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read output file: %v", err)
		}
		result := decodeDocsCLIResult(t, string(data))
		if result.Status != "clean" {
			t.Errorf("output file status=%q, want clean", result.Status)
		}
	})

	t.Run("output file for error result", func(t *testing.T) {
		base := t.TempDir()
		outPath := filepath.Join(base, "error.json")
		t.Chdir(base)
		code, stdout, stderr := runCLI(t, "docs.consistency", "--config", "missing.json", "--output", outPath)
		if code != 2 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read error output file: %v", err)
		}
		result := decodeDocsCLIResult(t, string(data))
		if result.Status != "error" || len(result.Errors) != 1 || result.Errors[0].Kind != "config_unreadable" {
			t.Errorf("error output result=%+v, want config_unreadable", result)
		}
		assertDocsCLINoMachinePath(t, string(data), base)
	})
}

func TestDocsConsistencyOutputWriteFailure(t *testing.T) {
	base := t.TempDir()
	writeDocsCLIFile(t, base, "docs/guide.md", "clean\n")
	writeDocsCLIJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), docsCLIConfig())
	t.Chdir(base)

	missingDir := filepath.Join(base, "missing-dir", "result.json")
	code, stdout, stderr := runCLI(t, "docs.consistency", "--output", missingDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("missing output dir code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "docs.consistency") {
		t.Errorf("stderr=%q, want docs.consistency diagnostic", stderr)
	}

	outDir := filepath.Join(base, "outdir")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir outdir: %v", err)
	}
	code, stdout, stderr = runCLI(t, "docs.consistency", "--output", outDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("output is directory code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}

	// A finding run must still report exit 2 when the output cannot be written.
	code, stdout, stderr = runCLI(t, "docs.consistency", "--config", docsFixtureConfig("retired"), "--output", missingDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("findings with write failure code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	if _, err := os.Stat(missingDir); !os.IsNotExist(err) {
		t.Errorf("output path unexpectedly exists after write failure (err=%v)", err)
	}
}

func TestDocsConsistencyOutputCollisionDoesNotOverwriteInputs(t *testing.T) {
	base := t.TempDir()
	guideContent := "clean guide\n"
	archiveContent := "legacy-name\n"
	writeDocsCLIFile(t, base, "docs/guide.md", guideContent)
	writeDocsCLIFile(t, base, "docs/archive/old.md", archiveContent)
	config := docsCLIConfig()
	config["source_scope"] = map[string]any{
		"include_selectors": []string{"docs/**"},
		"exclude_selectors": []any{
			map[string]any{"selector": "docs/archive/**", "reason": "Archived snapshots are outside the live scope."},
		},
	}
	configPath := filepath.Join(base, ".groundwork", "docs-consistency.json")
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
		{"config path", ".groundwork/docs-consistency.json", configPath, string(configData)},
		{"absolute config path", configPath, configPath, string(configData)},
		{"selected source", "docs/guide.md", filepath.Join(base, "docs", "guide.md"), guideContent},
		{"selected source denormalized", "./docs//guide.md", filepath.Join(base, "docs", "guide.md"), guideContent},
		{"excluded source", "docs/archive/old.md", filepath.Join(base, "docs", "archive", "old.md"), archiveContent},
	}
	for _, test := range collisions {
		t.Run(test.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, "docs.consistency", "--output", test.output)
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

	t.Run("collision with invalid config preserves config", func(t *testing.T) {
		invalidBase := t.TempDir()
		invalidPath := filepath.Join(invalidBase, ".groundwork", "docs-consistency.json")
		writeDocsCLIFile(t, invalidBase, ".groundwork/docs-consistency.json", "{invalid")
		t.Chdir(invalidBase)
		code, stdout, stderr := runCLI(t, "docs.consistency", "--output", ".groundwork/docs-consistency.json")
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

	t.Run("selected collision wins over selector error", func(t *testing.T) {
		selectorBase := t.TempDir()
		guidePath := writeDocsCLIFile(t, selectorBase, "docs/guide.md", guideContent)
		selectorConfig := docsCLIConfig()
		selectorConfig["source_scope"] = map[string]any{
			"include_selectors": []string{"docs/**", "missing/**"},
			"exclude_selectors": []any{},
		}
		writeDocsCLIJSON(t, filepath.Join(selectorBase, ".groundwork", "docs-consistency.json"), selectorConfig)
		t.Chdir(selectorBase)
		code, stdout, stderr := runCLI(t, "docs.consistency", "--output", "docs/guide.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(guidePath)
		if err != nil {
			t.Fatalf("read guide: %v", err)
		}
		if string(data) != guideContent {
			t.Errorf("guide overwritten: %q", string(data))
		}
	})
}

func TestDocsConsistencyDogfoodConfig(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	t.Chdir(repoRoot)

	code, stdout, stderr := runCLI(t, "docs.consistency")
	if code != 0 || stderr != "" {
		t.Fatalf("dogfood code=%d stderr=%q stdout=%s", code, stderr, stdout)
	}
	result := decodeDocsCLIResult(t, stdout)
	if result.SchemaVersion != "groundwork-docs-consistency-result-v1" || result.Status != "clean" {
		t.Fatalf("dogfood result header=(%q, %q), want clean result", result.SchemaVersion, result.Status)
	}
	if len(result.Findings) != 0 || len(result.Errors) != 0 {
		t.Fatalf("dogfood findings=%+v errors=%+v, want none", result.Findings, result.Errors)
	}
	if !result.Summary.ScanComplete || result.Summary.RetiredTermsChecked != 2 || result.Summary.ProbesChecked != 3 ||
		result.Summary.FindingCount != 0 || result.Summary.ErrorCount != 0 || result.Summary.SourceFilesScanned <= 0 {
		t.Errorf("dogfood summary=%+v, want complete clean scan with 2 terms and 3 probes", result.Summary)
	}
	foundConfigExclusion := false
	foundArchiveExclusion := false
	foundFixtureExclusion := false
	for _, excluded := range result.ExcludedSources {
		if excluded.Path == ".groundwork/docs-consistency.json" {
			foundConfigExclusion = true
		}
		if strings.HasPrefix(excluded.Path, "openspec/changes/archive/") {
			foundArchiveExclusion = true
		}
		if strings.HasPrefix(excluded.Path, "docs/harness/fixtures/") {
			foundFixtureExclusion = true
		}
	}
	if !foundConfigExclusion || !foundArchiveExclusion || !foundFixtureExclusion {
		t.Errorf("dogfood excluded_sources missing expected categories (config=%v archive=%v fixtures=%v)",
			foundConfigExclusion, foundArchiveExclusion, foundFixtureExclusion)
	}
	assertDocsCLINoMachinePath(t, stdout, repoRoot)
}
