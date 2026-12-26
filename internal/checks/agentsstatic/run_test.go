package agentsstatic

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const defaultTestConfig = `.groundwork/agents-static.json`

func writeProjectFile(t *testing.T, root, relativePath, content string) string {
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

func configJSON(root, canonical string, start, end string, targets, references []string) string {
	type markers struct {
		Start string `json:"start"`
		End   string `json:"end"`
	}
	type config struct {
		SchemaVersion   string    `json:"schema_version"`
		Root            string    `json:"root"`
		CanonicalSource string    `json:"canonical_source"`
		Markers         markers   `json:"markers"`
		Targets         []string  `json:"targets"`
		References      *[]string `json:"references,omitempty"`
	}
	value := config{
		SchemaVersion:   ConfigSchemaVersion,
		Root:            root,
		CanonicalSource: canonical,
		Markers:         markers{Start: start, End: end},
		Targets:         targets,
	}
	if references != nil {
		value.References = &references
	}
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

func writeStandardProject(t *testing.T, canonical, target string) string {
	t.Helper()
	dir := t.TempDir()
	writeProjectFile(t, dir, defaultTestConfig, configJSON("..", "rules.md", "<!-- start -->", "<!-- end -->", []string{"AGENTS.md"}, []string{"rules.md"}))
	writeProjectFile(t, dir, "rules.md", canonical)
	writeProjectFile(t, dir, "AGENTS.md", target)
	return dir
}

func runDefault(t *testing.T, dir string) Result {
	t.Helper()
	result, err := Run(Options{
		ConfigPath: defaultTestConfig,
		WorkingDir: dir,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	return result
}

func TestRunFixtures(t *testing.T) {
	cleanDir, err := filepath.Abs(filepath.Join("testdata", "clean"))
	if err != nil {
		t.Fatalf("resolve clean fixture: %v", err)
	}
	clean := runDefault(t, cleanDir)
	if clean.Status != StatusClean {
		t.Fatalf("clean status=%q, want clean; findings=%+v errors=%+v", clean.Status, clean.Findings, clean.Errors)
	}
	if len(clean.Findings) != 0 || len(clean.Errors) != 0 {
		t.Errorf("clean findings=%+v errors=%+v, want empty", clean.Findings, clean.Errors)
	}
	if !clean.Summary.ScanComplete || clean.Summary.TargetsChecked != 1 || clean.Summary.BlocksChecked != 1 || clean.Summary.ReferencesChecked != 1 {
		t.Errorf("clean summary=%+v", clean.Summary)
	}
	if ExitCode(clean) != 0 {
		t.Errorf("clean exit=%d, want 0", ExitCode(clean))
	}

	driftDir, err := filepath.Abs(filepath.Join("testdata", "drift"))
	if err != nil {
		t.Fatalf("resolve drift fixture: %v", err)
	}
	drift := runDefault(t, driftDir)
	if drift.Status != StatusFindings {
		t.Fatalf("drift status=%q, want findings; findings=%+v errors=%+v", drift.Status, drift.Findings, drift.Errors)
	}
	if len(drift.Findings) != 1 {
		t.Fatalf("drift findings=%+v, want one", drift.Findings)
	}
	finding := drift.Findings[0]
	if finding.Kind != FindingBlockDrift || finding.Path != "AGENTS.md" || finding.Line == nil || *finding.Line != 3 {
		t.Errorf("drift finding=%+v, want block_drift AGENTS.md line 3", finding)
	}
	if drift.Summary.BlocksChecked != 1 || ExitCode(drift) != 1 {
		t.Errorf("drift summary=%+v exit=%d", drift.Summary, ExitCode(drift))
	}
}

func TestRunComparisonNormalization(t *testing.T) {
	tests := []struct {
		name      string
		canonical string
		target    string
		wantDrift bool
	}{
		{
			name:      "LF matches",
			canonical: "# Rules\n\n1. One\n2. Two\n",
			target:    "# Agent\n<!-- start -->\n# Rules\n\n1. One\n2. Two\n<!-- end -->\n",
		},
		{
			name:      "CRLF matches LF",
			canonical: "# Rules\r\n\r\n1. One\r\n2. Two\r\n",
			target:    "# Agent\r\n<!-- start -->\r\n# Rules\r\n\r\n1. One\r\n2. Two\r\n<!-- end -->\r\n",
		},
		{
			name:      "lone CR matches",
			canonical: "# Rules\r\r1. One\r",
			target:    "<!-- start -->\r# Rules\r\r1. One\r<!-- end -->\r",
		},
		{
			name:      "edge blank lines ignored",
			canonical: "\n\n# Rules\n\n1. One\n\n\n",
			target:    "<!-- start -->\n\n# Rules\n\n1. One\n\n<!-- end -->",
		},
		{
			name:      "empty content matches empty canonical",
			canonical: "\n\n",
			target:    "intro\n<!-- start -->\n<!-- end -->\noutro",
		},
		{
			name:      "internal blank line is significant",
			canonical: "a\nb",
			target:    "<!-- start -->\na\n\nb\n<!-- end -->",
			wantDrift: true,
		},
		{
			name:      "leading space in line is significant",
			canonical: "a\nb",
			target:    "<!-- start -->\na\n b\n<!-- end -->",
			wantDrift: true,
		},
		{
			name:      "trailing tab in line is significant",
			canonical: "a\nb",
			target:    "<!-- start -->\na\nb\t\n<!-- end -->",
			wantDrift: true,
		},
		{
			name:      "case is significant",
			canonical: "Rule",
			target:    "<!-- start -->\nrule\n<!-- end -->",
			wantDrift: true,
		},
		{
			name:      "whitespace-only trailing line is significant",
			canonical: "a\nb",
			target:    "<!-- start -->\na\nb\n \n<!-- end -->",
			wantDrift: true,
		},
		{
			name:      "whitespace-only canonical edge line is significant",
			canonical: "a\nb\n ",
			target:    "<!-- start -->\na\nb\n<!-- end -->",
			wantDrift: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := writeStandardProject(t, test.canonical, test.target)
			result := runDefault(t, dir)
			if test.wantDrift {
				if result.Status != StatusFindings || len(result.Findings) != 1 {
					t.Fatalf("result=%+v, want one finding", result)
				}
				finding := result.Findings[0]
				if finding.Kind != FindingBlockDrift || finding.Line == nil || *finding.Line != 1 {
					t.Errorf("finding=%+v, want block_drift line 1", finding)
				}
				if result.Summary.BlocksChecked != 1 || ExitCode(result) != 1 {
					t.Errorf("summary=%+v exit=%d", result.Summary, ExitCode(result))
				}
				return
			}
			if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
				t.Fatalf("result=%+v, want clean", result)
			}
			if result.Summary.BlocksChecked != 1 || ExitCode(result) != 0 {
				t.Errorf("summary=%+v exit=%d", result.Summary, ExitCode(result))
			}
		})
	}
}

func TestRunStructuralFindings(t *testing.T) {
	const canonical = "a\nb\n"
	tests := []struct {
		name         string
		target       string
		wantKind     FindingKind
		wantLine     *int
		wantBlocks   int
		noDriftCheck bool
	}{
		{
			name:       "missing block",
			target:     "intro\nno markers here\n",
			wantKind:   FindingMissingBlock,
			wantLine:   nil,
			wantBlocks: 0,
		},
		{
			name: "duplicate block reports second start",
			target: "intro\n" +
				"<!-- start -->\na\n<!-- end -->\n" +
				"gap\n" +
				"<!-- start -->\na\n<!-- end -->\n",
			wantKind:   FindingDuplicateBlock,
			wantLine:   intPtr(6),
			wantBlocks: 0,
		},
		{
			name:       "end outside block",
			target:     "<!-- end -->\na\n",
			wantKind:   FindingMalformedBlock,
			wantLine:   intPtr(1),
			wantBlocks: 0,
		},
		{
			name: "nested start",
			target: "<!-- start -->\n" +
				"a\n" +
				"<!-- start -->\n" +
				"b\n<!-- end -->\n",
			wantKind:   FindingMalformedBlock,
			wantLine:   intPtr(3),
			wantBlocks: 0,
		},
		{
			name:       "unclosed start reports start line",
			target:     "intro\n<!-- start -->\na\n",
			wantKind:   FindingMalformedBlock,
			wantLine:   intPtr(2),
			wantBlocks: 0,
		},
		{
			name: "structural error wins over duplicate",
			target: "intro\n" +
				"<!-- start -->\na\n<!-- end -->\n" +
				"gap\n" +
				"<!-- start -->\na\n<!-- end -->\n" +
				"<!-- end -->\n",
			wantKind:   FindingMalformedBlock,
			wantLine:   intPtr(9),
			wantBlocks: 0,
		},
		{
			name: "spaces and tabs around markers are ignored",
			target: "intro\n" +
				" \t<!-- start -->\t \n" +
				"a\nb\n" +
				"  <!-- end -->  \n",
			wantKind:   "",
			wantLine:   nil,
			wantBlocks: 1,
		},
		{
			name: "markers inside fences are still structural",
			target: "```\n" +
				"<!-- start -->\n" +
				"```\n" +
				"<!-- end -->\n",
			wantKind:   "",
			wantLine:   nil,
			wantBlocks: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			canonicalContent := canonical
			if test.name == "markers inside fences are still structural" {
				canonicalContent = "```\n"
			}
			dir := writeStandardProject(t, canonicalContent, test.target)
			result := runDefault(t, dir)
			if test.wantKind == "" {
				if result.Status != StatusClean || len(result.Findings) != 0 {
					t.Fatalf("result=%+v, want clean", result)
				}
				if result.Summary.BlocksChecked != test.wantBlocks {
					t.Errorf("blocks_checked=%d, want %d", result.Summary.BlocksChecked, test.wantBlocks)
				}
				return
			}
			if result.Status != StatusFindings || len(result.Findings) != 1 {
				t.Fatalf("result=%+v, want one finding", result)
			}
			finding := result.Findings[0]
			if finding.Kind != test.wantKind {
				t.Errorf("kind=%q, want %q", finding.Kind, test.wantKind)
			}
			if finding.Path != "AGENTS.md" {
				t.Errorf("path=%q, want AGENTS.md", finding.Path)
			}
			if !equalIntPtr(finding.Line, test.wantLine) {
				t.Errorf("line=%v, want %v", ptrString(finding.Line), ptrString(test.wantLine))
			}
			if result.Summary.BlocksChecked != test.wantBlocks || ExitCode(result) != 1 {
				t.Errorf("summary=%+v exit=%d", result.Summary, ExitCode(result))
			}
		})
	}
}

func equalIntPtr(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func ptrString(value *int) string {
	if value == nil {
		return "null"
	}
	return strconv.Itoa(*value)
}

func TestRunReferences(t *testing.T) {
	dir := t.TempDir()
	writeProjectFile(t, dir, defaultTestConfig, configJSON("..", "rules.md", "<!-- start -->", "<!-- end -->", []string{"AGENTS.md"}, []string{"scripts/generate.sh", "missing.sh", "scripts"}))
	writeProjectFile(t, dir, "rules.md", "a\n")
	writeProjectFile(t, dir, "AGENTS.md", "<!-- start -->\na\n<!-- end -->\n")
	writeProjectFile(t, dir, "scripts/generate.sh", "#!/bin/sh\nexit 1\n")
	if err := os.MkdirAll(filepath.Join(dir, "scripts", "dir"), 0o755); err != nil {
		t.Fatalf("create directory: %v", err)
	}
	// A directory itself is declared as a reference path below through a
	// separate fixture; "scripts" is a directory and must not count as a file.

	result := runDefault(t, dir)
	if result.Status != StatusFindings || len(result.Errors) != 0 {
		t.Fatalf("result=%+v, want findings without errors", result)
	}
	if result.Summary.ReferencesChecked != 3 || result.Summary.TargetsChecked != 1 || result.Summary.BlocksChecked != 1 {
		t.Errorf("summary=%+v", result.Summary)
	}
	if len(result.Findings) != 2 {
		t.Fatalf("findings=%+v, want two missing_reference", result.Findings)
	}
	for i, wantPath := range []string{"missing.sh", "scripts"} {
		finding := result.Findings[i]
		if finding.Kind != FindingMissingReference || finding.Path != wantPath || finding.Line != nil {
			t.Errorf("findings[%d]=%+v, want missing_reference path %s line null", i, finding, wantPath)
		}
	}
	if ExitCode(result) != 1 {
		t.Errorf("exit=%d, want 1", ExitCode(result))
	}

	// A missing reference is a finding and continues checking other targets
	// and references.
	dir2 := t.TempDir()
	writeProjectFile(t, dir2, defaultTestConfig, configJSON("..", "rules.md", "<!-- start -->", "<!-- end -->", []string{"bad.md", "bad.md2"}, []string{"missing.sh"}))
	writeProjectFile(t, dir2, "rules.md", "a\n")
	writeProjectFile(t, dir2, "bad.md", "no marker\n")
	writeProjectFile(t, dir2, "bad.md2", "<!-- start -->\na\n<!-- end -->\n")
	result2 := runDefault(t, dir2)
	if result2.Status != StatusFindings || len(result2.Findings) != 2 {
		t.Fatalf("result=%+v, want two findings", result2)
	}
	if result2.Findings[0].Kind != FindingMissingBlock || result2.Findings[1].Kind != FindingMissingReference {
		t.Errorf("findings=%+v, want missing_block then missing_reference", result2.Findings)
	}
}

func TestRunPreflightErrors(t *testing.T) {
	t.Run("config unreadable missing", func(t *testing.T) {
		dir := t.TempDir()
		result, err := Run(Options{ConfigPath: defaultTestConfig, WorkingDir: dir})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertPreflightError(t, result, ErrorConfigUnreadable, nil)
	})

	t.Run("config unreadable directory", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, ".groundwork", "agents-static.json"), 0o755); err != nil {
			t.Fatalf("create config directory: %v", err)
		}
		result, err := Run(Options{ConfigPath: defaultTestConfig, WorkingDir: dir})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertPreflightError(t, result, ErrorConfigUnreadable, nil)
	})

	t.Run("invalid configuration stops before root", func(t *testing.T) {
		dir := t.TempDir()
		writeProjectFile(t, dir, defaultTestConfig, `{"schema_version":"wrong","root":"missing","canonical_source":"missing.md","markers":{"start":"S","end":"E"},"targets":["AGENTS.md"]}`)
		result := runDefault(t, dir)
		assertPreflightError(t, result, ErrorInvalidConfiguration, nil)
	})

	t.Run("root missing stops before inputs", func(t *testing.T) {
		dir := t.TempDir()
		writeProjectFile(t, dir, ".groundwork/sub/config.json", configJSON("missing-root", "rules.md", "S", "E", []string{"AGENTS.md"}, nil))
		result, err := Run(Options{ConfigPath: ".groundwork/sub/config.json", WorkingDir: dir})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertPreflightError(t, result, ErrorRootInvalid, nil)
	})

	t.Run("root is a file", func(t *testing.T) {
		dir := t.TempDir()
		writeProjectFile(t, dir, "rootfile", "not a directory\n")
		writeProjectFile(t, dir, defaultTestConfig, configJSON("../rootfile", "rules.md", "S", "E", []string{"AGENTS.md"}, nil))
		result := runDefault(t, dir)
		assertPreflightError(t, result, ErrorRootInvalid, nil)
	})

	t.Run("all unreadable inputs are listed", func(t *testing.T) {
		dir := t.TempDir()
		writeProjectFile(t, dir, defaultTestConfig, configJSON("..", "rules.md", "S", "E", []string{"z-missing.md", "a-dir.md", "good.md"}, []string{"missing.sh"}))
		writeProjectFile(t, dir, "good.md", "no markers\n")
		if err := os.MkdirAll(filepath.Join(dir, "a-dir.md"), 0o755); err != nil {
			t.Fatalf("create directory target: %v", err)
		}
		result := runDefault(t, dir)
		if result.Status != StatusError || result.Summary.ScanComplete || len(result.Findings) != 0 {
			t.Fatalf("result=%+v, want preflight error result", result)
		}
		if result.Summary.TargetsChecked != 0 || result.Summary.BlocksChecked != 0 || result.Summary.ReferencesChecked != 0 {
			t.Errorf("counters must be zero: %+v", result.Summary)
		}
		wantPaths := []string{"a-dir.md", "rules.md", "z-missing.md"}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want paths %v", result.Errors, wantPaths)
		}
		for i, want := range wantPaths {
			errItem := result.Errors[i]
			if errItem.Kind != ErrorInputUnreadable || errItem.Path == nil || *errItem.Path != want {
				t.Errorf("errors[%d]=%+v, want input_unreadable path %s", i, errItem, want)
			}
		}
		if ExitCode(result) != 2 {
			t.Errorf("exit=%d, want 2", ExitCode(result))
		}
	})

	t.Run("missing reference is not preflight error", func(t *testing.T) {
		dir := writeStandardProject(t, "a\n", "<!-- start -->\na\n<!-- end -->\n")
		writeProjectFile(t, dir, defaultTestConfig, configJSON("..", "rules.md", "<!-- start -->", "<!-- end -->", []string{"AGENTS.md"}, []string{"missing.sh"}))
		result := runDefault(t, dir)
		if result.Status != StatusFindings || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want findings without errors", result)
		}
		if len(result.Findings) != 1 || result.Findings[0].Kind != FindingMissingReference {
			t.Errorf("findings=%+v, want missing_reference", result.Findings)
		}
		if ExitCode(result) != 1 {
			t.Errorf("exit=%d, want 1", ExitCode(result))
		}
	})
}

func assertPreflightError(t *testing.T, result Result, kind ErrorKind, path *string) {
	t.Helper()
	if result.Status != StatusError || result.Summary.ScanComplete {
		t.Fatalf("result=%+v, want error with scan_complete false", result)
	}
	if len(result.Findings) != 0 {
		t.Errorf("findings=%+v, want empty", result.Findings)
	}
	if len(result.Errors) == 0 {
		t.Fatal("want at least one error")
	}
	first := result.Errors[0]
	if first.Kind != kind {
		t.Errorf("error kind=%q, want %q (errors=%+v)", first.Kind, kind, result.Errors)
	}
	if path == nil {
		if first.Path != nil {
			t.Errorf("error path=%q, want null", *first.Path)
		}
	} else if first.Path == nil || *first.Path != *path {
		t.Errorf("error path=%v, want %q", first.Path, *path)
	}
	if result.Summary.TargetsChecked != 0 || result.Summary.BlocksChecked != 0 ||
		result.Summary.ReferencesChecked != 0 || result.Summary.FindingCount != 0 || result.Summary.ErrorCount == 0 {
		t.Errorf("summary=%+v, want zero counters with error_count matching errors", result.Summary)
	}
	if result.Summary.ErrorCount != len(result.Errors) {
		t.Errorf("error_count=%d, len(errors)=%d", result.Summary.ErrorCount, len(result.Errors))
	}
	if ExitCode(result) != 2 {
		t.Errorf("exit=%d, want 2", ExitCode(result))
	}
}

func TestRunRootSelection(t *testing.T) {
	t.Run("relative root resolves from config directory", func(t *testing.T) {
		base := t.TempDir()
		writeProjectFile(t, base, "configs/agents.json", configJSON("../project", "rules.md", "S", "E", []string{"AGENTS.md"}, nil))
		writeProjectFile(t, base, "project/rules.md", "a\n")
		writeProjectFile(t, base, "project/AGENTS.md", "S\na\nE\n")
		result, err := Run(Options{ConfigPath: "configs/agents.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean {
			t.Fatalf("result=%+v, want clean", result)
		}
	})

	t.Run("root flag wins and overridden configured root is not checked", func(t *testing.T) {
		base := t.TempDir()
		writeProjectFile(t, base, "configs/agents.json", configJSON("does-not-exist", "rules.md", "S", "E", []string{"AGENTS.md"}, nil))
		writeProjectFile(t, base, "project/rules.md", "a\n")
		writeProjectFile(t, base, "project/AGENTS.md", "S\na\nE\n")
		result, err := Run(Options{
			ConfigPath: "configs/agents.json",
			RootPath:   "project",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean {
			t.Fatalf("result=%+v, want clean", result)
		}

		absoluteRoot, err := filepath.Abs(filepath.Join(base, "project"))
		if err != nil {
			t.Fatalf("resolve absolute root: %v", err)
		}
		result, err = Run(Options{
			ConfigPath: "configs/agents.json",
			RootPath:   absoluteRoot,
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error with absolute root: %v", err)
		}
		if result.Status != StatusClean {
			t.Fatalf("absolute root result=%+v, want clean", result)
		}
	})

	t.Run("invalid configured root syntax is rejected even with root flag", func(t *testing.T) {
		base := t.TempDir()
		writeProjectFile(t, base, "configs/agents.json", configJSON("/absolute", "rules.md", "S", "E", []string{"AGENTS.md"}, nil))
		result, err := Run(Options{ConfigPath: "configs/agents.json", RootPath: base, WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertPreflightError(t, result, ErrorInvalidConfiguration, nil)
	})

	t.Run("no upward config discovery", func(t *testing.T) {
		base := t.TempDir()
		writeProjectFile(t, base, ".groundwork/agents-static.json", configJSON("..", "rules.md", "S", "E", []string{"AGENTS.md"}, nil))
		child := filepath.Join(base, "child")
		if err := os.MkdirAll(child, 0o755); err != nil {
			t.Fatalf("create child dir: %v", err)
		}
		result, err := Run(Options{ConfigPath: ".groundwork/agents-static.json", WorkingDir: child})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertPreflightError(t, result, ErrorConfigUnreadable, nil)
	})
}

func TestRunOutputCollision(t *testing.T) {
	base := t.TempDir()
	writeProjectFile(t, base, defaultTestConfig, configJSON("..", "rules.md", "<!-- start -->", "<!-- end -->", []string{"AGENTS.md"}, []string{"rules.md"}))
	writeProjectFile(t, base, "rules.md", "a\n")
	writeProjectFile(t, base, "AGENTS.md", "<!-- start -->\na\n<!-- end -->\n")

	for _, output := range []string{
		".groundwork/agents-static.json",
		"./rules.md",
		"AGENTS.md",
		"rules.md",
	} {
		t.Run(output, func(t *testing.T) {
			beforeConfig, _ := os.ReadFile(filepath.Join(base, ".groundwork", "agents-static.json"))
			beforeRules, _ := os.ReadFile(filepath.Join(base, "rules.md"))
			beforeAgents, _ := os.ReadFile(filepath.Join(base, "AGENTS.md"))
			_, err := Run(Options{
				ConfigPath: defaultTestConfig,
				WorkingDir: base,
				OutputPath: output,
			})
			if !errors.Is(err, ErrOutputOverwritesInput) {
				t.Fatalf("err=%v, want ErrOutputOverwritesInput", err)
			}
			afterConfig, _ := os.ReadFile(filepath.Join(base, ".groundwork", "agents-static.json"))
			afterRules, _ := os.ReadFile(filepath.Join(base, "rules.md"))
			afterAgents, _ := os.ReadFile(filepath.Join(base, "AGENTS.md"))
			if !bytes.Equal(beforeConfig, afterConfig) || !bytes.Equal(beforeRules, afterRules) || !bytes.Equal(beforeAgents, afterAgents) {
				t.Fatal("input file changed after output collision")
			}
		})
	}
}

func TestRunReadOnlyAndDeterministic(t *testing.T) {
	dir := writeStandardProject(t, "a\n\nb\n", "intro\n<!-- start -->\na\n\nb\n<!-- end -->\noutro\n")
	writeProjectFile(t, dir, "scripts/tool.sh", "touch should-not-run\n")
	writeProjectFile(t, dir, defaultTestConfig, configJSON("..", "rules.md", "<!-- start -->", "<!-- end -->", []string{"AGENTS.md"}, []string{"rules.md", "scripts/tool.sh"}))

	before := snapshotProject(t, dir)
	first := runDefault(t, dir)
	after := snapshotProject(t, dir)
	if strings.Join(before.files, "\n") != strings.Join(after.files, "\n") {
		t.Errorf("file set changed:\nbefore=%v\nafter=%v", before.files, after.files)
	}
	for name, content := range before.contents {
		if after.contents[name] != content {
			t.Errorf("file %s changed during read-only run", name)
		}
	}
	if first.Status != StatusClean || len(first.Findings) != 0 || len(first.Errors) != 0 {
		t.Fatalf("result=%+v, want clean", first)
	}
	if _, err := os.Stat(filepath.Join(dir, "should-not-run")); err == nil {
		t.Error("reference script was executed")
	}
	if _, err := os.Stat(filepath.Join(dir, "harness", "manifest.json")); err == nil {
		t.Error("unexpected harness manifest created")
	}

	encodedFirst, err := EncodeJSON(first, false)
	if err != nil {
		t.Fatalf("encode first: %v", err)
	}
	for i := 0; i < 3; i++ {
		again := runDefault(t, dir)
		encodedAgain, err := EncodeJSON(again, false)
		if err != nil {
			t.Fatalf("encode repeat: %v", err)
		}
		if !bytes.Equal(encodedFirst, encodedAgain) {
			t.Errorf("run %d JSON differs:\n%s\n%s", i, encodedFirst, encodedAgain)
		}
	}
}

type projectSnapshot struct {
	files    []string
	contents map[string]string
}

func snapshotProject(t *testing.T, root string) projectSnapshot {
	t.Helper()
	snapshot := projectSnapshot{contents: map[string]string{}}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		snapshot.files = append(snapshot.files, rel)
		snapshot.contents[rel] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot project: %v", err)
	}
	sort.Strings(snapshot.files)
	return snapshot
}

func TestRunMultipleTargetsSortingAndCounts(t *testing.T) {
	dir := t.TempDir()
	writeProjectFile(t, dir, defaultTestConfig, configJSON("..", "rules.md", "<!-- start -->", "<!-- end -->", []string{"z-drift.md", "a-missing.md", "m-dup.md"}, []string{"z-ref", "a-ref"}))
	writeProjectFile(t, dir, "rules.md", "a\n")
	writeProjectFile(t, dir, "z-drift.md", "<!-- start -->\nb\n<!-- end -->\n")
	writeProjectFile(t, dir, "a-missing.md", "no block\n")
	writeProjectFile(t, dir, "m-dup.md", "<!-- start -->\na\n<!-- end -->\n<!-- start -->\na\n<!-- end -->\n")

	result := runDefault(t, dir)
	if result.Status != StatusFindings {
		t.Fatalf("status=%q, want findings; errors=%+v", result.Status, result.Errors)
	}
	if len(result.Findings) != 5 {
		t.Fatalf("findings=%+v, want five", result.Findings)
	}
	gotOrder := make([]string, 0, len(result.Findings))
	for _, finding := range result.Findings {
		gotOrder = append(gotOrder, finding.Path+":"+string(finding.Kind))
	}
	wantOrder := []string{
		"a-missing.md:missing_block",
		"a-ref:missing_reference",
		"m-dup.md:duplicate_block",
		"z-drift.md:block_drift",
		"z-ref:missing_reference",
	}
	if strings.Join(gotOrder, ",") != strings.Join(wantOrder, ",") {
		t.Errorf("finding order=%v, want %v", gotOrder, wantOrder)
	}
	// Duplicate reports the second start (line 4); drift reports start (line 1).
	if finding := result.Findings[2]; finding.Line == nil || *finding.Line != 4 {
		t.Errorf("duplicate finding=%+v, want line 4", finding)
	}
	if finding := result.Findings[3]; finding.Line == nil || *finding.Line != 1 {
		t.Errorf("drift finding=%+v, want line 1", finding)
	}
	summary := result.Summary
	if !summary.ScanComplete || summary.TargetsChecked != 3 || summary.BlocksChecked != 1 ||
		summary.ReferencesChecked != 2 || summary.FindingCount != 5 || summary.ErrorCount != 0 {
		t.Errorf("summary=%+v", summary)
	}
	if ExitCode(result) != 1 {
		t.Errorf("exit=%d, want 1", ExitCode(result))
	}
}

func TestResultJSONShapeAndDeterminism(t *testing.T) {
	dir := writeStandardProject(t, "a\n", "<!-- start -->\na\n<!-- end -->\n")
	clean := runDefault(t, dir)
	encoded, err := EncodeJSON(clean, false)
	if err != nil {
		t.Fatalf("encode clean: %v", err)
	}
	if !bytes.HasSuffix(encoded, []byte("\n")) || bytes.Count(encoded, []byte("\n")) != 1 {
		t.Errorf("compact JSON must be one line with trailing newline: %q", encoded)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &top); err != nil {
		t.Fatalf("decode clean JSON: %v", err)
	}
	assertExactKeys(t, top, []string{"schema_version", "status", "findings", "errors", "summary"})
	if string(top["schema_version"]) != `"groundwork-agents-static-result-v1"` {
		t.Errorf("schema_version=%s", top["schema_version"])
	}
	if string(top["status"]) != `"clean"` {
		t.Errorf("status=%s, want clean", top["status"])
	}
	if string(top["findings"]) != "[]" || string(top["errors"]) != "[]" {
		t.Errorf("findings=%s errors=%s, want empty arrays", top["findings"], top["errors"])
	}
	var summary map[string]json.RawMessage
	if err := json.Unmarshal(top["summary"], &summary); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	assertExactKeys(t, summary, []string{"scan_complete", "targets_checked", "blocks_checked", "references_checked", "finding_count", "error_count"})
	if string(summary["scan_complete"]) != "true" || string(summary["targets_checked"]) != "1" ||
		string(summary["blocks_checked"]) != "1" || string(summary["references_checked"]) != "1" ||
		string(summary["finding_count"]) != "0" || string(summary["error_count"]) != "0" {
		t.Errorf("summary JSON=%s", top["summary"])
	}

	pretty, err := EncodeJSON(clean, true)
	if err != nil {
		t.Fatalf("encode pretty: %v", err)
	}
	if !bytes.Contains(pretty, []byte("\n  \"schema_version\"")) || !bytes.HasSuffix(pretty, []byte("\n")) {
		t.Errorf("pretty JSON not indented with two spaces: %q", pretty)
	}
	var fromCompact, fromPretty any
	if err := json.Unmarshal(encoded, &fromCompact); err != nil {
		t.Fatalf("decode compact: %v", err)
	}
	if err := json.Unmarshal(pretty, &fromPretty); err != nil {
		t.Fatalf("decode pretty: %v", err)
	}
	compactCanonical, _ := json.Marshal(fromCompact)
	prettyCanonical, _ := json.Marshal(fromPretty)
	if !bytes.Equal(compactCanonical, prettyCanonical) {
		t.Errorf("pretty and compact JSON represent different values")
	}

	// Finding and error JSON shapes.
	driftDir := t.TempDir()
	writeProjectFile(t, driftDir, defaultTestConfig, configJSON("..", "rules.md", "S", "E", []string{"AGENTS.md"}, []string{"missing.sh"}))
	writeProjectFile(t, driftDir, "rules.md", "a\n")
	writeProjectFile(t, driftDir, "AGENTS.md", "S\nb\nE\n")
	withFindings := runDefault(t, driftDir)
	encodedFinding, err := EncodeJSON(withFindings, false)
	if err != nil {
		t.Fatalf("encode finding result: %v", err)
	}
	var findingTop map[string]json.RawMessage
	if err := json.Unmarshal(encodedFinding, &findingTop); err != nil {
		t.Fatalf("decode finding result: %v", err)
	}
	var findings []map[string]json.RawMessage
	if err := json.Unmarshal(findingTop["findings"], &findings); err != nil {
		t.Fatalf("decode findings: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("findings=%v, want 2", findings)
	}
	for _, finding := range findings {
		assertExactKeys(t, finding, []string{"kind", "path", "line", "message"})
	}
	if string(findings[0]["kind"]) != `"block_drift"` || string(findings[0]["line"]) != "1" {
		t.Errorf("first finding=%v, want block_drift line 1", findings[0])
	}
	if string(findings[1]["kind"]) != `"missing_reference"` || string(findings[1]["line"]) != "null" {
		t.Errorf("second finding=%v, want missing_reference line null", findings[1])
	}

	// Error JSON shapes.
	emptyDir := t.TempDir()
	missing := runDefault(t, emptyDir)
	encodedError, err := EncodeJSON(missing, false)
	if err != nil {
		t.Fatalf("encode error result: %v", err)
	}
	var errorTop map[string]json.RawMessage
	if err := json.Unmarshal(encodedError, &errorTop); err != nil {
		t.Fatalf("decode error result: %v", err)
	}
	var errorsList []map[string]json.RawMessage
	if err := json.Unmarshal(errorTop["errors"], &errorsList); err != nil {
		t.Fatalf("decode errors: %v", err)
	}
	if len(errorsList) != 1 {
		t.Fatalf("errors=%v, want 1", errorsList)
	}
	assertExactKeys(t, errorsList[0], []string{"kind", "path", "message"})
	if string(errorsList[0]["kind"]) != `"config_unreadable"` || string(errorsList[0]["path"]) != "null" {
		t.Errorf("error item=%v", errorsList[0])
	}
}

func assertExactKeys(t *testing.T, object map[string]json.RawMessage, want []string) {
	t.Helper()
	got := make([]string, 0, len(object))
	for key := range object {
		got = append(got, key)
	}
	sort.Strings(got)
	sortedWant := append([]string(nil), want...)
	sort.Strings(sortedWant)
	if strings.Join(got, ",") != strings.Join(sortedWant, ",") {
		t.Errorf("keys=%v, want exactly %v", got, want)
	}
}

func TestResultDoesNotContainMachinePaths(t *testing.T) {
	dir := writeStandardProject(t, "a\n", "<!-- start -->\nb\n<!-- end -->\n")
	writeProjectFile(t, dir, defaultTestConfig, configJSON("..", "rules.md", "<!-- start -->", "<!-- end -->", []string{"AGENTS.md"}, []string{"missing.sh"}))
	result := runDefault(t, dir)
	encoded, err := EncodeJSON(result, false)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if strings.Contains(string(encoded), filepath.ToSlash(dir)) {
		t.Errorf("result contains absolute working directory: %s", encoded)
	}
	if strings.Contains(string(encoded), strings.ReplaceAll(dir, `\`, `\\`)) {
		t.Errorf("result contains escaped absolute working directory: %s", encoded)
	}
	for _, finding := range result.Findings {
		if filepath.IsAbs(finding.Path) {
			t.Errorf("finding path is absolute: %q", finding.Path)
		}
		if strings.Contains(finding.Message, dir) {
			t.Errorf("finding message contains machine path: %q", finding.Message)
		}
	}
	for _, errItem := range result.Errors {
		if errItem.Path != nil && filepath.IsAbs(*errItem.Path) {
			t.Errorf("error path is absolute: %q", *errItem.Path)
		}
		if strings.Contains(errItem.Message, dir) {
			t.Errorf("error message contains machine path: %q", errItem.Message)
		}
	}
}

func TestRunRejectsSymlinkedInputsAndReferences(t *testing.T) {
	tests := []struct {
		name             string
		canonicalSymlink bool
		targetSymlink    bool
		targetViaDirLink bool
		referenceSymlink bool
	}{
		{name: "canonical source symlink", canonicalSymlink: true},
		{name: "target file symlink", targetSymlink: true},
		{name: "target path component symlink", targetViaDirLink: true},
		{name: "reference symlink", referenceSymlink: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, "project")
			outside := filepath.Join(parent, "outside")
			if err := os.MkdirAll(root, 0o755); err != nil {
				t.Fatalf("create project root: %v", err)
			}
			if err := os.MkdirAll(outside, 0o755); err != nil {
				t.Fatalf("create outside directory: %v", err)
			}

			canonicalPath := "rules.md"
			targetPath := "AGENTS.md"
			references := []string(nil)
			if test.referenceSymlink {
				references = []string{"outside-reference.md"}
			}

			if !test.canonicalSymlink {
				writeProjectFile(t, root, canonicalPath, "rule\n")
			}
			if !test.targetSymlink && !test.targetViaDirLink {
				writeProjectFile(t, root, targetPath, "<!-- start -->\nrule\n<!-- end -->\n")
			}
			if test.canonicalSymlink {
				outsideFile := writeProjectFile(t, outside, "canonical.md", "outside rule\n")
				if err := os.Symlink(outsideFile, filepath.Join(root, canonicalPath)); err != nil {
					t.Skipf("symlinks are unavailable: %v", err)
				}
			}
			if test.targetSymlink {
				outsideFile := writeProjectFile(t, outside, "target.md", "outside target\n")
				if err := os.Symlink(outsideFile, filepath.Join(root, targetPath)); err != nil {
					t.Skipf("symlinks are unavailable: %v", err)
				}
			}
			if test.targetViaDirLink {
				writeProjectFile(t, outside, targetPath, "outside target\n")
				if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
					t.Skipf("symlinks are unavailable: %v", err)
				}
				targetPath = "linked/AGENTS.md"
			}
			if test.referenceSymlink {
				outsideFile := writeProjectFile(t, outside, "reference.md", "outside reference\n")
				if err := os.Symlink(outsideFile, filepath.Join(root, "outside-reference.md")); err != nil {
					t.Skipf("symlinks are unavailable: %v", err)
				}
			}

			writeProjectFile(t, root, defaultTestConfig, configJSON("..", canonicalPath, "<!-- start -->", "<!-- end -->", []string{targetPath}, references))
			result := runDefault(t, root)
			if test.referenceSymlink {
				if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
					t.Fatalf("result=%+v, want a missing_reference finding", result)
				}
				finding := result.Findings[0]
				if finding.Kind != FindingMissingReference || finding.Path != "outside-reference.md" {
					t.Errorf("finding=%+v, want missing_reference for outside-reference.md", finding)
				}
				return
			}
			if result.Status != StatusError || len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInputUnreadable {
				t.Fatalf("result=%+v, want input_unreadable error", result)
			}
			wantPath := canonicalPath
			if !test.canonicalSymlink {
				wantPath = targetPath
			}
			if result.Errors[0].Path == nil || *result.Errors[0].Path != wantPath {
				t.Errorf("error path=%v, want %q", result.Errors[0].Path, wantPath)
			}
		})
	}
}

func TestConfigErrorMessagesAreStableWithoutMachinePaths(t *testing.T) {
	dir := t.TempDir()
	writeProjectFile(t, dir, defaultTestConfig, `{"schema_version":"wrong","root":"..","canonical_source":"rules.md","markers":{"start":"S","end":"E"},"targets":["AGENTS.md"]}`)
	first := runDefault(t, dir)
	second := runDefault(t, dir)
	firstJSON, _ := EncodeJSON(first, false)
	secondJSON, _ := EncodeJSON(second, false)
	if !bytes.Equal(firstJSON, secondJSON) {
		t.Errorf("invalid_configuration JSON is not deterministic:\n%s\n%s", firstJSON, secondJSON)
	}
	if strings.Contains(string(firstJSON), filepath.ToSlash(dir)) {
		t.Errorf("error result contains machine path: %s", firstJSON)
	}
}
