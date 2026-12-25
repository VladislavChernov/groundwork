package adrstatus

import (
	"path/filepath"
	"testing"
)

func TestStatusClaimsRules(t *testing.T) {
	t.Run("normalized line satisfies claim", func(t *testing.T) {
		adrs := []adrCase{{ID: "ADR-0001", Status: "принято"}}
		claims := []any{claimDef("ADR-0001", "README.md", "Статус ADR-0001: {status}")}
		for _, content := range []string{
			"Статус ADR-0001: принято\n",
			"Статус ADR-0001: принято",
			"Статус ADR-0001: принято\r\n",
			" \tСтатус ADR-0001: принято\t \r\n",
			"intro\nline\n  Статус ADR-0001: принято  \nmore\n",
		} {
			result := runClaimsCase(t, adrs, claims, map[string]string{"README.md": content})
			if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
				t.Errorf("content=%q findings=%+v errors=%+v, want clean", content, result.Findings, result.Errors)
			}
			if result.Summary.StatusClaimsChecked != 1 {
				t.Errorf("content=%q summary=%+v, want claims=1", content, result.Summary)
			}
		}
	})

	t.Run("stale and missing claims are findings", func(t *testing.T) {
		adrs := []adrCase{{ID: "ADR-0001", Status: "принято"}}
		claims := []any{
			claimDef("ADR-0001", "README.md", "Статус ADR-0001: {status}"),
			claimDef("ADR-0001", "docs/overview.md", "**Статус:** {status}"),
		}
		result := runClaimsCase(t, adrs, claims, map[string]string{
			"README.md":        "Статус ADR-0001: предложено\n",
			"docs/overview.md": "no claim line here\n",
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 2 {
			t.Fatalf("findings=%+v errors=%+v, want two stale_adr_status_claim findings", result.Findings, result.Errors)
		}
		// Sorted by path: README.md before docs/overview.md.
		assertADRFromFinding(t, result.Findings[0], FindingStaleADRStatusClaim, "README.md", nil, stringPtr("ADR-0001"), nil, nil)
		assertADRFromFinding(t, result.Findings[1], FindingStaleADRStatusClaim, "docs/overview.md", nil, stringPtr("ADR-0001"), nil, nil)
		if result.Summary.StatusClaimsChecked != 2 || result.Summary.FindingCount != 2 {
			t.Errorf("summary=%+v, want claims=2 findings=2", result.Summary)
		}
	})

	t.Run("matching line must equal rendered template after trim", func(t *testing.T) {
		adrs := []adrCase{{ID: "ADR-0001", Status: "принято"}}
		claims := []any{claimDef("ADR-0001", "README.md", "Статус ADR-0001: {status}")}
		contents := []string{
			"prefix Статус ADR-0001: принято\n",
			"Статус ADR-0001: принято suffix\n",
			"xСтатус ADR-0001: принято\n",
			"Статус ADR-0001:  принято\n",
			"Статус ADR-0001:\tпринято\n",
			"Статус ADR-0001: принято\u00a0\n",
			"",
		}
		for _, content := range contents {
			result := runClaimsCase(t, adrs, claims, map[string]string{"README.md": content})
			if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
				t.Errorf("content=%q findings=%+v errors=%+v, want one stale claim", content, result.Findings, result.Errors)
			}
		}
	})

	t.Run("template is not trimmed", func(t *testing.T) {
		adrs := []adrCase{{ID: "ADR-0001", Status: "принято"}}
		claims := []any{claimDef("ADR-0001", "README.md", " Статус ADR-0001: {status}")}
		for _, content := range []string{"Статус ADR-0001: принято\n", " Статус ADR-0001: принято\n"} {
			result := runClaimsCase(t, adrs, claims, map[string]string{"README.md": content})
			if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
				t.Errorf("content=%q findings=%+v errors=%+v, want one stale claim because template is not trimmed", content, result.Findings, result.Errors)
			}
		}
		claims = []any{claimDef("ADR-0001", "README.md", "Статус ADR-0001: {status} ")}
		result := runClaimsCase(t, adrs, claims, map[string]string{"README.md": "Статус ADR-0001: принято\n"})
		if result.Status != StatusFindings || len(result.Findings) != 1 {
			t.Errorf("findings=%+v, want one stale claim for template with trailing space", result.Findings)
		}
	})

	t.Run("raw status label is used instead of canonical class", func(t *testing.T) {
		adrs := []adrCase{{ID: "ADR-0001", Status: "заменено", Successors: "ADR-0002"}, {ID: "ADR-0002", Status: "принято"}}
		claims := []any{claimDef("ADR-0001", "README.md", "Статус ADR-0001: {status}")}
		result := runClaimsCase(t, adrs, claims, map[string]string{"README.md": "Статус ADR-0001: superseded\n"})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one stale claim for canonical class text", result.Findings, result.Errors)
		}
		result = runClaimsCase(t, adrs, claims, map[string]string{"README.md": "Статус ADR-0001: заменено\n"})
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("findings=%+v errors=%+v, want clean with raw label", result.Findings, result.Errors)
		}
	})

	t.Run("substitution is literal for dollar and regex-like labels", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		vocabulary := config["status_vocabulary"].(map[string]any)
		vocabulary["принято$1"] = "accepted"
		vocabulary["предложено (v.*)"] = "draft"
		vocabulary["заменено"] = "superseded"
		config["adrs"] = []any{
			adrDef("ADR-0001", "docs/decisions/0001-first.md"),
			adrDef("ADR-0002", "docs/decisions/0002-second.md"),
			adrDef("ADR-0003", "docs/decisions/0003-third.md"),
		}
		config["status_claims"] = []any{
			claimDef("ADR-0001", "README.md", "A: {status}"),
			claimDef("ADR-0002", "README.md", "B: {status}"),
		}
		writeADRRunProject(t, base, config, map[string]string{
			"docs/decisions/0001-first.md":  adrDocument("ADR-0001", "принято$1", ""),
			"docs/decisions/0002-second.md": adrDocument("ADR-0002", "предложено (v.*)", ""),
			"docs/decisions/0003-third.md":  adrDocument("ADR-0003", "принято", ""),
			"docs/decisions/README.md": registryDocument(
				"- [ADR-0001](0001-first.md)",
				"- [ADR-0002](0002-second.md)",
				"- [ADR-0003](0003-third.md)",
			),
			"README.md": "A: принято$1\nB: предложено (v.*)\n",
		})
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("findings=%+v errors=%+v, want clean literal substitution", result.Findings, result.Errors)
		}

		// A line produced by regex/dollar expansion instead of literal text must not match.
		writeRunFile(t, base, "README.md", "A: принято\nB: предложено (v123)\n")
		result, err = Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 2 {
			t.Fatalf("findings=%+v errors=%+v, want two stale claims without regex expansion", result.Findings, result.Errors)
		}
	})

	t.Run("invalid UTF-8 claim file is a stale claim not an error", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["adrs"] = []any{adrDef("ADR-0001", "docs/decisions/0001-first.md")}
		config["status_claims"] = []any{claimDef("ADR-0001", "README.md", "Статус: {status}")}
		writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
		writeRunFile(t, base, "docs/decisions/0001-first.md", adrDocument("ADR-0001", "принято", ""))
		writeRunFile(t, base, "docs/decisions/README.md", registryDocument("- [ADR-0001](0001-first.md)"))
		writeRunBytes(t, base, "README.md", []byte("Статус: \xff\xfe\n"))
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one stale claim and no preflight error", result.Findings, result.Errors)
		}
		assertADRFromFinding(t, result.Findings[0], FindingStaleADRStatusClaim, "README.md", nil, stringPtr("ADR-0001"), nil, nil)
	})

	t.Run("several claims can share a file and an ADR document", func(t *testing.T) {
		adrs := []adrCase{{ID: "ADR-0001", Status: "принято"}, {ID: "ADR-0002", Status: "предложено"}}
		claims := []any{
			claimDef("ADR-0001", "README.md", "A: {status}"),
			claimDef("ADR-0002", "README.md", "B: {status}"),
			claimDef("ADR-0001", "docs/decisions/0001-first.md", "Self: {status}"),
		}
		result := runClaimsCase(t, adrs, claims, map[string]string{
			"README.md":                    "A: принято\nB: предложено\n",
			"docs/decisions/0001-first.md": "# ADR-0001\n\n**Статус:** принято\nSelf: принято\n",
		})
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("findings=%+v errors=%+v, want clean", result.Findings, result.Errors)
		}
		if result.Summary.StatusClaimsChecked != 3 || result.Summary.ADRsChecked != 2 {
			t.Errorf("summary=%+v, want claims=3 adrs=2", result.Summary)
		}
	})

	t.Run("claim file is counted as declared input", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["status_claims"] = []any{claimDef("ADR-0001", "missing-claim.md", "Status: {status}")}
		writeADRRunProject(t, base, config, map[string]string{
			"docs/decisions/0001-first.md":  adrDocument("ADR-0001", "принято", ""),
			"docs/decisions/0002-second.md": adrDocument("ADR-0002", "принято", ""),
			"docs/decisions/README.md":      registryDocument("- [ADR-0001](0001-first.md)", "- [ADR-0002](0002-second.md)"),
		})
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one input_unreadable", result.Errors)
		}
		assertADRError(t, result.Errors[0], ErrorInputUnreadable, stringPtr("missing-claim.md"), nil, nil)
	})
}
