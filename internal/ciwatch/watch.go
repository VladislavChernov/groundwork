package ciwatch

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/VladislavChernov/groundwork/internal/atomicfile"
)

// Run loads the project config, applies CLI overrides and performs one
// synchronous watch. Expected input, credential, network and CI failures are
// represented in the returned report; a Go error is not used for them.
func Run(ctx context.Context, options Options) Report {
	cfg, err := effectiveConfig(ctx, options)
	if err != nil {
		return errorReport(nil, options, err)
	}
	return watch(ctx, cfg, options)
}

func effectiveConfig(ctx context.Context, options Options) (Config, error) {
	if options.PullRequest < 0 {
		return Config{}, errors.New("pull-request must not be negative")
	}
	if options.PollSeconds < 0 || options.DiscoveryTimeoutMin < 0 || options.JobsTimeoutMin < 0 || options.WaitForHeadSeconds < 0 {
		return Config{}, errors.New("timeout and polling values must not be negative")
	}
	cfg, err := readConfig(options.ConfigPath)
	if err != nil {
		return Config{}, err
	}
	if options.Repository != "" {
		cfg.Repository = options.Repository
	}
	if options.Workflow != "" {
		cfg.Workflow = options.Workflow
	}
	if len(options.Jobs) > 0 {
		cfg.RequiredJobs = append([]string{}, options.Jobs...)
	}
	if options.Event != "" {
		cfg.Event = options.Event
	}
	if options.PollSeconds > 0 {
		cfg.PollSeconds = options.PollSeconds
	}
	if options.DiscoveryTimeoutMin > 0 {
		cfg.DiscoveryTimeoutMin = options.DiscoveryTimeoutMin
	}
	if options.JobsTimeoutMin > 0 {
		cfg.JobsTimeoutMin = options.JobsTimeoutMin
	}
	if options.WaitForHeadSeconds > 0 {
		cfg.WaitForHeadSeconds = options.WaitForHeadSeconds
	}
	if options.LogsDir != "" {
		cfg.LogsDir = options.LogsDir
	}
	if strings.TrimSpace(cfg.Repository) == "" {
		repository, err := deriveRepository(ctx, "origin")
		if err != nil {
			return Config{}, fmt.Errorf("repository is required and could not be derived from remote origin: %w", err)
		}
		cfg.Repository = repository
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func watch(ctx context.Context, cfg Config, options Options) Report {
	report := newReport(cfg, options)
	selectors, err := parseStepLogSelectors(options.StepLogs)
	if err != nil {
		return errorReport(&cfg, options, err)
	}
	if len(selectors) > 0 && strings.TrimSpace(cfg.LogsDir) == "" {
		return errorReport(&cfg, options, errors.New("--step-log requires a non-empty logs_dir"))
	}
	if strings.TrimSpace(options.SHA) == "" {
		return errorReport(&cfg, options, errors.New("sha is required"))
	}

	client, err := newGitHubClient(ctx, cfg, options)
	if err != nil {
		return errorReport(&cfg, options, err)
	}

	pollInterval := options.PollInterval
	if pollInterval <= 0 {
		pollInterval = time.Duration(cfg.PollSeconds) * time.Second
	}
	discoveryTimeout := options.DiscoveryTimeout
	if discoveryTimeout <= 0 {
		discoveryTimeout = time.Duration(cfg.DiscoveryTimeoutMin) * time.Minute
	}
	jobsTimeout := options.JobsTimeout
	if jobsTimeout <= 0 {
		jobsTimeout = time.Duration(cfg.JobsTimeoutMin) * time.Minute
	}
	waitForHeadTimeout := options.WaitForHeadTimeout
	if waitForHeadTimeout <= 0 {
		waitForHeadTimeout = time.Duration(cfg.WaitForHeadSeconds) * time.Second
	}

	if options.PullRequest > 0 && waitForHeadTimeout > 0 {
		if failed := waitForPullRequestHead(ctx, client, cfg, &report, options, waitForHeadTimeout, pollInterval); failed != nil {
			return *failed
		}
	}

	deadline := options.now().Add(discoveryTimeout)
	var selected *apiRun
	for {
		runs, err := client.listRuns(ctx, options.SHA, cfg.Event)
		if err != nil {
			return errorReport(&cfg, options, client.sanitize(err))
		}
		selected = selectRun(runs, cfg.Workflow, options.SHA, cfg.Event)
		if selected != nil {
			break
		}
		if !options.now().Before(deadline) {
			setMissingJobs(&report, cfg.RequiredJobs)
			setMessage(&report, fmt.Sprintf("workflow %q did not produce a %s run for %s within the discovery timeout", cfg.Workflow, cfg.Event, options.SHA))
			report.State = StateTimeout
			return report
		}
		if err := options.sleep(ctx, pollInterval); err != nil {
			return errorReport(&cfg, options, err)
		}
	}

	report.RunID = int64Ptr(selected.ID)
	report.RunURL = stringPtr(selected.HTMLURL)
	if selected.HeadBranch != "" {
		report.Branch = stringPtr(selected.HeadBranch)
	}

	jobsDeadline := options.now().Add(jobsTimeout)
	for {
		current, err := client.getRun(ctx, selected.ID)
		if err != nil {
			return errorReport(&cfg, options, client.sanitize(err))
		}
		jobs, err := client.listJobs(ctx, selected.ID)
		if err != nil {
			return errorReport(&cfg, options, client.sanitize(err))
		}
		report.Jobs = buildJobs(cfg.RequiredJobs, jobs)
		if current.Status == "completed" {
			return finalizeCompleted(ctx, client, cfg, options, report, current, jobs, selectors)
		}
		if !options.now().Before(jobsDeadline) {
			setMessage(&report, fmt.Sprintf("required jobs for workflow %q did not finish within the jobs timeout", cfg.Workflow))
			report.State = StateTimeout
			return report
		}
		if err := options.sleep(ctx, pollInterval); err != nil {
			return errorReport(&cfg, options, err)
		}
	}
}

func waitForPullRequestHead(ctx context.Context, client *gitHubClient, cfg Config, report *Report, options Options, timeout, pollInterval time.Duration) *Report {
	deadline := options.now().Add(timeout)
	for {
		pull, err := client.getPullRequest(ctx, options.PullRequest)
		if err != nil {
			failed := errorReport(&cfg, options, client.sanitize(err))
			return &failed
		}
		if pull.Head.Ref != "" {
			report.Branch = stringPtr(pull.Head.Ref)
		}
		if pull.Head.SHA == options.SHA {
			return nil
		}
		if !options.now().Before(deadline) {
			setMissingJobs(report, cfg.RequiredJobs)
			setMessage(report, fmt.Sprintf("pull request #%d head did not match %s within the wait timeout", options.PullRequest, options.SHA))
			report.State = StateTimeout
			return report
		}
		if err := options.sleep(ctx, pollInterval); err != nil {
			failed := errorReport(&cfg, options, err)
			return &failed
		}
	}
}

func selectRun(runs []apiRun, workflow, sha, event string) *apiRun {
	var selected *apiRun
	for i := range runs {
		run := &runs[i]
		if run.Name != workflow || run.HeadSHA != sha || run.Event != event {
			continue
		}
		if selected == nil || run.CreatedAt.After(selected.CreatedAt) ||
			(run.CreatedAt.Equal(selected.CreatedAt) && run.ID > selected.ID) {
			selected = run
		}
	}
	return selected
}

func buildJobs(required []string, actual []apiJob) []Job {
	byName := make(map[string][]apiJob, len(actual))
	for _, job := range actual {
		byName[job.Name] = append(byName[job.Name], job)
	}
	result := make([]Job, 0, len(required))
	for _, name := range required {
		matches := byName[name]
		if len(matches) == 0 {
			result = append(result, Job{Name: name, Status: "missing", Steps: []Step{}})
			continue
		}
		item := Job{Name: name, URL: stringPtr(matches[0].HTMLURL), JobID: int64Ptr(matches[0].ID), Steps: reportSteps(matches[0].Steps)}
		status := "completed"
		hasNonSuccess := false
		hasNilConclusion := false
		var failureConclusion *string
		for _, match := range matches {
			if match.Status != "completed" {
				status = match.Status
				if item.URL == nil || *item.URL == matches[0].HTMLURL {
					item.URL = stringPtr(match.HTMLURL)
				}
			}
			if match.Conclusion == nil {
				hasNilConclusion = true
				continue
			}
			if *match.Conclusion != "success" && !hasNonSuccess {
				hasNonSuccess = true
				conclusion := *match.Conclusion
				failureConclusion = &conclusion
				item.URL = stringPtr(match.HTMLURL)
			}
		}
		item.Status = status
		switch {
		case hasNonSuccess:
			item.Conclusion = failureConclusion
		case hasNilConclusion:
			item.Conclusion = nil
		default:
			success := "success"
			item.Conclusion = &success
		}
		result = append(result, item)
	}
	return result
}

func reportSteps(steps []apiStep) []Step {
	result := make([]Step, 0, len(steps))
	for _, step := range steps {
		result = append(result, Step{
			Number:     step.Number,
			Name:       step.Name,
			Status:     step.Status,
			Conclusion: step.Conclusion,
		})
	}
	return result
}

func finalizeCompleted(ctx context.Context, client *gitHubClient, cfg Config, options Options, report Report, run apiRun, actualJobs []apiJob, selectors []stepLogSelector) Report {
	conclusion := ""
	if run.Conclusion != nil {
		conclusion = *run.Conclusion
	}
	switch conclusion {
	case "success":
		if message := jobsFailureMessage(cfg.RequiredJobs, report.Jobs); message != "" {
			setMessage(&report, message)
			report.State = StateFailure
		} else {
			report.State = StateSuccess
		}
	case "cancelled":
		setMessage(&report, "workflow run was cancelled")
		report.State = StateCancelled
	case "timed_out":
		setMessage(&report, "workflow run timed out")
		report.State = StateTimeout
	case "":
		setMessage(&report, "workflow run completed without a conclusion")
		report.State = StateFailure
	default:
		if detail := jobsFailureMessage(cfg.RequiredJobs, report.Jobs); detail != "" {
			setMessage(&report, fmt.Sprintf("workflow run concluded %q; %s", conclusion, detail))
		} else {
			setMessage(&report, fmt.Sprintf("workflow run concluded %q", conclusion))
		}
		report.State = StateFailure
	}
	if len(selectors) > 0 {
		if err := validateStepLogSelectors(report.Jobs, selectors); err != nil {
			report.State = StateError
			setMessage(&report, err.Error())
			return report
		}
	}
	if report.State != StateSuccess || len(selectors) > 0 {
		attachLogs(ctx, client, cfg, options, &report, actualJobs, selectors)
	}
	return report
}

func jobsFailureMessage(required []string, jobs []Job) string {
	byName := make(map[string]Job, len(jobs))
	for _, job := range jobs {
		if _, ok := byName[job.Name]; !ok {
			byName[job.Name] = job
		}
	}
	for _, name := range required {
		job, ok := byName[name]
		if !ok {
			return fmt.Sprintf("required job %q is missing", name)
		}
		if job.Status == "missing" {
			return fmt.Sprintf("required job %q is missing", name)
		}
		if job.Status != "completed" {
			return fmt.Sprintf("required job %q is %s, not completed", name, job.Status)
		}
		if job.Conclusion == nil {
			return fmt.Sprintf("required job %q completed without a conclusion", name)
		}
		if *job.Conclusion != "success" {
			return fmt.Sprintf("required job %q concluded %q", name, *job.Conclusion)
		}
	}
	return ""
}

type stepLogSelector struct {
	jobID      int64
	stepNumber int
}

func parseStepLogSelectors(values []string) ([]stepLogSelector, error) {
	selectors := make([]stepLogSelector, 0, len(values))
	seen := make(map[stepLogSelector]struct{}, len(values))
	for _, raw := range values {
		parts := strings.Split(strings.TrimSpace(raw), ":")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid --step-log %q: expected <job-id>:<step-number>", raw)
		}
		jobID, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || jobID <= 0 {
			return nil, fmt.Errorf("invalid --step-log %q: job ID must be a positive integer", raw)
		}
		stepNumber, err := strconv.Atoi(parts[1])
		if err != nil || stepNumber <= 0 {
			return nil, fmt.Errorf("invalid --step-log %q: step number must be a positive integer", raw)
		}
		selector := stepLogSelector{jobID: jobID, stepNumber: stepNumber}
		if _, exists := seen[selector]; exists {
			continue
		}
		seen[selector] = struct{}{}
		selectors = append(selectors, selector)
	}
	return selectors, nil
}

func validateStepLogSelectors(jobs []Job, selectors []stepLogSelector) error {
	for _, selector := range selectors {
		var selected *Job
		for i := range jobs {
			if jobs[i].JobID != nil && *jobs[i].JobID == selector.jobID {
				selected = &jobs[i]
				break
			}
		}
		if selected == nil {
			return fmt.Errorf("--step-log job ID %d is not a required job in the selected run", selector.jobID)
		}
		found := false
		for _, step := range selected.Steps {
			if step.Number == selector.stepNumber {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("--step-log step %d was not found in job %d", selector.stepNumber, selector.jobID)
		}
	}
	return nil
}

func attachLogs(ctx context.Context, client *gitHubClient, cfg Config, options Options, report *Report, actualJobs []apiJob, selectors []stepLogSelector) {
	if strings.TrimSpace(cfg.LogsDir) == "" {
		return
	}
	selected := make(map[stepLogSelector]struct{}, len(selectors))
	for _, selector := range selectors {
		selected[selector] = struct{}{}
	}
	actualByID := make(map[int64]apiJob, len(actualJobs))
	for _, job := range actualJobs {
		actualByID[job.ID] = job
	}
	logsDir := cfg.LogsDir
	if !filepath.IsAbs(logsDir) {
		logsDir = filepath.Clean(logsDir)
	}
	for i := range report.Jobs {
		job := &report.Jobs[i]
		if job.JobID == nil || job.Status == "missing" {
			continue
		}
		actual, ok := actualByID[*job.JobID]
		if !ok {
			continue
		}
		failedJob := job.Conclusion == nil || *job.Conclusion != "success"
		chosen := make([]apiStep, 0, len(actual.Steps))
		for _, step := range actual.Steps {
			selector := stepLogSelector{jobID: actual.ID, stepNumber: step.Number}
			_, explicitlySelected := selected[selector]
			failedStep := step.Conclusion != nil && (*step.Conclusion == "failure" || *step.Conclusion == "timed_out")
			if explicitlySelected || failedJob && failedStep {
				chosen = append(chosen, step)
			}
		}
		if len(chosen) == 0 {
			continue
		}
		var body strings.Builder
		failed := false
		for _, step := range chosen {
			data, err := client.downloadStepLog(ctx, actual.ID, step.Number)
			if err != nil {
				appendMessage(report, fmt.Sprintf("could not download log for job %q step %d: %v", job.Name, step.Number, err))
				failed = true
				continue
			}
			if client.token != "" {
				data = []byte(strings.ReplaceAll(string(data), client.token, "[REDACTED]"))
			}
			fmt.Fprintf(&body, "Step %d: %s\n", step.Number, step.Name)
			body.Write(data)
			if len(data) == 0 || data[len(data)-1] != '\n' {
				body.WriteByte('\n')
			}
		}
		if failed {
			continue
		}
		if err := os.MkdirAll(logsDir, 0o755); err != nil {
			appendMessage(report, fmt.Sprintf("could not create logs directory %q: %v", logsDir, err))
			continue
		}
		path := filepath.Join(logsDir, fmt.Sprintf("%d-%s.log", actual.ID, sanitizeFilePart(job.Name)))
		if err := atomicfile.WriteFile(path, []byte(body.String()), 0o644); err != nil {
			appendMessage(report, fmt.Sprintf("could not save logs for job %q: %v", job.Name, err))
			continue
		}
		job.LogURL = stringPtr(filepath.ToSlash(path))
	}
}

func setMissingJobs(report *Report, required []string) {
	if len(required) == 0 {
		return
	}
	report.Jobs = missingJobs(required)
}

func errorReport(cfg *Config, options Options, err error) Report {
	provider := ProviderGitHubActions
	repository := options.Repository
	workflow := options.Workflow
	event := options.Event
	required := options.Jobs
	if cfg != nil {
		provider = cfg.Provider
		repository = cfg.Repository
		workflow = cfg.Workflow
		event = cfg.Event
		required = cfg.RequiredJobs
	}
	if event == "" {
		event = defaultEvent
	}
	report := Report{
		SchemaVersion: ReportSchemaVersion,
		Provider:      provider,
		State:         StateError,
		Repository:    repository,
		SHA:           options.SHA,
		Workflow:      workflow,
		Event:         event,
		Jobs:          []Job{},
	}
	if options.PullRequest > 0 {
		number := options.PullRequest
		report.PullRequest = &number
	}
	if len(required) > 0 {
		report.Jobs = missingJobs(required)
	}
	if err != nil {
		setMessage(&report, err.Error())
	}
	return report
}
