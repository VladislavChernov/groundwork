package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/ciwatch"
)

func TestHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--help"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit=%d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "Usage:") || !strings.Contains(stdout.String(), "--sha") {
		t.Errorf("stdout=%q, want usage", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr=%q, want empty", stderr.String())
	}
}

func TestUsageErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"unknown flag", []string{"--unknown"}, "flag provided but not defined"},
		{"unexpected argument", []string{"extra"}, "unexpected argument"},
		{"remote without refs file", []string{"--remote", "origin"}, "must be used together"},
		{"refs file without remote", []string{"--refs-file", "refs.txt"}, "must be used together"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr)
			if code != 2 {
				t.Fatalf("exit=%d, want 2", code)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout=%q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), tc.want) {
				t.Errorf("stderr=%q, want substring %q", stderr.String(), tc.want)
			}
		})
	}
}

func TestSyncFlagsPassedToWatcher(t *testing.T) {
	previous := runWatch
	t.Cleanup(func() { runWatch = previous })
	var captured ciwatch.Options
	runWatch = func(ctx context.Context, options ciwatch.Options) ciwatch.Report {
		captured = options
		return ciwatch.Report{
			SchemaVersion: ciwatch.ReportSchemaVersion,
			Provider:      ciwatch.ProviderGitHubActions,
			State:         ciwatch.StateSuccess,
			Repository:    options.Repository,
			SHA:           options.SHA,
			Workflow:      options.Workflow,
			Event:         options.Event,
			Jobs:          []ciwatch.Job{{Name: "lint", Status: "completed"}},
		}
	}
	args := []string{
		"--config", "custom-config.json",
		"--sha", "abc123",
		"--pull-request", "9",
		"--repository", "flag/repo",
		"--workflow", "custom-workflow",
		"--job", "lint",
		"--job", "test (linux)",
		"--event", "push",
		"--logs-dir", "failed-logs",
		"--step-log", "23:4",
		"--step-log", "24:8",
		"--poll-seconds", "7",
		"--discovery-timeout-minutes", "11",
		"--jobs-timeout-minutes", "13",
		"--wait-for-head-seconds", "17",
	}
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit=%d, want 0, stderr=%s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr=%q, want empty", stderr.String())
	}
	if captured.ConfigPath != "custom-config.json" || captured.SHA != "abc123" || captured.PullRequest != 9 {
		t.Errorf("captured identity=%+v", captured)
	}
	if captured.Repository != "flag/repo" || captured.Workflow != "custom-workflow" || captured.Event != "push" {
		t.Errorf("captured overrides=%+v", captured)
	}
	if len(captured.Jobs) != 2 || captured.Jobs[0] != "lint" || captured.Jobs[1] != "test (linux)" {
		t.Errorf("captured jobs=%v", captured.Jobs)
	}
	if captured.LogsDir != "failed-logs" || captured.PollSeconds != 7 || captured.DiscoveryTimeoutMin != 11 || captured.JobsTimeoutMin != 13 || captured.WaitForHeadSeconds != 17 {
		t.Errorf("captured numeric/log options=%+v", captured)
	}
	if len(captured.StepLogs) != 2 || captured.StepLogs[0] != "23:4" || captured.StepLogs[1] != "24:8" {
		t.Errorf("captured step logs=%v", captured.StepLogs)
	}
	if captured.ReportPath != "" || captured.Pretty {
		t.Errorf("captured output options=%+v", captured)
	}
	var decoded ciwatch.Report
	if err := json.Unmarshal(stdout.Bytes(), &decoded); err != nil {
		t.Fatalf("decode stdout report: %v (stdout=%q)", err, stdout.String())
	}
	if decoded.State != ciwatch.StateSuccess || decoded.Repository != "flag/repo" {
		t.Errorf("decoded stdout=%+v", decoded)
	}
}

func TestSyncPrettyAndReportFile(t *testing.T) {
	previous := runWatch
	t.Cleanup(func() { runWatch = previous })
	runWatch = func(ctx context.Context, options ciwatch.Options) ciwatch.Report {
		return ciwatch.Report{
			SchemaVersion: ciwatch.ReportSchemaVersion,
			Provider:      ciwatch.ProviderGitHubActions,
			State:         ciwatch.StateFailure,
			Repository:    "acme/demo",
			SHA:           options.SHA,
			Workflow:      "custom-ci",
			Event:         "pull_request",
			Jobs:          []ciwatch.Job{{Name: "lint", Status: "completed"}},
		}
	}
	t.Run("stdout pretty", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--sha", "abc123", "--pretty"}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("exit=%d, want 1", code)
		}
		if !strings.Contains(stdout.String(), "\n  \"schema_version\"") {
			t.Errorf("stdout not pretty: %q", stdout.String())
		}
	})
	t.Run("report file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nested", "report.json")
		var stdout, stderr bytes.Buffer
		code := run([]string{"--sha", "abc123", "--report", path, "--pretty"}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("exit=%d, want 1, stderr=%s", code, stderr.String())
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout=%q, want empty with --report", stdout.String())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read report file: %v", err)
		}
		if !strings.Contains(string(data), "\n  \"state\": \"failure\"") {
			t.Errorf("report file not pretty-encoded: %s", data)
		}
		var decoded ciwatch.Report
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("decode report file: %v", err)
		}
		if decoded.State != ciwatch.StateFailure {
			t.Errorf("state=%q, want failure", decoded.State)
		}
	})
	t.Run("report write failure", func(t *testing.T) {
		blocker := filepath.Join(t.TempDir(), "not-a-dir")
		if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
			t.Fatalf("write blocker: %v", err)
		}
		var stdout, stderr bytes.Buffer
		code := run([]string{"--sha", "abc123", "--report", filepath.Join(blocker, "report.json")}, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit=%d, want 2", code)
		}
		if !strings.Contains(stderr.String(), "groundwork-ci-watch:") {
			t.Errorf("stderr=%q, want diagnostic", stderr.String())
		}
	})
}

func TestRefsModeFlagsAndExitCodes(t *testing.T) {
	previous := runRefs
	t.Cleanup(func() { runRefs = previous })
	var captured ciwatch.RefsOptions
	current := ciwatch.RefsResult{
		Reports: []ciwatch.Report{{State: ciwatch.StateSuccess}},
		Notes:   []string{"no open pull request for pushed branch"},
	}
	runRefs = func(ctx context.Context, options ciwatch.RefsOptions) ciwatch.RefsResult {
		captured = options
		return current
	}
	args := []string{
		"--config", "custom-config.json",
		"--remote", "upstream",
		"--refs-file", "refs.txt",
		"--report-dir", "reports",
	}

	t.Run("success with note", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit=%d, want 0", code)
		}
		if captured.ConfigPath != "custom-config.json" || captured.Remote != "upstream" || captured.RefsFile != "refs.txt" || captured.ReportDir != "reports" {
			t.Errorf("captured refs options=%+v", captured)
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout=%q, want empty in refs mode", stdout.String())
		}
		if !strings.Contains(stderr.String(), "no open pull request") {
			t.Errorf("stderr=%q, want note", stderr.String())
		}
	})

	t.Run("failure report exits 1", func(t *testing.T) {
		current = ciwatch.RefsResult{
			Reports: []ciwatch.Report{{State: ciwatch.StateSuccess}, {State: ciwatch.StateFailure}},
		}
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("exit=%d, want 1", code)
		}
	})

	t.Run("timeout report exits 1", func(t *testing.T) {
		current = ciwatch.RefsResult{Reports: []ciwatch.Report{{State: ciwatch.StateTimeout}}}
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("exit=%d, want 1", code)
		}
	})

	t.Run("error report exits 2", func(t *testing.T) {
		current = ciwatch.RefsResult{
			Reports: []ciwatch.Report{{State: ciwatch.StateFailure}, {State: ciwatch.StateError}},
			Notes:   []string{"config unreadable"},
		}
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit=%d, want 2", code)
		}
		if !strings.Contains(stderr.String(), "config unreadable") {
			t.Errorf("stderr=%q, want note", stderr.String())
		}
	})

	t.Run("persistence error exits 2 despite successful CI", func(t *testing.T) {
		current = ciwatch.RefsResult{
			Reports:           []ciwatch.Report{{State: ciwatch.StateSuccess}},
			PersistenceErrors: []string{"create report dir failed"},
			Notes:             []string{"create report dir failed"},
		}
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit=%d, want 2", code)
		}
		if !strings.Contains(stderr.String(), "create report dir failed") {
			t.Errorf("stderr=%q, want report persistence diagnostic", stderr.String())
		}
	})

	t.Run("no reports exits 0", func(t *testing.T) {
		current = ciwatch.RefsResult{Notes: []string{"no open pull request"}}
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit=%d, want 0", code)
		}
	})
}

func TestStringList(t *testing.T) {
	var jobs stringList
	if err := jobs.Set("lint"); err != nil {
		t.Fatalf("Set lint: %v", err)
	}
	if err := jobs.Set("test"); err != nil {
		t.Fatalf("Set test: %v", err)
	}
	if jobs.String() != "lint,test" || len(jobs) != 2 {
		t.Errorf("jobs=%v, want [lint test]", jobs)
	}
	if err := jobs.Set("   "); err == nil {
		t.Errorf("Set blank succeeded, want error")
	}
}
