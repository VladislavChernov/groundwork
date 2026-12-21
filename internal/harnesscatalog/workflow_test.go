package harnesscatalog

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWorkflowJobNames(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(validFixtureRoot(), ".github", "workflows", "demo.yml"))
	if err != nil {
		t.Fatal(err)
	}
	names, err := WorkflowJobNames(data)
	if err != nil {
		t.Fatalf("WorkflowJobNames() error = %v", err)
	}
	want := []string{"gofmt", "build", "cross-compile linux/amd64", "cross-compile linux/arm64"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("WorkflowJobNames() = %v, want %v", names, want)
	}
	if _, err := WorkflowJobNames([]byte("name: no jobs\n")); err == nil {
		t.Error("WorkflowJobNames(no jobs) error = nil, want error")
	}
	missingInclude := []byte("jobs:\n  matrix:\n    name: build ${{ matrix.os }}\n    runs-on: ubuntu-latest\n")
	if _, err := WorkflowJobNames(missingInclude); err == nil {
		t.Error("WorkflowJobNames(missing matrix include) error = nil, want error")
	}
}

func TestValidateCIWatchConfigErrors(t *testing.T) {
	cases := []struct {
		name   string
		config string
		want   string
	}{
		{
			name:   "invalid provider",
			config: `{"schema_version":"groundwork-ci-watch-config-v1","provider":"gitlab","repository":"owner/repo","workflow":"demo","required_jobs":["gofmt"]}`,
			want:   "provider not supported",
		},
		{
			name:   "missing required job in config",
			config: `{"schema_version":"groundwork-ci-watch-config-v1","provider":"github-actions","repository":"owner/repo","workflow":"demo","required_jobs":["gofmt","cross-compile linux/amd64","cross-compile linux/arm64"]}`,
			want:   "workflow job \"build\" is missing from required_jobs",
		},
		{
			name:   "unknown required job",
			config: `{"schema_version":"groundwork-ci-watch-config-v1","provider":"github-actions","repository":"owner/repo","workflow":"demo","required_jobs":["gofmt","build","unknown","cross-compile linux/amd64","cross-compile linux/arm64"]}`,
			want:   "required job \"unknown\" is not present",
		},
		{
			name:   "missing workflow file",
			config: `{"schema_version":"groundwork-ci-watch-config-v1","provider":"github-actions","repository":"owner/repo","workflow":"missing","required_jobs":["gofmt"]}`,
			want:   "workflow file",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := cloneValidFixture(t)
			configPath := filepath.Join(root, ".groundwork", "ci-watch.json")
			if err := os.WriteFile(configPath, []byte(tc.config), 0o644); err != nil {
				t.Fatal(err)
			}
			errs := ValidateCIWatchConfig(root, ".groundwork/ci-watch.json")
			if len(errs) == 0 {
				t.Fatal("ValidateCIWatchConfig() errors = none, want error")
			}
			requireErrorContains(t, errs, tc.want)
		})
	}
	t.Run("missing config", func(t *testing.T) {
		root := t.TempDir()
		errs := ValidateCIWatchConfig(root, ".groundwork/ci-watch.json")
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), "ci-watch config") {
			t.Fatalf("ValidateCIWatchConfig(missing) = %v", errs)
		}
	})
}

func TestValidateBootstrapRootDirectory(t *testing.T) {
	root := cloneValidFixture(t)
	content := "Use `harness/`, `harness/manifest.json` and `docs/harness/example.md`.\n"
	if err := os.WriteFile(filepath.Join(root, "BOOTSTRAP.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if errs := ValidateBootstrap(root, "BOOTSTRAP.md"); len(errs) > 0 {
		t.Fatalf("ValidateBootstrap() errors = %v, want none", errs)
	}
	t.Run("empty bootstrap", func(t *testing.T) {
		root := cloneValidFixture(t)
		if err := os.WriteFile(filepath.Join(root, "BOOTSTRAP.md"), []byte(" \n"), 0o644); err != nil {
			t.Fatal(err)
		}
		errs := ValidateBootstrap(root, "BOOTSTRAP.md")
		requireErrorContains(t, errs, "must not be empty")
	})
	t.Run("unsafe harness path", func(t *testing.T) {
		root := cloneValidFixture(t)
		if err := os.WriteFile(filepath.Join(root, "BOOTSTRAP.md"), []byte("Read `harness/../outside`.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		errs := ValidateBootstrap(root, "BOOTSTRAP.md")
		requireErrorContains(t, errs, "unsafe harness path")
	})
}

func TestResolvePath(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "nested")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(nested, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ResolvePath(root, "nested/file.txt"); got != file {
		t.Errorf("ResolvePath() = %q, want %q", got, file)
	}
	if got := ResolvePath(root, "missing.txt"); got != filepath.Join(root, "missing.txt") {
		t.Errorf("ResolvePath(missing) = %q, want root-joined", got)
	}
	if got := ResolvePath(".", "nested"); got != "nested" {
		t.Errorf("ResolvePath(.) = %q, want unchanged", got)
	}
}
