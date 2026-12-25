package adrstatus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunConfigUnreadableAndInvalidStopBeforeRoot(t *testing.T) {
	t.Run("missing config", func(t *testing.T) {
		base := t.TempDir()
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one config_unreadable", result.Errors)
		}
		assertADRError(t, result.Errors[0], ErrorConfigUnreadable, nil, nil, nil)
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
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorConfigUnreadable {
			t.Errorf("errors=%+v, want config_unreadable", result.Errors)
		}
	})

	t.Run("missing config path option", func(t *testing.T) {
		result, err := Run(Options{WorkingDir: t.TempDir()})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInvalidConfiguration {
			t.Errorf("errors=%+v, want invalid_configuration", result.Errors)
		}
	})

	t.Run("invalid config beats root and inputs", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, ".groundwork/adr-status.json", "{invalid")
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", RootPath: "missing-root", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one invalid_configuration", result.Errors)
		}
		assertADRError(t, result.Errors[0], ErrorInvalidConfiguration, nil, nil, nil)
		if !strings.HasPrefix(result.Errors[0].Message, msgInvalidConfiguration) {
			t.Errorf("message=%q, want prefix %q", result.Errors[0].Message, msgInvalidConfiguration)
		}
	})

	t.Run("config validation error beats root and inputs", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["root"] = "/absolute"
		config["status_vocabulary"] = map[string]any{"принято": "accepted"}
		writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", RootPath: "missing-root", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorInvalidConfiguration {
			t.Errorf("errors=%+v, want invalid_configuration", result.Errors)
		}
	})
}

func TestRunRootSelectionAndPreflight(t *testing.T) {
	t.Run("config root resolves relative to config directory", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "project/docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
		writeRunFile(t, base, "project/docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** принято\n")
		writeRunFile(t, base, "project/docs/decisions/README.md", "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n")
		config := baseRunConfig()
		config["root"] = "../project"
		writeRunJSON(t, filepath.Join(base, "configs", "adr-status.json"), config)
		result, err := Run(Options{ConfigPath: "configs/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want clean", result)
		}
	})

	t.Run("config root dot resolves from config directory", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, ".groundwork/docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
		writeRunFile(t, base, ".groundwork/docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** принято\n")
		writeRunFile(t, base, ".groundwork/docs/decisions/README.md", "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n")
		config := baseRunConfig()
		config["root"] = "."
		writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
		other := t.TempDir()
		result, err := Run(Options{ConfigPath: filepath.Join(base, ".groundwork", "adr-status.json"), WorkingDir: other})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean {
			t.Fatalf("result=%+v, want clean resolved from config directory", result)
		}
	})

	t.Run("root flag overrides missing config root", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "actual/docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
		writeRunFile(t, base, "actual/docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** принято\n")
		writeRunFile(t, base, "actual/docs/decisions/README.md", "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n")
		config := baseRunConfig()
		config["root"] = "missing-root"
		writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
		for _, rootArg := range []string{"actual", filepath.Join(base, "actual")} {
			result, err := Run(Options{
				ConfigPath: ".groundwork/adr-status.json",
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
		writeRunFile(t, base, "actual/docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
		writeRunFile(t, base, "actual/docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** принято\n")
		writeRunFile(t, base, "actual/docs/decisions/README.md", "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [ADR-0002](0002-second.md)\n")
		config := baseRunConfig()
		config["root"] = "/absolute"
		writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
		result, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			RootPath:   "actual",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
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
			{name: "config root is file", root: "../plain.txt"},
			{name: "missing root flag", root: "..", rootArg: "missing-root-flag"},
		}
		for _, test := range cases {
			t.Run(test.name, func(t *testing.T) {
				base := t.TempDir()
				writeRunFile(t, base, "plain.txt", "not a directory\n")
				config := baseRunConfig()
				config["root"] = test.root
				writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
				result, err := Run(Options{
					ConfigPath: ".groundwork/adr-status.json",
					RootPath:   test.rootArg,
					WorkingDir: base,
				})
				if err != nil {
					t.Fatalf("Run error: %v", err)
				}
				assertADRErrorShape(t, result)
				if len(result.Errors) != 1 {
					t.Fatalf("errors=%+v, want one root_invalid", result.Errors)
				}
				assertADRError(t, result.Errors[0], ErrorRootInvalid, nil, nil, nil)
			})
		}
	})

	t.Run("root flag pointing at file is root_invalid", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "plain.txt", "not a directory\n")
		writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), baseRunConfig())
		result, err := Run(Options{
			ConfigPath: ".groundwork/adr-status.json",
			RootPath:   "plain.txt",
			WorkingDir: base,
		})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorRootInvalid {
			t.Errorf("errors=%+v, want root_invalid", result.Errors)
		}
	})

	t.Run("no upward discovery of the default config", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, ".groundwork/adr-status.json", "{}")
		child := filepath.Join(base, "child")
		if err := os.MkdirAll(child, 0o755); err != nil {
			t.Fatalf("mkdir child: %v", err)
		}
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: child})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 || result.Errors[0].Kind != ErrorConfigUnreadable {
			t.Errorf("errors=%+v, want config_unreadable without upward discovery", result.Errors)
		}
	})
}

func TestRunPreflightPriority(t *testing.T) {
	t.Run("all unreadable declared inputs are unique and listed", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "docs/existing.md", "**Статус:** принято\n")
		if err := os.MkdirAll(filepath.Join(base, "docs", "dir-input.md"), 0o755); err != nil {
			t.Fatalf("mkdir dir-input: %v", err)
		}
		symlinkMade := os.Symlink(
			filepath.Join(base, "docs", "existing.md"),
			filepath.Join(base, "docs", "symlink.md"),
		) == nil

		config := baseRunConfig()
		adrs := []any{
			adrDef("ADR-0001", "docs/missing-a.md"),
			adrDef("ADR-0002", "docs/dir-input.md"),
			adrDef("ADR-0003", "docs/shared.md"),
		}
		if symlinkMade {
			adrs = append(adrs, adrDef("ADR-0004", "docs/symlink.md"))
		}
		config["adrs"] = adrs
		config["registries"] = []any{registryDef("docs/registry-missing.md", "Список ADR", "- [")}
		config["status_claims"] = []any{
			claimDef("ADR-0001", "docs/missing-a.md", "Status: {status}"),
			claimDef("ADR-0001", "docs/claim-missing.md", "Status: {status}"),
		}
		result := runADRProject(t, base, config)
		assertADRErrorShape(t, result)

		wantPaths := []string{"docs/claim-missing.md", "docs/dir-input.md", "docs/missing-a.md", "docs/registry-missing.md", "docs/shared.md"}
		if symlinkMade {
			wantPaths = append(wantPaths, "docs/symlink.md")
		} else {
			t.Log("symlink creation unsupported; symlink input check skipped")
		}
		if len(result.Errors) != len(wantPaths) {
			t.Fatalf("errors=%+v, want %d input_unreadable", result.Errors, len(wantPaths))
		}
		for index, wantPath := range wantPaths {
			assertADRError(t, result.Errors[index], ErrorInputUnreadable, stringPtr(wantPath), nil, nil)
		}
	})

	t.Run("input errors stop before ADR parsing", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "docs/bad.md", "# ADR-0001\n\nno status line\n")
		writeRunFile(t, base, "docs/decisions/README.md", "# Registry\n\n## Список ADR\n\n- [ADR-0001](bad.md)\n- [ADR-0002](missing.md)\n")
		config := baseRunConfig()
		config["adrs"] = []any{
			adrDef("ADR-0001", "docs/bad.md"),
			adrDef("ADR-0002", "docs/missing.md"),
		}
		result := runADRProject(t, base, config)
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one input_unreadable", result.Errors)
		}
		assertADRError(t, result.Errors[0], ErrorInputUnreadable, stringPtr("docs/missing.md"), nil, nil)
	})

	t.Run("ADR errors stop before registry parsing and findings", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
		writeRunFile(t, base, "docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** архивировано\n")
		writeRunFile(t, base, "docs/decisions/README.md", "# Registry without declared section\n")
		writeRunFile(t, base, "README.md", "Status: устарело\n")
		config := baseRunConfig()
		config["status_claims"] = []any{claimDef("ADR-0001", "README.md", "Status: {status}")}
		result := runADRProject(t, base, config)
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one unknown_adr_status", result.Errors)
		}
		assertADRError(t, result.Errors[0], ErrorUnknownADRStatus, stringPtr("docs/decisions/0002-second.md"), intPtr(3), stringPtr("ADR-0002"))
	})

	t.Run("registry errors stop before findings", func(t *testing.T) {
		base := t.TempDir()
		writeRunFile(t, base, "docs/decisions/0001-first.md", "# ADR-0001\n\n**Статус:** принято\n")
		writeRunFile(t, base, "docs/decisions/0002-second.md", "# ADR-0002\n\n**Статус:** принято\n")
		writeRunFile(t, base, "docs/decisions/README.md", "# Registry\n\n## Список ADR\n\n- [ADR-0001](0001-first.md)\n- [](broken.md)\n")
		writeRunFile(t, base, "README.md", "Status: устарело\n")
		config := baseRunConfig()
		config["status_claims"] = []any{claimDef("ADR-0001", "README.md", "Status: {status}")}
		result := runADRProject(t, base, config)
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one registry_invalid", result.Errors)
		}
		assertADRError(t, result.Errors[0], ErrorRegistryInvalid, stringPtr("docs/decisions/README.md"), intPtr(6), nil)
	})
}
