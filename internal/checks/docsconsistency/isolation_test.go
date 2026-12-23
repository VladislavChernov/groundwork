package docsconsistency

import (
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

func TestRunUnreadableDirectoryDuringWalk(t *testing.T) {
	skipOnWindows(t)

	base := t.TempDir()
	writeRunFile(t, base, "docs/good.md", "clean\n")
	writeRunFile(t, base, "docs/closed/hidden.md", "legacy-name\n")
	closed := filepath.Join(base, "docs", "closed")
	if err := os.Chmod(closed, 0); err != nil {
		t.Skipf("chmod unsupported: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(closed, 0o755)
	})
	if _, err := os.ReadDir(closed); err == nil {
		t.Skip("process can read chmod-0 directory; skipping unreadable-directory check")
	}

	result := runDefaultProject(t, base, defaultRunConfig())
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 1 {
		t.Fatalf("errors=%+v, want one input_unreadable directory error", result.Errors)
	}
	item := result.Errors[0]
	if item.Kind != ErrorInputUnreadable || item.Path == nil || *item.Path != "docs/closed" {
		t.Errorf("error=%+v, want input_unreadable path docs/closed", item)
	}
	if item.Selector != nil || item.TermID != nil || item.Message == "" {
		t.Errorf("error=%+v, want null selector/term_id and non-empty message", item)
	}
	if len(result.Findings) != 0 {
		t.Errorf("findings=%+v, want no scan when directory is unreadable", result.Findings)
	}
}

func TestRunSymlinksAreNotCandidates(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "clean\n")
	writeRunFile(t, base, "secret/target.md", "legacy-name\n")

	if err := os.Symlink(filepath.Join(base, "secret", "target.md"), filepath.Join(base, "docs", "link.md")); err != nil {
		t.Skipf("symlink creation unsupported: %v", err)
	}
	if err := os.Symlink(filepath.Join(base, "secret"), filepath.Join(base, "docs", "linkdir")); err != nil {
		t.Skipf("directory symlink creation unsupported: %v", err)
	}

	result := runDefaultProject(t, base, defaultRunConfig())
	if result.Status != StatusClean || len(result.Errors) != 0 {
		t.Fatalf("result=%+v, want clean", result)
	}
	if result.Summary.SourceFilesScanned != 1 || len(result.Findings) != 0 {
		t.Fatalf("summary=%+v findings=%+v, want only docs/a.md scanned", result.Summary, result.Findings)
	}

	// A selector naming the symlink must not match because symlinks are not
	// candidates.
	config := defaultRunConfig()
	setScope(config, []string{"docs/link.md"})
	result = runDefaultProject(t, base, config)
	assertErrorSummaryShape(t, result)
	if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorIncludeSelectorNoMatch ||
		result.Errors[0].Selector == nil || *result.Errors[0].Selector != "docs/link.md" {
		t.Fatalf("errors=%+v, want include_selector_no_match for symlink selector", result.Errors)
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

func TestRunIsReadOnlyAndCreatesNoStateFiles(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/guide.md", "clean\n")
	writeRunFile(t, base, "docs/archive/old.md", "legacy-name\n")
	writeRunFile(t, base, "notes.txt", "outside scope\n")
	config := defaultRunConfig()
	setScope(config,
		[]string{"docs/**"},
		excludeRule("docs/archive/**", "Archived snapshots are outside the live scope."),
	)
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)

	before := snapshotTree(t, base)
	result, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Status != StatusClean {
		t.Fatalf("status=%q, want clean", result.Status)
	}
	after := snapshotTree(t, base)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("project tree changed during Run:\nbefore=%v\nafter=%v", before, after)
	}
}

func TestRunOutputCollisionReturnsError(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "clean\n")
	writeRunFile(t, base, "docs/archive/old.md", "legacy-name\n")
	config := defaultRunConfig()
	setScope(config,
		[]string{"docs/**"},
		excludeRule("docs/archive/**", "Archived snapshots are outside the live scope."),
	)
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)

	outputs := []string{
		".groundwork/docs-consistency.json",
		filepath.Join(base, ".groundwork", "docs-consistency.json"),
		"docs/a.md",
		"./docs//a.md",
		filepath.Join(base, "docs", "a.md"),
		"docs/archive/old.md",
		"docs/../docs/a.md",
	}
	for _, outputPath := range outputs {
		t.Run(outputPath, func(t *testing.T) {
			result, err := Run(Options{
				ConfigPath: ".groundwork/docs-consistency.json",
				WorkingDir: base,
				OutputPath: outputPath,
			})
			if !errors.Is(err, ErrOutputOverwritesInput) {
				t.Fatalf("Run(output=%q) error=%v result=%+v, want ErrOutputOverwritesInput", outputPath, err, result)
			}
			if result.Status != "" || len(result.Findings) != 0 || len(result.Errors) != 0 {
				t.Errorf("result=%+v on collision, want zero result", result)
			}
		})
	}

	t.Run("non-colliding output is accepted by Run and not written", func(t *testing.T) {
		outputPath := filepath.Join(base, "result.json")
		result, err := Run(Options{
			ConfigPath: ".groundwork/docs-consistency.json",
			WorkingDir: base,
			OutputPath: outputPath,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean {
			t.Fatalf("status=%q, want clean", result.Status)
		}
		if _, err := os.Stat(outputPath); !os.IsNotExist(err) {
			t.Errorf("Run created output file %q (err=%v), writing is the CLI's responsibility", outputPath, err)
		}
	})

	t.Run("config collision wins over invalid config", func(t *testing.T) {
		invalidBase := t.TempDir()
		writeRunFile(t, invalidBase, ".groundwork/docs-consistency.json", "{invalid")
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-consistency.json",
			WorkingDir: invalidBase,
			OutputPath: ".groundwork/docs-consistency.json",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before config validation", err)
		}
	})

	t.Run("selected input collision wins over selector preflight error", func(t *testing.T) {
		selectorBase := t.TempDir()
		writeRunFile(t, selectorBase, "docs/a.md", "clean\n")
		selectorConfig := defaultRunConfig()
		setScope(selectorConfig, []string{"docs/**", "missing/**"})
		writeRunJSON(t, filepath.Join(selectorBase, ".groundwork", "docs-consistency.json"), selectorConfig)
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-consistency.json",
			WorkingDir: selectorBase,
			OutputPath: "docs/a.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before selector errors", err)
		}
	})

	t.Run("hard link alias collides with selected input", func(t *testing.T) {
		linkBase := t.TempDir()
		target := writeRunFile(t, linkBase, "docs/a.md", "clean\n")
		alias := filepath.Join(linkBase, "alias.md")
		if err := os.Link(target, alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		writeRunJSON(t, filepath.Join(linkBase, ".groundwork", "docs-consistency.json"), defaultRunConfig())
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-consistency.json",
			WorkingDir: linkBase,
			OutputPath: "alias.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for hard link alias", err)
		}
	})
}

func TestRunNoMachinePathsInResultMessages(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "legacy-name\n")
	config := defaultRunConfig()
	config["exceptions"] = []any{runException("legacy-name", "docs/missing.md")}
	result := runDefaultProject(t, base, config)
	if result.Status != StatusFindings {
		t.Fatalf("status=%q, want findings", result.Status)
	}
	encoded, err := EncodeJSON(result, false)
	if err != nil {
		t.Fatalf("EncodeJSON error: %v", err)
	}
	assertNoMachinePath(t, string(encoded), base)

	missingBase := t.TempDir()
	missingResult, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: missingBase})
	if err != nil {
		t.Fatalf("Run(missing config) error: %v", err)
	}
	encoded, err = EncodeJSON(missingResult, false)
	if err != nil {
		t.Fatalf("EncodeJSON(missing config) error: %v", err)
	}
	assertNoMachinePath(t, string(encoded), missingBase)
}
