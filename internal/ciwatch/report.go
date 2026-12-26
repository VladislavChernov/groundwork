package ciwatch

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/atomicfile"
)

// Terminal report states.
const (
	StateSuccess   = "success"
	StateFailure   = "failure"
	StateCancelled = "cancelled"
	StateTimeout   = "timeout"
	StateError     = "error"
)

// Job is one required job entry in the report. Jobs are ordered exactly like
// required_jobs in the project config.
type Job struct {
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	Conclusion *string `json:"conclusion"`
	URL        *string `json:"url"`
	LogURL     *string `json:"log_url"`
	JobID      *int64  `json:"job_id"`
	Steps      []Step  `json:"steps"`
}

// Step is the metadata GitHub exposes for one workflow job step.
type Step struct {
	Number     int     `json:"number"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	Conclusion *string `json:"conclusion"`
}

// Report is the stable machine-readable watcher result.
type Report struct {
	SchemaVersion string  `json:"schema_version"`
	Provider      string  `json:"provider"`
	State         string  `json:"state"`
	Repository    string  `json:"repository"`
	PullRequest   *int    `json:"pull_request"`
	Branch        *string `json:"branch"`
	SHA           string  `json:"sha"`
	Workflow      string  `json:"workflow"`
	Event         string  `json:"event"`
	RunID         *int64  `json:"run_id"`
	RunURL        *string `json:"run_url"`
	Jobs          []Job   `json:"jobs"`
	Message       *string `json:"message"`
}

// ExitCode maps the terminal report state to the CLI exit contract.
func (r Report) ExitCode() int {
	switch r.State {
	case StateSuccess:
		return 0
	case StateFailure, StateCancelled, StateTimeout:
		return 1
	default:
		return 2
	}
}

// EncodeReport returns canonical JSON followed by a newline.
func EncodeReport(report Report, pretty bool) ([]byte, error) {
	report.Jobs = append([]Job{}, report.Jobs...)
	if report.Jobs == nil {
		report.Jobs = []Job{}
	}
	for i := range report.Jobs {
		report.Jobs[i].Steps = append([]Step{}, report.Jobs[i].Steps...)
		if report.Jobs[i].Steps == nil {
			report.Jobs[i].Steps = []Step{}
		}
	}
	var (
		data []byte
		err  error
	)
	if pretty {
		data, err = json.MarshalIndent(report, "", "  ")
	} else {
		data, err = json.Marshal(report)
	}
	if err != nil {
		return nil, fmt.Errorf("encode report: %w", err)
	}
	return append(data, '\n'), nil
}

// WriteReport writes one report atomically, creating parent directories when
// needed.
func WriteReport(path string, report Report, pretty bool) error {
	data, err := EncodeReport(report, pretty)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create report directory %q: %w", dir, err)
		}
	}
	if err := atomicfile.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write report %q: %w", path, err)
	}
	return nil
}

// WriteReportDir writes a report under dir using a deterministic per-PR/SHA
// name, creating dir when needed.
func WriteReportDir(dir string, report Report) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create report dir %q: %w", dir, err)
	}
	name := reportFileName(report)
	path := filepath.Join(dir, name)
	if err := WriteReport(path, report, false); err != nil {
		return "", err
	}
	return path, nil
}

func reportFileName(report Report) string {
	sha := sanitizeFilePart(report.SHA)
	if report.PullRequest != nil {
		return fmt.Sprintf("pr-%d-%s.json", *report.PullRequest, sha)
	}
	return fmt.Sprintf("sha-%s.json", sha)
}

func sanitizeFilePart(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "unknown"
	}
	var builder strings.Builder
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
		case char >= 'A' && char <= 'Z':
			builder.WriteRune(char)
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
		case char == '.', char == '-', char == '_':
			builder.WriteRune(char)
		default:
			builder.WriteByte('-')
		}
	}
	result := strings.Trim(builder.String(), "-.")
	if result == "" {
		return "unknown"
	}
	return result
}

func newReport(cfg Config, options Options) Report {
	report := Report{
		SchemaVersion: ReportSchemaVersion,
		Provider:      cfg.Provider,
		Repository:    cfg.Repository,
		SHA:           options.SHA,
		Workflow:      cfg.Workflow,
		Event:         cfg.Event,
		Jobs:          []Job{},
	}
	if options.PullRequest > 0 {
		number := options.PullRequest
		report.PullRequest = &number
	}
	return report
}

func setMessage(report *Report, message string) {
	if strings.TrimSpace(message) == "" {
		report.Message = nil
		return
	}
	value := message
	report.Message = &value
}

func appendMessage(report *Report, message string) {
	if strings.TrimSpace(message) == "" {
		return
	}
	if report.Message == nil || strings.TrimSpace(*report.Message) == "" {
		setMessage(report, message)
		return
	}
	setMessage(report, *report.Message+"; "+message)
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func int64Ptr(value int64) *int64 { return &value }

func missingJobs(required []string) []Job {
	jobs := make([]Job, 0, len(required))
	for _, name := range required {
		jobs = append(jobs, Job{Name: name, Status: "missing", Steps: []Step{}})
	}
	return jobs
}

func writeReportTo(writer io.Writer, report Report, pretty bool) error {
	data, err := EncodeReport(report, pretty)
	if err != nil {
		return err
	}
	if _, err := writer.Write(data); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}
