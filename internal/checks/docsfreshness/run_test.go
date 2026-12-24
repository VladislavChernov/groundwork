package docsfreshness

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func assertNoMachinePath(t *testing.T, text string, directories ...string) {
	t.Helper()
	for _, directory := range directories {
		if directory == "" {
			continue
		}
		variants := []string{
			directory,
			filepath.ToSlash(directory),
			strings.ReplaceAll(directory, `\`, `\\`),
		}
		for _, variant := range variants {
			if variant != "" && strings.Contains(text, variant) {
				t.Errorf("text contains machine-specific path %q:\n%s", variant, text)
			}
		}
	}
}

func snapshotTree(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		snapshot[filepath.ToSlash(relative)] = string(data) + "\x00" + info.Mode().String()
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot tree: %v", err)
	}
	return snapshot
}

func writeRunFile(t *testing.T, root, relativePath, content string) string {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", relativePath, err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", relativePath, err)
	}
	return fullPath
}

func writeRunJSON(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("marshal JSON fixture: %v", err)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func cloneRunMap(t *testing.T, value map[string]any) map[string]any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal config map: %v", err)
	}
	var cloned map[string]any
	if err := json.Unmarshal(data, &cloned); err != nil {
		t.Fatalf("unmarshal config map: %v", err)
	}
	return cloned
}

func baseRunConfig() map[string]any {
	return map[string]any{
		"schema_version": ConfigSchemaVersion,
		"root":           "..",
		"sources": []any{
			map[string]any{"id": "release-version", "kind": "trimmed_file", "path": "VERSION"},
		},
		"header_claims": []any{
			map[string]any{"path": "docs/guide.md", "template": "**Версия:** {value}", "source": "release-version"},
		},
		"navigation_tables": []any{},
	}
}

func sourceTrimmed(id, path string) map[string]any {
	return map[string]any{"id": id, "kind": "trimmed_file", "path": path}
}

func sourceFirstHeading(id, path string) map[string]any {
	return map[string]any{"id": id, "kind": "first_heading_date", "path": path}
}

func sourceLineCount(id, path, match string) map[string]any {
	return map[string]any{"id": id, "kind": "matching_line_count", "path": path, "match": match}
}

func headerClaim(path, template, source string) map[string]any {
	return map[string]any{"path": path, "template": template, "source": source}
}

func navigationTable(path, section string, column int) map[string]any {
	return map[string]any{"path": path, "section": section, "column": column}
}

func runFreshnessProject(t *testing.T, base string, config map[string]any) Result {
	t.Helper()
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), config)
	result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	return result
}

func assertFreshnessErrorShape(t *testing.T, result Result) {
	t.Helper()
	if result.SchemaVersion != ResultSchemaVersion || result.Status != StatusError || ExitCode(result) != 2 {
		t.Errorf("result header=(%q, %q, exit %d), want error result/2", result.SchemaVersion, result.Status, ExitCode(result))
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Errorf("findings=%#v, want empty non-nil", result.Findings)
	}
	if result.Errors == nil || len(result.Errors) == 0 {
		t.Fatalf("errors=%#v, want non-empty", result.Errors)
	}
	wantSummary := Summary{ScanComplete: false, ErrorCount: len(result.Errors)}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}
	for _, item := range result.Errors {
		if item.Message == "" {
			t.Errorf("error=%+v has empty message", item)
		}
	}
}

func assertFreshnessFinding(t *testing.T, finding Finding, kind FindingKind, path string, line, column *int, source, target *string) {
	t.Helper()
	if finding.Kind != kind || finding.Path != path || !equalFreshnessIntPtr(finding.Line, line) ||
		!equalFreshnessIntPtr(finding.Column, column) || !equalFreshnessStringPtr(finding.Source, source) ||
		!equalFreshnessStringPtr(finding.Target, target) {
		t.Errorf("finding=%+v, want kind=%q path=%q line=%v column=%v source=%v target=%v",
			finding, kind, path, ptrText(line), ptrText(column), ptrText(source), ptrText(target))
	}
	if finding.Message == "" {
		t.Errorf("finding=%+v has empty message", finding)
	}
}

func equalFreshnessStringPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func equalFreshnessIntPtr(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func ptrText[T any](value *T) string {
	if value == nil {
		return "null"
	}
	data, _ := json.Marshal(*value)
	return string(data)
}

func TestRunFixtures(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: filepath.Join("testdata", "clean")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.SchemaVersion != ResultSchemaVersion || result.Status != StatusClean || ExitCode(result) != 0 {
			t.Fatalf("result header=(%q, %q, exit %d), want clean/0", result.SchemaVersion, result.Status, ExitCode(result))
		}
		if result.Findings == nil || len(result.Findings) != 0 || result.Errors == nil || len(result.Errors) != 0 {
			t.Fatalf("findings=%+v errors=%+v, want empty non-nil", result.Findings, result.Errors)
		}
		wantSummary := Summary{
			ScanComplete:             true,
			SourcesChecked:           3,
			HeaderClaimsChecked:      3,
			NavigationTablesChecked:  1,
			NavigationTargetsChecked: 2,
			FindingCount:             0,
			ErrorCount:               0,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("stale-claim", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: filepath.Join("testdata", "stale-claim")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || ExitCode(result) != 1 {
			t.Fatalf("status=%q exit=%d, want findings/1", result.Status, ExitCode(result))
		}
		if len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one finding", result.Findings, result.Errors)
		}
		assertFreshnessFinding(t, result.Findings[0], FindingStaleHeaderClaim, "PROJECT.md", nil, nil, stringPtr("release-version"), nil)
		wantSummary := Summary{
			ScanComplete:        true,
			SourcesChecked:      1,
			HeaderClaimsChecked: 2,
			FindingCount:        1,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("navigation", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: filepath.Join("testdata", "navigation")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || ExitCode(result) != 1 {
			t.Fatalf("status=%q exit=%d, want findings/1", result.Status, ExitCode(result))
		}
		if len(result.Errors) != 0 || len(result.Findings) != 3 {
			t.Fatalf("findings=%+v errors=%+v, want three findings", result.Findings, result.Errors)
		}
		assertFreshnessFinding(t, result.Findings[0], FindingMissingNavigationTarget, "docs/guide.md", intPtr(8), intPtr(2), nil, stringPtr("docs/missing.md"))
		assertFreshnessFinding(t, result.Findings[1], FindingInvalidNavigationTarget, "docs/guide.md", intPtr(9), intPtr(2), nil, nil)
		assertFreshnessFinding(t, result.Findings[2], FindingInvalidNavigationTarget, "docs/guide.md", intPtr(10), intPtr(2), nil, nil)
		wantSummary := Summary{
			ScanComplete:             true,
			NavigationTablesChecked:  1,
			NavigationTargetsChecked: 6,
			FindingCount:             3,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("sources", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: filepath.Join("testdata", "sources")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean || ExitCode(result) != 0 || len(result.Errors) != 0 || len(result.Findings) != 0 {
			t.Fatalf("result=%+v, want clean with no findings/errors", result)
		}
		wantSummary := Summary{
			ScanComplete:        true,
			SourcesChecked:      3,
			HeaderClaimsChecked: 3,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("missing-input", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: filepath.Join("testdata", "missing-input")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertFreshnessErrorShape(t, result)
		wantPaths := []string{"PROJECT.md", "VERSION", "docs/guide.md"}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want %d input_unreadable", result.Errors, len(wantPaths))
		}
		for index, wantPath := range wantPaths {
			item := result.Errors[index]
			if item.Kind != ErrorInputUnreadable || item.Path == nil || *item.Path != wantPath || item.Source != nil {
				t.Errorf("errors[%d]=%+v, want input_unreadable path %q source null", index, item, wantPath)
			}
		}
	})

	t.Run("source-unavailable", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: filepath.Join("testdata", "source-unavailable")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertFreshnessErrorShape(t, result)
		want := []struct{ path, source string }{{"EMPTY.txt", "empty-trim"}, {"NOTES.md", "no-date"}}
		if len(result.Errors) != len(want) {
			t.Fatalf("errors=%+v, want %d source_value_unavailable", result.Errors, len(want))
		}
		for index, expected := range want {
			item := result.Errors[index]
			if item.Kind != ErrorSourceValueUnavailable || item.Path == nil || *item.Path != expected.path ||
				item.Source == nil || *item.Source != expected.source {
				t.Errorf("errors[%d]=%+v, want source_value_unavailable path %q source %q", index, item, expected.path, expected.source)
			}
		}
	})

	t.Run("bad-table", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: filepath.Join("testdata", "bad-table")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertFreshnessErrorShape(t, result)
		wantPaths := []string{"docs/guide.md", "docs/other.md"}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want %d navigation_table_invalid", result.Errors, len(wantPaths))
		}
		for index, wantPath := range wantPaths {
			item := result.Errors[index]
			if item.Kind != ErrorNavigationTableInvalid || item.Path == nil || *item.Path != wantPath || item.Source != nil {
				t.Errorf("errors[%d]=%+v, want navigation_table_invalid path %q source null", index, item, wantPath)
			}
		}
	})
}

func TestRunConfigUnreadableAndInvalidStopBeforeRoot(t *testing.T) {
	t.Run("missing config", func(t *testing.T) {
		base := t.TempDir()
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertFreshnessErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one config_unreadable", result.Errors)
		}
		item := result.Errors[0]
		if item.Kind != ErrorConfigUnreadable || item.Path != nil || item.Source != nil {
			t.Errorf("error=%+v, want config_unreadable with null path/source", item)
		}
	})

	t.Run("config is directory", func(t *testing.T) {
		base := t.TempDir()
		if err := os.MkdirAll(filepath.Join(base, "config-dir"), 0o755); err != nil {
			t.Fatalf("mkdir config-dir: %v", err)
		}
		result, err := Run(Options{ConfigPath: "config-dir", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertFreshnessErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorConfigUnreadable {
			t.Errorf("errors=%+v, want config_unreadable", result.Errors)
		}
	})

	t.Run("missing config path option", func(t *testing.T) {
		result, err := Run(Options{WorkingDir: t.TempDir()})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertFreshnessErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInvalidConfiguration {
			t.Errorf("errors=%+v, want invalid_configuration", result.Errors)
		}
	})

	t.Run("invalid config beats root and inputs", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, ".groundwork/docs-freshness.json", "{invalid")
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", RootPath: "missing-root", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertFreshnessErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInvalidConfiguration ||
			result.Errors[0].Path != nil || result.Errors[0].Source != nil {
			t.Errorf("errors=%+v, want one invalid_configuration with null path/source", result.Errors)
		}
		if !strings.HasPrefix(result.Errors[0].Message, msgInvalidConfiguration) {
			t.Errorf("message=%q, want prefix %q", result.Errors[0].Message, msgInvalidConfiguration)
		}
	})
}

func TestRunRootSelectionAndPreflight(t *testing.T) {
	t.Run("config root resolves relative to config directory", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "project/VERSION", "1.0.0\n")
		writeRunFile(t, base, "project/docs/guide.md", "**Версия:** 1.0.0\n")
		writeRunFile(t, base, "VERSION", "9.9.9\n")
		config := baseRunConfig()
		config["root"] = "../project"
		writeRunJSON(t, filepath.Join(base, "configs", "docs-freshness.json"), config)
		result, err := Run(Options{ConfigPath: "configs/docs-freshness.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want clean", result)
		}
	})

	t.Run("config root dot resolves from config directory", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, ".groundwork/VERSION", "2.0.0\n")
		writeRunFile(t, base, ".groundwork/docs/guide.md", "**Версия:** 2.0.0\n")
		config := baseRunConfig()
		config["root"] = "."
		writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), config)
		other := t.TempDir()
		result, err := Run(Options{ConfigPath: filepath.Join(base, ".groundwork", "docs-freshness.json"), WorkingDir: other})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean {
			t.Fatalf("result=%+v, want clean resolved from config directory", result)
		}
	})

	t.Run("root flag overrides missing config root", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "actual/VERSION", "3.0.0\n")
		writeRunFile(t, base, "actual/docs/guide.md", "**Версия:** 3.0.0\n")
		config := baseRunConfig()
		config["root"] = "missing-root"
		writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), config)
		for _, rootArg := range []string{"actual", filepath.Join(base, "actual")} {
			result, err := Run(Options{
				ConfigPath: ".groundwork/docs-freshness.json",
				RootPath:   rootArg,
				WorkingDir: base,
			})
			if err != nil {
				t.Fatalf("Run(--root %q) error: %v", rootArg, err)
			}
			if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
				t.Errorf("--root %q result=%+v, want clean", rootArg, result)
			}
		}
	})

	t.Run("root flag still validates overridden config root syntax", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "actual/VERSION", "3.0.0\n")
		writeRunFile(t, base, "actual/docs/guide.md", "**Версия:** 3.0.0\n")
		config := baseRunConfig()
		config["root"] = "/absolute"
		writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), config)
		result, err := Run(Options{
			ConfigPath: ".groundwork/docs-freshness.json",
			RootPath:   "actual",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertFreshnessErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInvalidConfiguration {
			t.Errorf("errors=%+v, want invalid_configuration", result.Errors)
		}
	})

	t.Run("invalid effective root stops before inputs", func(t *testing.T) {
		cases := []struct {
			name    string
			root    string
			rootArg string
		}{
			{name: "missing config root", root: "missing-root"},
			{name: "config root is file", root: "plain.txt"},
			{name: "missing root flag", root: "..", rootArg: "missing-root-flag"},
		}
		for _, test := range cases {
			t.Run(test.name, func(t *testing.T) {
				base := t.TempDir()
				writeRunFile(t, base, "plain.txt", "not a directory\n")
				config := baseRunConfig()
				config["root"] = test.root
				writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), config)
				result, err := Run(Options{
					ConfigPath: ".groundwork/docs-freshness.json",
					RootPath:   test.rootArg,
					WorkingDir: base,
				})
				if err != nil {
					t.Fatalf("Run error: %v", err)
				}
				assertFreshnessErrorShape(t, result)
				if len(result.Errors) != 1 {
					t.Fatalf("errors=%+v, want one root_invalid", result.Errors)
				}
				item := result.Errors[0]
				if item.Kind != ErrorRootInvalid || item.Path != nil || item.Source != nil {
					t.Errorf("error=%+v, want root_invalid with null path/source", item)
				}
			})
		}
	})

	t.Run("root flag pointing at file is root_invalid", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "plain.txt", "not a directory\n")
		writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), baseRunConfig())
		result, err := Run(Options{
			ConfigPath: ".groundwork/docs-freshness.json",
			RootPath:   "plain.txt",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertFreshnessErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorRootInvalid {
			t.Errorf("errors=%+v, want root_invalid", result.Errors)
		}
	})
}

func TestRunPreflightPriority(t *testing.T) {
	t.Run("all unreadable declared inputs are unique and listed", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "VERSION", "0.4.0\n")
		writeRunFile(t, base, "docs/existing.md", "**Версия:** 0.4.0\n")
		if err := os.MkdirAll(filepath.Join(base, "docs", "dir-input.md"), 0o755); err != nil {
			t.Fatalf("mkdir dir-input: %v", err)
		}
		symlinkMade := os.Symlink(
			filepath.Join(base, "docs", "existing.md"),
			filepath.Join(base, "docs", "symlink.md"),
		) == nil

		config := baseRunConfig()
		config["sources"] = []any{
			sourceTrimmed("release-version", "VERSION"),
			sourceTrimmed("missing-version", "MISSING.txt"),
		}
		claims := []any{
			headerClaim("PROJECT.md", "**Версия:** {value}", "release-version"),
			headerClaim("docs/guide.md", "**Версия:** {value}", "release-version"),
			headerClaim("docs/dir-input.md", "**Версия:** {value}", "missing-version"),
		}
		if symlinkMade {
			claims = append(claims, headerClaim("docs/symlink.md", "**Версия:** {value}", "release-version"))
		}
		config["header_claims"] = claims
		config["navigation_tables"] = []any{
			navigationTable("docs/table.md", "Links", 2),
			navigationTable("docs/guide.md", "Links", 2),
		}
		result := runFreshnessProject(t, base, config)
		assertFreshnessErrorShape(t, result)

		wantPaths := []string{"MISSING.txt", "PROJECT.md", "docs/dir-input.md", "docs/guide.md"}
		if symlinkMade {
			wantPaths = append(wantPaths, "docs/symlink.md")
		}
		wantPaths = append(wantPaths, "docs/table.md")
		if !symlinkMade {
			t.Log("symlink creation unsupported; symlink input check skipped")
		}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want %d input_unreadable", result.Errors, len(wantPaths))
		}
		for index, wantPath := range wantPaths {
			item := result.Errors[index]
			if item.Kind != ErrorInputUnreadable || item.Path == nil || *item.Path != wantPath || item.Source != nil {
				t.Errorf("errors[%d]=%+v, want input_unreadable path %q source null", index, item, wantPath)
			}
		}
	})

	t.Run("source errors stop before tables and claims", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "EMPTY.txt", " \t\n")
		writeRunFile(t, base, "NOTES.md", "# no date\n")
		writeRunFile(t, base, "docs/guide.md", "# Guide\n\nNo table section.\n")
		config := baseRunConfig()
		config["sources"] = []any{
			sourceTrimmed("empty-trim", "EMPTY.txt"),
			sourceFirstHeading("no-date", "NOTES.md"),
		}
		config["header_claims"] = []any{
			headerClaim("docs/guide.md", "**Дата:** {value}", "empty-trim"),
			headerClaim("docs/guide.md", "**Дата:** {value}", "no-date"),
		}
		config["navigation_tables"] = []any{
			navigationTable("docs/guide.md", "Missing Section", 1),
		}
		result := runFreshnessProject(t, base, config)
		assertFreshnessErrorShape(t, result)
		if len(result.Errors) != 2 {
			t.Fatalf("errors=%+v, want two source_value_unavailable", result.Errors)
		}
		want := []struct{ path, source string }{{"EMPTY.txt", "empty-trim"}, {"NOTES.md", "no-date"}}
		for index, expected := range want {
			item := result.Errors[index]
			if item.Kind != ErrorSourceValueUnavailable || item.Path == nil || *item.Path != expected.path ||
				item.Source == nil || *item.Source != expected.source {
				t.Errorf("errors[%d]=%+v, want source_value_unavailable path %q source %q", index, item, expected.path, expected.source)
			}
		}
	})

	t.Run("table errors stop before claims", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "VERSION", "0.4.0\n")
		writeRunFile(t, base, "docs/guide.md", "# Guide\n\nNo table.\n")
		writeRunFile(t, base, "docs/table.md", "## Links\n| A | B |\n|--|---|\n| a | b |\n")
		config := baseRunConfig()
		config["header_claims"] = []any{
			headerClaim("docs/guide.md", "**Версия:** {value}", "release-version"),
		}
		config["navigation_tables"] = []any{
			navigationTable("docs/table.md", "Links", 2),
			navigationTable("docs/guide.md", "Links", 2),
		}
		result := runFreshnessProject(t, base, config)
		assertFreshnessErrorShape(t, result)
		wantPaths := []string{"docs/guide.md", "docs/table.md"}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want %d navigation_table_invalid", result.Errors, len(wantPaths))
		}
		for index, wantPath := range wantPaths {
			item := result.Errors[index]
			if item.Kind != ErrorNavigationTableInvalid || item.Path == nil || *item.Path != wantPath || item.Source != nil {
				t.Errorf("errors[%d]=%+v, want navigation_table_invalid path %q source null", index, item, wantPath)
			}
		}
	})
}

func TestRunHeaderClaimsAndNavigation(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "VERSION", "0.4.0\n")
	writeRunFile(t, base, "NOTES/label.txt", " \tβ версия $1 \n")
	writeRunFile(t, base, "PROJECT.md", "# Project\n\n**Версия:** old\n")
	writeRunFile(t, base, "docs/claims.md", "# Claims\r\n  **Версия:** 0.4.0\t\r\n**Метка:** β версия $1\r\n")
	writeRunFile(t, base, "docs/other.md", "# Other\n**Версия:** 0.4.0\n")
	writeRunFile(t, base, "docs/table.md", "# Table\n\n## Links\n\n| Name | Target | Extra |\n|:---|---:|---|\n| Good | `docs/claims.md` | x |\n| Link | [Other](docs/other.md) | x |\n| Dir | docs | x |\n| Norm | `docs/./sub/../other.md` | x |\n| Missing | docs/missing.md | x |\n| Empty |  | x |\n| Invalid | https://example.com | x |\n| Escape | ../outside.md | x |\n")
	writeRunFile(t, base, "docs/empty-table.md", "# Empty\n\n## No Rows\n\n| A | B |\n|---|---|\n\nAfter table.\n")
	if err := os.MkdirAll(filepath.Join(base, "docs", "sub"), 0o755); err != nil {
		t.Fatalf("mkdir docs/sub: %v", err)
	}

	config := baseRunConfig()
	config["sources"] = []any{
		sourceTrimmed("release-version", "VERSION"),
		sourceTrimmed("edition-label", "NOTES/label.txt"),
	}
	config["header_claims"] = []any{
		headerClaim("PROJECT.md", "**Версия:** {value} old", "release-version"),
		headerClaim("docs/claims.md", "**Версия:** {value}", "release-version"),
		headerClaim("docs/claims.md", "**Метка:** {value}", "edition-label"),
		headerClaim("docs/other.md", "**Версия:** {value}", "release-version"),
	}
	config["navigation_tables"] = []any{
		navigationTable("docs/table.md", "Links", 2),
		navigationTable("docs/empty-table.md", "No Rows", 2),
	}
	result := runFreshnessProject(t, base, config)
	if result.Status != StatusFindings || ExitCode(result) != 1 {
		t.Fatalf("status=%q exit=%d findings=%+v errors=%+v, want findings/1", result.Status, ExitCode(result), result.Findings, result.Errors)
	}
	if len(result.Errors) != 0 || len(result.Findings) != 5 {
		t.Fatalf("findings=%+v errors=%+v, want five findings", result.Findings, result.Errors)
	}

	// PROJECT.md claim is deliberately stale: the rendered template with " old"
	// is not present in the file.
	assertFreshnessFinding(t, result.Findings[0], FindingStaleHeaderClaim, "PROJECT.md", nil, nil, stringPtr("release-version"), nil)
	assertFreshnessFinding(t, result.Findings[1], FindingMissingNavigationTarget, "docs/table.md", intPtr(11), intPtr(2), nil, stringPtr("docs/missing.md"))
	assertFreshnessFinding(t, result.Findings[2], FindingInvalidNavigationTarget, "docs/table.md", intPtr(12), intPtr(2), nil, nil)
	assertFreshnessFinding(t, result.Findings[3], FindingInvalidNavigationTarget, "docs/table.md", intPtr(13), intPtr(2), nil, nil)
	assertFreshnessFinding(t, result.Findings[4], FindingInvalidNavigationTarget, "docs/table.md", intPtr(14), intPtr(2), nil, nil)

	wantSummary := Summary{
		ScanComplete:             true,
		SourcesChecked:           2,
		HeaderClaimsChecked:      4,
		NavigationTablesChecked:  2,
		NavigationTargetsChecked: 8,
		FindingCount:             5,
	}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}

	encoded, err := EncodeJSON(result, false)
	if err != nil {
		t.Fatalf("EncodeJSON error: %v", err)
	}
	assertNoMachinePath(t, string(encoded), base)
}

func TestRunNavigationSymlinkTargetIsMissing(t *testing.T) {
	base := t.TempDir()
	guidePath := writeRunFile(t, base, "docs/guide.md", "## Links\n| A | B |\n|---|---|\n| Symlink | docs/link.md |\n")
	if err := os.Symlink(guidePath, filepath.Join(base, "docs", "link.md")); err != nil {
		t.Skipf("symlink creation unsupported: %v", err)
	}
	config := baseRunConfig()
	config["sources"] = []any{}
	config["header_claims"] = []any{}
	config["navigation_tables"] = []any{navigationTable("docs/guide.md", "Links", 2)}
	result := runFreshnessProject(t, base, config)
	if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
		t.Fatalf("result=%+v, want one finding", result)
	}
	assertFreshnessFinding(t, result.Findings[0], FindingMissingNavigationTarget, "docs/guide.md", intPtr(4), intPtr(2), nil, stringPtr("docs/link.md"))
}

func TestRunDeterministicAndNoMachinePaths(t *testing.T) {
	runEncoded := func(t *testing.T, dir string) []byte {
		t.Helper()
		result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: dir})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		encoded, err := EncodeJSON(result, false)
		if err != nil {
			t.Fatalf("EncodeJSON error: %v", err)
		}
		return encoded
	}

	for _, fixture := range []string{"clean", "stale-claim", "navigation", "sources", "missing-input", "source-unavailable", "bad-table"} {
		t.Run(fixture, func(t *testing.T) {
			dir := filepath.Join("testdata", fixture)
			first := runEncoded(t, dir)
			second := runEncoded(t, dir)
			if !bytes.Equal(first, second) {
				t.Errorf("repeated run differs:\nfirst=%s\nsecond=%s", first, second)
			}
		})
	}

	t.Run("temporary base path absent from result", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "docs/guide.md", "# Guide\n")
		config := baseRunConfig()
		config["navigation_tables"] = []any{navigationTable("docs/guide.md", "Links", 2)}
		writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), config)
		encoded := runEncoded(t, base)
		assertNoMachinePath(t, string(encoded), base)
	})
}

func TestRunOutputCollisionReturnsError(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "VERSION", "0.4.0\n")
	writeRunFile(t, base, "docs/guide.md", "# Guide\n\n## Links\n\n| A | B |\n|---|---|\n| Good | `docs/other.md` |\n| Missing | docs/missing.md |\n")
	writeRunFile(t, base, "docs/other.md", "other\n")
	config := baseRunConfig()
	config["sources"] = []any{sourceTrimmed("release-version", "VERSION")}
	config["header_claims"] = []any{headerClaim("docs/guide.md", "**Версия:** {value}", "release-version")}
	config["navigation_tables"] = []any{navigationTable("docs/guide.md", "Links", 2)}
	configPath := filepath.Join(base, ".groundwork", "docs-freshness.json")
	writeRunJSON(t, configPath, config)

	outputs := []struct {
		name   string
		output string
	}{
		{name: "config relative", output: ".groundwork/docs-freshness.json"},
		{name: "config absolute", output: configPath},
		{name: "source", output: "VERSION"},
		{name: "source alias", output: "./VERSION"},
		{name: "source denormalized", output: "docs/../VERSION"},
		{name: "claim and table input", output: "docs/guide.md"},
		{name: "input alias", output: "./docs//guide.md"},
		{name: "input absolute", output: filepath.Join(base, "docs", "guide.md")},
		{name: "normalized target", output: "docs/other.md"},
		{name: "normalized target alias", output: "./docs//other.md"},
		{name: "missing normalized target", output: "docs/missing.md"},
	}
	for _, test := range outputs {
		t.Run(test.name, func(t *testing.T) {
			result, err := Run(Options{
				ConfigPath: ".groundwork/docs-freshness.json",
				WorkingDir: base,
				OutputPath: test.output,
			})
			if !errors.Is(err, ErrOutputOverwritesInput) {
				t.Fatalf("Run(output=%q) error=%v result=%+v, want ErrOutputOverwritesInput", test.output, err, result)
			}
			if result.Status != "" || len(result.Findings) != 0 || len(result.Errors) != 0 {
				t.Errorf("result=%+v on collision, want zero result", result)
			}
		})
	}

	t.Run("hard link alias to declared input", func(t *testing.T) {
		linkBase := t.TempDir()
		version := writeRunFile(t, linkBase, "VERSION", "0.4.0\n")
		writeRunFile(t, linkBase, "docs/guide.md", "**Версия:** 0.4.0\n")
		alias := filepath.Join(linkBase, "alias.txt")
		if err := os.Link(version, alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		writeRunJSON(t, filepath.Join(linkBase, ".groundwork", "docs-freshness.json"), baseRunConfig())
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-freshness.json",
			WorkingDir: linkBase,
			OutputPath: "alias.txt",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for hard link alias", err)
		}
	})

	t.Run("hard link alias to navigation target", func(t *testing.T) {
		linkBase := t.TempDir()
		writeRunFile(t, linkBase, "VERSION", "0.4.0\n")
		writeRunFile(t, linkBase, "docs/guide.md", "## Links\n| A | B |\n|---|---|\n| Other | docs/other.md |\n")
		target := writeRunFile(t, linkBase, "docs/other.md", "other\n")
		alias := filepath.Join(linkBase, "target-alias.md")
		if err := os.Link(target, alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		config := baseRunConfig()
		config["sources"] = []any{}
		config["header_claims"] = []any{}
		config["navigation_tables"] = []any{navigationTable("docs/guide.md", "Links", 2)}
		writeRunJSON(t, filepath.Join(linkBase, ".groundwork", "docs-freshness.json"), config)
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-freshness.json",
			WorkingDir: linkBase,
			OutputPath: "target-alias.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for hard link target alias", err)
		}
	})

	t.Run("symlink alias to declared input", func(t *testing.T) {
		linkBase := t.TempDir()
		writeRunFile(t, linkBase, "VERSION", "0.4.0\n")
		guide := writeRunFile(t, linkBase, "docs/guide.md", "**Версия:** 0.4.0\n")
		alias := filepath.Join(linkBase, "guide-alias.md")
		if err := os.Symlink(guide, alias); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		writeRunJSON(t, filepath.Join(linkBase, ".groundwork", "docs-freshness.json"), baseRunConfig())
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-freshness.json",
			WorkingDir: linkBase,
			OutputPath: "guide-alias.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for symlink alias", err)
		}
	})

	t.Run("config collision wins over missing config", func(t *testing.T) {
		missingBase := t.TempDir()
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-freshness.json",
			WorkingDir: missingBase,
			OutputPath: ".groundwork/docs-freshness.json",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before reading config", err)
		}
	})

	t.Run("config collision wins over invalid config", func(t *testing.T) {
		invalidBase := t.TempDir()
		writeRunFile(t, invalidBase, ".groundwork/docs-freshness.json", "{invalid")
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-freshness.json",
			WorkingDir: invalidBase,
			OutputPath: ".groundwork/docs-freshness.json",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before config validation", err)
		}
	})

	t.Run("declared input collision wins over root_invalid", func(t *testing.T) {
		rootBase := t.TempDir()
		writeRunJSON(t, filepath.Join(rootBase, ".groundwork", "docs-freshness.json"), baseRunConfig())
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-freshness.json",
			RootPath:   "missing-root",
			WorkingDir: rootBase,
			OutputPath: "missing-root/VERSION",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before root validation", err)
		}
	})

	t.Run("non-colliding output is accepted by Run and not written", func(t *testing.T) {
		outputPath := filepath.Join(base, "result.json")
		result, err := Run(Options{
			ConfigPath: ".groundwork/docs-freshness.json",
			WorkingDir: base,
			OutputPath: outputPath,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings {
			t.Fatalf("status=%q, want findings", result.Status)
		}
		if _, err := os.Stat(outputPath); !os.IsNotExist(err) {
			t.Errorf("Run created output file %q (err=%v), writing is the CLI's responsibility", outputPath, err)
		}
	})
}

func TestRunReadOnlySnapshot(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "VERSION", "0.4.0\n")
	writeRunFile(t, base, "CHANGELOG.md", "# History\n\n### 2026-12-24\n")
	writeRunFile(t, base, "PROJECT.md", "**Дата:** 2026-12-24.\n")
	writeRunFile(t, base, "docs/guide.md", "# Guide\n\n**Версия:** 0.4.0\n\n## Links\n\n| A | B |\n|---|---|\n| Missing | docs/missing.md |\n")
	config := baseRunConfig()
	config["sources"] = []any{
		sourceTrimmed("release-version", "VERSION"),
		sourceFirstHeading("latest-change-date", "CHANGELOG.md"),
	}
	config["header_claims"] = []any{
		headerClaim("PROJECT.md", "**Дата:** {value}.", "latest-change-date"),
		headerClaim("docs/guide.md", "**Версия:** {value}", "release-version"),
	}
	config["navigation_tables"] = []any{navigationTable("docs/guide.md", "Links", 2)}
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-freshness.json"), config)

	before := snapshotTree(t, base)
	result, err := Run(Options{ConfigPath: ".groundwork/docs-freshness.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusFindings {
		t.Fatalf("status=%q, want findings", result.Status)
	}
	after := snapshotTree(t, base)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("project tree changed during Run:\nbefore=%v\nafter=%v", before, after)
	}
	if len(after) != len(before) {
		t.Errorf("file count changed: before=%d after=%d", len(before), len(after))
	}
}
