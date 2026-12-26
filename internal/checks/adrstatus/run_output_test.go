package adrstatus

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
		"docs/decisions/0001-first.md":  "# ADR-0001\n\n**Статус:** принято\n",
		"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** принято\n",
		"docs/decisions/other.md":       "other\n",
		"README.md":                     "Status: принято\n",
		"docs/decisions/README.md": "# Registry\n\n## Список ADR\n\n" +
			"- [ADR-0001: First](0001-first.md)\n" +
			"- [ADR-0002: Second](0002-second.md)\n" +
			"- [ADR-0001: Other](other.md)\n" +
			"- [ADR-0002: Missing](missing.md)\n",
	}
	config := baseRunConfig()
	config["status_claims"] = []any{claimDef("ADR-0001", "README.md", "Status: {status}")}
	writeADRRunProject(t, base, config, contents)
	return base, filepath.Join(base, ".groundwork", "adr-status.json"), contents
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
		{"config relative", ".groundwork/adr-status.json"},
		{"config absolute", configPath},
		{"adr input", "docs/decisions/0001-first.md"},
		{"adr alias", "./docs//decisions/0001-first.md"},
		{"adr denormalized", "docs/decisions/../decisions/0001-first.md"},
		{"adr absolute", fullPath("docs/decisions/0001-first.md")},
		{"registry input", "docs/decisions/README.md"},
		{"claim input", "README.md"},
		{"normalized target", "docs/decisions/other.md"},
		{"normalized target alias", "./docs//decisions/other.md"},
		{"missing normalized target", "docs/decisions/missing.md"},
	}
	for _, test := range outputs {
		t.Run(test.name, func(t *testing.T) {
			result, err := Run(Options{
				ConfigPath: ".groundwork/adr-status.json",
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
		if _, err := os.Stat(fullPath("docs/decisions/missing.md")); !os.IsNotExist(err) {
			t.Errorf("missing normalized target was created (err=%v)", err)
		}
	})

	t.Run("hard link alias to declared input", func(t *testing.T) {
		linkBase := t.TempDir()
		contents := map[string]string{
			"docs/decisions/0001-first.md":  "# ADR-0001\n\n**Статус:** принято\n",
			"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** принято\n",
			"docs/decisions/README.md":      "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n",
		}
		writeADRRunProject(t, linkBase, baseRunConfig(), contents)
		alias := filepath.Join(linkBase, "adr-alias.md")
		if err := os.Link(filepath.Join(linkBase, "docs", "decisions", "0001-first.md"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		_, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: linkBase,
			OutputPath: "adr-alias.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for hard link alias", err)
		}
	})

	t.Run("hard link alias to normalized registry target", func(t *testing.T) {
		linkBase := t.TempDir()
		contents := map[string]string{
			"docs/decisions/0001-first.md":  "# ADR-0001\n\n**Статус:** принято\n",
			"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** принято\n",
			"docs/decisions/other.md":       "other\n",
			"docs/decisions/README.md": "# Registry\n\n## Список ADR\n\n" +
				"- [ADR-0001](0001-first.md)\n" +
				"- [ADR-0002](0002-second.md)\n" +
				"- [ADR-0001: Other](other.md)\n",
		}
		writeADRRunProject(t, linkBase, baseRunConfig(), contents)
		alias := filepath.Join(linkBase, "target-alias.md")
		if err := os.Link(filepath.Join(linkBase, "docs", "decisions", "other.md"), alias); err != nil {
			t.Skipf("hard link creation unsupported: %v", err)
		}
		_, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: linkBase,
			OutputPath: "target-alias.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for hard link target alias", err)
		}
	})

	t.Run("symlink alias to declared input", func(t *testing.T) {
		linkBase := t.TempDir()
		contents := map[string]string{
			"docs/decisions/0001-first.md":  "# ADR-0001\n\n**Статус:** принято\n",
			"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** принято\n",
			"docs/decisions/README.md":      "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n",
		}
		writeADRRunProject(t, linkBase, baseRunConfig(), contents)
		alias := filepath.Join(linkBase, "adr-symlink.md")
		if err := os.Symlink(filepath.Join(linkBase, "docs", "decisions", "0001-first.md"), alias); err != nil {
			t.Skipf("symlink creation unsupported: %v", err)
		}
		_, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: linkBase,
			OutputPath: "adr-symlink.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput for symlink alias", err)
		}
	})

	t.Run("config collision wins over missing config", func(t *testing.T) {
		missingBase := t.TempDir()
		_, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: missingBase,
			OutputPath: ".groundwork/adr-status.json",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before reading config", err)
		}
	})

	t.Run("config collision wins over invalid config", func(t *testing.T) {
		invalidBase := t.TempDir()
		writeRunFile(t, invalidBase, ".groundwork/adr-status.json", "{invalid")
		_, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: invalidBase,
			OutputPath: ".groundwork/adr-status.json",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before config validation", err)
		}
	})

	t.Run("declared input collision wins over root_invalid", func(t *testing.T) {
		rootBase := t.TempDir()
		writeRunJSON(t, filepath.Join(rootBase, ".groundwork", "adr-status.json"), baseRunConfig())
		_, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			RootPath:   "missing-root",
			WorkingDir: rootBase,
			OutputPath: "missing-root/docs/decisions/0001-first.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("error=%v, want ErrOutputOverwritesInput before root validation", err)
		}
	})

	t.Run("root_invalid stops before normalized target protection", func(t *testing.T) {
		rootBase := t.TempDir()
		writeADRRunProject(t, rootBase, baseRunConfig(), map[string]string{
			"docs/decisions/0001-first.md":  "# ADR-0001\n\n**Статус:** принято\n",
			"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** принято\n",
			"docs/decisions/README.md":      "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n",
		})
		result, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			RootPath:   "missing-root",
			WorkingDir: rootBase,
			OutputPath: "docs/decisions/other.md",
		})
		if err != nil {
			t.Fatalf("unexpected Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorRootInvalid {
			t.Errorf("errors=%+v, want root_invalid", result.Errors)
		}
	})

	t.Run("input_unreadable stops before normalized target protection", func(t *testing.T) {
		inputBase := t.TempDir()
		config := baseRunConfig()
		config["registries"] = []any{registryDef("docs/decisions/README.md", "Список ADR", "- [")}
		writeADRRunProject(t, inputBase, config, map[string]string{
			"docs/decisions/0001-first.md": "# ADR-0001\n\n**Статус:** принято\n",
			"docs/decisions/README.md": "# Registry\n\n## Список ADR\n\n" +
				"- [ADR-0001](0001-first.md)\n" +
				"- [ADR-0002](0002-second.md)\n" +
				"- [ADR-0001: Other](other.md)\n",
		})
		result, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: inputBase,
			OutputPath: "docs/decisions/other.md",
		})
		if err != nil {
			t.Fatalf("unexpected Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInputUnreadable || result.Errors[0].Path == nil ||
			*result.Errors[0].Path != "docs/decisions/0002-second.md" {
			t.Errorf("errors=%+v, want input_unreadable for missing ADR-0002", result.Errors)
		}
	})

	t.Run("undeclared registry target is not normalized or protected", func(t *testing.T) {
		extraBase := t.TempDir()
		writeADRRunProject(t, extraBase, baseRunConfig(), map[string]string{
			"docs/decisions/0001-first.md":  "# ADR-0001\n\n**Статус:** принято\n",
			"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** принято\n",
			"docs/decisions/README.md": "# Registry\n\n## Список ADR\n\n" +
				"- [ADR-0001](0001-first.md)\n" +
				"- [ADR-0002](0002-second.md)\n" +
				"- [ADR-9999: External](ext.md)\n",
		})
		result, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: extraBase,
			OutputPath: "docs/decisions/ext.md",
		})
		if err != nil {
			t.Fatalf("unexpected Run error: %v", err)
		}
		if result.Status != StatusFindings || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want findings without errors", result)
		}
		if _, err := os.Stat(filepath.Join(extraBase, "docs", "decisions", "ext.md")); !os.IsNotExist(err) {
			t.Errorf("undeclared target was created by Run (err=%v)", err)
		}
	})
}

func TestRunOutputCollisionWithRegistryInvalid(t *testing.T) {
	const targetContent = "ORIGINAL TARGET CONTENT\n"
	validRegistry := "# Registry\n\n## Список ADR\n\n" +
		"- [ADR-0001: First](0001-first.md)\n" +
		"- [ADR-0002: Second](0002-second.md)\n" +
		"- [ADR-0001: Other](other.md)\n"
	baseFiles := func(registry string) map[string]string {
		return map[string]string{
			"docs/decisions/0001-first.md":  "# ADR-0001\n\n**Статус:** принято\n",
			"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** принято\n",
			"docs/decisions/other.md":       targetContent,
			"docs/decisions/README.md":      registry,
		}
	}
	assertCollision := func(t *testing.T, base string) {
		t.Helper()
		result, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: base,
			OutputPath: "docs/decisions/other.md",
		})
		if !errors.Is(err, ErrOutputOverwritesInput) {
			t.Fatalf("Run error=%v result=%+v, want ErrOutputOverwritesInput", err, result)
		}
		if result.Status != "" || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Errorf("result=%+v on collision, want zero result", result)
		}
		data, readErr := os.ReadFile(filepath.Join(base, "docs", "decisions", "other.md"))
		if readErr != nil {
			t.Fatalf("read target: %v", readErr)
		}
		if string(data) != targetContent {
			t.Errorf("target changed: %q", string(data))
		}
	}

	t.Run("registry_invalid in another registry", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["registries"] = []any{
			registryDef("docs/decisions/README.md", "Список ADR", "- ["),
			registryDef("docs/decisions/BROKEN.md", "Список ADR", "- ["),
		}
		files := baseFiles(validRegistry)
		files["docs/decisions/BROKEN.md"] = "# Broken\n\nno section heading here\n"
		writeADRRunProject(t, base, config, files)
		assertCollision(t, base)
	})

	t.Run("registry_invalid in same registry", func(t *testing.T) {
		base := t.TempDir()
		registry := "# Registry\n\n## Список ADR\n\n" +
			"- [ADR-0001: First](0001-first.md)\n" +
			"- [ADR-0002: Bad]()\n" +
			"- [ADR-0002: Second](0002-second.md)\n" +
			"- [ADR-0001: Other](other.md)\n"
		writeADRRunProject(t, base, baseRunConfig(), baseFiles(registry))
		assertCollision(t, base)
	})

	t.Run("safe output still returns registry_invalid", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["registries"] = []any{
			registryDef("docs/decisions/README.md", "Список ADR", "- ["),
			registryDef("docs/decisions/BROKEN.md", "Список ADR", "- ["),
		}
		files := baseFiles(validRegistry)
		files["docs/decisions/BROKEN.md"] = "# Broken\n\nno section heading here\n"
		writeADRRunProject(t, base, config, files)
		result, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			WorkingDir: base,
			OutputPath: "result.json",
		})
		if err != nil {
			t.Fatalf("unexpected Run error: %v", err)
		}
		if result.Status != StatusError || len(result.Errors) == 0 {
			t.Fatalf("result=%+v, want registry_invalid error result", result)
		}
		found := false
		for _, item := range result.Errors {
			if item.Kind == ErrorRegistryInvalid {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("errors=%+v, want registry_invalid", result.Errors)
		}
	})
}
