package docsasbuilt

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func cleanBaseProjectFiles() map[string]string {
	return map[string]string{
		"docs/guide.md": "See `main.go:1`.\n",
		"main.go":       "package main\n",
	}
}

func TestRunConfigUnreadableAndInvalidStopBeforeRoot(t *testing.T) {
	t.Run("missing config", func(t *testing.T) {
		base := t.TempDir()
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one config_unreadable", result.Errors)
		}
		assertRunError(t, result.Errors[0], ErrorConfigUnreadable, nil)
		assertNoMachinePath(t, string(mustEncodeResult(t, result)), base)
	})

	t.Run("blank config path", func(t *testing.T) {
		base := t.TempDir()
		result, err := Run(Options{ConfigPath: "  ", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one invalid_configuration", result.Errors)
		}
		assertRunError(t, result.Errors[0], ErrorInvalidConfiguration, nil)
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
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorConfigUnreadable {
			t.Errorf("errors=%+v, want one config_unreadable", result.Errors)
		}
	})

	t.Run("invalid config stops before root and inputs", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, ".groundwork/docs-asbuilt.json", "{invalid")
		result, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			RootPath:   "missing-root",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want only invalid_configuration", result.Errors)
		}
		assertRunError(t, result.Errors[0], ErrorInvalidConfiguration, nil)
	})
}

func TestRunRootSelectionAndValidation(t *testing.T) {
	base := t.TempDir()
	writeDocsAsbuiltProject(t, base, baseRunConfig(), map[string]string{
		"project/docs/guide.md": "See `main.go:1`.\n",
		"project/main.go":       "package main\n",
		"plain.txt":             "not a directory\n",
	})

	writeRunJSON(t, filepath.Join(base, "configs", "asbuilt.json"), baseRunConfig())
	writeRunJSON(t, filepath.Join(base, "configs", "config-root.json"), func() map[string]any {
		config := baseRunConfig()
		config["root"] = "../project"
		return config
	}())
	writeRunJSON(t, filepath.Join(base, "configs", "missing-root.json"), func() map[string]any {
		config := baseRunConfig()
		config["root"] = "missing-configured-root"
		return config
	}())
	writeRunJSON(t, filepath.Join(base, "configs", "file-root.json"), func() map[string]any {
		config := baseRunConfig()
		config["root"] = "../plain.txt"
		return config
	}())
	writeRunJSON(t, filepath.Join(base, "configs", "invalid-root.json"), func() map[string]any {
		config := baseRunConfig()
		config["root"] = "/absolute"
		return config
	}())

	runClean := func(t *testing.T, options Options) {
		t.Helper()
		options.WorkingDir = base
		result, err := Run(options)
		if err != nil {
			t.Fatalf("Run(%+v) error: %v", options, err)
		}
		if result.Status != StatusClean || ExitCode(result) != 0 || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("Run(%+v)=%+v, want clean", options, result)
		}
		if result.Summary.DocumentsChecked != 1 || result.Summary.ReferencesChecked != 1 {
			t.Errorf("Run(%+v) summary=%+v, want documents=1 references=1", options, result.Summary)
		}
	}

	runClean(t, Options{ConfigPath: "configs/config-root.json"})
	runClean(t, Options{ConfigPath: filepath.Join(base, "configs", "config-root.json")})
	runClean(t, Options{ConfigPath: "configs/missing-root.json", RootPath: "project"})
	runClean(t, Options{ConfigPath: "configs/missing-root.json", RootPath: filepath.Join(base, "project")})
	runClean(t, Options{ConfigPath: "configs/asbuilt.json", RootPath: filepath.Join(base, "project")})

	t.Run("invalid overridden config root syntax is still rejected", func(t *testing.T) {
		result, err := Run(Options{
			ConfigPath: "configs/invalid-root.json",
			RootPath:   "project",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInvalidConfiguration {
			t.Errorf("errors=%+v, want invalid_configuration", result.Errors)
		}
	})

	for _, test := range []struct {
		name    string
		options Options
	}{
		{"config file root", Options{ConfigPath: "configs/file-root.json"}},
		{"root flag is file", Options{ConfigPath: "configs/missing-root.json", RootPath: "plain.txt"}},
		{"root flag missing", Options{ConfigPath: "configs/missing-root.json", RootPath: "missing-root"}},
		{"root flag overrides valid config root", Options{ConfigPath: "configs/config-root.json", RootPath: "missing-root"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.options.WorkingDir = base
			result, err := Run(test.options)
			if err != nil {
				t.Fatalf("Run error: %v", err)
			}
			assertRunErrorShape(t, result)
			if len(result.Errors) != 1 {
				t.Fatalf("errors=%+v, want only root_invalid", result.Errors)
			}
			assertRunError(t, result.Errors[0], ErrorRootInvalid, nil)
			assertNoMachinePath(t, string(mustEncodeResult(t, result)), base)
		})
	}

	t.Run("root may be reached through a symlink", func(t *testing.T) {
		link := filepath.Join(base, "linkroot")
		if err := os.Symlink(filepath.Join(base, "project"), link); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		result, err := Run(Options{
			ConfigPath: "configs/missing-root.json",
			RootPath:   "linkroot",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Errorf("result=%+v, want clean", result)
		}
	})

	t.Run("unreadable directory root", func(t *testing.T) {
		unreadableRoot := filepath.Join(base, "unreadable-root")
		if err := os.MkdirAll(unreadableRoot, 0o755); err != nil {
			t.Fatalf("mkdir unreadable root: %v", err)
		}
		if err := os.Chmod(unreadableRoot, 0); err != nil {
			t.Skipf("chmod unsupported: %v", err)
		}
		defer os.Chmod(unreadableRoot, 0o755)
		if _, err := os.ReadDir(unreadableRoot); err == nil {
			t.Skip("environment allows reading mode-000 directory")
		}
		result, err := Run(Options{
			ConfigPath: "configs/missing-root.json",
			RootPath:   "unreadable-root",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorRootInvalid {
			t.Errorf("errors=%+v, want root_invalid", result.Errors)
		}
	})
}

func TestRunDeclaredInputsValidation(t *testing.T) {
	t.Run("accumulates missing directory and skips extraction", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["documents"] = []any{"docs/guide.md", "docs/missing.md", "docs/dir"}
		writeDocsAsbuiltProject(t, base, config, map[string]string{
			"docs/guide.md":     "missing.go:1\n",
			"docs/dir/keep.txt": "keep\n",
		})
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		wantPaths := []string{"docs/dir", "docs/missing.md"}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want %d input_unreadable", result.Errors, len(wantPaths))
		}
		for index, wantPath := range wantPaths {
			assertRunError(t, result.Errors[index], ErrorInputUnreadable, stringPtr(wantPath))
		}
		if result.Summary != (Summary{ScanComplete: false, ErrorCount: 2}) {
			t.Errorf("summary=%+v, want zero counters except error_count=2", result.Summary)
		}
	})

	t.Run("documents paths are exact literal paths without glob expansion", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["documents"] = []any{"docs/*.md"}
		writeDocsAsbuiltProject(t, base, config, map[string]string{
			"docs/guide.md": "main.go:1\n",
			"main.go":       "package main\n",
		})
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one input_unreadable", result.Errors)
		}
		assertRunError(t, result.Errors[0], ErrorInputUnreadable, stringPtr("docs/*.md"))
	})

	t.Run("symlink document and symlink intermediate component are rejected", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["documents"] = []any{"docs/alias.md", "docs/linkdir/nested.md"}
		writeDocsAsbuiltProject(t, base, config, map[string]string{
			"docs/guide.md":  "main.go:1\n",
			"docs/nested.md": "main.go:1\n",
			"main.go":        "package main\n",
		})
		alias := filepath.Join(base, "docs", "alias.md")
		if err := os.Symlink(filepath.Join(base, "docs", "guide.md"), alias); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		if err := os.Symlink(filepath.Join(base, "docs"), filepath.Join(base, "docs", "linkdir")); err != nil {
			t.Skipf("directory symlink creation unsupported: %v", err)
		}
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		wantPaths := []string{"docs/alias.md", "docs/linkdir/nested.md"}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want %d input_unreadable", result.Errors, len(wantPaths))
		}
		for index, wantPath := range wantPaths {
			assertRunError(t, result.Errors[index], ErrorInputUnreadable, stringPtr(wantPath))
		}
	})

	t.Run("unreadable document", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["documents"] = []any{"docs/secret.md"}
		path := writeDocsAsbuiltProjectWithFile(t, base, config, "docs/secret.md", "main.go:1\n")
		if err := os.Chmod(path, 0); err != nil {
			t.Skipf("chmod unsupported: %v", err)
		}
		defer os.Chmod(path, 0o644)
		if _, err := os.ReadFile(path); err == nil {
			t.Skip("environment allows reading mode-000 file")
		}
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one input_unreadable", result.Errors)
		}
		assertRunError(t, result.Errors[0], ErrorInputUnreadable, stringPtr("docs/secret.md"))
	})
}

func TestRunPreflightStagePriority(t *testing.T) {
	t.Run("invalid config wins over root and input errors", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, ".groundwork/docs-asbuilt.json", `{"schema_version":"wrong"}`)
		result, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			RootPath:   "missing-root",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInvalidConfiguration {
			t.Errorf("errors=%+v, want only invalid_configuration", result.Errors)
		}
	})

	t.Run("root error wins over input errors", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["documents"] = []any{"docs/missing.md"}
		writeDocsAsbuiltProject(t, base, config, nil)
		result, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			RootPath:   "missing-root",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorRootInvalid {
			t.Errorf("errors=%+v, want only root_invalid", result.Errors)
		}
	})

	t.Run("input error wins over findings and target protection", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["documents"] = []any{"docs/guide.md", "docs/missing.md"}
		writeDocsAsbuiltProject(t, base, config, map[string]string{
			"docs/guide.md": "missing.go:1\n",
		})
		result, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			OutputPath: "missing.go",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v (target protection must not run before inputs are read)", err)
		}
		assertRunErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInputUnreadable {
			t.Errorf("errors=%+v, want only input_unreadable", result.Errors)
		}
		if _, statErr := os.Stat(filepath.Join(base, "missing.go")); !os.IsNotExist(statErr) {
			t.Errorf("Run created target file (err=%v)", statErr)
		}
	})

	t.Run("readable inputs produce findings without errors", func(t *testing.T) {
		base := t.TempDir()
		writeDocsAsbuiltProject(t, base, baseRunConfig(), map[string]string{
			"docs/guide.md": "missing.go:1\n",
		})
		result, err := Run(Options{ConfigPath: ".groundwork/docs-asbuilt.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Errorf("result=%+v, want one finding and no errors", result)
		}
		if errors.Is(err, ErrOutputOverwritesInput) {
			t.Errorf("unexpected collision error: %v", err)
		}
	})
}

func mustEncodeResult(t *testing.T, result Result) []byte {
	t.Helper()
	encoded, err := EncodeJSON(result, false)
	if err != nil {
		t.Fatalf("EncodeJSON error: %v", err)
	}
	return encoded
}

func writeDocsAsbuiltProjectWithFile(t *testing.T, base string, config map[string]any, relativePath, content string) string {
	t.Helper()
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-asbuilt.json"), config)
	return writeRunFile(t, base, relativePath, content)
}
