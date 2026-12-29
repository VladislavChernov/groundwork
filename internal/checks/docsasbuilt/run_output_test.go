package docsasbuilt

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func setupOutputCollisionProject(t *testing.T) (string, string, map[string]string) {
	t.Helper()
	base := t.TempDir()
	contents := map[string]string{
		"docs/guide.md":            "internal/app/main.go:1\ninternal/app/missing.go:1\ninternal/app/badrange.sh:9\n../escape.go:1\n",
		"docs/second.md":           "internal/app/main.go:1\n",
		"internal/app/main.go":     "package main\n\nfunc main() {}\n",
		"internal/app/badrange.sh": "#!/bin/sh\n",
	}
	config := baseRunConfig()
	config["documents"] = []any{"docs/guide.md", "docs/second.md"}
	writeDocsAsbuiltProject(t, base, config, contents)
	return base, filepath.Join(base, ".groundwork", "docs-asbuilt.json"), contents
}

func TestRunOutputCollisionReturnsError(t *testing.T) {
	base, configPath, contents := setupOutputCollisionProject(t)

	fullPath := func(relative string) string {
		return filepath.Join(base, filepath.FromSlash(relative))
	}
	outputs := []struct {
		name   string
		output string
	}{
		{"config relative", ".groundwork/docs-asbuilt.json"},
		{"config absolute", configPath},
		{"config alias", "./.groundwork//docs-asbuilt.json"},
		{"declared document", "docs/guide.md"},
		{"second declared document", "docs/second.md"},
		{"declared document alias", "./docs//guide.md"},
		{"declared document denormalized", "docs/../docs/guide.md"},
		{"declared document absolute", fullPath("docs/guide.md")},
		{"normalized target", "internal/app/main.go"},
		{"normalized target alias", "./internal//app/../app/main.go"},
		{"normalized target absolute", fullPath("internal/app/main.go")},
		{"missing normalized target", "internal/app/missing.go"},
		{"missing normalized target alias", "./internal//app/missing.go"},
		{"invalid-range normalized target", "internal/app/badrange.sh"},
		{"invalid-range normalized target alias", "internal//app/./badrange.sh"},
	}
	for _, test := range outputs {
		t.Run(test.name, func(t *testing.T) {
			result, err := Run(Options{
				ConfigPath: ".groundwork/docs-asbuilt.json",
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

	t.Run("protected inputs unchanged after collision attempts", func(t *testing.T) {
		for relativePath, original := range contents {
			data, err := os.ReadFile(fullPath(relativePath))
			if err != nil {
				t.Fatalf("read %s: %v", relativePath, err)
			}
			if string(data) != original {
				t.Errorf("%s changed after collision attempts", relativePath)
			}
		}
		for _, relativePath := range []string{"internal/app/missing.go", "escape.go"} {
			if _, err := os.Stat(fullPath(relativePath)); !os.IsNotExist(err) {
				t.Errorf("missing path %s was created (err=%v)", relativePath, err)
			}
		}
	})

	t.Run("invalid_asbuilt_reference has no protected normalized target", func(t *testing.T) {
		result, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			WorkingDir: base,
			OutputPath: "escape.go",
		})
		if err != nil {
			t.Fatalf("Run(output=escape.go) error=%v, want normal findings result", err)
		}
		if result.Status != StatusFindings || len(result.Findings) == 0 {
			t.Errorf("result=%+v, want findings", result)
		}
		if _, err := os.Stat(fullPath("escape.go")); !os.IsNotExist(err) {
			t.Errorf("Run created output file escape.go (err=%v)", err)
		}
	})

	t.Run("hard link alias to declared input", func(t *testing.T) {
		linkBase := t.TempDir()
		config := baseRunConfig()
		config["documents"] = []any{"docs/guide.md"}
		writeDocsAsbuiltProject(t, linkBase, config, map[string]string{
			"docs/guide.md": "main.go:1\n",
			"main.go":       "package main\n",
		})
		alias := filepath.Join(linkBase, "doc-alias.md")
		if err := os.Link(filepath.Join(linkBase, "docs", "guide.md"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			WorkingDir: linkBase,
			OutputPath: "doc-alias.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for hard link alias", err)
		}
	})

	t.Run("hard link alias to normalized target", func(t *testing.T) {
		linkBase := t.TempDir()
		writeDocsAsbuiltProject(t, linkBase, baseRunConfig(), map[string]string{
			"docs/guide.md": "main.go:1\n",
			"main.go":       "package main\n",
		})
		alias := filepath.Join(linkBase, "target-alias.go")
		if err := os.Link(filepath.Join(linkBase, "main.go"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			WorkingDir: linkBase,
			OutputPath: "target-alias.go",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for hard link target alias", err)
		}
	})

	t.Run("symlink alias to declared input", func(t *testing.T) {
		linkBase := t.TempDir()
		config := baseRunConfig()
		config["documents"] = []any{"docs/guide.md"}
		writeDocsAsbuiltProject(t, linkBase, config, map[string]string{
			"docs/guide.md": "main.go:1\n",
			"main.go":       "package main\n",
		})
		alias := filepath.Join(linkBase, "doc-symlink.md")
		if err := os.Symlink(filepath.Join(linkBase, "docs", "guide.md"), alias); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			WorkingDir: linkBase,
			OutputPath: "doc-symlink.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for symlink alias", err)
		}
	})

	t.Run("symlink alias to normalized target", func(t *testing.T) {
		linkBase := t.TempDir()
		writeDocsAsbuiltProject(t, linkBase, baseRunConfig(), map[string]string{
			"docs/guide.md": "main.go:1\n",
			"main.go":       "package main\n",
		})
		alias := filepath.Join(linkBase, "target-symlink.go")
		if err := os.Symlink(filepath.Join(linkBase, "main.go"), alias); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			WorkingDir: linkBase,
			OutputPath: "target-symlink.go",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for symlink target alias", err)
		}
	})

	t.Run("symlink directory alias to missing normalized target", func(t *testing.T) {
		linkBase := t.TempDir()
		writeDocsAsbuiltProject(t, linkBase, baseRunConfig(), map[string]string{
			"docs/guide.md": "internal/missing.go:1\n",
			"internal/keep": "keep\n",
		})
		if err := os.Symlink(filepath.Join(linkBase, "internal"), filepath.Join(linkBase, "internal-link")); err != nil {
			t.Skipf("directory symlink creation unsupported: %v", err)
		}
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			WorkingDir: linkBase,
			OutputPath: "internal-link/missing.go",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for symlinked missing target path", err)
		}
		if _, statErr := os.Stat(filepath.Join(linkBase, "internal", "missing.go")); !os.IsNotExist(statErr) {
			t.Errorf("missing target created through symlink (err=%v)", statErr)
		}
	})

	t.Run("config collision wins over missing config", func(t *testing.T) {
		missingBase := t.TempDir()
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			WorkingDir: missingBase,
			OutputPath: ".groundwork/docs-asbuilt.json",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before reading config", err)
		}
	})

	t.Run("config collision wins over invalid config", func(t *testing.T) {
		invalidBase := t.TempDir()
		writeRunFile(t, invalidBase, ".groundwork/docs-asbuilt.json", "{invalid")
		_, err := Run(Options{
			ConfigPath: ".groundwork/docs-asbuilt.json",
			WorkingDir: invalidBase,
			OutputPath: ".groundwork/docs-asbuilt.json",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before config validation", err)
		}
	})

	t.Run("declared document collision wins over root_invalid", func(t *testing.T) {
		rootBase := t.TempDir()
		config := baseRunConfig()
		config["root"] = "missing-root"
		writeRunJSON(t, filepath.Join(rootBase, ".groundwork", "docs-asbuilt.json"), config)
		for _, options := range []Options{
			{
				ConfigPath: ".groundwork/docs-asbuilt.json",
				WorkingDir: rootBase,
				OutputPath: ".groundwork/missing-root/docs/guide.md",
			},
			{
				ConfigPath: ".groundwork/docs-asbuilt.json",
				RootPath:   "missing-root",
				WorkingDir: rootBase,
				OutputPath: "./missing-root//docs/guide.md",
			},
		} {
			_, err := Run(options)
			if !errors.Is(err, ErrOutputOverwritesInput) {
				t.Fatalf("Run(%+v) error=%v, want ErrOutputOverwritesInput before root validation", options, err)
			}
		}
		if _, err := os.Stat(filepath.Join(rootBase, "missing-root", "docs", "guide.md")); !os.IsNotExist(err) {
			t.Errorf("document under missing root was created (err=%v)", err)
		}
	})
}
