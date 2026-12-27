package ciwatch

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeRefsFile(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "refs.txt")
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write refs file: %v", err)
	}
	return path
}

func refsOptions(configPath, reportDir, refsFile, apiURL string, clock *fakeClock) RefsOptions {
	return RefsOptions{
		ConfigPath:       configPath,
		Remote:           "origin",
		RefsFile:         refsFile,
		ReportDir:        reportDir,
		APIBaseURL:       apiURL,
		Token:            "test-token-value",
		PollInterval:     time.Second,
		DiscoveryTimeout: 3 * time.Second,
		JobsTimeout:      3 * time.Second,
		Now:              clock.Now,
		Sleep:            clock.Sleep,
	}
}

func TestRunRefsWritesReportsForOpenPullRequests(t *testing.T) {
	sha := "aaaabbbbccccddddeeeeffff0000111122223333"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	reportDir := filepath.Join(t.TempDir(), "reports")
	cfgPath := writeConfigMap(t, map[string]any{
		"repository":    "acme/demo",
		"workflow":      "custom-ci",
		"required_jobs": []string{"lint"},
		"event":         "pull_request",
		"report_dir":    reportDir,
	})
	refsFile := writeRefsFile(t,
		"refs/heads/feature/x "+sha+" refs/heads/feature/x 0000000000000000000000000000000000000000",
		"refs/tags/v1 "+sha+" refs/tags/v1 0000000000000000000000000000000000000000",
		"refs/heads/deleted 0000000000000000000000000000000000000000 refs/heads/deleted 0000000000000000000000000000000000000000",
	)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/pulls":
			query := req.URL.Query()
			if query.Get("state") != "open" || query.Get("head") != "acme:feature/x" {
				t.Errorf("unexpected pulls query: %s", req.URL.RawQuery)
			}
			writeJSONResponse(w, http.StatusOK, []map[string]any{
				{"number": 5, "head": map[string]any{"sha": sha, "ref": "feature/x"}},
			})
		case "/repos/acme/demo/actions/runs":
			query := req.URL.Query()
			if query.Get("head_sha") != sha || query.Get("event") != "pull_request" {
				t.Errorf("unexpected runs query: %s", req.URL.RawQuery)
			}
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(11, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/x"),
			))
		case "/repos/acme/demo/actions/runs/11":
			writeJSONResponse(w, http.StatusOK, runJSON(11, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/x"))
		case "/repos/acme/demo/actions/runs/11/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(1, "lint", "completed", "success")))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, recorder := newFakeAPI(t, handler)
	result := RunRefs(context.Background(), refsOptions(cfgPath, "", refsFile, server.URL, newFakeClock()))
	if len(result.Notes) != 0 {
		t.Fatalf("notes=%v, want none", result.Notes)
	}
	if len(result.Reports) != 1 {
		t.Fatalf("reports=%+v, want 1", result.Reports)
	}
	report := result.Reports[0]
	if report.State != StateSuccess || report.ExitCode() != 0 {
		t.Fatalf("report=%+v, want success", report)
	}
	if report.PullRequest == nil || *report.PullRequest != 5 {
		t.Fatalf("pull_request=%v, want 5", report.PullRequest)
	}
	if report.Repository != "acme/demo" || report.SHA != sha || report.Event != "pull_request" {
		t.Errorf("report identity=%+v", report)
	}
	expectedPath := filepath.Join(reportDir, "pr-5-"+sha+".json")
	data, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatalf("read report file %q: %v", expectedPath, err)
	}
	if strings.Contains(string(data), "test-token-value") {
		t.Fatalf("report file leaks token: %s", data)
	}
	var decoded Report
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode report file: %v", err)
	}
	if decoded.State != StateSuccess || decoded.PullRequest == nil || *decoded.PullRequest != 5 {
		t.Errorf("decoded report=%+v", decoded)
	}
	if recorder.countPath("/repos/acme/demo/pulls") != 1 {
		t.Errorf("pulls calls=%d, want 1", recorder.countPath("/repos/acme/demo/pulls"))
	}
}

func TestRunRefsReportPersistenceFailurePreservesSuccessfulCIState(t *testing.T) {
	sha := "ecef000011112222333344445555666677778888"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocker, []byte("block"), 0o644); err != nil {
		t.Fatalf("write report-dir blocker: %v", err)
	}
	cfgPath := writeConfigMap(t, map[string]any{
		"repository":    "acme/demo",
		"workflow":      "custom-ci",
		"required_jobs": []string{"lint"},
	})
	refsFile := writeRefsFile(t, "refs/heads/feature/persist "+sha+" refs/heads/feature/persist 0000000000000000000000000000000000000000")
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/pulls":
			writeJSONResponse(w, http.StatusOK, []map[string]any{{"number": 7, "head": map[string]any{"sha": sha, "ref": "feature/persist"}}})
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(runJSON(27, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/persist")))
		case "/repos/acme/demo/actions/runs/27":
			writeJSONResponse(w, http.StatusOK, runJSON(27, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/persist"))
		case "/repos/acme/demo/actions/runs/27/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(9, "lint", "completed", "success")))
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, _ := newFakeAPI(t, handler)
	result := RunRefs(context.Background(), refsOptions(cfgPath, blocker, refsFile, server.URL, newFakeClock()))
	if len(result.Reports) != 1 || result.Reports[0].State != StateSuccess || result.Reports[0].ExitCode() != 0 {
		t.Fatalf("CI report=%+v, want successful CI state preserved", result.Reports)
	}
	if len(result.PersistenceErrors) != 1 || !strings.Contains(result.PersistenceErrors[0], "create report dir") {
		t.Fatalf("persistence errors=%v, want report directory failure", result.PersistenceErrors)
	}
}

func TestRunRefsNoOpenPullRequestAddsNote(t *testing.T) {
	sha := "bbbbccccddddeeeeffff00001111222233334444"
	cfgPath := writeConfigMap(t, map[string]any{
		"repository":    "acme/demo",
		"workflow":      "custom-ci",
		"required_jobs": []string{"lint"},
	})
	refsFile := writeRefsFile(t, "refs/heads/feature/no-pr "+sha+" refs/heads/feature/no-pr 0000000000000000000000000000000000000000")
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/pulls":
			writeJSONResponse(w, http.StatusOK, []map[string]any{})
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.String())
			http.NotFound(w, req)
		}
	})
	server, recorder := newFakeAPI(t, handler)
	reportDir := filepath.Join(t.TempDir(), "reports")
	result := RunRefs(context.Background(), refsOptions(cfgPath, reportDir, refsFile, server.URL, newFakeClock()))
	if len(result.Reports) != 0 {
		t.Fatalf("reports=%+v, want none", result.Reports)
	}
	if len(result.Notes) != 1 || !strings.Contains(result.Notes[0], "no open pull request") || !strings.Contains(result.Notes[0], "feature/no-pr") {
		t.Fatalf("notes=%v, want no open pull request note", result.Notes)
	}
	if recorder.countPath("/repos/acme/demo/actions/runs") != 0 {
		t.Errorf("watcher must not run without an open PR")
	}
	if _, err := os.Stat(reportDir); !os.IsNotExist(err) {
		t.Errorf("report dir should not be created without reports, stat err=%v", err)
	}
}

func TestRunRefsReportDirOverride(t *testing.T) {
	sha := "ccccddddeeeeffff000011112222333344445555"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	configReportDir := filepath.Join(t.TempDir(), "config-reports")
	overrideReportDir := filepath.Join(t.TempDir(), "override-reports")
	cfgPath := writeConfigMap(t, map[string]any{
		"repository":    "acme/demo",
		"workflow":      "custom-ci",
		"required_jobs": []string{"lint"},
		"event":         "pull_request",
		"report_dir":    configReportDir,
	})
	refsFile := writeRefsFile(t, "refs/heads/feature/override "+sha+" refs/heads/feature/override 0000000000000000000000000000000000000000")
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/pulls":
			writeJSONResponse(w, http.StatusOK, []map[string]any{
				{"number": 8, "head": map[string]any{"sha": sha, "ref": "feature/override"}},
			})
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(18, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/override"),
			))
		case "/repos/acme/demo/actions/runs/18":
			writeJSONResponse(w, http.StatusOK, runJSON(18, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/override"))
		case "/repos/acme/demo/actions/runs/18/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(1, "lint", "completed", "success")))
		default:
			http.NotFound(w, req)
		}
	})
	server, _ := newFakeAPI(t, handler)
	result := RunRefs(context.Background(), refsOptions(cfgPath, overrideReportDir, refsFile, server.URL, newFakeClock()))
	if len(result.Reports) != 1 || result.Reports[0].State != StateSuccess {
		t.Fatalf("result=%+v, want one success report", result)
	}
	if _, err := os.Stat(filepath.Join(overrideReportDir, "pr-8-"+sha+".json")); err != nil {
		t.Errorf("override report file missing: %v", err)
	}
	if _, err := os.Stat(configReportDir); !os.IsNotExist(err) {
		t.Errorf("config report dir should not be used when --report-dir overrides it, err=%v", err)
	}
}

func TestRunRefsSortsPullRequestsAndWritesAllReports(t *testing.T) {
	sha := "ddddeeeeffff0000111122223333444455556666"
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	reportDir := filepath.Join(t.TempDir(), "reports")
	cfgPath := writeConfigMap(t, map[string]any{
		"repository":    "acme/demo",
		"workflow":      "custom-ci",
		"required_jobs": []string{"lint"},
		"event":         "pull_request",
		"report_dir":    reportDir,
	})
	refsFile := writeRefsFile(t, "refs/heads/feature/multi "+sha+" refs/heads/feature/multi 0000000000000000000000000000000000000000")
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/acme/demo/pulls":
			writeJSONResponse(w, http.StatusOK, []map[string]any{
				{"number": 9, "head": map[string]any{"sha": sha, "ref": "feature/multi"}},
				{"number": 3, "head": map[string]any{"sha": sha, "ref": "feature/multi"}},
			})
		case "/repos/acme/demo/actions/runs":
			writeJSONResponse(w, http.StatusOK, runsResponse(
				runJSON(19, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/multi"),
			))
		case "/repos/acme/demo/actions/runs/19":
			writeJSONResponse(w, http.StatusOK, runJSON(19, "custom-ci", sha, "pull_request", "completed", "success", base, "feature/multi"))
		case "/repos/acme/demo/actions/runs/19/jobs":
			writeJSONResponse(w, http.StatusOK, jobsResponse(jobJSON(1, "lint", "completed", "success")))
		default:
			http.NotFound(w, req)
		}
	})
	server, _ := newFakeAPI(t, handler)
	result := RunRefs(context.Background(), refsOptions(cfgPath, "", refsFile, server.URL, newFakeClock()))
	if len(result.Reports) != 2 {
		t.Fatalf("reports=%+v, want 2", result.Reports)
	}
	if *result.Reports[0].PullRequest != 3 || *result.Reports[1].PullRequest != 9 {
		t.Fatalf("reports not sorted by PR number: %+v", result.Reports)
	}
	for _, number := range []string{"3", "9"} {
		path := filepath.Join(reportDir, "pr-"+number+"-"+sha+".json")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("report file %q missing: %v", path, err)
		}
	}
}

func TestRunRefsErrors(t *testing.T) {
	sha := "eeeeffff00001111222233334444555566667777"
	t.Run("missing config", func(t *testing.T) {
		server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			t.Errorf("unexpected request")
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}))
		reportDir := filepath.Join(t.TempDir(), "reports")
		refsFile := writeRefsFile(t, "refs/heads/feature/x "+sha+" refs/heads/feature/x 0000000000000000000000000000000000000000")
		result := RunRefs(context.Background(), refsOptions(filepath.Join(t.TempDir(), "missing.json"), reportDir, refsFile, server.URL, newFakeClock()))
		assertRefsError(t, result, reportDir, "read config")
		if recorder.count() != 0 {
			t.Errorf("network requests=%d, want 0", recorder.count())
		}
	})

	t.Run("missing refs file", func(t *testing.T) {
		cfgPath := writeConfigMap(t, map[string]any{
			"repository":    "acme/demo",
			"workflow":      "custom-ci",
			"required_jobs": []string{"lint"},
		})
		server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			t.Errorf("unexpected request")
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}))
		reportDir := filepath.Join(t.TempDir(), "reports")
		result := RunRefs(context.Background(), refsOptions(cfgPath, reportDir, filepath.Join(t.TempDir(), "missing-refs.txt"), server.URL, newFakeClock()))
		assertRefsError(t, result, reportDir, "read refs file")
		if recorder.count() != 0 {
			t.Errorf("network requests=%d, want 0", recorder.count())
		}
	})

	t.Run("invalid refs line", func(t *testing.T) {
		cfgPath := writeConfigMap(t, map[string]any{
			"repository":    "acme/demo",
			"workflow":      "custom-ci",
			"required_jobs": []string{"lint"},
		})
		server, _ := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			t.Errorf("unexpected request")
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}))
		reportDir := filepath.Join(t.TempDir(), "reports")
		refsFile := writeRefsFile(t, "too few fields")
		result := RunRefs(context.Background(), refsOptions(cfgPath, reportDir, refsFile, server.URL, newFakeClock()))
		assertRefsError(t, result, reportDir, "4 fields")
	})

	t.Run("no branch heads in refs", func(t *testing.T) {
		cfgPath := writeConfigMap(t, map[string]any{
			"repository":    "acme/demo",
			"workflow":      "custom-ci",
			"required_jobs": []string{"lint"},
		})
		server, _ := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			t.Errorf("unexpected request")
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}))
		reportDir := filepath.Join(t.TempDir(), "reports")
		refsFile := writeRefsFile(t, "refs/tags/v1 "+sha+" refs/tags/v1 0000000000000000000000000000000000000000")
		result := RunRefs(context.Background(), refsOptions(cfgPath, reportDir, refsFile, server.URL, newFakeClock()))
		assertRefsError(t, result, reportDir, "no pushed branch heads")
	})

	t.Run("unsupported provider in config", func(t *testing.T) {
		cfgPath := writeConfigMap(t, map[string]any{
			"provider":      "gitlab-ci",
			"repository":    "acme/demo",
			"workflow":      "custom-ci",
			"required_jobs": []string{"lint"},
		})
		server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			t.Errorf("unexpected request")
			http.Error(w, "unexpected", http.StatusInternalServerError)
		}))
		reportDir := filepath.Join(t.TempDir(), "reports")
		refsFile := writeRefsFile(t, "refs/heads/feature/x "+sha+" refs/heads/feature/x 0000000000000000000000000000000000000000")
		result := RunRefs(context.Background(), refsOptions(cfgPath, reportDir, refsFile, server.URL, newFakeClock()))
		assertRefsError(t, result, reportDir, "provider not supported")
		if recorder.count() != 0 {
			t.Errorf("network requests=%d, want 0", recorder.count())
		}
	})
}

func assertRefsError(t *testing.T, result RefsResult, reportDir, wantMessage string) {
	t.Helper()
	if len(result.Reports) != 1 {
		t.Fatalf("reports=%+v, want 1 error report", result.Reports)
	}
	report := result.Reports[0]
	if report.State != StateError || report.ExitCode() != 2 {
		t.Fatalf("report=%+v, want error exit 2", report)
	}
	if report.Message == nil || !strings.Contains(*report.Message, wantMessage) {
		t.Fatalf("message=%v, want substring %q", report.Message, wantMessage)
	}
	if len(result.Notes) == 0 {
		t.Fatalf("notes empty, want diagnostic note")
	}
	entries, err := os.ReadDir(reportDir)
	if err != nil {
		t.Fatalf("read report dir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatalf("no error report file written to %q", reportDir)
	}
	matched := false
	for _, entry := range entries {
		if entry.Name() == "sha-unknown.json" {
			matched = true
		}
	}
	if !matched {
		t.Fatalf("report dir entries=%v, want sha-unknown.json", entries)
	}
}
