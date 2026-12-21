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
