package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type docsAsbuiltCLIFinding struct {
	Kind    string  `json:"kind"`
	Path    string  `json:"path"`
	Line    *int    `json:"line"`
	Column  *int    `json:"column"`
	Target  *string `json:"target"`
	Range   string  `json:"range"`
	Message string  `json:"message"`
}

type docsAsbuiltCLIError struct {
	Kind    string  `json:"kind"`
	Path    *string `json:"path"`
	Message string  `json:"message"`
}

type docsAsbuiltCLISummary struct {
	ScanComplete      bool `json:"scan_complete"`
	DocumentsChecked  int  `json:"documents_checked"`
	ReferencesChecked int  `json:"references_checked"`
	FindingCount      int  `json:"finding_count"`
	ErrorCount        int  `json:"error_count"`
}

type docsAsbuiltCLIResult struct {
	SchemaVersion string                  `json:"schema_version"`
	Status        string                  `json:"status"`
	Findings      []docsAsbuiltCLIFinding `json:"findings"`
	Errors        []docsAsbuiltCLIError   `json:"errors"`
	Summary       docsAsbuiltCLISummary   `json:"summary"`
}

func docsAsbuiltCLIConfig() map[string]any {
	return map[string]any{
		"schema_version":  "groundwork-docs-asbuilt-config-v1",
		"root":            "..",
		"documents":       []any{"docs/guide.md"},
		"source_suffixes": []any{".go", ".sh"},
	}
}

func writeDocsAsbuiltCLIProject(t *testing.T, base string, config map[string]any, files map[string]string) {
	t.Helper()
	writeDocsCLIJSON(t, filepath.Join(base, ".groundwork", "docs-asbuilt.json"), config)
	for relativePath, content := range files {
		writeDocsCLIFile(t, base, relativePath, content)
	}
}

func decodeDocsAsbuiltCLIResult(t *testing.T, stdout string) docsAsbuiltCLIResult {
	t.Helper()
	var result docsAsbuiltCLIResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("stdout is not valid docs.asbuilt JSON: %v\n%s", err, stdout)
	}
	return result
}

func docsAsbuiltFixtureConfig(name string) string {
	return filepath.Join("..", "..", "internal", "checks", "docsasbuilt", "testdata", name, ".groundwork", "docs-asbuilt.json")
}

func assertDocsAsbuiltNoMachinePath(t *testing.T, text string, directories ...string) {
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

func assertDocsAsbuiltErrorResult(t *testing.T, result docsAsbuiltCLIResult, wantErrors int) {
	t.Helper()
	if result.SchemaVersion != "groundwork-docs-asbuilt-result-v1" || result.Status != "error" {
		t.Errorf("header=(%q, %q), want error result", result.SchemaVersion, result.Status)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Errorf("findings=%+v, want empty non-nil", result.Findings)
	}
	if result.Errors == nil || len(result.Errors) != wantErrors {
		t.Fatalf("errors=%+v, want %d errors", result.Errors, wantErrors)
	}
	for index, item := range result.Errors {
		if item.Kind == "" || item.Message == "" {
			t.Errorf("errors[%d]=%+v, want kind and non-empty message", index, item)
		}
	}
	wantSummary := docsAsbuiltCLISummary{ScanComplete: false, ErrorCount: wantErrors}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}
}

func TestDocsAsbuiltRootHelpAndUsage(t *testing.T) {
	code, stdout, stderr := runCLI(t, "help")
	if code != 0 || stderr != "" {
		t.Fatalf("help code=%d stderr=%q, want 0/empty", code, stderr)
	}
	for _, want := range []string{
		"groundwork docs.asbuilt",
		"Check declared as-built file and line-range references.",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("root help missing %q:\n%s", want, stdout)
		}
	}

	for _, helpArg := range []string{"--help", "-h"} {
		code, stdout, stderr = runCLI(t, "docs.asbuilt", helpArg)
		if code != 0 || stderr != "" {
			t.Fatalf("docs.asbuilt %s code=%d stderr=%q, want 0/empty", helpArg, code, stderr)
		}
		for _, want := range []string{
			"groundwork docs.asbuilt", "--config", "--root", "--output", "--pretty",
			".groundwork/docs-asbuilt.json", "Exit codes:",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("docs.asbuilt %s help missing %q:\n%s", helpArg, want, stdout)
			}
		}
	}
}

func TestDocsAsbuiltUsageErrors(t *testing.T) {
	cases := [][]string{
		{"docs.asbuilt", "--nope"},
		{"docs.asbuilt", "--config"},
		{"docs.asbuilt", "--root"},
		{"docs.asbuilt", "--output"},
		{"docs.asbuilt", "extra"},
		{"docs.asbuilt", "--pretty", "extra"},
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
			if !strings.Contains(stderr, "groundwork docs.asbuilt") {
				t.Errorf("stderr=%q, want docs.asbuilt diagnostic", stderr)
			}
		})
	}
}

func TestDocsAsbuiltDefaultConfigAndExplicitOverride(t *testing.T) {
	base := t.TempDir()
	writeDocsAsbuiltCLIProject(t, base, docsAsbuiltCLIConfig(), map[string]string{
		"docs/guide.md": "See `main.go:1`.\n",
		"main.go":       "package main\n",
	})
	override := docsAsbuiltCLIConfig()
	override["root"] = "../clean-project"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "asbuilt.json"), override)
	writeDocsCLIFile(t, base, "clean-project/docs/guide.md", "See `main.go:1`.\n")
	writeDocsCLIFile(t, base, "clean-project/main.go", "package main\n")
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "docs.asbuilt")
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
	if !strings.HasPrefix(body, `{"schema_version":"groundwork-docs-asbuilt-result-v1",`) {
		t.Errorf("unexpected compact prefix:\n%s", stdout)
	}
	result := decodeDocsAsbuiltCLIResult(t, stdout)
	if result.Status != "clean" || result.Findings == nil || result.Errors == nil ||
		len(result.Findings) != 0 || len(result.Errors) != 0 {
		t.Errorf("result=%+v, want clean with empty arrays", result)
	}
	wantSummary := docsAsbuiltCLISummary{
		ScanComplete:      true,
		DocumentsChecked:  1,
		ReferencesChecked: 1,
	}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}

	// Explicit --config takes priority over a broken default config.
	writeDocsCLIFile(t, base, ".groundwork/docs-asbuilt.json", "{broken")
	code, stdout, stderr = runCLI(t, "docs.asbuilt", "--config", "configs/asbuilt.json")
	if code != 0 || stderr != "" {
		t.Fatalf("explicit config code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}
	if decodeDocsAsbuiltCLIResult(t, stdout).Status != "clean" {
		t.Errorf("explicit config status not clean:\n%s", stdout)
	}
	code, stdout, stderr = runCLI(t, "docs.asbuilt")
	if code != 2 || stderr != "" {
		t.Fatalf("broken default code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	broken := decodeDocsAsbuiltCLIResult(t, stdout)
	assertDocsAsbuiltErrorResult(t, broken, 1)
	if broken.Errors[0].Kind != "invalid_configuration" || broken.Errors[0].Path != nil {
		t.Errorf("invalid_configuration error=%+v, want null path", broken.Errors[0])
	}

	// No upward discovery: the default config in the parent is not found from a child.
	subdir := filepath.Join(base, "child")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatalf("mkdir child: %v", err)
	}
	t.Chdir(subdir)
	code, stdout, stderr = runCLI(t, "docs.asbuilt")
	if code != 2 || stderr != "" {
		t.Fatalf("missing default code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	missing := decodeDocsAsbuiltCLIResult(t, stdout)
	assertDocsAsbuiltErrorResult(t, missing, 1)
	if missing.Errors[0].Kind != "config_unreadable" || missing.Errors[0].Path != nil {
		t.Errorf("config_unreadable error=%+v, want null path", missing.Errors[0])
	}
}

func TestDocsAsbuiltRootResolutionAndFlagPrecedence(t *testing.T) {
	base := t.TempDir()
	writeDocsAsbuiltCLIProject(t, base, docsAsbuiltCLIConfig(), map[string]string{
		"project/docs/guide.md": "See `main.go:1`.\n",
		"project/main.go":       "package main\n",
		"plain.txt":             "not a directory\n",
	})
	config := docsAsbuiltCLIConfig()
	config["root"] = "../project"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "asbuilt.json"), config)

	missingRoot := docsAsbuiltCLIConfig()
	missingRoot["root"] = "missing-configured-root"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "missing-root.json"), missingRoot)

	fileRoot := docsAsbuiltCLIConfig()
	fileRoot["root"] = "../plain.txt"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "file-root.json"), fileRoot)

	invalidRoot := docsAsbuiltCLIConfig()
	invalidRoot["root"] = "/absolute"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "invalid-root.json"), invalidRoot)
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "docs.asbuilt", "--config", "configs/asbuilt.json")
	if code != 0 || stderr != "" {
		t.Fatalf("config root code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}
	if result := decodeDocsAsbuiltCLIResult(t, stdout); result.Status != "clean" || result.Summary.DocumentsChecked != 1 {
		t.Errorf("config root result=%+v, want clean documents=1", result)
	}

	code, stdout, stderr = runCLI(t, "docs.asbuilt", "--config", filepath.Join(base, "configs", "asbuilt.json"))
	if code != 0 || stderr != "" {
		t.Fatalf("absolute config path code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}

	for _, rootArg := range []string{"project", filepath.Join(base, "project")} {
		code, stdout, stderr = runCLI(t, "docs.asbuilt", "--config", "configs/missing-root.json", "--root", rootArg)
		if code != 0 || stderr != "" {
			t.Fatalf("--root %q code=%d stderr=%q stdout=%q, want clean/0", rootArg, code, stderr, stdout)
		}
		result := decodeDocsAsbuiltCLIResult(t, stdout)
		if result.Status != "clean" || result.Summary.DocumentsChecked != 1 || result.Summary.ReferencesChecked != 1 {
			t.Errorf("--root %q result=%+v, want clean documents=1 references=1", rootArg, result)
		}
	}

	code, stdout, stderr = runCLI(t, "docs.asbuilt", "--config", "configs/invalid-root.json", "--root", "project")
	if code != 2 || stderr != "" {
		t.Fatalf("invalid config root with --root code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	result := decodeDocsAsbuiltCLIResult(t, stdout)
	assertDocsAsbuiltErrorResult(t, result, 1)
	if result.Errors[0].Kind != "invalid_configuration" {
		t.Errorf("error kind=%q, want invalid_configuration", result.Errors[0].Kind)
	}

	for _, args := range [][]string{
		{"docs.asbuilt", "--config", "configs/file-root.json"},
		{"docs.asbuilt", "--config", "configs/missing-root.json", "--root", "plain.txt"},
		{"docs.asbuilt", "--config", "configs/missing-root.json", "--root", "missing-root"},
	} {
		code, stdout, stderr = runCLI(t, args...)
		if code != 2 || stderr != "" {
			t.Fatalf("%v code=%d stderr=%q stdout=%q, want error result/2", args, code, stderr, stdout)
		}
		result = decodeDocsAsbuiltCLIResult(t, stdout)
		assertDocsAsbuiltErrorResult(t, result, 1)
		if result.Errors[0].Kind != "root_invalid" || result.Errors[0].Path != nil {
			t.Errorf("%v errors=%+v, want root_invalid with null path", args, result.Errors)
		}
		assertDocsAsbuiltNoMachinePath(t, stdout, base)
	}
}

func TestDocsAsbuiltExitCodesAndFixtures(t *testing.T) {
	t.Run("clean fixture exits 0", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--config", docsAsbuiltFixtureConfig("clean"))
		if code != 0 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 0/empty", code, stderr, stdout)
		}
		result := decodeDocsAsbuiltCLIResult(t, stdout)
		if result.Status != "clean" || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Errorf("result=%+v, want clean", result)
		}
		want := docsAsbuiltCLISummary{
			ScanComplete:      true,
			DocumentsChecked:  1,
			ReferencesChecked: 4,
		}
		if result.Summary != want {
			t.Errorf("summary=%+v, want %+v", result.Summary, want)
		}
	})

	t.Run("findings fixture exits 1", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--config", docsAsbuiltFixtureConfig("findings"))
		if code != 1 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, stdout)
		}
		result := decodeDocsAsbuiltCLIResult(t, stdout)
		if result.Status != "findings" || len(result.Errors) != 0 || len(result.Findings) != 12 {
			t.Fatalf("findings=%d errors=%+v, want 12 findings and no errors", len(result.Findings), result.Errors)
		}
		want := docsAsbuiltCLISummary{
			ScanComplete:      true,
			DocumentsChecked:  2,
			ReferencesChecked: 17,
			FindingCount:      12,
		}
		if result.Summary != want {
			t.Errorf("summary=%+v, want %+v", result.Summary, want)
		}
		for _, finding := range result.Findings {
			if finding.Message == "" || finding.Line == nil || finding.Column == nil || finding.Range == "" {
				t.Errorf("finding=%+v, want message, line, column and range", finding)
			}
			if finding.Kind == "invalid_asbuilt_reference" && finding.Target != nil {
				t.Errorf("invalid_asbuilt_reference target=%v, want null", *finding.Target)
			}
			if finding.Kind != "invalid_asbuilt_reference" && finding.Target == nil {
				t.Errorf("finding=%+v, want normalized target", finding)
			}
		}
	})

	t.Run("errors fixture exits 2", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--config", docsAsbuiltFixtureConfig("errors"))
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeDocsAsbuiltCLIResult(t, stdout)
		assertDocsAsbuiltErrorResult(t, result, 3)
		wantPaths := []string{"docs/dir", "docs/guide.md", "docs/missing.md"}
		for index, wantPath := range wantPaths {
			item := result.Errors[index]
			if item.Kind != "input_unreadable" || item.Path == nil || *item.Path != wantPath {
				t.Errorf("errors[%d]=%+v, want input_unreadable path %q", index, item, wantPath)
			}
		}
	})
}

func TestDocsAsbuiltOutputFileAndPretty(t *testing.T) {
	base := t.TempDir()
	writeDocsAsbuiltCLIProject(t, base, docsAsbuiltCLIConfig(), map[string]string{
		"docs/guide.md": "main.go:9\nmissing.go:1\n",
		"main.go":       "package main\n",
	})
	configPath := filepath.Join(base, ".groundwork", "docs-asbuilt.json")
	cleanFixtureConfig, err := filepath.Abs(docsAsbuiltFixtureConfig("clean"))
	if err != nil {
		t.Fatalf("resolve clean fixture config: %v", err)
	}
	t.Chdir(base)

	code, compactStdout, stderr := runCLI(t, "docs.asbuilt", "--config", configPath)
	if code != 1 || stderr != "" {
		t.Fatalf("compact code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, compactStdout)
	}
	code, prettyStdout, stderr := runCLI(t, "docs.asbuilt", "--config", configPath, "--pretty")
	if code != 1 || stderr != "" {
		t.Fatalf("pretty code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, prettyStdout)
	}
	if !strings.HasPrefix(prettyStdout, "{\n  \"schema_version\": \"groundwork-docs-asbuilt-result-v1\",\n") {
		t.Errorf("pretty prefix unexpected:\n%s", prettyStdout)
	}
	if !strings.HasSuffix(prettyStdout, "}\n") || strings.ContainsRune(prettyStdout, '\t') {
		t.Errorf("pretty output must be two-space indented and end with newline:\n%s", prettyStdout)
	}

	t.Run("output file for findings", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "result.json")
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--config", configPath, "--output", outPath)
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
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--config", configPath, "--pretty", "--output", outPath)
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
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--config", cleanFixtureConfig, "--output", outPath)
		if code != 0 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 0/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read output file: %v", err)
		}
		if result := decodeDocsAsbuiltCLIResult(t, string(data)); result.Status != "clean" {
			t.Errorf("output file status=%q, want clean", result.Status)
		}
	})

	t.Run("output file for error result", func(t *testing.T) {
		errorBase := t.TempDir()
		outPath := filepath.Join(errorBase, "error.json")
		t.Chdir(errorBase)
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--config", "missing.json", "--output", outPath)
		if code != 2 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read error output file: %v", err)
		}
		result := decodeDocsAsbuiltCLIResult(t, string(data))
		assertDocsAsbuiltErrorResult(t, result, 1)
		if result.Errors[0].Kind != "config_unreadable" {
			t.Errorf("error kind=%q, want config_unreadable", result.Errors[0].Kind)
		}
		assertDocsAsbuiltNoMachinePath(t, string(data), errorBase)
	})
}

func TestDocsAsbuiltOutputWriteFailure(t *testing.T) {
	base := t.TempDir()
	writeDocsAsbuiltCLIProject(t, base, docsAsbuiltCLIConfig(), map[string]string{
		"docs/guide.md": "main.go:1\n",
		"main.go":       "package main\n",
	})
	t.Chdir(base)

	assertNoDocsAsbuiltTempFiles := func(t *testing.T) {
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
	code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", missingDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("missing output dir code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "docs.asbuilt") {
		t.Errorf("stderr=%q, want docs.asbuilt diagnostic", stderr)
	}
	if _, err := os.Stat(missingDir); !os.IsNotExist(err) {
		t.Errorf("missing output path unexpectedly exists after failure (err=%v)", err)
	}
	assertNoDocsAsbuiltTempFiles(t)

	outDir := filepath.Join(base, "outdir")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir outdir: %v", err)
	}
	code, stdout, stderr = runCLI(t, "docs.asbuilt", "--output", outDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("output is directory code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	assertNoDocsAsbuiltTempFiles(t)

	// A finding run must still report exit 2 when the output cannot be written.
	findingsFixtureConfig, err := filepath.Abs(docsAsbuiltFixtureConfig("findings"))
	if err != nil {
		t.Fatalf("resolve findings fixture config: %v", err)
	}
	code, stdout, stderr = runCLI(t, "docs.asbuilt", "--config", findingsFixtureConfig, "--output", missingDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("findings with write failure code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	assertNoDocsAsbuiltTempFiles(t)
}

func TestDocsAsbuiltOutputCollisionDoesNotOverwriteInputs(t *testing.T) {
	base := t.TempDir()
	guideContent := "internal/app/main.go:1\ninternal/app/missing.go:1\ninternal/app/range.sh:9\n../escape.go:1\n"
	secondContent := "internal/app/main.go:1\n"
	mainContent := "package main\n\nfunc main() {}\n"
	rangeContent := "#!/bin/sh\n"
	config := docsAsbuiltCLIConfig()
	config["documents"] = []any{"docs/guide.md", "docs/second.md"}
	writeDocsAsbuiltCLIProject(t, base, config, map[string]string{
		"docs/guide.md":         guideContent,
		"docs/second.md":        secondContent,
		"internal/app/main.go":  mainContent,
		"internal/app/range.sh": rangeContent,
	})
	configPath := filepath.Join(base, ".groundwork", "docs-asbuilt.json")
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
		{"config path", ".groundwork/docs-asbuilt.json", configPath, string(configData)},
		{"absolute config path", configPath, configPath, string(configData)},
		{"declared document", "docs/guide.md", filepath.Join(base, "docs", "guide.md"), guideContent},
		{"declared document alias", "./docs//guide.md", filepath.Join(base, "docs", "guide.md"), guideContent},
		{"declared document denormalized", "docs/../docs/guide.md", filepath.Join(base, "docs", "guide.md"), guideContent},
		{"declared document absolute", filepath.Join(base, "docs", "guide.md"), filepath.Join(base, "docs", "guide.md"), guideContent},
		{"second declared document", "docs/second.md", filepath.Join(base, "docs", "second.md"), secondContent},
		{"normalized target", "internal/app/main.go", filepath.Join(base, "internal", "app", "main.go"), mainContent},
		{"normalized target alias", "./internal//app/../app/main.go", filepath.Join(base, "internal", "app", "main.go"), mainContent},
		{"normalized target absolute", filepath.Join(base, "internal", "app", "main.go"), filepath.Join(base, "internal", "app", "main.go"), mainContent},
		{"invalid range target", "internal/app/range.sh", filepath.Join(base, "internal", "app", "range.sh"), rangeContent},
	}
	for _, test := range collisions {
		t.Run(test.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", test.output)
			if code != 2 || stdout != "" || stderr == "" {
				t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
			}
			if !strings.Contains(stderr, "docs.asbuilt") {
				t.Errorf("stderr=%q, want docs.asbuilt diagnostic", stderr)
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
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", "internal/app/missing.go")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		if _, err := os.Stat(filepath.Join(base, "internal", "app", "missing.go")); !os.IsNotExist(err) {
			t.Errorf("missing target was created by --output (err=%v)", err)
		}
	})

	t.Run("escape reference is not a protected target", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "result.json")
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", outPath)
		if code != 1 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want findings/1 with empty stdout/stderr", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read output: %v", err)
		}
		result := decodeDocsAsbuiltCLIResult(t, string(data))
		if result.Status != "findings" || len(result.Findings) == 0 {
			t.Errorf("result=%+v, want findings", result)
		}
		if _, err := os.Stat(filepath.Join(base, "escape.go")); !os.IsNotExist(err) {
			t.Errorf("escape.go was created (err=%v)", err)
		}
	})

	t.Run("hard link alias to declared document", func(t *testing.T) {
		alias := filepath.Join(base, "doc-alias.md")
		if err := os.Link(filepath.Join(base, "docs", "guide.md"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", "doc-alias.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(alias)
		if err != nil {
			t.Fatalf("read alias: %v", err)
		}
		if string(data) != guideContent {
			t.Errorf("document hard-link alias overwritten: %q", string(data))
		}
	})

	t.Run("hard link alias to normalized target", func(t *testing.T) {
		alias := filepath.Join(base, "target-alias.go")
		if err := os.Link(filepath.Join(base, "internal", "app", "main.go"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", "target-alias.go")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(alias)
		if err != nil {
			t.Fatalf("read alias: %v", err)
		}
		if string(data) != mainContent {
			t.Errorf("target hard-link alias overwritten: %q", string(data))
		}
	})

	t.Run("symlink alias to declared document", func(t *testing.T) {
		alias := filepath.Join(base, "doc-symlink.md")
		if err := os.Symlink(filepath.Join(base, "docs", "guide.md"), alias); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", "doc-symlink.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(alias)
		if err != nil {
			t.Fatalf("read alias: %v", err)
		}
		if string(data) != guideContent {
			t.Errorf("document symlink alias overwritten: %q", string(data))
		}
	})

	t.Run("symlink alias to normalized target", func(t *testing.T) {
		alias := filepath.Join(base, "target-symlink.go")
		if err := os.Symlink(filepath.Join(base, "internal", "app", "main.go"), alias); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", "target-symlink.go")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(alias)
		if err != nil {
			t.Fatalf("read alias: %v", err)
		}
		if string(data) != mainContent {
			t.Errorf("target symlink alias overwritten: %q", string(data))
		}
	})

	t.Run("collision with invalid config preserves config", func(t *testing.T) {
		invalidBase := t.TempDir()
		invalidPath := filepath.Join(invalidBase, ".groundwork", "docs-asbuilt.json")
		writeDocsCLIFile(t, invalidBase, ".groundwork/docs-asbuilt.json", "{invalid")
		t.Chdir(invalidBase)
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", ".groundwork/docs-asbuilt.json")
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

	t.Run("config collision wins over missing config", func(t *testing.T) {
		missingBase := t.TempDir()
		t.Chdir(missingBase)
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", ".groundwork/docs-asbuilt.json")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		if _, err := os.Stat(filepath.Join(missingBase, ".groundwork", "docs-asbuilt.json")); !os.IsNotExist(err) {
			t.Errorf("config file was created by --output (err=%v)", err)
		}
	})

	t.Run("declared document collision wins over root_invalid", func(t *testing.T) {
		rootBase := t.TempDir()
		rootConfig := docsAsbuiltCLIConfig()
		rootConfig["root"] = "../missing-root"
		writeDocsCLIJSON(t, filepath.Join(rootBase, ".groundwork", "docs-asbuilt.json"), rootConfig)
		t.Chdir(rootBase)
		code, stdout, stderr := runCLI(t, "docs.asbuilt", "--output", "missing-root/docs/guide.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		code, stdout, stderr = runCLI(t, "docs.asbuilt", "--root", "missing-root", "--output", "missing-root/docs/guide.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("--root code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
	})
}

func TestDocsAsbuiltDogfoodConfig(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	t.Chdir(repoRoot)

	code, stdout, stderr := runCLI(t, "docs.asbuilt")
	if code != 0 || stderr != "" {
		t.Fatalf("dogfood code=%d stderr=%q stdout=%s", code, stderr, stdout)
	}
	result := decodeDocsAsbuiltCLIResult(t, stdout)
	if result.SchemaVersion != "groundwork-docs-asbuilt-result-v1" || result.Status != "clean" {
		t.Fatalf("dogfood result header=(%q, %q), want clean result", result.SchemaVersion, result.Status)
	}
	if len(result.Findings) != 0 || len(result.Errors) != 0 {
		t.Fatalf("dogfood findings=%+v errors=%+v, want none", result.Findings, result.Errors)
	}
	if !result.Summary.ScanComplete || result.Summary.DocumentsChecked == 0 || result.Summary.ReferencesChecked == 0 ||
		result.Summary.FindingCount != 0 || result.Summary.ErrorCount != 0 {
		t.Errorf("dogfood summary=%+v, want complete scan with documents and references", result.Summary)
	}
	assertDocsAsbuiltNoMachinePath(t, stdout, repoRoot)
}
