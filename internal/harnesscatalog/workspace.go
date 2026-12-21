package harnesscatalog

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/ciwatch"
)

var (
	bootstrapHarnessPathRE = regexp.MustCompile(`(?:^|[^A-Za-z0-9._/-])(harness/[A-Za-z0-9._/-]*)`)
	machinePathRE          = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])[A-Za-z]:\\`)
)

// ResolvePath resolves value against root when value is relative. An absolute
// value or an existing path relative to the current directory wins; otherwise
// the path is joined with root.
func ResolvePath(root, value string) string {
	if value == "" || filepath.IsAbs(value) {
		return value
	}
	if root == "" || root == "." {
		return value
	}
	candidate := filepath.Join(root, value)
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	if _, err := os.Stat(value); err == nil {
		return value
	}
	return candidate
}

// ValidateBootstrap checks that the bootstrap instruction exists, contains no
// Windows absolute machine paths and only references existing harness/ catalog
// paths under root.
func ValidateBootstrap(root, bootstrapPath string) []error {
	if root == "" {
		root = "."
	}
	if bootstrapPath == "" {
		bootstrapPath = "BOOTSTRAP.md"
	}
	resolved := ResolvePath(root, bootstrapPath)
	data, err := os.ReadFile(resolved)
	if err != nil {
		return []error{fmt.Errorf("bootstrap %q: %v", bootstrapPath, err)}
	}
	text := string(data)
	if strings.TrimSpace(text) == "" {
		return []error{fmt.Errorf("bootstrap %q must not be empty", bootstrapPath)}
	}
	var errs []error
	if machinePathRE.MatchString(text) {
		errs = append(errs, fmt.Errorf("bootstrap %q contains an absolute Windows machine path", bootstrapPath))
	}
	matches := bootstrapHarnessPathRE.FindAllStringSubmatch(text, -1)
	seen := make(map[string]struct{}, len(matches))
	var paths []string
	for _, match := range matches {
		p := strings.TrimRight(match[1], ".,;:)")
		if p == "" {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if err := validateSafeRelativePath(strings.TrimSuffix(p, "/")); err != nil {
			errs = append(errs, fmt.Errorf("bootstrap %q references unsafe harness path %q: %v", bootstrapPath, p, err))
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(strings.TrimSuffix(p, "/")))
		if _, err := os.Lstat(full); err != nil {
			errs = append(errs, fmt.Errorf("bootstrap %q references missing harness path %q: %v", bootstrapPath, p, err))
		}
	}
	return errs
}

// ValidateCIWatchConfig validates a project watcher config and, when the
// repository has a .github/workflows directory, checks that required_jobs
// mirror the display names of all jobs in the configured workflow file.
func ValidateCIWatchConfig(root, configPath string) []error {
	if root == "" {
		root = "."
	}
	if configPath == "" {
		return []error{fmt.Errorf("ci-watch config path is required")}
	}
	resolved := ResolvePath(root, configPath)
	cfg, err := ciwatch.LoadConfig(resolved)
	if err != nil {
		return []error{fmt.Errorf("ci-watch config: %v", err)}
	}
	var errs []error
	workflowsDir := filepath.Join(root, ".github", "workflows")
	info, statErr := os.Stat(workflowsDir)
	if statErr != nil || !info.IsDir() {
		return errs
	}
	if strings.ContainsAny(cfg.Workflow, `/\`) || strings.Contains(cfg.Workflow, "..") {
		return append(errs, fmt.Errorf("ci-watch config: unsafe workflow name %q", cfg.Workflow))
	}
	var workflowFile string
	for _, ext := range []string{".yml", ".yaml"} {
		candidate := filepath.Join(workflowsDir, cfg.Workflow+ext)
		if candidateInfo, candidateErr := os.Stat(candidate); candidateErr == nil && candidateInfo.Mode().IsRegular() {
			workflowFile = candidate
			break
		}
	}
	if workflowFile == "" {
		return append(errs, fmt.Errorf("ci-watch config: workflow file for %q was not found under .github/workflows", cfg.Workflow))
	}
	data, readErr := os.ReadFile(workflowFile)
	if readErr != nil {
		return append(errs, fmt.Errorf("read workflow %q: %v", workflowFile, readErr))
	}
	names, parseErr := WorkflowJobNames(data)
	if parseErr != nil {
		return append(errs, fmt.Errorf("parse workflow %q: %v", workflowFile, parseErr))
	}
	actual := make(map[string]struct{}, len(names))
	for _, name := range names {
		actual[name] = struct{}{}
	}
	required := make(map[string]struct{}, len(cfg.RequiredJobs))
	for _, job := range cfg.RequiredJobs {
		required[job] = struct{}{}
		if _, ok := actual[job]; !ok {
			errs = append(errs, fmt.Errorf("ci-watch config: required job %q is not present in workflow %q", job, cfg.Workflow))
		}
	}
	for _, name := range names {
		if _, ok := required[name]; !ok {
			errs = append(errs, fmt.Errorf("ci-watch config: workflow job %q is missing from required_jobs", name))
		}
	}
	return errs
}
