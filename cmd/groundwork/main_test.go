package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type cliResult struct {
	Status string `json:"status"`
	Errors []struct {
		Kind string `json:"kind"`
	} `json:"errors"`
}

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func fixturePath(parts ...string) string {
	base := []string{"..", "..", "internal", "testdata", "docslinks"}
	return filepath.Join(append(base, parts...)...)
}

func decodeCLIResult(t *testing.T, stdout string) cliResult {
	t.Helper()
	var result cliResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
	}
	return result
}

func TestVersion(t *testing.T) {
	code, stdout, stderr := runCLI(t, "version")
	if code != 0 {
		t.Fatalf("exit code=%d, want 0 (stderr=%q)", code, stderr)
	}
	if !strings.HasPrefix(stdout, "groundwork ") {
		t.Errorf("stdout=%q, want groundwork version", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr=%q, want empty", stderr)
	}
}

func TestRootHelp(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"--help"}, {"-h"}} {
		code, stdout, stderr := runCLI(t, args...)
		if code != 0 {
			t.Errorf("%v: exit code=%d, want 0", args, code)
		}
		if !strings.Contains(stdout, "groundwork docs.links") {
			t.Errorf("%v: stdout=%q, want usage", args, stdout)
		}
		if stderr != "" {
			t.Errorf("%v: stderr=%q, want empty", args, stderr)
		}
	}
}

func TestDocsLinksHelp(t *testing.T) {
	code, stdout, stderr := runCLI(t, "docs.links", "--help")
	if code != 0 {
		t.Fatalf("exit code=%d, want 0 (stderr=%q)", code, stderr)
	}
	if !strings.Contains(stdout, "--profile") {
		t.Errorf("stdout=%q, want docs.links usage", stdout)
	}
}

func TestNoCommandIsUsageError(t *testing.T) {
	code, stdout, stderr := runCLI(t)
	if code != 2 {
		t.Errorf("exit code=%d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout=%q, want empty", stdout)
	}
	if !strings.Contains(stderr, "Usage:") {
		t.Errorf("stderr=%q, want usage", stderr)
	}
}

func TestUnknownCommandIsUsageError(t *testing.T) {
	code, stdout, stderr := runCLI(t, "unknown")
	if code != 2 {
		t.Errorf("exit code=%d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout=%q, want empty", stdout)
	}
	if !strings.Contains(stderr, "unknown command") {
		t.Errorf("stderr=%q, want unknown command message", stderr)
	}
}

func TestDocsLinksUsesDefaultProfile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	code, stdout, stderr := runCLI(t, "docs.links")
	if code != 2 {
		t.Errorf("exit code=%d, want 2", code)
	}
	if stderr != "" {
		t.Errorf("stderr=%q, want empty", stderr)
	}
	result := decodeCLIResult(t, stdout)
	if result.Status != "error" {
		t.Errorf("status=%q, want error", result.Status)
	}
	if len(result.Errors) != 1 || result.Errors[0].Kind != "input_unreadable" {
		t.Errorf("errors=%+v, want input_unreadable for missing default profile", result.Errors)
	}
}

func TestDocsLinksReadsDefaultProfile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	profileDir := filepath.Join(dir, ".groundwork")
	if err := os.MkdirAll(profileDir, 0o755); err != nil {
		t.Fatalf("create default profile directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(profileDir, "profile.json"), []byte("{"), 0o644); err != nil {
		t.Fatalf("write default profile: %v", err)
	}

	code, stdout, stderr := runCLI(t, "docs.links")
	if code != 2 {
		t.Errorf("exit code=%d, want 2", code)
	}
	if stderr != "" {
		t.Errorf("stderr=%q, want empty", stderr)
	}
	result := decodeCLIResult(t, stdout)
	if result.Status != "error" {
		t.Errorf("status=%q, want error", result.Status)
	}
	if len(result.Errors) == 0 || result.Errors[0].Kind != "invalid_profile" {
		t.Errorf("errors=%+v, want invalid_profile from the default profile", result.Errors)
	}
}

func TestDocsLinksRejectsUnknownFlag(t *testing.T) {
	code, stdout, _ := runCLI(t, "docs.links", "--nope")
	if code != 2 {
		t.Errorf("exit code=%d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout=%q, want empty", stdout)
	}
}

func TestDocsLinksCleanRun(t *testing.T) {
	code, stdout, stderr := runCLI(t, "docs.links", "--profile", fixturePath("clean", "profile.json"))
	if code != 0 {
		t.Fatalf("exit code=%d, want 0 (stderr=%q)", code, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr=%q, want empty", stderr)
	}
	result := decodeCLIResult(t, stdout)
	if result.Status != "clean" {
		t.Errorf("status=%q, want clean", result.Status)
	}
	if !strings.HasSuffix(stdout, "\n") {
		t.Errorf("stdout must end with a newline")
	}
}

func TestDocsLinksFindingsRun(t *testing.T) {
	code, stdout, stderr := runCLI(t, "docs.links", "--profile", fixturePath("findings", "profile.json"))
	if code != 1 {
		t.Fatalf("exit code=%d, want 1 (stderr=%q)", code, stderr)
	}
	result := decodeCLIResult(t, stdout)
	if result.Status != "findings" {
		t.Errorf("status=%q, want findings", result.Status)
	}
}

func TestDocsLinksApprovalMissingRun(t *testing.T) {
	code, stdout, stderr := runCLI(t, "docs.links", "--profile", fixturePath("cases", "approval-missing", "profile.json"))
	if code != 2 {
		t.Fatalf("exit code=%d, want 2 (stderr=%q)", code, stderr)
	}
	result := decodeCLIResult(t, stdout)
	if result.Status != "error" {
		t.Errorf("status=%q, want error", result.Status)
	}
	found := false
	for _, item := range result.Errors {
		if item.Kind == "profile_not_approved" {
			found = true
		}
	}
	if !found {
		t.Errorf("errors=%+v, want profile_not_approved", result.Errors)
	}
}

func TestDocsLinksPretty(t *testing.T) {
	code, stdout, stderr := runCLI(t, "docs.links", "--profile", fixturePath("clean", "profile.json"), "--pretty")
	if code != 0 {
		t.Fatalf("exit code=%d, want 0 (stderr=%q)", code, stderr)
	}
	if !strings.Contains(stdout, "\n  \"schema_version\"") {
		t.Errorf("stdout is not indented with two spaces:\n%s", stdout)
	}
	if !strings.HasSuffix(stdout, "\n") {
		t.Errorf("stdout must end with a newline")
	}
}

func TestDocsLinksOutputFile(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "result.json")

	code, stdout, stderr := runCLI(
		t,
		"docs.links",
		"--profile", fixturePath("clean", "profile.json"),
		"--output", outputPath,
	)
	if code != 0 {
		t.Fatalf("exit code=%d, want 0 (stderr=%q)", code, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout=%q, want empty when --output is set", stdout)
	}

	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	result := decodeCLIResult(t, string(data))
	if result.Status != "clean" {
		t.Errorf("status=%q, want clean", result.Status)
	}
	fixture, err := os.ReadFile(fixturePath("clean", "expected.json"))
	if err != nil {
		t.Fatalf("read expected fixture: %v", err)
	}
	var want cliResult
	if err := json.Unmarshal(fixture, &want); err != nil {
		t.Fatalf("decode expected fixture: %v", err)
	}
	if result.Status != want.Status {
		t.Errorf("status=%q, want %q", result.Status, want.Status)
	}
}

type agentsStaticCLIResult struct {
	SchemaVersion string `json:"schema_version"`
	Status        string `json:"status"`
	Findings      []struct {
		Kind    string `json:"kind"`
		Path    string `json:"path"`
		Line    *int   `json:"line"`
		Message string `json:"message"`
	} `json:"findings"`
	Errors []struct {
		Kind    string  `json:"kind"`
		Path    *string `json:"path"`
		Message string  `json:"message"`
	} `json:"errors"`
	Summary struct {
		ScanComplete      bool `json:"scan_complete"`
		TargetsChecked    int  `json:"targets_checked"`
		BlocksChecked     int  `json:"blocks_checked"`
		ReferencesChecked int  `json:"references_checked"`
		FindingCount      int  `json:"finding_count"`
		ErrorCount        int  `json:"error_count"`
	} `json:"summary"`
}

func decodeAgentsStaticResult(t *testing.T, output string) agentsStaticCLIResult {
	t.Helper()
	var result agentsStaticCLIResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("stdout is not valid agents.static JSON: %v\n%s", err, output)
	}
	return result
}

func writeAgentsProjectFile(t *testing.T, root, relativePath, content string) string {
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

func newAgentsProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeAgentsProjectFile(t, dir, ".groundwork/agents-static.json", `{
  "schema_version": "groundwork-agents-static-config-v1",
  "root": "..",
  "canonical_source": "rules.md",
  "markers": {"start": "<!-- start -->", "end": "<!-- end -->"},
  "targets": ["AGENTS.md"],
  "references": ["rules.md"]
}
`)
	writeAgentsProjectFile(t, dir, "rules.md", "line one\nline two\n")
	writeAgentsProjectFile(t, dir, "AGENTS.md", "intro\n<!-- start -->\nline one\nline two\n<!-- end -->\noutro\n")
	return dir
}

func TestRootHelpMentionsAgentsStatic(t *testing.T) {
	code, stdout, stderr := runCLI(t, "help")
	if code != 0 || stderr != "" {
		t.Fatalf("exit=%d stderr=%q, want 0 and empty stderr", code, stderr)
	}
	if !strings.Contains(stdout, "agents.static") {
		t.Errorf("stdout=%q, want agents.static command", stdout)
	}
}

func TestAgentsStaticHelp(t *testing.T) {
	code, stdout, stderr := runCLI(t, "agents.static", "--help")
	if code != 0 {
		t.Fatalf("exit code=%d, want 0 (stderr=%q)", code, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr=%q, want empty", stderr)
	}
	for _, expected := range []string{"--config", "--root", "--output", "--pretty", "groundwork agents.static"} {
		if !strings.Contains(stdout, expected) {
			t.Errorf("stdout=%q, want %q", stdout, expected)
		}
	}
}

func TestAgentsStaticUsageErrors(t *testing.T) {
	tests := [][]string{
		{"agents.static", "--nope"},
		{"agents.static", "--config"},
		{"agents.static", "extra"},
	}
	for _, args := range tests {
		code, stdout, stderr := runCLI(t, args...)
		if code != 2 {
			t.Errorf("%v: exit code=%d, want 2", args, code)
		}
		if stdout != "" {
			t.Errorf("%v: stdout=%q, want empty", args, stdout)
		}
		if stderr == "" {
			t.Errorf("%v: stderr is empty, want diagnostic", args)
		}
	}
}

func TestAgentsStaticDefaultConfigFromWorkingDirectory(t *testing.T) {
	dir := newAgentsProject(t)
	t.Chdir(dir)

	code, stdout, stderr := runCLI(t, "agents.static")
	if code != 0 {
		t.Fatalf("exit code=%d, want 0 (stderr=%q stdout=%q)", code, stderr, stdout)
	}
	if stderr != "" {
		t.Errorf("stderr=%q, want empty", stderr)
	}
	if strings.Count(stdout, "\n") != 1 || !strings.HasSuffix(stdout, "\n") {
		t.Errorf("compact stdout must be one line with trailing newline: %q", stdout)
	}
	result := decodeAgentsStaticResult(t, stdout)
	if result.SchemaVersion != "groundwork-agents-static-result-v1" || result.Status != "clean" {
		t.Errorf("result=%+v, want clean result", result)
	}
	if !result.Summary.ScanComplete || result.Summary.TargetsChecked != 1 ||
		result.Summary.BlocksChecked != 1 || result.Summary.ReferencesChecked != 1 ||
		result.Summary.FindingCount != 0 || result.Summary.ErrorCount != 0 {
		t.Errorf("summary=%+v", result.Summary)
	}
	if len(result.Findings) != 0 || len(result.Errors) != 0 {
		t.Errorf("findings=%+v errors=%+v, want empty", result.Findings, result.Errors)
	}
}

func TestAgentsStaticExplicitConfigAndRootPrecedence(t *testing.T) {
	base := t.TempDir()
	// Default config in cwd is invalid and must be ignored when --config is set.
	writeAgentsProjectFile(t, base, ".groundwork/agents-static.json", `{`)
	writeAgentsProjectFile(t, base, "configs/agents.json", `{
  "schema_version": "groundwork-agents-static-config-v1",
  "root": "missing-configured-root",
  "canonical_source": "rules.md",
  "markers": {"start": "S", "end": "E"},
  "targets": ["AGENTS.md"]
}
`)
	writeAgentsProjectFile(t, base, "project/rules.md", "rule\n")
	writeAgentsProjectFile(t, base, "project/AGENTS.md", "S\nrule\nE\n")
	t.Chdir(base)

	code, stdout, stderr := runCLI(t, "agents.static", "--config", "configs/agents.json", "--root", "project")
	if code != 0 {
		t.Fatalf("exit code=%d, want 0 (stderr=%q stdout=%q)", code, stderr, stdout)
	}
	result := decodeAgentsStaticResult(t, stdout)
	if result.Status != "clean" || len(result.Errors) != 0 {
		t.Errorf("result=%+v, want clean", result)
	}
}

func TestAgentsStaticFindingsExitCode(t *testing.T) {
	dir := newAgentsProject(t)
	writeAgentsProjectFile(t, dir, "AGENTS.md", "intro\n<!-- start -->\nline one changed\nline two\n<!-- end -->\n")
	t.Chdir(dir)

	code, stdout, stderr := runCLI(t, "agents.static")
	if code != 1 {
		t.Fatalf("exit code=%d, want 1 (stderr=%q)", code, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr=%q, want empty", stderr)
	}
	result := decodeAgentsStaticResult(t, stdout)
	if result.Status != "findings" || len(result.Findings) != 1 {
		t.Fatalf("result=%+v, want one finding", result)
	}
	finding := result.Findings[0]
	if finding.Kind != "block_drift" || finding.Path != "AGENTS.md" || finding.Line == nil || *finding.Line != 2 {
		t.Errorf("finding=%+v, want block_drift AGENTS.md line 2", finding)
	}
	if result.Summary.BlocksChecked != 1 || result.Summary.FindingCount != 1 {
		t.Errorf("summary=%+v", result.Summary)
	}
}

func TestAgentsStaticErrorExitCode(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	code, stdout, stderr := runCLI(t, "agents.static")
	if code != 2 {
		t.Fatalf("exit code=%d, want 2 (stderr=%q)", code, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr=%q, want empty", stderr)
	}
	result := decodeAgentsStaticResult(t, stdout)
	if result.Status != "error" || result.Summary.ScanComplete || len(result.Findings) != 0 {
		t.Errorf("result=%+v, want preflight error", result)
	}
	if len(result.Errors) != 1 || result.Errors[0].Kind != "config_unreadable" || result.Errors[0].Path != nil {
		t.Errorf("errors=%+v, want config_unreadable with null path", result.Errors)
	}
	if result.Summary.TargetsChecked != 0 || result.Summary.BlocksChecked != 0 ||
		result.Summary.ReferencesChecked != 0 || result.Summary.FindingCount != 0 || result.Summary.ErrorCount != 1 {
		t.Errorf("summary=%+v, want zero counters and error_count 1", result.Summary)
	}
}

func TestAgentsStaticOutputFileAndPretty(t *testing.T) {
	dir := newAgentsProject(t)
	t.Chdir(dir)

	outputPath := filepath.Join(t.TempDir(), "result.json")
	code, stdout, stderr := runCLI(t, "agents.static", "--output", outputPath, "--pretty")
	if code != 0 {
		t.Fatalf("exit code=%d, want 0 (stderr=%q)", code, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout=%q, want empty when --output is set", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr=%q, want empty", stderr)
	}
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if !strings.Contains(string(data), "\n  \"schema_version\"") || !strings.HasSuffix(string(data), "\n") {
		t.Errorf("output JSON is not two-space pretty JSON with trailing newline:\n%s", data)
	}
	result := decodeAgentsStaticResult(t, string(data))
	if result.Status != "clean" {
		t.Errorf("status=%q, want clean", result.Status)
	}
}

func TestAgentsStaticOutputWriteFailure(t *testing.T) {
	dir := newAgentsProject(t)
	t.Chdir(dir)
	outputDir := filepath.Join(t.TempDir(), "existing-dir")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatalf("create output directory: %v", err)
	}

	code, stdout, stderr := runCLI(t, "agents.static", "--output", outputDir)
	if code != 2 {
		t.Errorf("exit code=%d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout=%q, want empty on output failure", stdout)
	}
	if stderr == "" {
		t.Errorf("stderr is empty, want diagnostic")
	}
}

func TestAgentsStaticOutputCollisionRejectsWithoutOverwrite(t *testing.T) {
	dir := newAgentsProject(t)
	t.Chdir(dir)
	configBefore, err := os.ReadFile(filepath.Join(dir, ".groundwork", "agents-static.json"))
	if err != nil {
		t.Fatalf("read config before: %v", err)
	}
	agentsBefore, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read target before: %v", err)
	}

	for _, outputPath := range []string{".groundwork/agents-static.json", "AGENTS.md", "rules.md"} {
		code, stdout, stderr := runCLI(t, "agents.static", "--output", outputPath)
		if code != 2 {
			t.Errorf("output=%s: exit code=%d, want 2", outputPath, code)
		}
		if stdout != "" {
			t.Errorf("output=%s: stdout=%q, want empty", outputPath, stdout)
		}
		if stderr == "" {
			t.Errorf("output=%s: stderr is empty, want diagnostic", outputPath)
		}
	}

	configAfter, _ := os.ReadFile(filepath.Join(dir, ".groundwork", "agents-static.json"))
	agentsAfter, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if string(configBefore) != string(configAfter) || string(agentsBefore) != string(agentsAfter) {
		t.Error("input files changed after rejected --output collision")
	}
}

func TestAgentsStaticDogfoodRepository(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repository root: %v", err)
	}
	t.Chdir(repoRoot)

	code, stdout, stderr := runCLI(t, "agents.static")
	if code != 0 {
		t.Fatalf("dogfood exit code=%d, want 0 (stderr=%q stdout=%q)", code, stderr, stdout)
	}
	clean := decodeAgentsStaticResult(t, stdout)
	if clean.Status != "clean" || len(clean.Findings) != 0 || len(clean.Errors) != 0 {
		t.Fatalf("dogfood result=%+v, want clean", clean)
	}
	if !clean.Summary.ScanComplete || clean.Summary.TargetsChecked != 1 ||
		clean.Summary.BlocksChecked != 1 || clean.Summary.ReferencesChecked != 1 {
		t.Errorf("dogfood summary=%+v", clean.Summary)
	}

	driftConfig, err := filepath.Abs(filepath.Join("internal", "checks", "agentsstatic", "testdata", "drift", ".groundwork", "agents-static.json"))
	if err != nil {
		t.Fatalf("resolve drift fixture config: %v", err)
	}
	code, stdout, stderr = runCLI(t, "agents.static", "--config", driftConfig)
	if code != 1 {
		t.Fatalf("drift fixture exit code=%d, want 1 (stderr=%q stdout=%q)", code, stderr, stdout)
	}
	drift := decodeAgentsStaticResult(t, stdout)
	if drift.Status != "findings" || len(drift.Findings) != 1 || drift.Findings[0].Kind != "block_drift" {
		t.Errorf("drift result=%+v, want one block_drift finding", drift)
	}
}
