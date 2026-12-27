package ciwatch

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncodeReportNullableFieldsAndDeterminism(t *testing.T) {
	report := Report{
		SchemaVersion: ReportSchemaVersion,
		Provider:      ProviderGitHubActions,
		State:         StateTimeout,
		Repository:    "acme/demo",
		SHA:           "abc123",
		Workflow:      "custom-ci",
		Event:         "pull_request",
	}
	data, err := EncodeReport(report, false)
	if err != nil {
		t.Fatalf("EncodeReport: %v", err)
	}
	if !bytes.HasSuffix(data, []byte("\n")) {
		t.Fatalf("encoded report must end with newline: %q", data)
	}
	again, err := EncodeReport(report, false)
	if err != nil {
		t.Fatalf("EncodeReport second: %v", err)
	}
	if !bytes.Equal(data, again) {
		t.Fatalf("EncodeReport not deterministic:\n%s\n%s", data, again)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	for _, field := range []string{"pull_request", "branch", "run_id", "run_url", "message", "jobs"} {
		value, ok := decoded[field]
		if !ok {
			t.Errorf("missing field %q", field)
			continue
		}
		if field == "jobs" {
			jobs, ok := value.([]any)
			if !ok || len(jobs) != 0 {
				t.Errorf("jobs=%v, want empty array", value)
			}
			continue
		}
		if value != nil {
			t.Errorf("%s=%v, want null", field, value)
		}
	}

	pretty, err := EncodeReport(report, true)
	if err != nil {
		t.Fatalf("EncodeReport pretty: %v", err)
	}
	if !strings.Contains(string(pretty), "\n  \"schema_version\": \"") {
		t.Errorf("pretty report must use two-space indentation:\n%s", pretty)
	}
	var prettyDecoded map[string]any
	if err := json.Unmarshal(pretty, &prettyDecoded); err != nil {
		t.Fatalf("decode pretty report: %v", err)
	}
	if prettyDecoded["state"] != StateTimeout {
		t.Errorf("pretty state=%v, want timeout", prettyDecoded["state"])
	}
}

func TestEncodeReportJobFields(t *testing.T) {
	report := Report{
		SchemaVersion: ReportSchemaVersion,
		Provider:      ProviderGitHubActions,
		State:         StateFailure,
		Repository:    "acme/demo",
		SHA:           "abc123",
		Workflow:      "custom-ci",
		Event:         "pull_request",
		Jobs: []Job{
			{Name: "lint", Status: "missing"},
			{Name: "test", Status: "completed", Conclusion: stringPtr("failure"), URL: stringPtr("https://job/2"), LogURL: stringPtr("logs/2-test.log")},
		},
	}
	data, err := EncodeReport(report, false)
	if err != nil {
		t.Fatalf("EncodeReport: %v", err)
	}
	var decoded struct {
		Jobs []map[string]any `json:"jobs"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if len(decoded.Jobs) != 2 {
		t.Fatalf("jobs=%v, want 2", decoded.Jobs)
	}
	for _, field := range []string{"name", "status", "conclusion", "url", "log_url", "job_id", "steps"} {
		if _, ok := decoded.Jobs[0][field]; !ok {
			t.Errorf("first job missing nullable field %q: %v", field, decoded.Jobs[0])
		}
	}
	if decoded.Jobs[0]["conclusion"] != nil || decoded.Jobs[0]["url"] != nil || decoded.Jobs[0]["log_url"] != nil || decoded.Jobs[0]["job_id"] != nil {
		t.Errorf("missing job must serialize nullable fields as null: %v", decoded.Jobs[0])
	}
	steps, ok := decoded.Jobs[0]["steps"].([]any)
	if !ok || len(steps) != 0 {
		t.Errorf("missing job steps=%v, want empty array", decoded.Jobs[0]["steps"])
	}
	if decoded.Jobs[1]["url"] != "https://job/2" || decoded.Jobs[1]["log_url"] != "logs/2-test.log" {
		t.Errorf("second job fields=%v", decoded.Jobs[1])
	}
}

func TestReportExitCodes(t *testing.T) {
	cases := map[string]int{
		StateSuccess:   0,
		StateFailure:   1,
		StateCancelled: 1,
		StateTimeout:   1,
		StateError:     2,
		"unknown":      2,
		"":             2,
	}
	for state, want := range cases {
		if got := (Report{State: state}).ExitCode(); got != want {
			t.Errorf("state=%q exit=%d, want %d", state, got, want)
		}
	}
}

func TestWriteReportReplacesAtomically(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "report.json")
	if err := WriteReport(path, Report{SchemaVersion: ReportSchemaVersion, State: StateSuccess}, false); err != nil {
		t.Fatalf("WriteReport first: %v", err)
	}
	if err := WriteReport(path, Report{SchemaVersion: ReportSchemaVersion, State: StateFailure}, true); err != nil {
		t.Fatalf("WriteReport second: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "report.json" {
		t.Fatalf("dir entries=%v, want only report.json", entries)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	var decoded Report
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if decoded.State != StateFailure {
		t.Fatalf("state=%q, want failure", decoded.State)
	}
	if !strings.Contains(string(data), "\n  \"schema_version\"") {
		t.Errorf("plain WriteReport should keep canonical compact encoding, got %s", data)
	}
}

func TestWriteReportDirNames(t *testing.T) {
	base := t.TempDir()
	number := 12
	report := Report{
		SchemaVersion: ReportSchemaVersion,
		Provider:      ProviderGitHubActions,
		State:         StateSuccess,
		Repository:    "acme/demo",
		PullRequest:   &number,
		SHA:           "abc/def",
		Workflow:      "custom-ci",
		Event:         "pull_request",
	}
	dir := filepath.Join(base, "nested", "reports")
	path, err := WriteReportDir(dir, report)
	if err != nil {
		t.Fatalf("WriteReportDir: %v", err)
	}
	wantPath := filepath.Join(dir, "pr-12-abc-def.json")
	if path != wantPath {
		t.Fatalf("path=%q, want %q", path, wantPath)
	}
	if _, err := os.Stat(wantPath); err != nil {
		t.Fatalf("stat report: %v", err)
	}

	report.PullRequest = nil
	report.SHA = ""
	path, err = WriteReportDir(dir, report)
	if err != nil {
		t.Fatalf("WriteReportDir without PR: %v", err)
	}
	if filepath.Base(path) != "sha-unknown.json" {
		t.Fatalf("filename=%q, want sha-unknown.json", filepath.Base(path))
	}
}

func TestSanitizeFilePart(t *testing.T) {
	cases := map[string]string{
		"":                "unknown",
		"   ":             "unknown",
		"---":             "unknown",
		"abc-def_123.git": "abc-def_123.git",
		"a/b c(d)":        "a-b-c-d",
		"../escape":       "escape",
	}
	for input, want := range cases {
		if got := sanitizeFilePart(input); got != want {
			t.Errorf("sanitizeFilePart(%q)=%q, want %q", input, got, want)
		}
	}
}
