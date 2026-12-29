package docsasbuilt

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeRunFile(t *testing.T, root, relativePath, content string) string {
	t.Helper()
	return writeRunBytes(t, root, relativePath, []byte(content))
}

func writeRunBytes(t *testing.T, root, relativePath string, content []byte) string {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", relativePath, err)
	}
	if err := os.WriteFile(fullPath, content, 0o644); err != nil {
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
		"schema_version":  ConfigSchemaVersion,
		"root":            "..",
		"documents":       []any{"docs/guide.md"},
		"source_suffixes": []any{".go", ".sh"},
	}
}

func writeDocsAsbuiltProject(t *testing.T, base string, config map[string]any, files map[string]string) {
	t.Helper()
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-asbuilt.json"), config)
	for relativePath, content := range files {
		writeRunFile(t, base, relativePath, content)
	}
}

func runDocsAsbuiltProject(t *testing.T, base string, config map[string]any) Result {
	t.Helper()
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-asbuilt.json"), config)
	result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	return result
}

func assertRunErrorShape(t *testing.T, result Result) {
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

func assertRunError(t *testing.T, item Error, kind ErrorKind, path *string) {
	t.Helper()
	if item.Kind != kind || !equalStringPtr(item.Path, path) {
		t.Errorf("error=%+v, want kind=%q path=%s", item, kind, ptrText(path))
	}
	if item.Message == "" {
		t.Errorf("error=%+v has empty message", item)
	}
}

func assertRunFinding(t *testing.T, finding Finding, kind FindingKind, path string, line, column int, target *string, rangeRaw string) {
	t.Helper()
	if finding.Kind != kind || finding.Path != path || !equalIntPtr(finding.Line, intPtr(line)) ||
		!equalIntPtr(finding.Column, intPtr(column)) || !equalStringPtr(finding.Target, target) ||
		finding.Range != rangeRaw {
		t.Errorf("finding=%+v, want kind=%q path=%q line=%d column=%d target=%s range=%q",
			finding, kind, path, line, column, ptrText(target), rangeRaw)
	}
	if finding.Message == "" {
		t.Errorf("finding=%+v has empty message", finding)
	}
}

func equalStringPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func equalIntPtr(a, b *int) bool {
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

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse time %q: %v", value, err)
	}
	return parsed
}

func TestRunFixtures(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: filepath.Join("testdata", "clean")})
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
			ScanComplete:      true,
			DocumentsChecked:  1,
			ReferencesChecked: 4,
			FindingCount:      0,
			ErrorCount:        0,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("findings", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: filepath.Join("testdata", "findings")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.SchemaVersion != ResultSchemaVersion || result.Status != StatusFindings || ExitCode(result) != 1 {
			t.Fatalf("result header=(%q, %q, exit %d), want findings/1", result.SchemaVersion, result.Status, ExitCode(result))
		}
		if result.Errors == nil || len(result.Errors) != 0 {
			t.Fatalf("errors=%+v, want empty non-nil", result.Errors)
		}
		if len(result.Findings) != 12 {
			t.Fatalf("findings=%+v, want 12", result.Findings)
		}
		guide := "docs/guide.md"
		second := "docs/second.md"
		mainTarget := "internal/app/main.go"
		assertRunFinding(t, result.Findings[0], FindingInvalidRange, guide, 4, 5, &mainTarget, "6")
		assertRunFinding(t, result.Findings[1], FindingInvalidRange, guide, 5, 5, &mainTarget, "4-2")
		assertRunFinding(t, result.Findings[2], FindingInvalidRange, guide, 6, 5, &mainTarget, "0")
		emptyTarget := "internal/app/empty.sh"
		assertRunFinding(t, result.Findings[3], FindingInvalidRange, guide, 7, 5, &emptyTarget, "1")
		missingTarget := "internal/app/missing.go"
		assertRunFinding(t, result.Findings[4], FindingMissingTarget, guide, 8, 5, &missingTarget, "1")
		dirTarget := "internal/app/dir.go"
		assertRunFinding(t, result.Findings[5], FindingMissingTarget, guide, 9, 5, &dirTarget, "1")
		otherTarget := "docs/other.go"
		assertRunFinding(t, result.Findings[6], FindingMissingTarget, guide, 10, 5, &otherTarget, "1")
		assertRunFinding(t, result.Findings[7], FindingInvalidReference, guide, 11, 5, nil, "1")
		overflowRange := "999999999999999999999999"
		assertRunFinding(t, result.Findings[8], FindingInvalidRange, guide, 13, 6, &mainTarget, overflowRange)
		assertRunFinding(t, result.Findings[9], FindingMissingTarget, guide, 15, 6, &missingTarget, "2")
		scriptTarget := "scripts/check.sh"
		assertRunFinding(t, result.Findings[10], FindingInvalidRange, second, 4, 4, &scriptTarget, "3")
		assertRunFinding(t, result.Findings[11], FindingInvalidReference, second, 6, 4, nil, "2")

		wantSummary := Summary{
			ScanComplete:      true,
			DocumentsChecked:  2,
			ReferencesChecked: 17,
			FindingCount:      12,
			ErrorCount:        0,
		}
		if result.Summary != wantSummary {
			t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
		}
	})

	t.Run("errors", func(t *testing.T) {
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: filepath.Join("testdata", "errors")})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		wantPaths := []string{"docs/dir", "docs/guide.md", "docs/missing.md"}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want %d input_unreadable", result.Errors, len(wantPaths))
		}
		for index, wantPath := range wantPaths {
			assertRunError(t, result.Errors[index], ErrorInputUnreadable, stringPtr(wantPath))
		}
	})
}

func TestRunDeterministicAndNoMachinePaths(t *testing.T) {
	runEncoded := func(t *testing.T, dir string) []byte {
		t.Helper()
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: dir})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		encoded, err := EncodeJSON(result, false)
		if err != nil {
			t.Fatalf("EncodeJSON error: %v", err)
		}
		return encoded
	}

	for _, fixture := range []string{"clean", "findings", "errors"} {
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
		config := baseRunConfig()
		config["documents"] = []any{"docs/guide.md", "docs/missing.md"}
		writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-asbuilt.json"), config)
		encoded := runEncoded(t, base)
		assertNoMachinePath(t, string(encoded), base)
	})

	t.Run("findings result has no absolute path", func(t *testing.T) {
		base := t.TempDir()
		writeDocsAsbuiltProject(t, base, baseRunConfig(), map[string]string{
			"docs/guide.md": "missing.go:1\n",
		})
		encoded := runEncoded(t, base)
		assertNoMachinePath(t, string(encoded), base)
		if !strings.Contains(string(encoded), `"kind":"missing_asbuilt_target"`) {
			t.Errorf("result missing expected finding:\n%s", encoded)
		}
	})

	t.Run("mtime does not change the result", func(t *testing.T) {
		base := t.TempDir()
		writeDocsAsbuiltProject(t, base, baseRunConfig(), map[string]string{
			"docs/guide.md": "main.go:1\n",
			"main.go":       "package main\n",
		})
		first := runEncoded(t, base)
		target := filepath.Join(base, "main.go")
		if err := os.Chtimes(target, mustTime(t, "2001-01-01T00:00:00Z"), mustTime(t, "2001-01-01T00:00:00Z")); err != nil {
			t.Fatalf("chtimes: %v", err)
		}
		second := runEncoded(t, base)
		if !bytes.Equal(first, second) {
			t.Errorf("result changed after mtime change:\nfirst=%s\nsecond=%s", first, second)
		}
	})
}

func TestRunReadOnlySnapshot(t *testing.T) {
	base := t.TempDir()
	writeDocsAsbuiltProject(t, base, baseRunConfig(), map[string]string{
		"docs/guide.md": "main.go:1\nmissing.go:2\n../escape.go:3\n",
		"main.go":       "package main\n",
	})

	before := snapshotTree(t, base)
	result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusFindings {
		t.Fatalf("status=%q, want findings", result.Status)
	}
	after := snapshotTree(t, base)
	if len(after) != len(before) {
		t.Errorf("file count changed: before=%d after=%d", len(before), len(after))
	}
	for path, value := range before {
		if after[path] != value {
			t.Errorf("file %s changed during Run", path)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("Run created file %s", path)
		}
	}

	t.Run("non-colliding output is not written by Run", func(t *testing.T) {
		outputPath := filepath.Join(base, "result.json")
		if _, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			WorkingDir: base,
			OutputPath: outputPath,
		}); err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if _, err := os.Stat(outputPath); !os.IsNotExist(err) {
			t.Errorf("Run created output file %q (err=%v), writing is the caller's responsibility", outputPath, err)
		}
	})
}

func TestRunByteLineAndCRLFSemantics(t *testing.T) {
	base := t.TempDir()
	config := baseRunConfig()
	config["documents"] = []any{"docs/guide.md"}
	config["source_suffixes"] = []any{".go"}
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-asbuilt.json"), config)
	writeRunBytes(t, base, "target.go", []byte{0xff, '\r', '\n', 'x', '\n'})
	writeRunBytes(t, base, "cr.go", []byte("a\rb\r"))
	writeRunBytes(t, base, "docs/guide.md", []byte("привет target.go:2\r\n\xff target.go:3\r\ntarget.go:1\ncr.go:2\n"))

	result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusFindings || len(result.Errors) != 0 {
		t.Fatalf("result=%+v, want findings without errors", result)
	}
	if len(result.Findings) != 2 {
		t.Fatalf("findings=%+v, want 2", result.Findings)
	}
	target := "target.go"
	assertRunFinding(t, result.Findings[0], FindingInvalidRange, "docs/guide.md", 2, 3, &target, "3")
	crTarget := "cr.go"
	assertRunFinding(t, result.Findings[1], FindingInvalidRange, "docs/guide.md", 4, 1, &crTarget, "2")
	wantSummary := Summary{
		ScanComplete:      true,
		DocumentsChecked:  1,
		ReferencesChecked: 4,
		FindingCount:      2,
		ErrorCount:        0,
	}
	if result.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", result.Summary, wantSummary)
	}
}

func TestCountLines(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want int
	}{
		{"empty", nil, 0},
		{"only newline", []byte("\n"), 1},
		{"one line with newline", []byte("a\n"), 1},
		{"one line without newline", []byte("a"), 1},
		{"two lines with trailing newline", []byte("a\nb\n"), 2},
		{"two lines without trailing newline", []byte("a\nb"), 2},
		{"blank line between", []byte("a\n\nb\n"), 3},
		{"CR is not a separator", []byte("a\rb\r"), 1},
		{"CRLF counts as newline", []byte("a\r\nb\r\n"), 2},
		{"only CR", []byte("\r"), 1},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := countLines(test.data); got != test.want {
				t.Errorf("countLines(%q)=%d, want %d", test.data, got, test.want)
			}
		})
	}
}

func TestRangeValid(t *testing.T) {
	cases := []struct {
		start, end string
		lineCount  int
		want       bool
	}{
		{"1", "1", 1, true},
		{"1", "1", 0, false},
		{"0", "0", 5, false},
		{"1", "2", 2, true},
		{"2", "1", 5, false},
		{"1", "2", 1, false},
		{"01", "002", 2, true},
		{"000", "001", 2, false},
		{"3", "3", 2, false},
		{"1", "18446744073709551615", 5, false},
		{"18446744073709551616", "18446744073709551616", 5, false},
		{"1", "18446744073709551616", 5, false},
		{"", "1", 5, false},
		{"1", "", 5, false},
		{"-1", "1", 5, false},
		{"1", "2", 2, true},
	}
	for _, test := range cases {
		if got := rangeValid(test.start, test.end, test.lineCount); got != test.want {
			t.Errorf("rangeValid(%q, %q, %d)=%v, want %v", test.start, test.end, test.lineCount, got, test.want)
		}
	}
}
