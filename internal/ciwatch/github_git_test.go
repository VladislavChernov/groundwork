package ciwatch

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"testing"
)

func TestRepositoryFromRemoteURL(t *testing.T) {
	cases := []struct {
		url  string
		want string
		ok   bool
	}{
		{"git@github.com:acme/demo.git", "acme/demo", true},
		{"git@github.com:acme/demo", "acme/demo", true},
		{"https://github.com/acme/demo.git", "acme/demo", true},
		{"https://github.com/acme/demo", "acme/demo", true},
		{"https://token@github.com/acme/demo.git", "acme/demo", true},
		{"ssh://git@github.com/acme/demo.git", "acme/demo", true},
		{"ssh://git@github.com:22/acme/demo.git", "acme/demo", true},
		{"git@gitlab.com:acme/demo.git", "", false},
		{"https://example.com/acme/demo.git", "", false},
		{"", "", false},
	}
	for _, tc := range cases {
		got, err := repositoryFromRemoteURL(tc.url)
		if tc.ok {
			if err != nil {
				t.Errorf("repositoryFromRemoteURL(%q) error: %v", tc.url, err)
				continue
			}
			if got != tc.want {
				t.Errorf("repositoryFromRemoteURL(%q)=%q, want %q", tc.url, got, tc.want)
			}
			continue
		}
		if err == nil {
			t.Errorf("repositoryFromRemoteURL(%q)=%q, want error", tc.url, got)
		}
	}
}

func TestParseRefsFile(t *testing.T) {
	sha := "1111111111111111111111111111111111111111"
	other := "2222222222222222222222222222222222222222"
	contents := strings.Join([]string{
		"refs/heads/feature/x " + sha + " refs/heads/feature/x 0000000000000000000000000000000000000000",
		"refs/heads/feature/x " + sha + " refs/heads/feature/x 0000000000000000000000000000000000000000",
		"refs/heads/zero 0000000000000000000000000000000000000000 refs/heads/zero 0000000000000000000000000000000000000000",
		"refs/tags/v1 " + sha + " refs/tags/v1 0000000000000000000000000000000000000000",
		"refs/heads/feature/y " + other + " refs/heads/feature/y 0000000000000000000000000000000000000000",
		"",
	}, "\n")
	pushed, err := parseRefsFile([]byte(contents))
	if err != nil {
		t.Fatalf("parseRefsFile: %v", err)
	}
	if len(pushed) != 2 {
		t.Fatalf("pushed=%+v, want 2 branches", pushed)
	}
	if pushed[0].Branch != "feature/x" || pushed[0].SHA != sha {
		t.Errorf("pushed[0]=%+v", pushed[0])
	}
	if pushed[1].Branch != "feature/y" || pushed[1].SHA != other {
		t.Errorf("pushed[1]=%+v", pushed[1])
	}
}

func TestParseRefsFileErrors(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{"wrong field count", "a b c\n", "must contain 4 fields"},
		{"only zero sha", "refs/heads/main 0000000000000000000000000000000000000000 refs/heads/main 0000\n", "no pushed branch heads"},
		{"only tags", "refs/tags/v1 1111111111111111111111111111111111111111 refs/tags/v1 0000\n", "no pushed branch heads"},
		{"empty", "\n\n", "no pushed branch heads"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseRefsFile([]byte(tc.content))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestDeriveRepositoryFromGitRemote(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	runGit("init")
	runGit("remote", "add", "origin", "git@github.com:acme/demo.git")
	repository, err := deriveRepository(context.Background(), "origin")
	if err != nil {
		t.Fatalf("deriveRepository: %v", err)
	}
	if repository != "acme/demo" {
		t.Fatalf("repository=%q, want acme/demo", repository)
	}
}

func TestResolveTokenPrecedence(t *testing.T) {
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")

	token, err := resolveToken(context.Background(), Options{Token: "explicit"})
	if err != nil || token != "explicit" {
		t.Fatalf("explicit token: token=%q err=%v", token, err)
	}

	token, err = resolveToken(context.Background(), Options{
		TokenSource: func(context.Context) (string, error) { return "from-source", nil },
	})
	if err != nil || token != "from-source" {
		t.Fatalf("TokenSource: token=%q err=%v", token, err)
	}

	_, err = resolveToken(context.Background(), Options{
		TokenSource: func(context.Context) (string, error) { return "  ", nil },
	})
	if err == nil || !strings.Contains(err.Error(), "empty token") {
		t.Fatalf("empty TokenSource: err=%v", err)
	}

	_, err = resolveToken(context.Background(), Options{
		TokenSource: func(context.Context) (string, error) { return "", errors.New("helper failed") },
	})
	if err == nil || !strings.Contains(err.Error(), "GitHub credentials are unavailable") {
		t.Fatalf("TokenSource error: err=%v", err)
	}

	t.Setenv("GH_TOKEN", "gh-env-token")
	token, err = resolveToken(context.Background(), Options{})
	if err != nil || token != "gh-env-token" {
		t.Fatalf("GH_TOKEN: token=%q err=%v", token, err)
	}

	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "github-env-token")
	token, err = resolveToken(context.Background(), Options{})
	if err != nil || token != "github-env-token" {
		t.Fatalf("GITHUB_TOKEN: token=%q err=%v", token, err)
	}
}

func TestGitHubClientRedactsTokenFromErrors(t *testing.T) {
	const token = "super-secret-token-value"
	server, _ := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		writeJSONResponse(w, http.StatusUnauthorized, map[string]any{
			"message": "bad credentials " + token,
		})
	}))
	logical, err := newGitHubClient(context.Background(), Config{
		Repository: "acme/demo",
		Provider:   ProviderGitHubActions,
	}, Options{APIBaseURL: server.URL, Token: token})
	if err != nil {
		t.Fatalf("newGitHubClient: %v", err)
	}
	_, err = logical.listRuns(context.Background(), "abc123", "pull_request")
	if err == nil {
		t.Fatal("listRuns succeeded, want error")
	}
	if strings.Contains(err.Error(), token) {
		t.Fatalf("error leaks token: %v", err)
	}
	if !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("error=%v, want [REDACTED] marker", err)
	}
	if !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("error=%v, want HTTP 401", err)
	}
}

func TestGitHubClientErrorWithoutMessage(t *testing.T) {
	server, _ := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	logical, err := newGitHubClient(context.Background(), Config{
		Repository: "acme/demo",
		Provider:   ProviderGitHubActions,
	}, Options{APIBaseURL: server.URL, Token: "token"})
	if err != nil {
		t.Fatalf("newGitHubClient: %v", err)
	}
	_, err = logical.listRuns(context.Background(), "abc123", "pull_request")
	if err == nil || !strings.Contains(err.Error(), "returned HTTP 500") {
		t.Fatalf("err=%v, want HTTP 500 error", err)
	}
}

func TestGitHubClientDownloadStepLog(t *testing.T) {
	server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/repos/acme/demo/actions/jobs/42/steps/3/logs" {
			t.Errorf("step-log path=%q, unexpected", req.URL.Path)
			http.NotFound(w, req)
			return
		}
		_, _ = w.Write([]byte("only selected step"))
	}))
	client, err := newGitHubClient(context.Background(), Config{Repository: "acme/demo", Provider: ProviderGitHubActions}, Options{APIBaseURL: server.URL, Token: "token"})
	if err != nil {
		t.Fatalf("newGitHubClient: %v", err)
	}
	body, err := client.downloadStepLog(context.Background(), 42, 3)
	if err != nil {
		t.Fatalf("downloadStepLog: %v", err)
	}
	if string(body) != "only selected step" || recorder.countPath("/repos/acme/demo/actions/jobs/42/steps/3/logs") != 1 {
		t.Fatalf("body=%q requests=%+v", body, recorder.snapshot())
	}
}

func TestGitHubClientRejectsResponseOver32MiB(t *testing.T) {
	for _, size := range []int{32 << 20, (32 << 20) + 1} {
		t.Run(itoa(int64(size)), func(t *testing.T) {
			server, _ := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				_, _ = io.WriteString(w, strings.Repeat("x", size))
			}))
			client, err := newGitHubClient(context.Background(), Config{Repository: "acme/demo", Provider: ProviderGitHubActions}, Options{APIBaseURL: server.URL, Token: "token"})
			if err != nil {
				t.Fatalf("newGitHubClient: %v", err)
			}
			body, err := client.getBytes(context.Background(), "/large", nil)
			if size == 32<<20 {
				if err != nil || len(body) != size {
					t.Fatalf("body length=%d err=%v, want complete body of %d bytes", len(body), err, size)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "32 MiB limit") || body != nil {
				t.Fatalf("body length=%d err=%v, want explicit error and no partial body", len(body), err)
			}
		})
	}
}

func TestGitHubClientListJobsPaginates(t *testing.T) {
	server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/repos/acme/demo/actions/runs/42/jobs" {
			http.NotFound(w, req)
			return
		}
		if req.URL.Query().Get("page") == "1" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"total_count": 2,
				"jobs":        []map[string]any{jobJSON(1, "lint", "completed", "success")},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"total_count": 2,
			"jobs":        []map[string]any{jobJSON(2, "test", "completed", "success")},
		})
	}))
	logical, err := newGitHubClient(context.Background(), Config{
		Repository: "acme/demo",
		Provider:   ProviderGitHubActions,
	}, Options{APIBaseURL: server.URL, Token: "token"})
	if err != nil {
		t.Fatalf("newGitHubClient: %v", err)
	}
	jobs, err := logical.listJobs(context.Background(), 42)
	if err != nil {
		t.Fatalf("listJobs: %v", err)
	}
	if len(jobs) != 2 || jobs[0].Name != "lint" || jobs[1].Name != "test" {
		t.Fatalf("jobs=%+v, want lint then test", jobs)
	}
	if recorder.countPath("/repos/acme/demo/actions/runs/42/jobs") != 2 {
		t.Fatalf("requests=%+v, want 2 job pages", recorder.snapshot())
	}
}

func TestGitHubClientListRunsPaginates(t *testing.T) {
	server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/repos/acme/demo/actions/runs" {
			http.NotFound(w, req)
			return
		}
		if req.URL.Query().Get("head_sha") != "abc123" || req.URL.Query().Get("event") != "pull_request" {
			t.Errorf("query = %v, want matching head_sha and event", req.URL.Query())
		}
		switch req.URL.Query().Get("page") {
		case "1":
			writeJSONResponse(w, http.StatusOK, map[string]any{
				"total_count":   2,
				"workflow_runs": []map[string]any{{"id": 1, "name": "older"}},
			})
		case "2":
			writeJSONResponse(w, http.StatusOK, map[string]any{
				"total_count":   2,
				"workflow_runs": []map[string]any{{"id": 2, "name": "desired"}},
			})
		default:
			writeJSONResponse(w, http.StatusOK, map[string]any{
				"total_count":   2,
				"workflow_runs": []map[string]any{},
			})
		}
	}))
	client, err := newGitHubClient(context.Background(), Config{
		Repository: "acme/demo",
		Provider:   ProviderGitHubActions,
	}, Options{APIBaseURL: server.URL, Token: "token"})
	if err != nil {
		t.Fatalf("newGitHubClient: %v", err)
	}

	runs, err := client.listRuns(context.Background(), "abc123", "pull_request")
	if err != nil {
		t.Fatalf("listRuns: %v", err)
	}
	if len(runs) != 2 || runs[1].ID != 2 || runs[1].Name != "desired" {
		t.Fatalf("runs = %+v, want desired run from page 2", runs)
	}
	requests := recorder.snapshot()
	if len(requests) != 2 {
		t.Fatalf("requests = %+v, want exactly pages 1 and 2", requests)
	}
	if !strings.Contains(requests[0].Query, "page=1") || !strings.Contains(requests[1].Query, "page=2") {
		t.Fatalf("page queries = %+v, want page 1 then page 2", requests)
	}
}

func TestGitHubClientListRunsStopsAtEmptyPage(t *testing.T) {
	server, recorder := newFakeAPI(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Query().Get("page") {
		case "1":
			writeJSONResponse(w, http.StatusOK, map[string]any{
				"total_count":   2,
				"workflow_runs": []map[string]any{{"id": 1, "name": "only run"}},
			})
		default:
			writeJSONResponse(w, http.StatusOK, map[string]any{
				"total_count":   2,
				"workflow_runs": []map[string]any{},
			})
		}
	}))
	client, err := newGitHubClient(context.Background(), Config{
		Repository: "acme/demo",
		Provider:   ProviderGitHubActions,
	}, Options{APIBaseURL: server.URL, Token: "token"})
	if err != nil {
		t.Fatalf("newGitHubClient: %v", err)
	}

	runs, err := client.listRuns(context.Background(), "abc123", "pull_request")
	if err != nil {
		t.Fatalf("listRuns: %v", err)
	}
	if len(runs) != 1 || runs[0].ID != 1 {
		t.Fatalf("runs = %+v, want available run from page 1", runs)
	}
	if got := recorder.countPath("/repos/acme/demo/actions/runs"); got != 2 {
		t.Fatalf("requests = %d, want stop after empty page 2", got)
	}
}
