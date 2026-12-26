package adrstatus

import (
	"path/filepath"
	"testing"
)

func TestRegistryRules(t *testing.T) {
	t.Run("normalized target forms are accepted in any order", func(t *testing.T) {
		result := runRegistryCase(t, []registryADRFix{
			{ID: "A-0001", Path: "docs/decisions/0001-first.md"},
			{ID: "A-0002", Path: "docs/decisions/0002-second.md"},
			{ID: "A-0003", Path: "docs/decisions/0003-third.md"},
		}, registryDocument(
			"- [A-0003](./sub/../0003-third.md)",
			"- [A-0002](../decisions/0002-second.md)",
			"- [A-0001](0001-first.md)",
		), nil)
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("findings=%+v errors=%+v, want clean", result.Findings, result.Errors)
		}
		if result.Summary.RegistriesChecked != 1 || result.Summary.RegistryEntriesChecked != 3 {
			t.Errorf("summary=%+v, want registries=1 entries=3", result.Summary)
		}
	})

	t.Run("missing duplicate unexpected and mismatch", func(t *testing.T) {
		registry := registryDocument(
			"- [A-0001: One](0001-first.md)",
			"- [A-0001: Again](001-first.md)",
			"- [A-9999: Other](../../../escape.md)",
			"- [a-0001: Lower](0001-first.md)",
		)
		result := runRegistryCase(t, []registryADRFix{
			{ID: "A-0001", Path: "docs/decisions/0001-first.md"},
			{ID: "A-0002", Path: "docs/decisions/0002-second.md"},
		}, registry, nil)
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 5 {
			t.Fatalf("findings=%+v errors=%+v, want five findings", result.Findings, result.Errors)
		}
		regPath := "docs/decisions/README.md"
		assertADRFromFinding(t, result.Findings[0], FindingMissingRegistryEntry, regPath, nil, stringPtr("A-0002"), nil, nil)
		assertADRFromFinding(t, result.Findings[1], FindingDuplicateRegistryEntry, regPath, intPtr(6), stringPtr("A-0001"), nil, nil)
		assertADRFromFinding(t, result.Findings[2], FindingRegistryEntryTargetMismatch, regPath, intPtr(6), stringPtr("A-0001"), nil, stringPtr("docs/decisions/001-first.md"))
		assertADRFromFinding(t, result.Findings[3], FindingUnexpectedRegistryEntry, regPath, intPtr(7), stringPtr("A-9999"), nil, nil)
		assertADRFromFinding(t, result.Findings[4], FindingUnexpectedRegistryEntry, regPath, intPtr(8), stringPtr("a-0001"), nil, nil)
		if result.Summary.ADRsChecked != 2 || result.Summary.RegistryEntriesChecked != 4 {
			t.Errorf("summary=%+v, want adrs=2 entries=4", result.Summary)
		}
	})

	t.Run("invalid target forms produce null target", func(t *testing.T) {
		registry := registryDocument(
			"- [A-0001: Abs](/0001-first.md)",
			"- [A-0001: Esc](../../../x.md)",
			"- [A-0001: Back](sub\\0001-first.md)",
			"- [A-0001: Scheme](https://example.com/x.md)",
			"- [A-0001: Hash](0001-first.md#x)",
			"- [A-0001: Query](0001-first.md?x=1)",
		)
		result := runRegistryCase(t, []registryADRFix{
			{ID: "A-0001", Path: "docs/decisions/0001-first.md"},
		}, registry, nil)
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 11 {
			t.Fatalf("findings=%+v errors=%+v, want 11 findings", result.Findings, result.Errors)
		}
		assertADRFromFinding(t, result.Findings[0], FindingRegistryEntryTargetMismatch, "docs/decisions/README.md", intPtr(5), stringPtr("A-0001"), nil, nil)
		for index := 1; index < 11; index += 2 {
			line := intPtr(5 + (index+1)/2)
			assertADRFromFinding(t, result.Findings[index], FindingDuplicateRegistryEntry, "docs/decisions/README.md", line, stringPtr("A-0001"), nil, nil)
			assertADRFromFinding(t, result.Findings[index+1], FindingRegistryEntryTargetMismatch, "docs/decisions/README.md", line, stringPtr("A-0001"), nil, nil)
		}
		if result.Summary.RegistryEntriesChecked != 6 {
			t.Errorf("summary=%+v, want entries=6", result.Summary)
		}
	})

	t.Run("registry link target is not read or required to exist", func(t *testing.T) {
		result := runRegistryCase(t, []registryADRFix{
			{ID: "A-0001", Path: "docs/decisions/0001-first.md"},
		}, registryDocument("- [A-0001](ignored.md)"), nil)
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one mismatch without input errors", result.Findings, result.Errors)
		}
		assertADRFromFinding(t, result.Findings[0], FindingRegistryEntryTargetMismatch, "docs/decisions/README.md", intPtr(5), stringPtr("A-0001"), nil, stringPtr("docs/decisions/ignored.md"))
	})

	t.Run("target comparison is case-sensitive", func(t *testing.T) {
		result := runRegistryCase(t, []registryADRFix{
			{ID: "A-0001", Path: "docs/decisions/0001-first.md"},
		}, registryDocument("- [A-0001](0001-First.md)"), nil)
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one mismatch", result.Findings, result.Errors)
		}
		assertADRFromFinding(t, result.Findings[0], FindingRegistryEntryTargetMismatch, "docs/decisions/README.md", intPtr(5), stringPtr("A-0001"), nil, stringPtr("docs/decisions/0001-First.md"))
	})

	t.Run("heading rules boundaries and next section", func(t *testing.T) {
		registry := "# Registry\n" +
			"- [A-0001](before-heading-ignored.md)\n" +
			"\n" +
			"##\tСписок ADR\n" +
			"\n" +
			"- [A-0001](0001-first.md)\n" +
			"#NotHeading\n" +
			"- [A-0002](0002-second.md)\n" +
			"### Next section\n" +
			"\n" +
			"- [A-0003](0003-third.md)\n"
		result := runRegistryCase(t, []registryADRFix{
			{ID: "A-0001", Path: "docs/decisions/0001-first.md"},
			{ID: "A-0002", Path: "docs/decisions/0002-second.md"},
			{ID: "A-0003", Path: "docs/decisions/0003-third.md"},
		}, registry, nil)
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one finding", result.Findings, result.Errors)
		}
		assertADRFromFinding(t, result.Findings[0], FindingMissingRegistryEntry, "docs/decisions/README.md", nil, stringPtr("A-0003"), nil, nil)
		if result.Summary.RegistryEntriesChecked != 2 {
			t.Errorf("summary=%+v, want entries=2", result.Summary)
		}
	})

	t.Run("custom entry prefix ignores other lines", func(t *testing.T) {
		registry := "# Registry\n\n## Список ADR\n\n- [A-9999](ignored.md)\n* [A-0001](0001-first.md)\n"
		result := runRegistryCase(t, []registryADRFix{
			{ID: "A-0001", Path: "docs/decisions/0001-first.md"},
		}, registry, func(config map[string]any) {
			config["registries"] = []any{registryDef("docs/decisions/README.md", "Список ADR", "* [")}
		})
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want clean", result)
		}
		if result.Summary.RegistryEntriesChecked != 1 {
			t.Errorf("summary=%+v, want entries=1", result.Summary)
		}
	})

	t.Run("multiple registries each check every declared ADR", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["adrs"] = []any{
			adrDef("A-0001", "docs/decisions/0001-first.md"),
			adrDef("A-0002", "docs/decisions/0002-second.md"),
		}
		config["registries"] = []any{
			registryDef("docs/decisions/README.md", "Список ADR", "- ["),
			registryDef("docs/decisions/INDEX.md", "Index", "- ["),
		}
		writeADRRunProject(t, base, config, map[string]string{
			"docs/decisions/0001-first.md":  adrDocument("A-0001", "принято", ""),
			"docs/decisions/0002-second.md": adrDocument("A-0002", "принято", ""),
			"docs/decisions/README.md":      registryDocument("- [A-0001](0001-first.md)", "- [A-0002](0002-second.md)"),
			"docs/decisions/INDEX.md":       "# ADR Index\n\n## Index\n\n- [A-0001](0001-first.md)\n",
		})
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one missing entry in INDEX.md", result.Findings, result.Errors)
		}
		assertADRFromFinding(t, result.Findings[0], FindingMissingRegistryEntry, "docs/decisions/INDEX.md", nil, stringPtr("A-0002"), nil, nil)
		if result.Summary.RegistriesChecked != 2 || result.Summary.RegistryEntriesChecked != 3 {
			t.Errorf("summary=%+v, want registries=2 entries=3", result.Summary)
		}
	})
}

func TestRegistryFencesDoNotAffectSectionDiscoveryOrBoundaries(t *testing.T) {
	t.Run("section heading inside fence is ignored", func(t *testing.T) {
		registry := "# Registry\n" +
			"```markdown\n" +
			"## Список ADR\n" +
			"- [A-9999](ignored.md)\n" +
			"```\n" +
			"## Список ADR\n" +
			"- [A-0001](0001-first.md)\n"
		result := runRegistryCase(t, []registryADRFix{
			{ID: "A-0001", Path: "docs/decisions/0001-first.md"},
		}, registry, nil)
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want clean", result)
		}
		if result.Summary.RegistryEntriesChecked != 1 {
			t.Errorf("summary=%+v, want one registry entry", result.Summary)
		}
	})

	t.Run("header inside fence does not end section", func(t *testing.T) {
		registry := "# Registry\n" +
			"## Список ADR\n" +
			"- [A-0001](0001-first.md)\n" +
			"~~~markdown\n" +
			"# Next section\n" +
			"- [A-9999](ignored.md)\n" +
			"~~~\n" +
			"- [A-0002](0002-second.md)\n" +
			"## Next section\n" +
			"- [A-9998](also-ignored.md)\n"
		result := runRegistryCase(t, []registryADRFix{
			{ID: "A-0001", Path: "docs/decisions/0001-first.md"},
			{ID: "A-0002", Path: "docs/decisions/0002-second.md"},
		}, registry, nil)
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want clean", result)
		}
		if result.Summary.RegistryEntriesChecked != 2 {
			t.Errorf("summary=%+v, want two registry entries", result.Summary)
		}
	})
}

func TestRegistryStructuralErrors(t *testing.T) {
	invalidUTF8 := []byte{0xff, 0xfe, '\n'}
	cases := []struct {
		name    string
		content []byte
	}{
		{"invalid UTF-8", invalidUTF8},
		{"duplicate section heading", []byte("# R\n\n## Список ADR\n\n## Список ADR\n")},
		{"missing section heading", []byte("# R\n\n## Other\n")},
		{"closing hashes are not stripped", []byte("# R\n\n## Список ADR ##\n")},
		{"leading space is not a heading", []byte("# R\n\n ## Список ADR\n")},
		{"missing heading separator", []byte("# R\n\n##Список ADR\n")},
		{"seven hashes is not a heading", []byte("# R\n\n####### Список ADR\n")},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			base := t.TempDir()
			config := baseRunConfig()
			config["adrs"] = []any{adrDef("A-0001", "docs/decisions/0001-first.md")}
			writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
			writeRunFile(t, base, "docs/decisions/0001-first.md", adrDocument("A-0001", "принято", ""))
			writeRunBytes(t, base, "docs/decisions/README.md", test.content)
			result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
			if err != nil {
				t.Fatalf("Run error: %v", err)
			}
			assertADRErrorShape(t, result)
			if len(result.Errors) != 1 {
				t.Fatalf("errors=%+v, want one registry_invalid", result.Errors)
			}
			assertADRError(t, result.Errors[0], ErrorRegistryInvalid, stringPtr("docs/decisions/README.md"), nil, nil)
		})
	}
}
