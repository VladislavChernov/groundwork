package adrstatus

import (
	"path/filepath"
	"testing"
)

func TestADRParsingRules(t *testing.T) {
	t.Run("CRLF and surrounding whitespace are accepted", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["adrs"] = []any{
			adrDef("ADR-0001", "docs/decisions/0001-first.md"),
			adrDef("ADR-0002", "docs/decisions/0002-second.md"),
			adrDef("ADR-0003", "docs/decisions/0003-third.md"),
		}
		writeADRRunProject(t, base, config, map[string]string{
			"docs/decisions/0001-first.md":  "# ADR-0001\r\n\r\n \t**Статус:**\tзаменено \t\r\n\t**Заменён:**\tADR-0002 , \tADR-0003\t\r\n",
			"docs/decisions/0002-second.md": "# ADR-0002\r\n\r\n**Статус:** принято\r\n",
			"docs/decisions/0003-third.md":  "# ADR-0003\r\n\r\n**Статус:** принято\r\n",
			"docs/decisions/README.md": registryDocument(
				"- [ADR-0001](0001-first.md)",
				"- [ADR-0002](0002-second.md)",
				"- [ADR-0003](0003-third.md)",
			),
		})
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want clean", result)
		}
		if result.Summary.SupersededADRsChecked != 1 || result.Summary.SupersessionLinksChecked != 2 {
			t.Errorf("summary=%+v, want one superseded ADR and two links", result.Summary)
		}
	})

	t.Run("status prefix must start the trimmed line", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["adrs"] = []any{adrDef("ADR-0001", "docs/decisions/0001-first.md")}
		writeADRRunProject(t, base, config, map[string]string{
			"docs/decisions/0001-first.md": "# ADR-0001\n\nText **Статус:** принято\n",
			"docs/decisions/README.md":     registryDocument("- [ADR-0001](0001-first.md)"),
		})
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one", result.Errors)
		}
		assertADRError(t, result.Errors[0], ErrorADRDocumentInvalid, stringPtr("docs/decisions/0001-first.md"), nil, stringPtr("ADR-0001"))
	})

	t.Run("only one trailing CR is removed from each line", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["adrs"] = []any{adrDef("ADR-0001", "docs/decisions/0001-first.md")}
		writeADRRunProject(t, base, config, map[string]string{
			"docs/decisions/0001-first.md": "# ADR-0001\n\n**Статус:** принято\r\r\n",
			"docs/decisions/README.md":     registryDocument("- [ADR-0001](0001-first.md)"),
		})
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one", result.Errors)
		}
		assertADRError(t, result.Errors[0], ErrorUnknownADRStatus, stringPtr("docs/decisions/0001-first.md"), intPtr(3), stringPtr("ADR-0001"))
	})

	t.Run("status label comparison is exact and case-sensitive", func(t *testing.T) {
		cases := []struct {
			name  string
			label string
		}{
			{"capitalized", "Принято"},
			{"trailing non-breaking space", "принято\u00a0"},
			{"leading non-breaking space", "\u00a0принято"},
		}
		for _, test := range cases {
			t.Run(test.name, func(t *testing.T) {
				base := t.TempDir()
				config := baseRunConfig()
				config["adrs"] = []any{adrDef("ADR-0001", "docs/decisions/0001-first.md")}
				writeADRRunProject(t, base, config, map[string]string{
					"docs/decisions/0001-first.md": "# ADR-0001\n\n**Статус:** " + test.label + "\n",
					"docs/decisions/README.md":     registryDocument("- [ADR-0001](0001-first.md)"),
				})
				result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
				if err != nil {
					t.Fatalf("Run error: %v", err)
				}
				assertADRErrorShape(t, result)
				if len(result.Errors) != 1 {
					t.Fatalf("errors=%+v, want one unknown_adr_status", result.Errors)
				}
				assertADRError(t, result.Errors[0], ErrorUnknownADRStatus, stringPtr("docs/decisions/0001-first.md"), intPtr(3), stringPtr("ADR-0001"))
			})
		}
	})

	t.Run("invalid UTF-8 ADR gives one error without further parsing", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["adrs"] = []any{adrDef("ADR-0001", "docs/decisions/0001-first.md")}
		writeRunJSON(t, filepath.Join(base, ".groundwork", "adr-status.json"), config)
		writeRunBytes(t, base, "docs/decisions/0001-first.md", []byte{0xff, 0xfe, '\n', 'x'})
		writeRunFile(t, base, "docs/decisions/README.md", registryDocument("- [ADR-0001](0001-first.md)"))
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 1 {
			t.Fatalf("errors=%+v, want one", result.Errors)
		}
		assertADRError(t, result.Errors[0], ErrorADRDocumentInvalid, stringPtr("docs/decisions/0001-first.md"), nil, stringPtr("ADR-0001"))
	})

	t.Run("all ADR errors are collected across documents and fields", func(t *testing.T) {
		base := t.TempDir()
		config := baseRunConfig()
		config["adrs"] = []any{
			adrDef("ADR-0001", "docs/decisions/0001-first.md"),
			adrDef("ADR-0002", "docs/decisions/0002-second.md"),
			adrDef("ADR-0003", "docs/decisions/0003-third.md"),
		}
		writeADRRunProject(t, base, config, map[string]string{
			"docs/decisions/0001-first.md":  "# ADR-0001\n**Заменён:** ADR-0001,,ADR-0002\n",
			"docs/decisions/0002-second.md": "# ADR-0002\n\n**Статус:** принято\n**Статус:** принято\n**Заменён:** ADR-0001\n**Заменён:** ADR-0003\n",
			"docs/decisions/0003-third.md":  "# ADR-0003\n\n**Статус:** архивировано\n",
			"docs/decisions/README.md": registryDocument(
				"- [ADR-0001](0001-first.md)",
				"- [ADR-0002](0002-second.md)",
				"- [ADR-0003](0003-third.md)",
			),
		})
		result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
		assertADRErrorShape(t, result)
		if len(result.Errors) != 5 {
			t.Fatalf("errors=%+v, want 5", result.Errors)
		}
		invalid := ErrorADRDocumentInvalid
		assertADRError(t, result.Errors[0], invalid, stringPtr("docs/decisions/0001-first.md"), nil, stringPtr("ADR-0001"))
		assertADRError(t, result.Errors[1], invalid, stringPtr("docs/decisions/0001-first.md"), intPtr(2), stringPtr("ADR-0001"))
		assertADRError(t, result.Errors[2], invalid, stringPtr("docs/decisions/0002-second.md"), nil, stringPtr("ADR-0002"))
		assertADRError(t, result.Errors[3], invalid, stringPtr("docs/decisions/0002-second.md"), intPtr(6), stringPtr("ADR-0002"))
		assertADRError(t, result.Errors[4], ErrorUnknownADRStatus, stringPtr("docs/decisions/0003-third.md"), intPtr(3), stringPtr("ADR-0003"))
	})
}

func TestParsedADRFromDocument(t *testing.T) {
	config, configErr := parseConfig(encodeConfigMap(t, validConfigMap()))
	if configErr != nil {
		t.Fatalf("parseConfig validConfigMap: %v", configErr)
	}

	t.Run("valid document with CRLF and tabs", func(t *testing.T) {
		data := []byte("# ADR-0001\r\n\r\n \t**Статус:**\tзаменено \t\r\n\t**Заменён:**\tADR-0002 , \tADR-0003\t\r\n")
		parsed, errorsList := parsedADRFromDocument(ADR{ID: "ADR-0001", Path: "docs/decisions/0001-first.md"}, data, config)
		if len(errorsList) != 0 {
			t.Fatalf("errors=%+v, want none", errorsList)
		}
		if parsed.Class != ClassSuperseded || parsed.RawStatus != "заменено" || parsed.SuccessorLine != 4 {
			t.Errorf("parsed=%+v, want superseded/заменено/line 4", parsed)
		}
		if len(parsed.Successors) != 2 || parsed.Successors[0] != "ADR-0002" || parsed.Successors[1] != "ADR-0003" {
			t.Errorf("successors=%#v, want [ADR-0002 ADR-0003]", parsed.Successors)
		}
	})

	t.Run("accepted and draft classes", func(t *testing.T) {
		for label, wantClass := range map[string]ADRClass{
			"принято":    ClassAccepted,
			"предложено": ClassDraft,
			"зАменено":   "",
		} {
			parsed, errorsList := parsedADRFromDocument(ADR{ID: "ADR-0001", Path: "a.md"}, []byte("# A\n\n**Статус:** "+label+"\n"), config)
			if wantClass == "" {
				if len(errorsList) != 1 || errorsList[0].Kind != ErrorUnknownADRStatus {
					t.Errorf("label %q errors=%+v, want one unknown_adr_status", label, errorsList)
				}
				continue
			}
			if len(errorsList) != 0 || parsed.Class != wantClass || parsed.RawStatus != label {
				t.Errorf("label %q parsed=%+v errors=%+v, want class %q", label, parsed, errorsList, wantClass)
			}
		}
	})

	t.Run("empty label maps to the status line", func(t *testing.T) {
		_, errorsList := parsedADRFromDocument(ADR{ID: "ADR-0001", Path: "a.md"}, []byte("# A\n\n**Статус:**  \t\n"), config)
		if len(errorsList) != 1 {
			t.Fatalf("errors=%+v, want one", errorsList)
		}
		assertADRError(t, errorsList[0], ErrorADRDocumentInvalid, stringPtr("a.md"), intPtr(3), stringPtr("ADR-0001"))
	})

	t.Run("missing and multiple status lines have null line", func(t *testing.T) {
		cases := [][]byte{
			[]byte("# A\n\nno status\n"),
			[]byte("# A\n\n**Статус:** принято\n**Статус:** предложено\n"),
		}
		for _, data := range cases {
			_, errorsList := parsedADRFromDocument(ADR{ID: "ADR-0001", Path: "a.md"}, data, config)
			if len(errorsList) != 1 {
				t.Fatalf("data=%q errors=%+v, want one", data, errorsList)
			}
			assertADRError(t, errorsList[0], ErrorADRDocumentInvalid, stringPtr("a.md"), nil, stringPtr("ADR-0001"))
		}
	})

	t.Run("successor list errors map to the successor line", func(t *testing.T) {
		cases := []struct {
			name       string
			successors string
		}{
			{"empty", ""},
			{"empty element", "ADR-0001,,ADR-0002"},
			{"malformed element", "ADR-0001,AD R-0002"},
			{"duplicate element", "ADR-0001,ADR-0001"},
		}
		for _, test := range cases {
			t.Run(test.name, func(t *testing.T) {
				data := []byte("# A\n\n**Статус:** принято\n**Заменён:** " + test.successors + "\n")
				_, errorsList := parsedADRFromDocument(ADR{ID: "ADR-0001", Path: "a.md"}, data, config)
				if len(errorsList) != 1 {
					t.Fatalf("errors=%+v, want one", errorsList)
				}
				assertADRError(t, errorsList[0], ErrorADRDocumentInvalid, stringPtr("a.md"), intPtr(4), stringPtr("ADR-0001"))
			})
		}
	})

	t.Run("multiple successor lines map to the second line", func(t *testing.T) {
		data := []byte("# A\n\n**Статус:** принято\n**Заменён:** ADR-0002\n**Заменён:** ADR-0003\n")
		_, errorsList := parsedADRFromDocument(ADR{ID: "ADR-0001", Path: "a.md"}, data, config)
		if len(errorsList) != 1 {
			t.Fatalf("errors=%+v, want one", errorsList)
		}
		assertADRError(t, errorsList[0], ErrorADRDocumentInvalid, stringPtr("a.md"), intPtr(5), stringPtr("ADR-0001"))
	})

	t.Run("status and successor errors are independent and collected together", func(t *testing.T) {
		data := []byte("# A\n**Заменён:** ADR-0001,,ADR-0002\n")
		_, errorsList := parsedADRFromDocument(ADR{ID: "ADR-0001", Path: "a.md"}, data, config)
		if len(errorsList) != 2 {
			t.Fatalf("errors=%+v, want two", errorsList)
		}
		assertADRError(t, errorsList[0], ErrorADRDocumentInvalid, stringPtr("a.md"), nil, stringPtr("ADR-0001"))
		assertADRError(t, errorsList[1], ErrorADRDocumentInvalid, stringPtr("a.md"), intPtr(2), stringPtr("ADR-0001"))

		data = []byte("# A\n\n**Статус:** принято\n**Статус:** предложено\n**Заменён:** ADR-0002\n**Заменён:** ADR-0003\n")
		_, errorsList = parsedADRFromDocument(ADR{ID: "ADR-0001", Path: "a.md"}, data, config)
		if len(errorsList) != 2 {
			t.Fatalf("errors=%+v, want two", errorsList)
		}
		assertADRError(t, errorsList[0], ErrorADRDocumentInvalid, stringPtr("a.md"), nil, stringPtr("ADR-0001"))
		assertADRError(t, errorsList[1], ErrorADRDocumentInvalid, stringPtr("a.md"), intPtr(6), stringPtr("ADR-0001"))
	})
}
