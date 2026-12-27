package ciwatch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const baseConfigJSON = `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "provider": "github-actions",
  "repository": "acme/demo",
  "workflow": "custom-ci",
  "required_jobs": ["lint"],
  "event": "pull_request"
}`

func checkJob(t *testing.T, job Job, name, status string, conclusion *string) {
	t.Helper()
	if job.Name != name {
		t.Errorf("job name=%q, want %q", job.Name, name)
	}
	if job.Status != status {
		t.Errorf("job %q status=%q, want %q", job.Name, job.Status, status)
	}
	switch {
	case conclusion == nil && job.Conclusion != nil:
		t.Errorf("job %q conclusion=%q, want nil", job.Name, *job.Conclusion)
	case conclusion != nil && job.Conclusion == nil:
		t.Errorf("job %q conclusion=nil, want %q", job.Name, *conclusion)
	case conclusion != nil && job.Conclusion != nil && *job.Conclusion != *conclusion:
		t.Errorf("job %q conclusion=%q, want %q", job.Name, *job.Conclusion, *conclusion)
	}
}

func TestRunSelectsPullRequestRunAndSucceeds(t *testing.T) {
	sha := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgPath := writeConfigFile(t, `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "provider": "github-actions",
  "repository": "acme/demo",
  "workflow": "custom-ci",
  "required_jobs": ["lint", "test (linux)", "test (windows)"],
  "event": "pull_request",
  "wait_for_head_seconds": 0
}`)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			query := req.URL.Query()
			if query.Get("head_sha") != sha || query.Get("event") != "pull_request" {
				t.Errorf("unexpected runs query: %s", req.URL.RawQuery)
			}
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(5, "custom-ci", sha, "pull_request", "completed", "failure", base, "feature/old"),
				runJSON(10, "custom-ci", sha, "pull_request", "completed", "success", base.Add(time.Minute), "feature/x"),
				runJSON(20, "custom-ci", sha, "push", "completed", "success", base.Add(2*time.Minute), "feature/x"),
				runJSON(30, "other-workflow", sha, "pull_request", "completed", "success", base.Add(3*time.Minute), "feature/x"),
				runJSON(40, "custom-ci", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "pull_request", "completed", "success", base.Add(4*time.Minute), "feature/x"),
			))
		case "/repos/acme/demo/actions/runs/10":
			writeJSONResponse(w, http.StatusOK, runJSON(10, "custom-ci", sha, "pull_request", "completed", "success", base.Add(time.Minute), "feature/x"))
		case "/repos/acme/demo/actions/runs/10/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(
				jobJSON(3, "test (windows)", "completed", "success"),
				jobJSON(1, "lint", "completed", "success"),
				jobJSON(4, "optional", "queued", nil),
				jobJSON(2, "test (linux)", "completed", "success"),
			))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, recorder := newFakeAPI(t, handler)
	clock := newFakeClock()
	options := testOptions(cfgPath, server.URL, clock)
	options.SHA = sha

	report := Run(context.Background(), options)
	if report.State != StateSuccess || report.ExitCode() != 0 {
		t.Fatalf("report=%+v, want success exit 0", report)
	}
	if report.SchemaVersion != ReportSchemaVersion || report.Provider != ProviderGitHubActions {
		t.Errorf("report header=%+v", report)
	}
	if report.Repository != "acme/demo" || report.Workflow != "custom-ci" || report.Event != "pull_request" {
		t.Errorf("report identity=%+v", report)
	}
	if report.SHA != sha {
		t.Errorf("report sha=%q, want %q", report.SHA, sha)
	}
	if report.PullRequest != nil {
		t.Errorf("pull_request=%v, want nil", *report.PullRequest)
	}
	if derefInt64(report.RunID) != 10 {
		t.Errorf("run_id=%d, want 10", derefInt64(report.RunID))
	}
	if derefString(report.RunURL) != "https://github.example/runs/10" {
		t.Errorf("run_url=%q", derefString(report.RunURL))
	}
	if derefString(report.Branch) != "feature/x" {
		t.Errorf("branch=%q, want feature/x", derefString(report.Branch))
	}
	if report.Message != nil {
		t.Errorf("message=%q, want nil", *report.Message)
	}
	if len(report.Jobs) != 3 {
		t.Fatalf("jobs=%+v, want 3", report.Jobs)
	}
	checkJob(t, report.Jobs[0], "lint", "completed", stringPtr("success"))
	checkJob(t, report.Jobs[1], "test (linux)", "completed", stringPtr("success"))
	checkJob(t, report.Jobs[2], "test (windows)", "completed", stringPtr("success"))
	for _, job := range report.Jobs {
		if job.URL == nil || *job.URL == "" {
			t.Errorf("job %q url is empty", job.Name)
		}
		if job.LogURL != nil {
			t.Errorf("job %q log_url=%q, want nil without logs_dir", job.Name, *job.LogURL)
		}
	}
	requests := recorder.snapshot()
	if len(requests) == 0 {
		t.Fatal("no API requests recorded")
	}
	for _, request := range requests {
		if request.Method != http.MethodGet {
			t.Errorf("unexpected non-GET request: %+v", request)
		}
		if request.Auth != "Bearer test-token-value" {
			t.Errorf("Authorization=%q, want bearer token", request.Auth)
		}
	}
	encoded := string(mustEncodeReport(t, report))
	if strings.Contains(encoded, "test-token-value") {
		t.Fatalf("report leaks token: %s", encoded)
	}
}

func TestRunDiscoveryPollsUntilRunAppearsAndBreaksTies(t *testing.T) {
	sha := "cccccccccccccccccccccccccccccccccccccccc"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgPath := writeConfigFile(t, baseConfigJSON)
	var polls atomic.Int64
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			if polls.Add(1) == 1 {
				writeJSONResponse(w, http.StatusOK, runsResponse())
				return
			}
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(7, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/tie"),
				runJSON(9, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/tie"),
				runJSON(8, "custom-ci", sha, "pull_request", "completed", "failure", base.Add(-time.Minute), "feature/tie"),
			))
		case "/repos/acme/demo/actions/runs/9":
			writeJSONResponse(w, http.StatusOK, runJSON(9, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/tie"))
		case "/repos/acme/demo/actions/runs/9/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(1, "lint", "completed", "success")))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, _ := newFakeAPI(t, handler)
	clock := newFakeClock()
	options := testOptions(cfgPath, server.URL, clock)
	options.SHA = sha

	report := Run(context.Background(), options)
	if report.State != StateSuccess {
		t.Fatalf("report=%+v, want success", report)
	}
	if derefInt64(report.RunID) != 9 {
		t.Fatalf("run_id=%d, want 9 (newest id on created_at tie)", derefInt64(report.RunID))
	}
	if polls.Load() != 2 {
		t.Fatalf("runs polls=%d, want 2", polls.Load())
	}
}

func TestRunDiscoveryTimeout(t *testing.T) {
	sha := "dddddddddddddddddddddddddddddddddddddddd"
	cfgPath := writeConfigFile(t, `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "repository": "acme/demo",
  "workflow": "custom-ci",
  "required_jobs": ["lint", "test"],
  "event": "pull_request"
}`)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			// Only non-matching runs exist.
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(1, "custom-ci", sha, "push", "completed", "success", time.Now(), "master"),
				runJSON(2, "other", sha, "pull_request", "completed", "success", time.Now(), "feature/x"),
			))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, recorder := newFakeAPI(t, handler)
	clock := newFakeClock()
	options := testOptions(cfgPath, server.URL, clock)
	options.SHA = sha

	report := Run(context.Background(), options)
	if report.State != StateTimeout || report.ExitCode() != 1 {
		t.Fatalf("report=%+v, want timeout exit 1", report)
	}
	if report.RunID != nil || report.RunURL != nil {
		t.Errorf("run fields should be nil on timeout: %+v", report)
	}
	if len(report.Jobs) != 2 {
		t.Fatalf("jobs=%+v, want 2 missing entries", report.Jobs)
	}
	checkJob(t, report.Jobs[0], "lint", "missing", nil)
	checkJob(t, report.Jobs[1], "test", "missing", nil)
	if report.Message == nil || !strings.Contains(*report.Message, "discovery timeout") {
		t.Errorf("message=%v, want discovery timeout text", report.Message)
	}
	if recorder.countPath("/repos/acme/demo/actions/runs") != 4 {
		t.Errorf("runs polls=%d, want 4", recorder.countPath("/repos/acme/demo/actions/runs"))
	}
	if recorder.countPath("/repos/acme/demo/actions/runs/1") != 0 {
		t.Errorf("watcher must not read jobs of non-matching run")
	}
}

func TestRunMissingRequiredJobFails(t *testing.T) {
	sha := "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgPath := writeConfigFile(t, `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "repository": "acme/demo",
  "workflow": "custom-ci",
  "required_jobs": ["lint", "test", "docs"]
}`)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(12, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/missing"),
			))
		case "/repos/acme/demo/actions/runs/12":
			writeJSONResponse(w, http.StatusOK, runJSON(12, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/missing"))
		case "/repos/acme/demo/actions/runs/12/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(1, "lint", "completed", "success")))
		default:
			http.NotFound(w, req)
		}
	})
	server, _ := newFakeAPI(t, handler)
	options := testOptions(cfgPath, server.URL, newFakeClock())
	options.SHA = sha

	report := Run(context.Background(), options)
	if report.State != StateFailure || report.ExitCode() != 1 {
		t.Fatalf("report=%+v, want failure exit 1", report)
	}
	if len(report.Jobs) != 3 {
		t.Fatalf("jobs=%+v, want 3", report.Jobs)
	}
	checkJob(t, report.Jobs[0], "lint", "completed", stringPtr("success"))
	checkJob(t, report.Jobs[1], "test", "missing", nil)
	checkJob(t, report.Jobs[2], "docs", "missing", nil)
	for _, job := range report.Jobs[1:] {
		if job.URL != nil || job.LogURL != nil || job.Conclusion != nil {
			t.Errorf("missing job %q must have nil url/log_url/conclusion: %+v", job.Name, job)
		}
	}
	if report.Message == nil || !strings.Contains(*report.Message, `required job "test" is missing`) {
		t.Errorf("message=%v, want missing job message", report.Message)
	}
}

func TestRunMatrixJobFailureReportsFailedJob(t *testing.T) {
	sha := "ffffffffffffffffffffffffffffffffffffffff"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgPath := writeConfigFile(t, `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "repository": "acme/demo",
  "workflow": "custom-ci",
  "required_jobs": ["test (linux)", "test (windows)", "lint"]
}`)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(15, "custom-ci", sha, "pull_request", "completed", "failure", base, "feature/matrix"),
			))
		case "/repos/acme/demo/actions/runs/15":
			writeJSONResponse(w, http.StatusOK, runJSON(15, "custom-ci", sha, "pull_request", "completed", "failure", base, "feature/matrix"))
		case "/repos/acme/demo/actions/runs/15/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(
				jobJSON(51, "test (windows)", "completed", "failure"),
				jobJSON(52, "lint", "completed", "skipped"),
				jobJSON(53, "test (linux)", "completed", "success"),
			))
		default:
			http.NotFound(w, req)
		}
	})
	server, _ := newFakeAPI(t, handler)
	options := testOptions(cfgPath, server.URL, newFakeClock())
	options.SHA = sha

	report := Run(context.Background(), options)
	if report.State != StateFailure || report.ExitCode() != 1 {
		t.Fatalf("report=%+v, want failure exit 1", report)
	}
	if len(report.Jobs) != 3 {
		t.Fatalf("jobs=%+v, want 3", report.Jobs)
	}
	checkJob(t, report.Jobs[0], "test (linux)", "completed", stringPtr("success"))
	checkJob(t, report.Jobs[1], "test (windows)", "completed", stringPtr("failure"))
	checkJob(t, report.Jobs[2], "lint", "completed", stringPtr("skipped"))
	if report.Message == nil || !strings.Contains(*report.Message, "test (windows)") || !strings.Contains(*report.Message, "failure") {
		t.Errorf("message=%v, want failed job details", report.Message)
	}
}

func TestRunNonSuccessConclusionsDoNotSucceed(t *testing.T) {
	sha := "abababababababababababababababababababab"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cases := []struct {
		name       string
		conclusion any
		wantState  string
		wantText   string
	}{
		{"failure", "failure", StateFailure, `concluded "failure"`},
		{"cancelled", "cancelled", StateCancelled, "cancelled"},
		{"timed_out", "timed_out", StateTimeout, "timed out"},
		{"no conclusion", nil, StateFailure, "without a conclusion"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfgPath := writeConfigFile(t, baseConfigJSON)
			handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				switch req.URL.Path {
				case "/repos/acme/demo/actions/runs":
					writeJSONResponse(w, http.StatusOK, runsResponse(
						runJSON(21, "custom-ci", sha, "pull_request", "completed", tc.conclusion, base, "feature/x"),
					))
				case "/repos/acme/demo/actions/runs/21":
					writeJSONResponse(w, http.StatusOK, runJSON(21, "custom-ci", sha, "pull_request", "completed", tc.conclusion, base, "feature/x"))
				case "/repos/acme/demo/actions/runs/21/jobs":
					writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(1, "lint", "completed", "success")))
				default:
					http.NotFound(w, req)
				}
			})
			server, _ := newFakeAPI(t, handler)
			options := testOptions(cfgPath, server.URL, newFakeClock())
			options.SHA = sha
			report := Run(context.Background(), options)
			if report.State != tc.wantState || report.ExitCode() != 1 {
				t.Fatalf("report=%+v, want %s exit 1", report, tc.wantState)
			}
			if report.Message == nil || !strings.Contains(*report.Message, tc.wantText) {
				t.Errorf("message=%v, want substring %q", report.Message, tc.wantText)
			}
			if len(report.Jobs) != 1 {
				t.Errorf("jobs=%+v, want required jobs retained", report.Jobs)
			}
			checkJob(t, report.Jobs[0], "lint", "completed", stringPtr("success"))
		})
	}
}

func TestRunAttachesOnlyFailedStepLogs(t *testing.T) {
	sha := "1234567890abcdef1234567890abcdef12345678"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	logsDir := filepath.Join(t.TempDir(), "failed-logs")
	cfgPath := writeConfigMap(t, map[string]any{
		"repository":    "acme/demo",
		"workflow":      "custom-ci",
		"required_jobs": []string{"lint", "test (linux)", "test (windows)", "missing-job"},
		"logs_dir":      logsDir,
		"event":         "pull_request",
	})
	const token = "test-token-value"
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(30, "custom-ci", sha, "pull_request", "completed", "failure", base, "feature/logs"),
			))
		case "/repos/acme/demo/actions/runs/30":
			writeJSONResponse(w, http.StatusOK, runJSON(30, "custom-ci", sha, "pull_request", "completed", "failure", base, "feature/logs"))
		case "/repos/acme/demo/actions/runs/30/jobs":
			failed := jobJSON(2, "test (linux)", "completed", "failure")
			failed["steps"] = []map[string]any{
				{"number": 1, "name": "setup", "status": "completed", "conclusion": "success"},
				{"number": 2, "name": "run tests", "status": "completed", "conclusion": "failure"},
				{"number": 3, "name": "cleanup", "status": "completed", "conclusion": "success"},
				{"number": 4, "name": "collect artifacts", "status": "completed", "conclusion": "timed_out"},
			}
			writeJSONResponse(w, http.StatusOK, jobsResponse(
				jobJSON(1, "lint", "completed", "success"),
				failed,
				jobJSON(3, "test (windows)", "completed", "skipped"),
			))
		case "/repos/acme/demo/actions/jobs/2/steps/2/logs":
			_, _ = w.Write([]byte("test failure with " + token + "\n"))
		case "/repos/acme/demo/actions/jobs/2/steps/4/logs":
			_, _ = w.Write([]byte("artifact collection timed out\n"))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, recorder := newFakeAPI(t, handler)
	options := testOptions(cfgPath, server.URL, newFakeClock())
	options.SHA = sha
	options.Token = token

	report := Run(context.Background(), options)
	if report.State != StateFailure || report.ExitCode() != 1 {
		t.Fatalf("report=%+v, want failure exit 1", report)
	}
	if len(report.Jobs) != 4 {
		t.Fatalf("jobs=%+v, want 4", report.Jobs)
	}
	if report.Jobs[0].LogURL != nil || report.Jobs[2].LogURL != nil || report.Jobs[3].LogURL != nil {
		t.Errorf("successful, skipped, and missing jobs must have no log_url: %+v", report.Jobs)
	}
	if report.Jobs[1].LogURL == nil {
		t.Fatalf("failed job has no step-log artifact: %+v", report.Jobs[1])
	}
	logPath := derefString(report.Jobs[1].LogURL)
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read step log %q: %v", logPath, err)
	}
	if strings.Contains(string(data), token) || !strings.Contains(string(data), "[REDACTED]") {
		t.Errorf("step log must redact token: %s", data)
	}
	if !strings.Contains(string(data), "Step 2: run tests") || strings.Contains(string(data), "Step 1: setup") || !strings.Contains(string(data), "Step 4: collect artifacts") {
		t.Errorf("artifact must contain only failed/timed-out steps with labels: %s", data)
	}
	if recorder.countPath("/repos/acme/demo/actions/jobs/1/logs") != 0 ||
		recorder.countPath("/repos/acme/demo/actions/jobs/2/logs") != 0 ||
		recorder.countPath("/repos/acme/demo/actions/jobs/2/steps/1/logs") != 0 ||
		recorder.countPath("/repos/acme/demo/actions/jobs/2/steps/3/logs") != 0 ||
		recorder.countPath("/repos/acme/demo/actions/jobs/3/steps/1/logs") != 0 {
		t.Errorf("watcher fetched a full job log or a non-failed step: %+v", recorder.snapshot())
	}
	if recorder.countPath("/repos/acme/demo/actions/jobs/2/steps/2/logs") != 1 || recorder.countPath("/repos/acme/demo/actions/jobs/2/steps/4/logs") != 1 {
		t.Errorf("failed/timed-out step request counts: failure=%d timed_out=%d, want 1 each", recorder.countPath("/repos/acme/demo/actions/jobs/2/steps/2/logs"), recorder.countPath("/repos/acme/demo/actions/jobs/2/steps/4/logs"))
	}
	var encoded map[string]any
	if err := json.Unmarshal(mustEncodeReport(t, report), &encoded); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	jobs := encoded["jobs"].([]any)
	failedReportJob := jobs[1].(map[string]any)
	if failedReportJob["job_id"] != float64(2) {
		t.Errorf("job_id=%v, want 2", failedReportJob["job_id"])
	}
	steps, ok := failedReportJob["steps"].([]any)
	if !ok || len(steps) != 4 {
		t.Fatalf("steps=%v, want metadata for all 4 steps", failedReportJob["steps"])
	}
	step2 := steps[1].(map[string]any)
	if step2["number"] != float64(2) || step2["name"] != "run tests" || step2["conclusion"] != "failure" {
		t.Errorf("step metadata=%v", step2)
	}
	if strings.Contains(string(mustEncodeReport(t, report)), token) {
		t.Fatalf("report leaks token")
	}
}

func TestRunDoesNotSaveOversizedStepLog(t *testing.T) {
	sha := "3234567890abcdef1234567890abcdef12345678"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	logsDir := filepath.Join(t.TempDir(), "oversized-logs")
	cfgPath := writeConfigMap(t, map[string]any{
		"repository":    "acme/demo",
		"workflow":      "custom-ci",
		"required_jobs": []string{"test"},
		"logs_dir":      logsDir,
	})
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(runJSON(32, "custom-ci", sha, "pull_request", "completed", "failure", base, "feature/large-log")))
		case "/repos/acme/demo/actions/runs/32":
			writeJSONResponse(w, http.StatusOK, runJSON(32, "custom-ci", sha, "pull_request", "completed", "failure", base, "feature/large-log"))
		case "/repos/acme/demo/actions/runs/32/jobs":
			job := jobJSON(22, "test", "completed", "failure")
			job["steps"] = []map[string]any{{"number": 1, "name": "test", "status": "completed", "conclusion": "failure"}}
			writeJSONResponse(w, http.StatusOK, jobsResponse(job))
		case "/repos/acme/demo/actions/jobs/22/steps/1/logs":
			_, _ = w.Write([]byte(strings.Repeat("x", (32<<20)+1)))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, _ := newFakeAPI(t, handler)
	options := testOptions(cfgPath, server.URL, newFakeClock())
	options.SHA = sha
	report := Run(context.Background(), options)
	if report.State != StateFailure || report.ExitCode() != 1 {
		t.Fatalf("report=%+v, want original CI failure", report)
	}
	if report.Jobs[0].LogURL != nil {
		t.Fatalf("oversized step log must not get a partial artifact URL: %+v", report.Jobs[0])
	}
	if report.Message == nil || !strings.Contains(*report.Message, "32 MiB") {
		t.Fatalf("message=%v, want explicit oversized-log diagnostic", report.Message)
	}
	entries, err := os.ReadDir(logsDir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read logs dir: %v", err)
	}
	if err == nil && len(entries) != 0 {
		t.Fatalf("oversized step log left partial files: %v", entries)
	}
}

func TestRunAdditionalStepLogRequestIsSelective(t *testing.T) {
	sha := "4234567890abcdef1234567890abcdef12345678"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	logsDir := filepath.Join(t.TempDir(), "selected-logs")
	cfgPath := writeConfigMap(t, map[string]any{
		"repository":    "acme/demo",
		"workflow":      "custom-ci",
		"required_jobs": []string{"test"},
		"logs_dir":      logsDir,
	})
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(runJSON(42, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/extra-step")))
		case "/repos/acme/demo/actions/runs/42":
			writeJSONResponse(w, http.StatusOK, runJSON(42, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/extra-step"))
		case "/repos/acme/demo/actions/runs/42/jobs":
			job := jobJSON(4, "test", "completed", "success")
			job["steps"] = []map[string]any{
				{"number": 1, "name": "setup", "status": "completed", "conclusion": "success"},
				{"number": 2, "name": "inspect", "status": "completed", "conclusion": "success"},
				{"number": 3, "name": "finish", "status": "completed", "conclusion": "success"},
			}
			writeJSONResponse(w, http.StatusOK, jobsResponse(job))
		case "/repos/acme/demo/actions/jobs/4/steps/2/logs":
			_, _ = w.Write([]byte("selected context\n"))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, recorder := newFakeAPI(t, handler)
	options := testOptions(cfgPath, server.URL, newFakeClock())
	options.SHA = sha
	options.StepLogs = []string{"4:2", "4:2"}
	report := Run(context.Background(), options)
	if report.State != StateSuccess || report.ExitCode() != 0 {
		t.Fatalf("report=%+v, want CI success unchanged", report)
	}
	if report.Jobs[0].LogURL == nil {
		t.Fatalf("requested successful step has no artifact: %+v", report.Jobs[0])
	}
	if recorder.countPath("/repos/acme/demo/actions/jobs/4/steps/2/logs") != 1 {
		t.Errorf("duplicate selectors caused %d requests, want one", recorder.countPath("/repos/acme/demo/actions/jobs/4/steps/2/logs"))
	}
	if recorder.countPath("/repos/acme/demo/actions/jobs/4/logs") != 0 || recorder.countPath("/repos/acme/demo/actions/jobs/4/steps/1/logs") != 0 || recorder.countPath("/repos/acme/demo/actions/jobs/4/steps/3/logs") != 0 {
		t.Errorf("watcher fetched unselected context: %+v", recorder.snapshot())
	}
}

func TestRunRejectsStepLogWithoutLogsDirectoryOrValidSyntax(t *testing.T) {
	for _, tc := range []struct {
		name      string
		selector  string
		logsDir   string
		wantError string
	}{
		{name: "no logs dir", selector: "4:2", wantError: "requires a non-empty logs_dir"},
		{name: "malformed selector", selector: "four:two", logsDir: "logs", wantError: "invalid --step-log"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfgPath := writeConfigMap(t, map[string]any{
				"repository":    "acme/demo",
				"workflow":      "custom-ci",
				"required_jobs": []string{"test"},
				"logs_dir":      tc.logsDir,
			})
			server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				t.Errorf("unexpected network request %s", req.URL.Path)
				http.NotFound(w, req)
			}))
			options := testOptions(cfgPath, server.URL, newFakeClock())
			options.SHA = "5234567890abcdef1234567890abcdef12345678"
			options.StepLogs = []string{tc.selector}
			report := Run(context.Background(), options)
			if report.State != StateError || report.ExitCode() != 2 || report.Message == nil || !strings.Contains(*report.Message, tc.wantError) {
				t.Fatalf("report=%+v, want error containing %q", report, tc.wantError)
			}
			if recorder.count() != 0 {
				t.Errorf("invalid selector caused %d network requests", recorder.count())
			}
		})
	}
}

func TestRunRejectsUnknownStepLogJobOrStep(t *testing.T) {
	sha := "6234567890abcdef1234567890abcdef12345678"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, selector := range []string{"99:1", "4:99"} {
		t.Run(selector, func(t *testing.T) {
			cfgPath := writeConfigMap(t, map[string]any{
				"repository":    "acme/demo",
				"workflow":      "custom-ci",
				"required_jobs": []string{"test"},
				"logs_dir":      filepath.Join(t.TempDir(), "logs"),
			})
			handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				switch req.URL.Path {
				case "/repos/acme/demo/actions/runs":
					writeJSONResponse(w, http.StatusOK, runsResponse(runJSON(62, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/unknown-step")))
				case "/repos/acme/demo/actions/runs/62":
					writeJSONResponse(w, http.StatusOK, runJSON(62, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/unknown-step"))
				case "/repos/acme/demo/actions/runs/62/jobs":
					job := jobJSON(4, "test", "completed", "success")
					job["steps"] = []map[string]any{{"number": 1, "name": "test", "status": "completed", "conclusion": "success"}}
					writeJSONResponse(w, http.StatusOK, jobsResponse(job))
				default:
					t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
					http.NotFound(w, req)
				}
			})
			server, recorder := newFakeAPI(t, handler)
			options := testOptions(cfgPath, server.URL, newFakeClock())
			options.SHA = sha
			options.StepLogs = []string{selector}
			report := Run(context.Background(), options)
			if report.State != StateError || report.ExitCode() != 2 {
				t.Fatalf("report=%+v, want input error exit 2", report)
			}
			if recorder.countPath("/repos/acme/demo/actions/jobs/4/steps/1/logs") != 0 || recorder.countPath("/repos/acme/demo/actions/jobs/4/steps/99/logs") != 0 {
				t.Errorf("invalid selector caused step-log requests: %+v", recorder.snapshot())
			}
		})
	}
}

func TestRunDoesNotDownloadLogsWithoutLogsDir(t *testing.T) {
	sha := "2234567890abcdef1234567890abcdef12345678"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgPath := writeConfigFile(t, baseConfigJSON)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(31, "custom-ci", sha, "pull_request", "completed", "failure", base, "feature/logs"),
			))
		case "/repos/acme/demo/actions/runs/31":
			writeJSONResponse(w, http.StatusOK, runJSON(31, "custom-ci", sha, "pull_request", "completed", "failure", base, "feature/logs"))
		case "/repos/acme/demo/actions/runs/31/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(4, "lint", "completed", "failure")))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, recorder := newFakeAPI(t, handler)
	options := testOptions(cfgPath, server.URL, newFakeClock())
	options.SHA = sha
	report := Run(context.Background(), options)
	if report.State != StateFailure || report.ExitCode() != 1 {
		t.Fatalf("report=%+v, want failure exit 1", report)
	}
	if report.Jobs[0].LogURL != nil {
		t.Errorf("log_url=%q, want nil", *report.Jobs[0].LogURL)
	}
	if recorder.countPath("/repos/acme/demo/actions/jobs/4/logs") != 0 {
		t.Errorf("logs must not be downloaded without logs_dir")
	}
}

func TestRunJobsTimeoutWhileRunInProgress(t *testing.T) {
	sha := "3234567890abcdef1234567890abcdef12345678"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgPath := writeConfigFile(t, `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "repository": "acme/demo",
  "workflow": "custom-ci",
  "required_jobs": ["lint", "test"]
}`)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(41, "custom-ci", sha, "pull_request", "in_progress", nil, base, "feature/slow"),
			))
		case "/repos/acme/demo/actions/runs/41":
			writeJSONResponse(w, http.StatusOK, runJSON(41, "custom-ci", sha, "pull_request", "in_progress", nil, base, "feature/slow"))
		case "/repos/acme/demo/actions/runs/41/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(
				jobJSON(1, "lint", "completed", "success"),
				jobJSON(2, "test", "in_progress", nil),
			))
		default:
			http.NotFound(w, req)
		}
	})
	server, recorder := newFakeAPI(t, handler)
	clock := newFakeClock()
	options := testOptions(cfgPath, server.URL, clock)
	options.SHA = sha
	options.JobsTimeout = 2 * time.Second

	report := Run(context.Background(), options)
	if report.State != StateTimeout || report.ExitCode() != 1 {
		t.Fatalf("report=%+v, want timeout exit 1", report)
	}
	if report.Message == nil || !strings.Contains(*report.Message, "jobs timeout") {
		t.Errorf("message=%v, want jobs timeout text", report.Message)
	}
	if len(report.Jobs) != 2 {
		t.Fatalf("jobs=%+v, want 2", report.Jobs)
	}
	checkJob(t, report.Jobs[0], "lint", "completed", stringPtr("success"))
	checkJob(t, report.Jobs[1], "test", "in_progress", nil)
	if recorder.countPath("/repos/acme/demo/actions/runs/41") != 3 {
		t.Errorf("getRun calls=%d, want 3", recorder.countPath("/repos/acme/demo/actions/runs/41"))
	}
}

func TestRunWaitForPullRequestHead(t *testing.T) {
	sha := "newsha-1234567890abcdef"
	oldSHA := "oldsha-0000000000000000"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgContent := `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "repository": "acme/demo",
  "workflow": "custom-ci",
  "required_jobs": ["lint"],
  "event": "pull_request",
  "wait_for_head_seconds": 10
}`

	t.Run("waits until head matches", func(t *testing.T) {
		cfgPath := writeConfigFile(t, cfgContent)
		var pulls atomic.Int64
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			switch req.URL.Path {
			case "/repos/acme/demo/pulls/42":
				if pulls.Add(1) == 1 {
					writeJSONResponse(w, http.StatusOK, map[string]any{
						"number": 42,
						"head":   map[string]any{"sha": oldSHA, "ref": "feature/x"},
					})
					return
				}
				writeJSONResponse(w, http.StatusOK, map[string]any{
					"number": 42,
					"head":   map[string]any{"sha": sha, "ref": "feature/x"},
				})
			case "/repos/acme/demo/actions/runs":
				writeJSONResponse(w, http.StatusOK, runsResponse(
					runJSON(55, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/x"),
				))
			case "/repos/acme/demo/actions/runs/55":
				writeJSONResponse(w, http.StatusOK, runJSON(55, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/x"))
			case "/repos/acme/demo/actions/runs/55/jobs":
				writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(1, "lint", "completed", "success")))
			default:
				t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
				http.NotFound(w, req)
			}
		})
		server, _ := newFakeAPI(t, handler)
		options := testOptions(cfgPath, server.URL, newFakeClock())
		options.SHA = sha
		options.PullRequest = 42

		report := Run(context.Background(), options)
		if report.State != StateSuccess || report.ExitCode() != 0 {
			t.Fatalf("report=%+v, want success", report)
		}
		if report.PullRequest == nil || *report.PullRequest != 42 {
			t.Fatalf("pull_request=%v, want 42", report.PullRequest)
		}
		if derefString(report.Branch) != "feature/x" {
			t.Errorf("branch=%q, want feature/x", derefString(report.Branch))
		}
		if pulls.Load() != 2 {
			t.Errorf("pull polls=%d, want 2", pulls.Load())
		}
	})

	t.Run("times out when head never matches", func(t *testing.T) {
		cfgPath := writeConfigFile(t, cfgContent)
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			switch req.URL.Path {
			case "/repos/acme/demo/pulls/42":
				writeJSONResponse(w, http.StatusOK, map[string]any{
					"number": 42,
					"head":   map[string]any{"sha": oldSHA, "ref": "feature/x"},
				})
			default:
				t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
				http.NotFound(w, req)
			}
		})
		server, recorder := newFakeAPI(t, handler)
		options := testOptions(cfgPath, server.URL, newFakeClock())
		options.SHA = sha
		options.PullRequest = 42

		report := Run(context.Background(), options)
		if report.State != StateTimeout || report.ExitCode() != 1 {
			t.Fatalf("report=%+v, want timeout exit 1", report)
		}
		if report.Message == nil || !strings.Contains(*report.Message, "did not match") {
			t.Errorf("message=%v, want head mismatch text", report.Message)
		}
		if len(report.Jobs) != 1 || report.Jobs[0].Name != "lint" || report.Jobs[0].Status != "missing" {
			t.Errorf("jobs=%+v, want missing required job", report.Jobs)
		}
		if recorder.countPath("/repos/acme/demo/pulls/42") != 11 {
			t.Errorf("pull polls=%d, want 11", recorder.countPath("/repos/acme/demo/pulls/42"))
		}
		if recorder.countPath("/repos/acme/demo/actions/runs") != 0 {
			t.Errorf("runs must not be listed when head wait times out")
		}
	})

	t.Run("api error during head wait is error state", func(t *testing.T) {
		cfgPath := writeConfigFile(t, cfgContent)
		handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			switch req.URL.Path {
			case "/repos/acme/demo/pulls/42":
				writeJSONResponse(w, http.StatusInternalServerError, map[string]any{"message": "boom"})
			default:
				http.NotFound(w, req)
			}
		})
		server, _ := newFakeAPI(t, handler)
		options := testOptions(cfgPath, server.URL, newFakeClock())
		options.SHA = sha
		options.PullRequest = 42

		report := Run(context.Background(), options)
		if report.State != StateError || report.ExitCode() != 2 {
			t.Fatalf("report=%+v, want error exit 2", report)
		}
		if report.Message == nil || !strings.Contains(*report.Message, "HTTP 500") {
			t.Errorf("message=%v, want HTTP 500", report.Message)
		}
		if report.Repository != "acme/demo" || report.Workflow != "custom-ci" || report.PullRequest == nil {
			t.Errorf("error report lost identity: %+v", report)
		}
	})
}

func TestRunErrorsBeforeNetwork(t *testing.T) {
	cases := []struct {
		name    string
		content string
		mutate  func(*Options)
		want    string
	}{
		{
			name:    "unsupported provider",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","provider":"gitlab-ci","repository":"acme/demo","workflow":"custom-ci","required_jobs":["lint"]}`,
			want:    "provider not supported",
		},
		{
			name:    "trailing json",
			content: validConfigJSON() + " {}",
			want:    "unexpected trailing JSON",
		},
		{
			name:    "wrong schema",
			content: `{"schema_version":"v0","repository":"acme/demo","workflow":"custom-ci","required_jobs":["lint"]}`,
			want:    "schema_version",
		},
		{
			name:    "missing workflow",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","required_jobs":["lint"]}`,
			want:    "workflow is required",
		},
		{
			name:    "empty required jobs",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"custom-ci","required_jobs":[]}`,
			want:    "required_jobs must not be empty",
		},
		{
			name:    "duplicate required jobs",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"custom-ci","required_jobs":["lint","lint"]}`,
			want:    "duplicate",
		},
		{
			name:    "invalid repository",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"broken","workflow":"custom-ci","required_jobs":["lint"]}`,
			want:    "repository must be owner/name",
		},
		{
			name:    "negative poll override",
			content: validConfigJSON(),
			mutate:  func(o *Options) { o.PollSeconds = -1 },
			want:    "must not be negative",
		},
		{
			name:    "negative timeout override",
			content: validConfigJSON(),
			mutate:  func(o *Options) { o.JobsTimeoutMin = -5 },
			want:    "must not be negative",
		},
		{
			name:    "negative pull request",
			content: validConfigJSON(),
			mutate:  func(o *Options) { o.PullRequest = -2 },
			want:    "pull-request must not be negative",
		},
		{
			name:    "invalid repository override",
			content: validConfigJSON(),
			mutate:  func(o *Options) { o.Repository = "not-a-repository" },
			want:    "repository must be owner/name",
		},
		{
			name:    "duplicate job override",
			content: validConfigJSON(),
			mutate:  func(o *Options) { o.Jobs = []string{"a", "a"} },
			want:    "duplicate",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfgPath := writeConfigFile(t, tc.content)
			server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				t.Errorf("unexpected network request: %s %s", req.Method, req.URL.String())
				http.Error(w, "unexpected", http.StatusInternalServerError)
			}))
			options := testOptions(cfgPath, server.URL, newFakeClock())
			options.SHA = "abc123"
			if tc.mutate != nil {
				tc.mutate(&options)
			}
			report := Run(context.Background(), options)
			if report.State != StateError || report.ExitCode() != 2 {
				t.Fatalf("report=%+v, want error exit 2", report)
			}
			if report.SchemaVersion != ReportSchemaVersion {
				t.Errorf("schema_version=%q", report.SchemaVersion)
			}
			if report.Message == nil || !strings.Contains(*report.Message, tc.want) {
				t.Fatalf("message=%v, want substring %q", report.Message, tc.want)
			}
			if recorder.count() != 0 {
				t.Fatalf("requests=%+v, want none before validation", recorder.snapshot())
			}
		})
	}
}

func validConfigJSON() string {
	return `{"schema_version":"groundwork-ci-watch-config-v1","provider":"github-actions","repository":"acme/demo","workflow":"custom-ci","required_jobs":["lint"],"event":"pull_request"}`
}

func TestRunMissingConfigFile(t *testing.T) {
	server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		t.Errorf("unexpected network request")
		http.Error(w, "unexpected", http.StatusInternalServerError)
	}))
	options := testOptions(filepath.Join(t.TempDir(), "missing.json"), server.URL, newFakeClock())
	options.SHA = "abc123"
	report := Run(context.Background(), options)
	if report.State != StateError || report.ExitCode() != 2 {
		t.Fatalf("report=%+v, want error exit 2", report)
	}
	if report.Message == nil || !strings.Contains(*report.Message, "read config") {
		t.Fatalf("message=%v, want read config error", report.Message)
	}
	if recorder.count() != 0 {
		t.Fatalf("network request made for missing config")
	}
}

func TestRunNetworkAndCredentialErrors(t *testing.T) {
	sha := "4234567890abcdef1234567890abcdef12345678"
	const token = "network-secret-token"

	t.Run("http error", func(t *testing.T) {
		cfgPath := writeConfigFile(t, baseConfigJSON)
		server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			writeJSONResponse(w, http.StatusInternalServerError, map[string]any{"message": "upstream exploded"})
		}))
		options := testOptions(cfgPath, server.URL, newFakeClock())
		options.SHA = sha
		report := Run(context.Background(), options)
		if report.State != StateError || report.ExitCode() != 2 {
			t.Fatalf("report=%+v, want error exit 2", report)
		}
		if report.Message == nil || !strings.Contains(*report.Message, "HTTP 500") || !strings.Contains(*report.Message, "upstream exploded") {
			t.Fatalf("message=%v, want HTTP 500 upstream error", report.Message)
		}
		if len(report.Jobs) != 1 || report.Jobs[0].Name != "lint" || report.Jobs[0].Status != "missing" {
			t.Errorf("jobs=%+v, want missing required job", report.Jobs)
		}
		if recorder.count() != 1 {
			t.Errorf("requests=%d, want 1 failing request", recorder.count())
		}
	})

	t.Run("api error redacts token", func(t *testing.T) {
		cfgPath := writeConfigFile(t, baseConfigJSON)
		server, _ := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			writeJSONResponse(w, http.StatusUnauthorized, map[string]any{"message": "bad credential " + token})
		}))
		options := testOptions(cfgPath, server.URL, newFakeClock())
		options.SHA = sha
		options.Token = token
		report := Run(context.Background(), options)
		if report.State != StateError || report.ExitCode() != 2 {
			t.Fatalf("report=%+v, want error exit 2", report)
		}
		encoded := string(mustEncodeReport(t, report))
		if strings.Contains(encoded, token) {
			t.Fatalf("report leaks token: %s", encoded)
		}
		if report.Message == nil || !strings.Contains(*report.Message, "[REDACTED]") {
			t.Fatalf("message=%v, want redacted token", report.Message)
		}
	})

	t.Run("transport error redacts token", func(t *testing.T) {
		cfgPath := writeConfigFile(t, baseConfigJSON)
		options := testOptions(cfgPath, "http://127.0.0.1:1", newFakeClock())
		options.SHA = sha
		options.Token = token
		options.HTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return nil, errors.New("network down while sending " + token)
		})}
		report := Run(context.Background(), options)
		if report.State != StateError || report.ExitCode() != 2 {
			t.Fatalf("report=%+v, want error exit 2", report)
		}
		if report.Message == nil || !strings.Contains(*report.Message, "network down") || !strings.Contains(*report.Message, "[REDACTED]") {
			t.Fatalf("message=%v, want redacted transport error", report.Message)
		}
		if strings.Contains(string(mustEncodeReport(t, report)), token) {
			t.Fatalf("report leaks token")
		}
	})

	t.Run("credentials unavailable", func(t *testing.T) {
		cfgPath := writeConfigFile(t, baseConfigJSON)
		server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			t.Errorf("unexpected request without credentials")
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}))
		options := testOptions(cfgPath, server.URL, newFakeClock())
		options.SHA = sha
		options.Token = ""
		options.TokenSource = func(context.Context) (string, error) {
			return "", errors.New("credential helper failed")
		}
		report := Run(context.Background(), options)
		if report.State != StateError || report.ExitCode() != 2 {
			t.Fatalf("report=%+v, want error exit 2", report)
		}
		if report.Message == nil || !strings.Contains(*report.Message, "GitHub credentials are unavailable") {
			t.Fatalf("message=%v, want credentials error", report.Message)
		}
		if recorder.count() != 0 {
			t.Errorf("requests=%d, want 0", recorder.count())
		}
	})

	t.Run("empty credential token", func(t *testing.T) {
		cfgPath := writeConfigFile(t, baseConfigJSON)
		server, _ := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			t.Errorf("unexpected request")
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}))
		options := testOptions(cfgPath, server.URL, newFakeClock())
		options.SHA = sha
		options.Token = ""
		options.TokenSource = func(context.Context) (string, error) { return "   ", nil }
		report := Run(context.Background(), options)
		if report.State != StateError || report.ExitCode() != 2 {
			t.Fatalf("report=%+v, want error exit 2", report)
		}
		if report.Message == nil || !strings.Contains(*report.Message, "empty token") {
			t.Fatalf("message=%v, want empty token error", report.Message)
		}
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRunOverridesConfigValues(t *testing.T) {
	sha := "5234567890abcdef1234567890abcdef12345678"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgPath := writeConfigFile(t, `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "repository": "config/repo",
  "workflow": "config-workflow",
  "required_jobs": ["config-job"],
  "event": "push"
}`)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/flag/repo/actions/runs":
			query := req.URL.Query()
			if query.Get("head_sha") != sha || query.Get("event") != "pull_request" {
				t.Errorf("runs query=%s, want overridden sha/event", req.URL.RawQuery)
			}
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(77, "flag-workflow", sha, "pull_request", "completed", "success", base, "feature/flag"),
			))
		case "/repos/flag/repo/actions/runs/77":
			writeJSONResponse(w, http.StatusOK, runJSON(77, "flag-workflow", sha, "pull_request", "completed", "success", base, "feature/flag"))
		case "/repos/flag/repo/actions/runs/77/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(
				jobJSON(2, "flag-job-b", "completed", "success"),
				jobJSON(1, "flag-job-a", "completed", "success"),
			))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, _ := newFakeAPI(t, handler)
	options := testOptions(cfgPath, server.URL, newFakeClock())
	options.SHA = sha
	options.Repository = "flag/repo"
	options.Workflow = "flag-workflow"
	options.Jobs = []string{"flag-job-a", "flag-job-b"}
	options.Event = "pull_request"

	report := Run(context.Background(), options)
	if report.State != StateSuccess || report.ExitCode() != 0 {
		t.Fatalf("report=%+v, want success", report)
	}
	if report.Repository != "flag/repo" || report.Workflow != "flag-workflow" || report.Event != "pull_request" {
		t.Errorf("report identity=%+v, want overridden values", report)
	}
	if len(report.Jobs) != 2 || report.Jobs[0].Name != "flag-job-a" || report.Jobs[1].Name != "flag-job-b" {
		t.Errorf("jobs=%+v, want overridden jobs in order", report.Jobs)
	}
}

func TestEffectiveConfigOverridesAllFields(t *testing.T) {
	cfgPath := writeConfigFile(t, `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "repository": "config/repo",
  "workflow": "config-workflow",
  "required_jobs": ["config-job"],
  "event": "push",
  "poll_seconds": 20,
  "discovery_timeout_minutes": 60,
  "jobs_timeout_minutes": 60,
  "wait_for_head_seconds": 0,
  "report_dir": ".git/ci-watch",
  "logs_dir": ""
}`)
	cfg, err := effectiveConfig(context.Background(), Options{
		ConfigPath:          cfgPath,
		Repository:          "flag/repo",
		Workflow:            "flag-workflow",
		Jobs:                []string{"flag-a", "flag-b"},
		Event:               "workflow_dispatch",
		PollSeconds:         7,
		DiscoveryTimeoutMin: 11,
		JobsTimeoutMin:      13,
		WaitForHeadSeconds:  17,
		LogsDir:             "custom-logs",
	})
	if err != nil {
		t.Fatalf("effectiveConfig: %v", err)
	}
	if cfg.Repository != "flag/repo" || cfg.Workflow != "flag-workflow" || cfg.Event != "workflow_dispatch" {
		t.Errorf("identity overrides not applied: %+v", cfg)
	}
	if len(cfg.RequiredJobs) != 2 || cfg.RequiredJobs[0] != "flag-a" || cfg.RequiredJobs[1] != "flag-b" {
		t.Errorf("required_jobs=%v, want flag override", cfg.RequiredJobs)
	}
	if cfg.PollSeconds != 7 || cfg.DiscoveryTimeoutMin != 11 || cfg.JobsTimeoutMin != 13 || cfg.WaitForHeadSeconds != 17 {
		t.Errorf("numeric overrides not applied: %+v", cfg)
	}
	if cfg.LogsDir != "custom-logs" {
		t.Errorf("logs_dir=%q, want custom-logs", cfg.LogsDir)
	}
}

func TestRunIdempotentRepeatedRead(t *testing.T) {
	sha := "6234567890abcdef1234567890abcdef12345678"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgPath := writeConfigFile(t, baseConfigJSON)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet {
			t.Errorf("method=%s, want GET only", req.Method)
		}
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(88, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/idempotent"),
			))
		case "/repos/acme/demo/actions/runs/88":
			writeJSONResponse(w, http.StatusOK, runJSON(88, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/idempotent"))
		case "/repos/acme/demo/actions/runs/88/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(1, "lint", "completed", "success")))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, recorder := newFakeAPI(t, handler)

	first := Run(context.Background(), func() Options {
		options := testOptions(cfgPath, server.URL, newFakeClock())
		options.SHA = sha
		return options
	}())
	second := Run(context.Background(), func() Options {
		options := testOptions(cfgPath, server.URL, newFakeClock())
		options.SHA = sha
		return options
	}())
	if first.State != StateSuccess || second.State != StateSuccess {
		t.Fatalf("first=%+v second=%+v, want success", first, second)
	}
	firstJSON := mustEncodeReport(t, first)
	secondJSON := mustEncodeReport(t, second)
	if string(firstJSON) != string(secondJSON) {
		t.Fatalf("reports differ between identical runs:\nfirst:  %s\nsecond: %s", firstJSON, secondJSON)
	}
	for _, request := range recorder.snapshot() {
		if request.Method != http.MethodGet {
			t.Errorf("unexpected non-GET request: %+v", request)
		}
	}
	if recorder.countPath("/repos/acme/demo/actions/runs/88") != 2 {
		t.Errorf("second read of completed run should re-read it: %+v", recorder.snapshot())
	}
}

func TestRunJSONReportShape(t *testing.T) {
	sha := "7234567890abcdef1234567890abcdef12345678"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfgPath := writeConfigFile(t, baseConfigJSON)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(99, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/shape"),
			))
		case "/repos/acme/demo/actions/runs/99":
			writeJSONResponse(w, http.StatusOK, runJSON(99, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/shape"))
		case "/repos/acme/demo/actions/runs/99/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(1, "lint", "completed", "success")))
		default:
			http.NotFound(w, req)
		}
	})
	server, _ := newFakeAPI(t, handler)
	options := testOptions(cfgPath, server.URL, newFakeClock())
	options.SHA = sha
	report := Run(context.Background(), options)

	var decoded map[string]any
	if err := json.Unmarshal(mustEncodeReport(t, report), &decoded); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	for _, field := range []string{
		"schema_version", "provider", "state", "repository", "pull_request",
		"branch", "sha", "workflow", "event", "run_id", "run_url", "jobs", "message",
	} {
		if _, ok := decoded[field]; !ok {
			t.Errorf("report JSON missing field %q: %v", field, decoded)
		}
	}
	if decoded["schema_version"] != ReportSchemaVersion {
		t.Errorf("schema_version=%v", decoded["schema_version"])
	}
	if decoded["pull_request"] != nil || decoded["message"] != nil {
		t.Errorf("nullable fields not null: %v", decoded)
	}
	jobs, ok := decoded["jobs"].([]any)
	if !ok || len(jobs) != 1 {
		t.Fatalf("jobs=%v, want 1-element array", decoded["jobs"])
	}
	job, ok := jobs[0].(map[string]any)
	if !ok {
		t.Fatalf("job=%v, want object", jobs[0])
	}
	for _, field := range []string{"name", "status", "conclusion", "url", "log_url"} {
		if _, ok := job[field]; !ok {
			t.Errorf("job JSON missing field %q: %v", field, job)
		}
	}
	if job["log_url"] != nil {
		t.Errorf("log_url=%v, want null", job["log_url"])
	}
}

func TestBuildJobsAggregatesDuplicateNames(t *testing.T) {
	jobs := buildJobs(
		[]string{"lint", "test", "pending", "missing", "nil-conclusion"},
		[]apiJob{
			{ID: 1, Name: "lint", Status: "completed", Conclusion: stringPtr("success"), HTMLURL: "https://jobs/1"},
			{ID: 2, Name: "lint", Status: "completed", Conclusion: stringPtr("failure"), HTMLURL: "https://jobs/2"},
			{ID: 3, Name: "test", Status: "completed", Conclusion: stringPtr("success"), HTMLURL: "https://jobs/3"},
			{ID: 4, Name: "test", Status: "completed", Conclusion: stringPtr("success"), HTMLURL: "https://jobs/4"},
			{ID: 5, Name: "pending", Status: "in_progress", Conclusion: nil, HTMLURL: "https://jobs/5"},
			{ID: 6, Name: "pending", Status: "completed", Conclusion: stringPtr("success"), HTMLURL: "https://jobs/6"},
			{ID: 7, Name: "nil-conclusion", Status: "completed", Conclusion: nil, HTMLURL: "https://jobs/7"},
		},
	)
	if len(jobs) != 5 {
		t.Fatalf("jobs=%+v, want 5", jobs)
	}
	checkJob(t, jobs[0], "lint", "completed", stringPtr("failure"))
	if derefString(jobs[0].URL) != "https://jobs/2" {
		t.Errorf("lint url=%q, want failed job url", derefString(jobs[0].URL))
	}
	checkJob(t, jobs[1], "test", "completed", stringPtr("success"))
	checkJob(t, jobs[2], "pending", "in_progress", nil)
	checkJob(t, jobs[3], "missing", "missing", nil)
	checkJob(t, jobs[4], "nil-conclusion", "completed", nil)
	if message := jobsFailureMessage([]string{"lint", "test", "pending", "missing", "nil-conclusion"}, jobs); !strings.Contains(message, "lint") || !strings.Contains(message, "failure") {
		t.Errorf("jobsFailureMessage=%q, want lint failure", message)
	}
	if message := jobsFailureMessage([]string{"pending"}, jobs); !strings.Contains(message, "pending") || !strings.Contains(message, "not completed") {
		t.Errorf("jobsFailureMessage=%q, want pending job", message)
	}
	if message := jobsFailureMessage([]string{"lint"}, jobs); !strings.Contains(message, "lint") {
		t.Errorf("jobsFailureMessage=%q, want lint failure", message)
	}
	if message := jobsFailureMessage([]string{"missing"}, jobs); !strings.Contains(message, "missing") || !strings.Contains(message, "is missing") {
		t.Errorf("jobsFailureMessage=%q, want missing job", message)
	}
	if message := jobsFailureMessage([]string{"nil-conclusion"}, jobs); !strings.Contains(message, "without a conclusion") {
		t.Errorf("jobsFailureMessage=%q, want nil conclusion message", message)
	}
}
