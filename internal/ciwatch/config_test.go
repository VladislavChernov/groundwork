package ciwatch

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigAppliesDefaults(t *testing.T) {
	path := writeConfigFile(t, `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "repository": "acme/demo",
  "workflow": "custom-ci",
  "required_jobs": ["lint", "test"]
}`)
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Provider != ProviderGitHubActions {
		t.Errorf("provider=%q, want %q", cfg.Provider, ProviderGitHubActions)
	}
	if cfg.Event != defaultEvent {
		t.Errorf("event=%q, want %q", cfg.Event, defaultEvent)
	}
	if cfg.PollSeconds != defaultPollSeconds {
		t.Errorf("poll_seconds=%d, want %d", cfg.PollSeconds, defaultPollSeconds)
	}
	if cfg.DiscoveryTimeoutMin != defaultDiscoveryTimeoutMin {
		t.Errorf("discovery_timeout_minutes=%d, want %d", cfg.DiscoveryTimeoutMin, defaultDiscoveryTimeoutMin)
	}
	if cfg.JobsTimeoutMin != defaultJobsTimeoutMin {
		t.Errorf("jobs_timeout_minutes=%d, want %d", cfg.JobsTimeoutMin, defaultJobsTimeoutMin)
	}
	if cfg.WaitForHeadSeconds != 0 {
		t.Errorf("wait_for_head_seconds=%d, want 0", cfg.WaitForHeadSeconds)
	}
	if cfg.ReportDir != defaultReportDir {
		t.Errorf("report_dir=%q, want %q", cfg.ReportDir, defaultReportDir)
	}
	if cfg.LogsDir != "" {
		t.Errorf("logs_dir=%q, want empty", cfg.LogsDir)
	}
}

func TestLoadConfigDefaultPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := writeFixtureFile(t, filepath.Join(dir, ".groundwork", "ci-watch.json"), `{
  "schema_version": "groundwork-ci-watch-config-v1",
  "repository": "acme/demo",
  "workflow": "custom-ci",
  "required_jobs": ["lint"]
}`); err != nil {
		t.Fatalf("write default config: %v", err)
	}
	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatalf("LoadConfig default: %v", err)
	}
	if cfg.Workflow != "custom-ci" {
		t.Errorf("workflow=%q, want custom-ci", cfg.Workflow)
	}
	if DefaultConfigPath() != ".groundwork/ci-watch.json" {
		t.Errorf("DefaultConfigPath()=%q", DefaultConfigPath())
	}
}

func TestLoadConfigRejectsInvalid(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "unsupported provider",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","provider":"gitlab","repository":"acme/demo","workflow":"ci","required_jobs":["lint"]}`,
			want:    "provider not supported",
		},
		{
			name:    "wrong schema",
			content: `{"schema_version":"v0","repository":"acme/demo","workflow":"ci","required_jobs":["lint"]}`,
			want:    "schema_version",
		},
		{
			name:    "missing workflow",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","required_jobs":["lint"]}`,
			want:    "workflow is required",
		},
		{
			name:    "missing required jobs",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci"}`,
			want:    "required_jobs must not be empty",
		},
		{
			name:    "empty required jobs",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci","required_jobs":[]}`,
			want:    "required_jobs must not be empty",
		},
		{
			name:    "blank job",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci","required_jobs":["lint","  "]}`,
			want:    "required_jobs[1] must not be empty",
		},
		{
			name:    "duplicate job",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci","required_jobs":["lint","test","lint"]}`,
			want:    "duplicate",
		},
		{
			name:    "non-string job",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci","required_jobs":["lint",3]}`,
			want:    "decode config",
		},
		{
			name:    "invalid repository",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"demo","workflow":"ci","required_jobs":["lint"]}`,
			want:    "repository must be owner/name",
		},
		{
			name:    "empty repository",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","workflow":"ci","required_jobs":["lint"]}`,
			want:    "repository must be owner/name",
		},
		{
			name:    "negative poll",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci","required_jobs":["lint"],"poll_seconds":-1}`,
			want:    "poll_seconds must be positive",
		},
		{
			name:    "negative discovery timeout",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci","required_jobs":["lint"],"discovery_timeout_minutes":-1}`,
			want:    "discovery_timeout_minutes must be positive",
		},
		{
			name:    "negative jobs timeout",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci","required_jobs":["lint"],"jobs_timeout_minutes":-1}`,
			want:    "jobs_timeout_minutes must be positive",
		},
		{
			name:    "negative wait for head",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci","required_jobs":["lint"],"wait_for_head_seconds":-1}`,
			want:    "wait_for_head_seconds must not be negative",
		},
		{
			name:    "trailing json",
			content: `{"schema_version":"groundwork-ci-watch-config-v1","repository":"acme/demo","workflow":"ci","required_jobs":["lint"]} {}`,
			want:    "unexpected trailing JSON",
		},
		{
			name:    "truncated json",
			content: `{"schema_version":`,
			want:    "decode config",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfigFile(t, tc.content)
			_, err := LoadConfig(path)
			if err == nil {
				t.Fatal("LoadConfig succeeded, want error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := LoadConfig(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil || !strings.Contains(err.Error(), "read config") {
		t.Fatalf("err=%v, want read config error", err)
	}
}
