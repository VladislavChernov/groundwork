package ciwatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

const defaultAPIBaseURL = "https://api.github.com"

type gitHubClient struct {
	baseURL string
	owner   string
	repo    string
	token   string
	http    *http.Client
}

type apiRun struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	HeadSHA    string    `json:"head_sha"`
	Event      string    `json:"event"`
	Status     string    `json:"status"`
	Conclusion *string   `json:"conclusion"`
	HTMLURL    string    `json:"html_url"`
	HeadBranch string    `json:"head_branch"`
	CreatedAt  time.Time `json:"created_at"`
}

type apiRunsResponse struct {
	TotalCount   int      `json:"total_count"`
	WorkflowRuns []apiRun `json:"workflow_runs"`
}

type apiPullRequest struct {
	Number  int    `json:"number"`
	HTMLURL string `json:"html_url"`
	Head    struct {
		SHA string `json:"sha"`
		Ref string `json:"ref"`
	} `json:"head"`
}

type apiJobsResponse struct {
	TotalCount int      `json:"total_count"`
	Jobs       []apiJob `json:"jobs"`
}

type apiJob struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	Conclusion *string   `json:"conclusion"`
	HTMLURL    string    `json:"html_url"`
	Steps      []apiStep `json:"steps"`
}

type apiStep struct {
	Number     int     `json:"number"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	Conclusion *string `json:"conclusion"`
}

func newGitHubClient(ctx context.Context, cfg Config, options Options) (*gitHubClient, error) {
	parts := strings.SplitN(cfg.Repository, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("repository must be owner/name, got %q", cfg.Repository)
	}
	token, err := resolveToken(ctx, options)
	if err != nil {
		return nil, err
	}
	baseURL := strings.TrimRight(options.APIBaseURL, "/")
	if baseURL == "" {
		baseURL = defaultAPIBaseURL
	}
	client := options.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &gitHubClient{
		baseURL: baseURL,
		owner:   parts[0],
		repo:    parts[1],
		token:   token,
		http:    client,
	}, nil
}

func resolveToken(ctx context.Context, options Options) (string, error) {
	if options.Token != "" {
		return options.Token, nil
	}
	if options.TokenSource != nil {
		token, err := options.TokenSource(ctx)
		if err != nil {
			return "", fmt.Errorf("GitHub credentials are unavailable: %w", err)
		}
		if strings.TrimSpace(token) == "" {
			return "", errors.New("GitHub credentials are unavailable: empty token")
		}
		return token, nil
	}
	for _, name := range []string{"GH_TOKEN", "GITHUB_TOKEN"} {
		if token := strings.TrimSpace(os.Getenv(name)); token != "" {
			return token, nil
		}
	}
	command := exec.CommandContext(ctx, "git", "credential", "fill")
	command.Stdin = strings.NewReader("protocol=https\nhost=github.com\n\n")
	var output strings.Builder
	command.Stdout = &output
	command.Stderr = io.Discard
	if err := command.Run(); err != nil {
		return "", errors.New("GitHub credentials are unavailable: git credential fill failed")
	}
	for _, line := range strings.Split(output.String(), "\n") {
		if strings.HasPrefix(line, "password=") {
			token := strings.TrimSpace(strings.TrimPrefix(line, "password="))
			if token != "" {
				return token, nil
			}
		}
	}
	return "", errors.New("GitHub credentials are unavailable: git credential fill returned no password")
}

func (c *gitHubClient) repoPath(suffix string) string {
	return "/repos/" + url.PathEscape(c.owner) + "/" + url.PathEscape(c.repo) + suffix
}

func (c *gitHubClient) listRuns(ctx context.Context, sha, event string) ([]apiRun, error) {
	// GitHub caps filtered workflow-run searches at 1,000 results.
	const maxPages = 10
	var runs []apiRun
	path := c.repoPath("/actions/runs")
	for page := 1; page <= maxPages; page++ {
		query := url.Values{}
		query.Set("head_sha", sha)
		query.Set("event", event)
		query.Set("per_page", "100")
		query.Set("page", fmt.Sprintf("%d", page))
		var response apiRunsResponse
		if err := c.getJSON(ctx, path, query, &response); err != nil {
			return nil, err
		}
		runs = append(runs, response.WorkflowRuns...)
		if len(response.WorkflowRuns) == 0 || len(runs) >= response.TotalCount {
			return runs, nil
		}
	}
	return nil, fmt.Errorf("GitHub API returned more than %d run pages", maxPages)
}

func (c *gitHubClient) getPullRequest(ctx context.Context, number int) (apiPullRequest, error) {
	var pull apiPullRequest
	path := c.repoPath(fmt.Sprintf("/pulls/%d", number))
	if err := c.getJSON(ctx, path, nil, &pull); err != nil {
		return apiPullRequest{}, err
	}
	return pull, nil
}

func (c *gitHubClient) listOpenPullRequests(ctx context.Context, branch string) ([]apiPullRequest, error) {
	query := url.Values{}
	query.Set("state", "open")
	query.Set("head", c.owner+":"+branch)
	query.Set("per_page", "100")
	var pulls []apiPullRequest
	if err := c.getJSON(ctx, c.repoPath("/pulls"), query, &pulls); err != nil {
		return nil, err
	}
	return pulls, nil
}

func (c *gitHubClient) getRun(ctx context.Context, runID int64) (apiRun, error) {
	var run apiRun
	path := c.repoPath(fmt.Sprintf("/actions/runs/%d", runID))
	if err := c.getJSON(ctx, path, nil, &run); err != nil {
		return apiRun{}, err
	}
	return run, nil
}

func (c *gitHubClient) listJobs(ctx context.Context, runID int64) ([]apiJob, error) {
	const maxPages = 100
	var jobs []apiJob
	for page := 1; page <= maxPages; page++ {
		query := url.Values{}
		query.Set("per_page", "100")
		query.Set("page", fmt.Sprintf("%d", page))
		var response apiJobsResponse
		path := c.repoPath(fmt.Sprintf("/actions/runs/%d/jobs", runID))
		if err := c.getJSON(ctx, path, query, &response); err != nil {
			return nil, err
		}
		jobs = append(jobs, response.Jobs...)
		if len(response.Jobs) == 0 || len(jobs) >= response.TotalCount {
			return jobs, nil
		}
	}
	return nil, fmt.Errorf("GitHub API returned more than %d job pages", maxPages)
}

func (c *gitHubClient) downloadStepLog(ctx context.Context, jobID int64, stepNumber int) ([]byte, error) {
	path := c.repoPath(fmt.Sprintf("/actions/jobs/%d/steps/%d/logs", jobID, stepNumber))
	return c.getBytes(ctx, path, nil)
}

func (c *gitHubClient) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	data, err := c.getBytes(ctx, path, query)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return c.sanitize(fmt.Errorf("decode GitHub API response for %s: %w", path, err))
	}
	return nil
}

func (c *gitHubClient) getBytes(ctx context.Context, path string, query url.Values) ([]byte, error) {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, c.sanitize(fmt.Errorf("create GitHub API request for %s: %w", path, err))
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	request.Header.Set("User-Agent", "groundwork-ci-watch")
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return nil, c.sanitize(fmt.Errorf("GitHub API request for %s failed: %w", path, err))
	}
	defer response.Body.Close()

	const maxBody = 32 << 20
	body, readErr := io.ReadAll(io.LimitReader(response.Body, maxBody+1))
	if readErr != nil {
		return nil, c.sanitize(fmt.Errorf("read GitHub API response for %s: %w", path, readErr))
	}
	if len(body) > maxBody {
		return nil, c.sanitize(fmt.Errorf("GitHub API response for %s exceeds the 32 MiB limit", path))
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, c.sanitize(gitHubAPIError(response.StatusCode, path, body))
	}
	return body, nil
}

func gitHubAPIError(status int, path string, body []byte) error {
	var payload struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(body, &payload)
	message := strings.TrimSpace(payload.Message)
	if message == "" {
		message = strings.TrimSpace(string(body))
	}
	if len(message) > 500 {
		message = message[:500]
	}
	if message == "" {
		return fmt.Errorf("GitHub API %s returned HTTP %d", path, status)
	}
	return fmt.Errorf("GitHub API %s returned HTTP %d: %s", path, status, message)
}

func (c *gitHubClient) sanitize(err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	if c.token != "" {
		message = strings.ReplaceAll(message, c.token, "[REDACTED]")
	}
	return errors.New(message)
}
