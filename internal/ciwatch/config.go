// Package ciwatch implements the deterministic GitHub Actions watcher used by
// the portable harness. It has no dependency on the harness catalog or on
// bootstrap instructions.
package ciwatch

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	// ConfigSchemaVersion is the only supported project config schema.
	ConfigSchemaVersion = "groundwork-ci-watch-config-v1"
	// ReportSchemaVersion is the stable watcher report schema.
	ReportSchemaVersion = "groundwork-ci-watch-report-v1"
	// ProviderGitHubActions is the only supported CI provider.
	ProviderGitHubActions = "github-actions"

	defaultConfigPath          = ".groundwork/ci-watch.json"
	defaultProvider            = ProviderGitHubActions
	defaultEvent               = "pull_request"
	defaultPollSeconds         = 20
	defaultDiscoveryTimeoutMin = 60
	defaultJobsTimeoutMin      = 60
	defaultReportDir           = ".git/ci-watch"
)

// Config is a project watcher configuration. Fields are intentionally data,
// not behavior: workflow and required jobs are never compiled into the binary.
type Config struct {
	SchemaVersion       string   `json:"schema_version"`
	Provider            string   `json:"provider"`
	Repository          string   `json:"repository"`
	Workflow            string   `json:"workflow"`
	RequiredJobs        []string `json:"required_jobs"`
	Event               string   `json:"event"`
	PollSeconds         int      `json:"poll_seconds"`
	DiscoveryTimeoutMin int      `json:"discovery_timeout_minutes"`
	JobsTimeoutMin      int      `json:"jobs_timeout_minutes"`
	WaitForHeadSeconds  int      `json:"wait_for_head_seconds"`
	ReportDir           string   `json:"report_dir"`
	LogsDir             string   `json:"logs_dir"`
}

// LoadConfig reads and validates a project config.
func LoadConfig(path string) (Config, error) {
	cfg, err := readConfig(path)
	if err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("config %q: %w", path, err)
	}
	return cfg, nil
}

func readConfig(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		path = defaultConfigPath
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg Config
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config %q: %w", path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return Config{}, fmt.Errorf("decode config %q: unexpected trailing JSON", path)
		}
		return Config{}, fmt.Errorf("decode config %q: %w", path, err)
	}
	return cfg, nil
}

// DefaultConfigPath returns the project config path used when --config is not
// passed.
func DefaultConfigPath() string { return defaultConfigPath }

// Validate applies defaults and rejects an invalid project config.
func (c *Config) Validate() error {
	if c.SchemaVersion != ConfigSchemaVersion {
		return fmt.Errorf("schema_version must be %q", ConfigSchemaVersion)
	}
	if c.Provider == "" {
		c.Provider = defaultProvider
	}
	if c.Provider != ProviderGitHubActions {
		return fmt.Errorf("provider not supported: %q", c.Provider)
	}
	if err := validateRepository(c.Repository); err != nil {
		return err
	}
	if strings.TrimSpace(c.Workflow) == "" {
		return errors.New("workflow is required")
	}
	if len(c.RequiredJobs) == 0 {
		return errors.New("required_jobs must not be empty")
	}
	seen := make(map[string]struct{}, len(c.RequiredJobs))
	for i, job := range c.RequiredJobs {
		job = strings.TrimSpace(job)
		if job == "" {
			return fmt.Errorf("required_jobs[%d] must not be empty", i)
		}
		if _, ok := seen[job]; ok {
			return fmt.Errorf("required_jobs contains duplicate %q", job)
		}
		seen[job] = struct{}{}
		c.RequiredJobs[i] = job
	}
	if c.Event == "" {
		c.Event = defaultEvent
	}
	if strings.TrimSpace(c.Event) == "" {
		return errors.New("event must not be empty")
	}
	if c.PollSeconds == 0 {
		c.PollSeconds = defaultPollSeconds
	}
	if c.PollSeconds < 0 {
		return errors.New("poll_seconds must be positive")
	}
	if c.DiscoveryTimeoutMin == 0 {
		c.DiscoveryTimeoutMin = defaultDiscoveryTimeoutMin
	}
	if c.DiscoveryTimeoutMin < 0 {
		return errors.New("discovery_timeout_minutes must be positive")
	}
	if c.JobsTimeoutMin == 0 {
		c.JobsTimeoutMin = defaultJobsTimeoutMin
	}
	if c.JobsTimeoutMin < 0 {
		return errors.New("jobs_timeout_minutes must be positive")
	}
	if c.WaitForHeadSeconds < 0 {
		return errors.New("wait_for_head_seconds must not be negative")
	}
	if c.ReportDir == "" {
		c.ReportDir = defaultReportDir
	}
	if strings.TrimSpace(c.ReportDir) == "" {
		return errors.New("report_dir must not be empty")
	}
	return nil
}

func validateRepository(repository string) error {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return fmt.Errorf("repository must be owner/name, got %q", repository)
	}
	return nil
}

func resolvePath(base, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(base, path)
}
