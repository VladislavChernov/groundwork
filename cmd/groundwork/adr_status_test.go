package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type adrStatusCLIFinding struct {
	Kind         string  `json:"kind"`
	Path         string  `json:"path"`
	Line         *int    `json:"line"`
	ADRID        *string `json:"adr_id"`
	RelatedADRID *string `json:"related_adr_id"`
	Target       *string `json:"target"`
	Message      string  `json:"message"`
}

type adrStatusCLIError struct {
	Kind    string  `json:"kind"`
	Path    *string `json:"path"`
	Line    *int    `json:"line"`
	ADRID   *string `json:"adr_id"`
	Message string  `json:"message"`
}

type adrStatusCLISummary struct {
	ScanComplete             bool `json:"scan_complete"`
	ADRsChecked              int  `json:"adrs_checked"`
	SupersededADRsChecked    int  `json:"superseded_adrs_checked"`
	SupersessionLinksChecked int  `json:"supersession_links_checked"`
	RegistriesChecked        int  `json:"registries_checked"`
	RegistryEntriesChecked   int  `json:"registry_entries_checked"`
	StatusClaimsChecked      int  `json:"status_claims_checked"`
	FindingCount             int  `json:"finding_count"`
	ErrorCount               int  `json:"error_count"`
}

type adrStatusCLIResult struct {
	SchemaVersion string                `json:"schema_version"`
	Status        string                `json:"status"`
	Findings      []adrStatusCLIFinding `json:"findings"`
	Errors        []adrStatusCLIError   `json:"errors"`
	Summary       adrStatusCLISummary   `json:"summary"`
}

func adrStatusCLIConfig() map[string]any {
	return map[string]any{
		"schema_version":       "groundwork-adr-status-config-v1",
		"root":                 "..",
		"status_prefix":        "**Статус:**",
		"superseded_by_prefix": "**Заменён:**",
		"status_vocabulary": map[string]any{
			"принято":    "accepted",
			"предложено": "draft",
			"заменено":   "superseded",
		},
		"adrs": []any{
			map[string]any{"id": "ADR-0001", "path": "docs/decisions/0001-first.md"},
			map[string]any{"id": "ADR-0002", "path": "docs/decisions/0002-second.md"},
		},
		"registries": []any{
			map[string]any{"path": "docs/decisions/README.md", "section": "Список ADR", "entry_prefix": "- ["},
		},
		"status_claims": []any{},
	}
}

func adrStatusCLIProject(t *testing.T, base string, config map[string]any) {
	t.Helper()
	writeDocsCLIFile(t, base, "docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
	writeDocsCLIFile(t, base, "docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** предложено\n")
	writeDocsCLIFile(t, base, "docs/decisions/README.md",
		"# Registry\n\n## Список ADR\n\n- [ADR-0001: First](0001-first.md)\n- [ADR-0002: Second](0002-second.md)\n")
	writeDocsCLIJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
}

func decodeADRStatusCLIResult(t *testing.T, stdout string) adrStatusCLIResult {
	t.Helper()
	var result adrStatusCLIResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("stdout is not valid adr.status JSON: %v\n%s", err, stdout)
	}
	return result
}

func adrStatusFixtureConfig(name string) string {
	return filepath.Join("..", "..", "internal", "checks", "adrstatus", "testdata", name, ".groundwork", "adr-status.json")
}

func assertADRStatusNoMachinePath(t *testing.T, text string, directories ...string) {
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

func assertADRStatusErrorResult(t *testing.T, result adrStatusCLIResult, wantErrors int) {
	t.Helper()
	if result.SchemaVersion != "groundwork-adr-status-result-v1" || result.Status != "error" {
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
	wantSummary := adrStatusCLISummary{ScanComplete: false, ErrorCount: wantErrors}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}
}

func TestADRStatusRootHelpAndUsage(t *testing.T) {
	code, stdout, stderr := runCLI(t, "help")
	if code != 0 || stderr != "" {
		t.Fatalf("help code=%d stderr=%q, want 0/empty", code, stderr)
	}
	for _, want := range []string{
		"groundwork adr.status",
		"Check declared ADR lifecycle, supersession, registries and status claims.",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("root help missing %q:\n%s", want, stdout)
		}
	}

	for _, helpArg := range []string{"--help", "-h"} {
		code, stdout, stderr = runCLI(t, "adr.status", helpArg)
		if code != 0 || stderr != "" {
			t.Fatalf("adr.status %s code=%d stderr=%q, want 0/empty", helpArg, code, stderr)
		}
		for _, want := range []string{
			"groundwork adr.status", "--config", "--root", "--output", "--pretty",
			".groundwork/adr-status.json", "Exit codes:",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("adr.status %s help missing %q:\n%s", helpArg, want, stdout)
			}
		}
	}
}

func TestADRStatusUsageErrors(t *testing.T) {
	cases := [][]string{
		{"adr.status", "--nope"},
		{"adr.status", "--config"},
		{"adr.status", "--root"},
		{"adr.status", "--output"},
		{"adr.status", "extra"},
		{"adr.status", "--pretty", "extra"},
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
			if !strings.Contains(stderr, "groundwork adr.status") {
				t.Errorf("stderr=%q, want adr.status diagnostic", stderr)
			}
		})
	}
}

func TestADRStatusDefaultConfigAndExplicitOverride(t *testing.T) {
	base := t.TempDir()
	adrStatusCLIProject(t, base, adrStatusCLIConfig())
	writeDocsCLIFile(t, base, "clean-project/docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
	writeDocsCLIFile(t, base, "clean-project/docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** принято\n")
	writeDocsCLIFile(t, base, "clean-project/docs/decisions/README.md",
		"# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n")
	override := adrStatusCLIConfig()
	override["root"] = "../clean-project"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "adr.json"), override)
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "adr.status")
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
	if !strings.HasPrefix(body, `{"schema_version":"groundwork-adr-status-result-v1",`) {
		t.Errorf("unexpected compact prefix:\n%s", stdout)
	}
	result := decodeADRStatusCLIResult(t, stdout)
	if result.Status != "clean" || result.Findings == nil || result.Errors == nil ||
		len(result.Findings) != 0 || len(result.Errors) != 0 {
		t.Errorf("result=%+v, want clean with empty arrays", result)
	}
	wantSummary := adrStatusCLISummary{
		ScanComplete:           true,
		ADRsChecked:            2,
		SupersededADRsChecked:  0,
		RegistriesChecked:      1,
		RegistryEntriesChecked: 2,
	}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}

	// Explicit --config takes priority over a broken default config.
	writeDocsCLIFile(t, base, ".groundwork/adr-status.json", "{broken")
	code, stdout, stderr = runCLI(t, "adr.status", "--config", "configs/adr.json")
	if code != 0 || stderr != "" {
		t.Fatalf("explicit config code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}
	if decodeADRStatusCLIResult(t, stdout).Status != "clean" {
		t.Errorf("explicit config status not clean:\n%s", stdout)
	}
	code, stdout, stderr = runCLI(t, "adr.status")
	if code != 2 || stderr != "" {
		t.Fatalf("broken default code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	broken := decodeADRStatusCLIResult(t, stdout)
	assertADRStatusErrorResult(t, broken, 1)
	if broken.Errors[0].Kind != "invalid_configuration" || broken.Errors[0].Path != nil || broken.Errors[0].Line != nil || broken.Errors[0].ADRID != nil {
		t.Errorf("invalid_configuration error=%+v, want null fields", broken.Errors[0])
	}

	// No upward discover: the default config in the parent is not found from a child.
	subdir := filepath.Join(base, "child")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatalf("mkdir child: %v", err)
	}
	t.Chdir(subdir)
	code, stdout, stderr = runCLI(t, "adr.status")
	if code != 2 || stderr != "" {
		t.Fatalf("missing default code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	missing := decodeADRStatusCLIResult(t, stdout)
	assertADRStatusErrorResult(t, missing, 1)
	if missing.Errors[0].Kind != "config_unreadable" || missing.Errors[0].Path != nil {
		t.Errorf("config_unreadable error=%+v, want null path", missing.Errors[0])
	}
}

func TestADRStatusRootResolutionAndFlagPrecedence(t *testing.T) {
	base := t.TempDir()
	writeDocsCLIFile(t, base, "project/docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
	writeDocsCLIFile(t, base, "project/docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** принято\n")
	writeDocsCLIFile(t, base, "project/docs/decisions/README.md",
		"# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n")
	writeDocsCLIFile(t, base, "plain.txt", "not a directory\n")

	config := adrStatusCLIConfig()
	config["root"] = "../project"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "adr.json"), config)

	missingRoot := adrStatusCLIConfig()
	missingRoot["root"] = "missing-configured-root"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "missing-root.json"), missingRoot)

	fileRoot := adrStatusCLIConfig()
	fileRoot["root"] = "../plain.txt"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "file-root.json"), fileRoot)

	invalidRoot := adrStatusCLIConfig()
	invalidRoot["root"] = "/absolute"
	writeDocsCLIJSON(t, filepath.Join(base, "configs", "invalid-root.json"), invalidRoot)
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "adr.status", "--config", "configs/adr.json")
	if code != 0 || stderr != "" {
		t.Fatalf("config root code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}
	if result := decodeADRStatusCLIResult(t, stdout); result.Status != "clean" || result.Summary.ADRsChecked != 2 {
		t.Errorf("config root result=%+v, want clean adrs=2", result)
	}

	code, stdout, stderr = runCLI(t, "adr.status", "--config", filepath.Join(base, "configs", "adr.json"))
	if code != 0 || stderr != "" {
		t.Fatalf("absolute config path code=%d stderr=%q stdout=%q, want clean/0", code, stderr, stdout)
	}

	for _, rootArg := range []string{"project", filepath.Join(base, "project")} {
		code, stdout, stderr = runCLI(t, "adr.status", "--config", "configs/missing-root.json", "--root", rootArg)
		if code != 0 || stderr != "" {
			t.Fatalf("--root %q code=%d stderr=%q stdout=%q, want clean/0", rootArg, code, stderr, stdout)
		}
		result := decodeADRStatusCLIResult(t, stdout)
		if result.Status != "clean" || result.Summary.ADRsChecked != 2 || result.Summary.RegistryEntriesChecked != 2 {
			t.Errorf("--root %q result=%+v, want clean adrs=2 entries=2", rootArg, result)
		}
	}

	code, stdout, stderr = runCLI(t, "adr.status", "--config", "configs/invalid-root.json", "--root", "project")
	if code != 2 || stderr != "" {
		t.Fatalf("invalid config root with --root code=%d stderr=%q stdout=%q, want error result/2", code, stderr, stdout)
	}
	result := decodeADRStatusCLIResult(t, stdout)
	assertADRStatusErrorResult(t, result, 1)
	if result.Errors[0].Kind != "invalid_configuration" {
		t.Errorf("error kind=%q, want invalid_configuration", result.Errors[0].Kind)
	}

	for _, args := range [][]string{
		{"adr.status", "--config", "configs/file-root.json"},
		{"adr.status", "--config", "configs/missing-root.json", "--root", "plain.txt"},
		{"adr.status", "--config", "configs/missing-root.json", "--root", "missing-root"},
	} {
		code, stdout, stderr = runCLI(t, args...)
		if code != 2 || stderr != "" {
			t.Fatalf("%v code=%d stderr=%q stdout=%q, want error result/2", args, code, stderr, stdout)
		}
		result = decodeADRStatusCLIResult(t, stdout)
		assertADRStatusErrorResult(t, result, 1)
		if result.Errors[0].Kind != "root_invalid" || result.Errors[0].Path != nil {
			t.Errorf("%v errors=%+v, want root_invalid with null path", args, result.Errors)
		}
		assertADRStatusNoMachinePath(t, stdout, base)
	}
}

func TestADRStatusExitCodesAndFixtures(t *testing.T) {
	t.Run("clean fixture exits 0", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "adr.status", "--config", adrStatusFixtureConfig("clean"))
		if code != 0 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 0/empty", code, stderr, stdout)
		}
		result := decodeADRStatusCLIResult(t, stdout)
		if result.Status != "clean" || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Errorf("result=%+v, want clean", result)
		}
		want := adrStatusCLISummary{
			ScanComplete:             true,
			ADRsChecked:              4,
			SupersededADRsChecked:    2,
			SupersessionLinksChecked: 3,
			RegistriesChecked:        1,
			RegistryEntriesChecked:   4,
			StatusClaimsChecked:      1,
		}
		if result.Summary != want {
			t.Errorf("summary=%+v, want %+v", result.Summary, want)
		}
	})

	t.Run("claims fixture exits 1", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "adr.status", "--config", adrStatusFixtureConfig("claims"))
		if code != 1 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, stdout)
		}
		result := decodeADRStatusCLIResult(t, stdout)
		if result.Status != "findings" || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("result=%+v, want one finding", result)
		}
		finding := result.Findings[0]
		if finding.Kind != "stale_adr_status_claim" || finding.Path != "README.md" || finding.Line != nil ||
			finding.ADRID == nil || *finding.ADRID != "ADR-0001" || finding.RelatedADRID != nil || finding.Target != nil {
			t.Errorf("finding=%+v, want stale_adr_status_claim for ADR-0001 in README.md", finding)
		}
		want := adrStatusCLISummary{
			ScanComplete:           true,
			ADRsChecked:            2,
			RegistriesChecked:      1,
			RegistryEntriesChecked: 2,
			StatusClaimsChecked:    2,
			FindingCount:           1,
		}
		if result.Summary != want {
			t.Errorf("summary=%+v, want %+v", result.Summary, want)
		}
	})

	t.Run("supersession fixture exits 1", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "adr.status", "--config", adrStatusFixtureConfig("supersession"))
		if code != 1 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, stdout)
		}
		result := decodeADRStatusCLIResult(t, stdout)
		if result.Status != "findings" || len(result.Errors) != 0 || len(result.Findings) != 10 {
			t.Fatalf("findings=%+v errors=%+v, want ten findings", result.Findings, result.Errors)
		}
		want := adrStatusCLISummary{
			ScanComplete:             true,
			ADRsChecked:              6,
			SupersededADRsChecked:    3,
			SupersessionLinksChecked: 6,
			RegistriesChecked:        1,
			RegistryEntriesChecked:   6,
			FindingCount:             10,
		}
		if result.Summary != want {
			t.Errorf("summary=%+v, want %+v", result.Summary, want)
		}
		cycles := 0
		for _, finding := range result.Findings {
			if finding.Kind == "superseded_chain_cycle" {
				cycles++
			}
		}
		if cycles != 2 {
			t.Errorf("cycle findings=%d, want 2", cycles)
		}
	})

	t.Run("registry fixture exits 1", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "adr.status", "--config", adrStatusFixtureConfig("registry"))
		if code != 1 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, stdout)
		}
		result := decodeADRStatusCLIResult(t, stdout)
		if result.Status != "findings" || len(result.Errors) != 0 || len(result.Findings) != 9 {
			t.Fatalf("findings=%+v errors=%+v, want nine findings", result.Findings, result.Errors)
		}
		if result.Summary.ADRsChecked != 4 || result.Summary.RegistriesChecked != 1 ||
			result.Summary.RegistryEntriesChecked != 7 || result.Summary.FindingCount != 9 {
			t.Errorf("summary=%+v, want adrs=4 registries=1 entries=7 findings=9", result.Summary)
		}
		if result.Findings[0].Kind != "missing_registry_entry" || result.Findings[0].Line != nil ||
			result.Findings[0].ADRID == nil || *result.Findings[0].ADRID != "ADR-0004" {
			t.Errorf("findings[0]=%+v, want missing_registry_entry for ADR-0004 with null line", result.Findings[0])
		}
	})

	t.Run("status fixture exits 2", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "adr.status", "--config", adrStatusFixtureConfig("status"))
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeADRStatusCLIResult(t, stdout)
		assertADRStatusErrorResult(t, result, 7)
		if result.Errors[0].Kind != "adr_document_invalid" || result.Errors[0].Line != nil ||
			result.Errors[0].Path == nil || *result.Errors[0].Path != "docs/decisions/0001-missing-status.md" {
			t.Errorf("errors[0]=%+v, want adr_document_invalid line null for 0001", result.Errors[0])
		}
		last := result.Errors[6]
		if last.Kind != "unknown_adr_status" || last.Line == nil || *last.Line != 3 ||
			last.Path == nil || *last.Path != "docs/decisions/0004-unknown-status.md" ||
			last.ADRID == nil || *last.ADRID != "ADR-0004" {
			t.Errorf("errors[6]=%+v, want unknown_adr_status line 3 for ADR-0004", last)
		}
	})

	t.Run("errors fixture exits 2", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "adr.status", "--config", adrStatusFixtureConfig("errors"))
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeADRStatusCLIResult(t, stdout)
		assertADRStatusErrorResult(t, result, 5)
		if result.Errors[0].Kind != "registry_invalid" || result.Errors[0].Line != nil || result.Errors[0].ADRID != nil ||
			result.Errors[0].Path == nil || *result.Errors[0].Path != "docs/decisions/README.md" {
			t.Errorf("errors[0]=%+v, want registry_invalid line null", result.Errors[0])
		}
		for index, line := range []int{6, 7, 8, 9} {
			item := result.Errors[index+1]
			if item.Kind != "registry_invalid" || item.Line == nil || *item.Line != line {
				t.Errorf("errors[%d]=%+v, want registry_invalid line %d", index+1, item, line)
			}
		}
	})

	t.Run("missing-input fixture exits 2", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "adr.status", "--config", adrStatusFixtureConfig("missing-input"))
		if code != 2 || stderr != "" {
			t.Fatalf("code=%d stderr=%q stdout=%q, want 2/empty", code, stderr, stdout)
		}
		result := decodeADRStatusCLIResult(t, stdout)
		assertADRStatusErrorResult(t, result, 3)
		wantPaths := []string{"README.md", "docs/decisions/0002-missing.md", "docs/decisions/README.md"}
		for index, wantPath := range wantPaths {
			item := result.Errors[index]
			if item.Kind != "input_unreadable" || item.Path == nil || *item.Path != wantPath ||
				item.Line != nil || item.ADRID != nil {
				t.Errorf("errors[%d]=%+v, want input_unreadable path %q", index, item, wantPath)
			}
		}
	})
}

func TestADRStatusOutputFileAndPretty(t *testing.T) {
	claimBase := t.TempDir()
	claimConfig := adrStatusCLIConfig()
	claimConfig["status_claims"] = []any{
		map[string]any{"adr_id": "ADR-0001", "path": "README.md", "template": "Status: {status}"},
	}
	adrStatusCLIProject(t, claimBase, claimConfig)
	writeDocsCLIFile(t, claimBase, "README.md", "Status: предложено\n")
	claimConfigPath := filepath.Join(claimBase, ".groundwork", "adr-status.json")
	cleanFixtureConfig, err := filepath.Abs(adrStatusFixtureConfig("clean"))
	if err != nil {
		t.Fatalf("resolve clean fixture config: %v", err)
	}
	t.Chdir(claimBase)

	code, compactStdout, stderr := runCLI(t, "adr.status", "--config", claimConfigPath)
	if code != 1 || stderr != "" {
		t.Fatalf("compact code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, compactStdout)
	}
	code, prettyStdout, stderr := runCLI(t, "adr.status", "--config", claimConfigPath, "--pretty")
	if code != 1 || stderr != "" {
		t.Fatalf("pretty code=%d stderr=%q stdout=%q, want 1/empty", code, stderr, prettyStdout)
	}
	if !strings.HasPrefix(prettyStdout, "{\n  \"schema_version\": \"groundwork-adr-status-result-v1\",\n") {
		t.Errorf("pretty prefix unexpected:\n%s", prettyStdout)
	}
	if !strings.HasSuffix(prettyStdout, "}\n") || strings.ContainsRune(prettyStdout, '\t') {
		t.Errorf("pretty output must be two-space indented and end with newline:\n%s", prettyStdout)
	}

	t.Run("output file for findings", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "result.json")
		code, stdout, stderr := runCLI(t, "adr.status", "--config", claimConfigPath, "--output", outPath)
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
		code, stdout, stderr := runCLI(t, "adr.status", "--config", claimConfigPath, "--pretty", "--output", outPath)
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
		code, stdout, stderr := runCLI(t, "adr.status", "--config", cleanFixtureConfig, "--output", outPath)
		if code != 0 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 0/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read output file: %v", err)
		}
		if result := decodeADRStatusCLIResult(t, string(data)); result.Status != "clean" {
			t.Errorf("output file status=%q, want clean", result.Status)
		}
	})

	t.Run("output file for error result", func(t *testing.T) {
		base := t.TempDir()
		outPath := filepath.Join(base, "error.json")
		t.Chdir(base)
		code, stdout, stderr := runCLI(t, "adr.status", "--config", "missing.json", "--output", outPath)
		if code != 2 || stdout != "" || stderr != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/empty", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read error output file: %v", err)
		}
		result := decodeADRStatusCLIResult(t, string(data))
		assertADRStatusErrorResult(t, result, 1)
		if result.Errors[0].Kind != "config_unreadable" {
			t.Errorf("error kind=%q, want config_unreadable", result.Errors[0].Kind)
		}
		assertADRStatusNoMachinePath(t, string(data), base)
	})
}

func TestADRStatusOutputWriteFailure(t *testing.T) {
	base := t.TempDir()
	adrStatusCLIProject(t, base, adrStatusCLIConfig())
	t.Chdir(base)

	assertNoADRStatusTempFiles := func(t *testing.T) {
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
	code, stdout, stderr := runCLI(t, "adr.status", "--output", missingDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("missing output dir code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "adr.status") {
		t.Errorf("stderr=%q, want adr.status diagnostic", stderr)
	}
	if _, err := os.Stat(missingDir); !os.IsNotExist(err) {
		t.Errorf("missing output path unexpectedly exists after failure (err=%v)", err)
	}
	assertNoADRStatusTempFiles(t)

	outDir := filepath.Join(base, "outdir")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir outdir: %v", err)
	}
	code, stdout, stderr = runCLI(t, "adr.status", "--output", outDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("output is directory code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	assertNoADRStatusTempFiles(t)

	// A finding run must still report exit 2 when the output cannot be written.
	claimsFixtureConfig, err := filepath.Abs(adrStatusFixtureConfig("claims"))
	if err != nil {
		t.Fatalf("resolve claims fixture config: %v", err)
	}
	code, stdout, stderr = runCLI(t, "adr.status", "--config", claimsFixtureConfig, "--output", missingDir)
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("findings with write failure code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	assertNoADRStatusTempFiles(t)
}

func TestADRStatusOutputCollisionDoesNotOverwriteInputs(t *testing.T) {
	base := t.TempDir()
	firstContent := "# ADR-0001\n\n**Статус:** принято\n"
	secondContent := "# ADR-0002\n\n**Статус:** принято\n"
	otherContent := "other\n"
	claimContent := "Status: принято\n"
	registryContent := "# Registry\n\n## Список ADR\n\n" +
		"- [ADR-0001: First](0001-first.md)\n" +
		"- [ADR-0002: Second](0002-second.md)\n" +
		"- [ADR-0001: Other](other.md)\n" +
		"- [ADR-0002: Missing](missing.md)\n"
	writeDocsCLIFile(t, base, "docs/decisions/0001-first.md", firstContent)
	writeDocsCLIFile(t, base, "docs/decisions/0002-second.md", secondContent)
	writeDocsCLIFile(t, base, "docs/decisions/other.md", otherContent)
	writeDocsCLIFile(t, base, "README.md", claimContent)
	writeDocsCLIFile(t, base, "docs/decisions/README.md", registryContent)
	config := adrStatusCLIConfig()
	config["status_claims"] = []any{
		map[string]any{"adr_id": "ADR-0001", "path": "README.md", "template": "Status: {status}"},
	}
	configPath := filepath.Join(base, ".groundwork", "adr-status.json")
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
		{"config path", ".groundwork/adr-status.json", configPath, string(configData)},
		{"absolute config path", configPath, configPath, string(configData)},
		{"adr input", "docs/decisions/0001-first.md", filepath.Join(base, "docs", "decisions", "0001-first.md"), firstContent},
		{"adr alias", "./docs//decisions/0001-first.md", filepath.Join(base, "docs", "decisions", "0001-first.md"), firstContent},
		{"adr denormalized", "docs/decisions/../decisions/0001-first.md", filepath.Join(base, "docs", "decisions", "0001-first.md"), firstContent},
		{"adr absolute", filepath.Join(base, "docs", "decisions", "0001-first.md"), filepath.Join(base, "docs", "decisions", "0001-first.md"), firstContent},
		{"registry input", "docs/decisions/README.md", filepath.Join(base, "docs", "decisions", "README.md"), registryContent},
		{"claim input", "README.md", filepath.Join(base, "README.md"), claimContent},
		{"normalized target", "docs/decisions/other.md", filepath.Join(base, "docs", "decisions", "other.md"), otherContent},
		{"normalized target alias", "./docs//decisions/other.md", filepath.Join(base, "docs", "decisions", "other.md"), otherContent},
	}
	for _, test := range collisions {
		t.Run(test.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, "adr.status", "--output", test.output)
			if code != 2 || stdout != "" || stderr == "" {
				t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
			}
			if !strings.Contains(stderr, "adr.status") {
				t.Errorf("stderr=%q, want adr.status diagnostic", stderr)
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
		code, stdout, stderr := runCLI(t, "adr.status", "--output", "docs/decisions/missing.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		if _, err := os.Stat(filepath.Join(base, "docs", "decisions", "missing.md")); !os.IsNotExist(err) {
			t.Errorf("missing target was created by --output (err=%v)", err)
		}
	})

	t.Run("hard link alias to adr input", func(t *testing.T) {
		alias := filepath.Join(base, "adr-alias.md")
		if err := os.Link(filepath.Join(base, "docs", "decisions", "0001-first.md"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "adr.status", "--output", "adr-alias.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(alias)
		if err != nil {
			t.Fatalf("read alias: %v", err)
		}
		if string(data) != firstContent {
			t.Errorf("ADR hard-link alias overwritten: %q", string(data))
		}
	})

	t.Run("hard link alias to normalized registry target", func(t *testing.T) {
		alias := filepath.Join(base, "target-alias.md")
		if err := os.Link(filepath.Join(base, "docs", "decisions", "other.md"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "adr.status", "--output", "target-alias.md")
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
		alias := filepath.Join(base, "adr-symlink.md")
		if err := os.Symlink(filepath.Join(base, "docs", "decisions", "0001-first.md"), alias); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		code, stdout, stderr := runCLI(t, "adr.status", "--output", "adr-symlink.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		data, err := os.ReadFile(alias)
		if err != nil {
			t.Fatalf("read alias: %v", err)
		}
		if string(data) != firstContent {
			t.Errorf("input symlink alias overwritten: %q", string(data))
		}
	})

	t.Run("collision with invalid config preserves config", func(t *testing.T) {
		invalidBase := t.TempDir()
		invalidPath := filepath.Join(invalidBase, ".groundwork", "adr-status.json")
		writeDocsCLIFile(t, invalidBase, ".groundwork/adr-status.json", "{invalid")
		t.Chdir(invalidBase)
		code, stdout, stderr := runCLI(t, "adr.status", "--output", ".groundwork/adr-status.json")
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
		code, stdout, stderr := runCLI(t, "adr.status", "--output", ".groundwork/adr-status.json")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		if _, err := os.Stat(filepath.Join(missingBase, ".groundwork", "adr-status.json")); !os.IsNotExist(err) {
			t.Errorf("config file was created by --output (err=%v)", err)
		}
	})

	t.Run("declared input collision wins over root_invalid", func(t *testing.T) {
		rootBase := t.TempDir()
		rootConfig := adrStatusCLIConfig()
		rootConfig["root"] = "../missing-root"
		writeDocsCLIJSON(t, filepath.Join(rootBase, ".groundwork", "adr-status.json"), rootConfig)
		t.Chdir(rootBase)
		code, stdout, stderr := runCLI(t, "adr.status", "--output", "missing-root/docs/decisions/0001-first.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
		code, stdout, stderr = runCLI(t, "adr.status", "--root", "missing-root", "--output", "missing-root/docs/decisions/0001-first.md")
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("--root code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
		}
	})
}

func TestADRStatusOutputCollisionWithRegistryInvalidDoesNotOverwriteTarget(t *testing.T) {
	base := t.TempDir()
	targetContent := "ORIGINAL TARGET CONTENT\n"
	writeDocsCLIFile(t, base, "docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
	writeDocsCLIFile(t, base, "docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** принято\n")
	writeDocsCLIFile(t, base, "docs/decisions/other.md", targetContent)
	writeDocsCLIFile(t, base, "docs/decisions/README.md",
		"# Registry\n\n## Список ADR\n\n"+
			"- [ADR-0001: First](0001-first.md)\n"+
			"- [ADR-0002: Second](0002-second.md)\n"+
			"- [ADR-0001: Other](other.md)\n")
	writeDocsCLIFile(t, base, "docs/decisions/BROKEN.md", "# Broken\n\nno section heading here\n")
	config := adrStatusCLIConfig()
	config["registries"] = []any{
		map[string]any{"path": "docs/decisions/README.md", "section": "Список ADR", "entry_prefix": "- ["},
		map[string]any{"path": "docs/decisions/BROKEN.md", "section": "Список ADR", "entry_prefix": "- ["},
	}
	writeDocsCLIJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "adr.status", "--output", "docs/decisions/other.md")
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("code=%d stdout=%q stderr=%q, want 2/empty/diagnostic", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "output path must not overwrite") {
		t.Errorf("stderr=%q, want output collision diagnostic", stderr)
	}
	data, err := os.ReadFile(filepath.Join(base, "docs", "decisions", "other.md"))
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if string(data) != targetContent {
		t.Errorf("target changed: %q", string(data))
	}
}

func TestADRStatusDogfoodConfig(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	t.Chdir(repoRoot)

	code, stdout, stderr := runCLI(t, "adr.status")
	if code != 0 || stderr != "" {
		t.Fatalf("dogfood code=%d stderr=%q stdout=%s", code, stderr, stdout)
	}
	result := decodeADRStatusCLIResult(t, stdout)
	if result.SchemaVersion != "groundwork-adr-status-result-v1" || result.Status != "clean" {
		t.Fatalf("dogfood result header=(%q, %q), want clean result", result.SchemaVersion, result.Status)
	}
	if len(result.Findings) != 0 || len(result.Errors) != 0 {
		t.Fatalf("dogfood findings=%+v errors=%+v, want none", result.Findings, result.Errors)
	}
	wantSummary := adrStatusCLISummary{
		ScanComplete:           true,
		ADRsChecked:            7,
		SupersededADRsChecked:  0,
		RegistriesChecked:      1,
		RegistryEntriesChecked: 7,
		StatusClaimsChecked:    3,
		FindingCount:           0,
		ErrorCount:             0,
	}
	if result.Summary != wantSummary {
		t.Errorf("dogfood summary=%+v, want %+v", result.Summary, wantSummary)
	}
	assertADRStatusNoMachinePath(t, stdout, repoRoot)
}
