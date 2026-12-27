package ciwatch

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// RefsOptions configures the background pre-push hook mode. The watcher finds
// open pull requests for pushed branch heads and records per-PR reports.
type RefsOptions struct {
	ConfigPath string
	Remote     string
	RefsFile   string
	ReportDir  string

	APIBaseURL         string
	HTTPClient         *http.Client
	Token              string
	TokenSource        func(context.Context) (string, error)
	PollInterval       time.Duration
	DiscoveryTimeout   time.Duration
	JobsTimeout        time.Duration
	WaitForHeadTimeout time.Duration
	Now                func() time.Time
	Sleep              func(context.Context, time.Duration) error
}

// RefsResult is the hook-mode outcome. Reports are also written to report_dir.
type RefsResult struct {
	Reports           []Report
	PersistenceErrors []string
	Notes             []string
}

// RunRefs performs hook-mode discovery for the pushed branch heads in
// RefsFile. Output reports are written under the configured report_dir.
func RunRefs(ctx context.Context, refsOptions RefsOptions) RefsResult {
	result := RefsResult{}
	reportDir := refsOptions.ReportDir
	if reportDir == "" {
		reportDir = defaultReportDir
	}
	record := func(report Report) {
		result.Reports = append(result.Reports, report)
		if _, err := WriteReportDir(reportDir, report); err != nil {
			result.Notes = append(result.Notes, err.Error())
			result.PersistenceErrors = append(result.PersistenceErrors, err.Error())
		}
	}

	cfg, err := readConfig(refsOptions.ConfigPath)
	if err != nil {
		options := optionsFromRefs(refsOptions)
		record(errorReport(nil, options, err))
		result.Notes = append(result.Notes, err.Error())
		return result
	}
	if refsOptions.ReportDir != "" {
		cfg.ReportDir = refsOptions.ReportDir
		reportDir = cfg.ReportDir
	}
	if strings.TrimSpace(cfg.Repository) == "" {
		remote := refsOptions.Remote
		if remote == "" {
			remote = "origin"
		}
		repository, err := deriveRepository(ctx, remote)
		if err != nil {
			options := optionsFromRefs(refsOptions)
			record(errorReport(&cfg, options, fmt.Errorf("repository is required and could not be derived from remote %q: %w", remote, err)))
			result.Notes = append(result.Notes, err.Error())
			return result
		}
		cfg.Repository = repository
	}
	if err := cfg.Validate(); err != nil {
		options := optionsFromRefs(refsOptions)
		record(errorReport(&cfg, options, err))
		result.Notes = append(result.Notes, err.Error())
		return result
	}
	reportDir = cfg.ReportDir

	data, err := os.ReadFile(refsOptions.RefsFile)
	if err != nil {
		options := optionsFromRefs(refsOptions)
		record(errorReport(&cfg, options, fmt.Errorf("read refs file %q: %w", refsOptions.RefsFile, err)))
		result.Notes = append(result.Notes, err.Error())
		return result
	}
	pushed, err := parseRefsFile(data)
	if err != nil {
		options := optionsFromRefs(refsOptions)
		record(errorReport(&cfg, options, err))
		result.Notes = append(result.Notes, err.Error())
		return result
	}

	baseOptions := optionsFromRefs(refsOptions)
	for _, branch := range pushed {
		pullsResult, err := listPullsForBranch(ctx, cfg, refsOptions, branch.Branch)
		if err != nil {
			options := baseOptions
			options.SHA = branch.SHA
			options.Event = cfg.Event
			record(errorReport(&cfg, options, err))
			result.Notes = append(result.Notes, err.Error())
			continue
		}
		if len(pullsResult) == 0 {
			result.Notes = append(result.Notes,
				fmt.Sprintf("no open pull request for pushed branch %q at %s; CI watch skipped", branch.Branch, branch.SHA))
			continue
		}
		sort.Slice(pullsResult, func(i, j int) bool {
			return pullsResult[i].Number < pullsResult[j].Number
		})
		for _, pull := range pullsResult {
			options := baseOptions
			options.SHA = branch.SHA
			options.PullRequest = pull.Number
			options.Event = cfg.Event
			report := watch(ctx, cfg, options)
			record(report)
		}
	}
	return result
}

func listPullsForBranch(ctx context.Context, cfg Config, refsOptions RefsOptions, branch string) ([]apiPullRequest, error) {
	options := optionsFromRefs(refsOptions)
	client, err := newGitHubClient(ctx, cfg, options)
	if err != nil {
		return nil, err
	}
	return client.listOpenPullRequests(ctx, branch)
}

func optionsFromRefs(refsOptions RefsOptions) Options {
	return Options{
		ConfigPath:         refsOptions.ConfigPath,
		APIBaseURL:         refsOptions.APIBaseURL,
		HTTPClient:         refsOptions.HTTPClient,
		Token:              refsOptions.Token,
		TokenSource:        refsOptions.TokenSource,
		PollInterval:       refsOptions.PollInterval,
		DiscoveryTimeout:   refsOptions.DiscoveryTimeout,
		JobsTimeout:        refsOptions.JobsTimeout,
		WaitForHeadTimeout: refsOptions.WaitForHeadTimeout,
		Now:                refsOptions.Now,
		Sleep:              refsOptions.Sleep,
	}
}
