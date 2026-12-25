package adrstatus

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validConfigMap() map[string]any {
	return map[string]any{
		"schema_version":       ConfigSchemaVersion,
		"root":                 "..",
		"status_prefix":        "**Статус:**",
		"superseded_by_prefix": "**Заменён:**",
		"status_vocabulary": map[string]any{
			"принято":    "accepted",
			"предложено": "draft",
			"заменено":   "superseded",
		},
		"adrs": []any{
			map[string]any{"id": "ADR-0001", "path": "docs/decisions/0001-first.md"},
			map[string]any{"id": "ADR-0002", "path": "docs/decisions/0002-second.md"},
		},
		"registries": []any{
			map[string]any{"path": "docs/decisions/README.md", "section": "Список ADR", "entry_prefix": "- ["},
		},
		"status_claims": []any{
			map[string]any{"adr_id": "ADR-0001", "path": "README.md", "template": "Current status: {status}"},
		},
	}
}

func cloneConfigMap(t *testing.T, value map[string]any) map[string]any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal config template: %v", err)
	}
	var clone map[string]any
	if err := json.Unmarshal(data, &clone); err != nil {
		t.Fatalf("unmarshal config clone: %v", err)
	}
	return clone
}

func encodeConfigMap(t *testing.T, value map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	return data
}

func TestParseConfigValidDocuments(t *testing.T) {
	t.Run("full config", func(t *testing.T) {
		config, err := parseConfig(encodeConfigMap(t, validConfigMap()))
		if err != nil {
			t.Fatalf("parseConfig returned error: %v", err)
		}
		if config.SchemaVersion != ConfigSchemaVersion || config.Root != ".." ||
			config.StatusPrefix != "**Статус:**" || config.SupersededByPrefix != "**Заменён:**" {
			t.Errorf("unexpected config header: %+v", config)
		}
		if len(config.ADRs) != 2 || len(config.Registries) != 1 || len(config.StatusClaims) != 1 {
			t.Errorf("unexpected item counts: %+v", config)
		}
		if config.StatusVocabulary["принято"] != ClassAccepted ||
			config.StatusVocabulary["предложено"] != ClassDraft ||
			config.StatusVocabulary["заменено"] != ClassSuperseded {
			t.Errorf("unexpected vocabulary: %+v", config.StatusVocabulary)
		}
	})

	t.Run("empty registries and claims are allowed", func(t *testing.T) {
		value := validConfigMap()
		value["registries"] = []any{}
		value["status_claims"] = []any{}
		value["root"] = "a/../b"
		if _, err := parseConfig(encodeConfigMap(t, value)); err != nil {
			t.Fatalf("parseConfig returned error: %v", err)
		}
	})

	t.Run("dot root and all class labels", func(t *testing.T) {
		value := validConfigMap()
		value["root"] = "."
		value["status_vocabulary"] = map[string]any{
			"d1": "draft", "d2": "draft",
			"a1": "accepted",
			"s1": "superseded",
		}
		if _, err := parseConfig(encodeConfigMap(t, value)); err != nil {
			t.Fatalf("parseConfig returned error: %v", err)
		}
	})

	t.Run("fixture configs parse", func(t *testing.T) {
		names := []string{"clean", "claims", "supersession", "registry", "status", "errors", "missing-input"}
		for _, name := range names {
			data, err := os.ReadFile(filepath.Join("testdata", name, ".groundwork", "adr-status.json"))
			if err != nil {
				t.Fatalf("read %s config: %v", name, err)
			}
			if _, err := parseConfig(data); err != nil {
				t.Errorf("%s config returned error: %v", name, err)
			}
		}
	})
}

func TestParseConfigRawDocumentErrors(t *testing.T) {
	valid := encodeConfigMap(t, validConfigMap())
	cases := []struct {
		name    string
		data    []byte
		message string
	}{
		{"empty", []byte(""), "single JSON object"},
		{"array", []byte("[]"), "single JSON object"},
		{"invalid UTF-8", []byte{0xff, 0xfe}, "valid UTF-8"},
		{"BOM", append([]byte{0xEF, 0xBB, 0xBF}, valid...), "BOM"},
		{"trailing garbage", append(append([]byte{}, valid...), []byte(" {}")...), "trailing data"},
		{"invalid JSON", []byte("{invalid"), "not valid JSON"},
		{"duplicate top-level member", []byte(`{"schema_version":"groundwork-adr-status-config-v1","schema_version":"groundwork-adr-status-config-v1"}`), "duplicate object member"},
		{"duplicate nested member", []byte(`{"status_vocabulary":{"a":"draft","a":"accepted"}}`), "duplicate object member"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, err := parseConfig(test.data)
			if err == nil {
				t.Fatal("parseConfig succeeded, want error")
			}
			if !strings.Contains(err.Error(), test.message) {
				t.Errorf("error = %q, want substring %q", err.Error(), test.message)
			}
		})
	}
}

func TestParseConfigRejectsInvalidFields(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, value map[string]any)
	}{
		{"schema_version wrong", func(t *testing.T, v map[string]any) { v["schema_version"] = "v2" }},
		{"schema_version wrong type", func(t *testing.T, v map[string]any) { v["schema_version"] = 1 }},
		{"missing field", func(t *testing.T, v map[string]any) { delete(v, "status_claims") }},
		{"unknown field", func(t *testing.T, v map[string]any) { v["extra"] = true }},
		{"root empty", func(t *testing.T, v map[string]any) { v["root"] = "" }},
		{"root absolute", func(t *testing.T, v map[string]any) { v["root"] = "/abs" }},
		{"root drive", func(t *testing.T, v map[string]any) { v["root"] = "C:/project" }},
		{"root backslash", func(t *testing.T, v map[string]any) { v["root"] = `a\b` }},
		{"root empty segment", func(t *testing.T, v map[string]any) { v["root"] = "a//b" }},
		{"root NUL", func(t *testing.T, v map[string]any) { v["root"] = "a\x00b" }},
		{"root wrong type", func(t *testing.T, v map[string]any) { v["root"] = 5 }},
		{"status_prefix empty", func(t *testing.T, v map[string]any) { v["status_prefix"] = "" }},
		{"status_prefix leading space", func(t *testing.T, v map[string]any) { v["status_prefix"] = " Status:" }},
		{"status_prefix trailing tab", func(t *testing.T, v map[string]any) { v["status_prefix"] = "Status:\t" }},
		{"status_prefix CR", func(t *testing.T, v map[string]any) { v["status_prefix"] = "Status:\r" }},
		{"status_prefix LF", func(t *testing.T, v map[string]any) { v["status_prefix"] = "Status:\n" }},
		{"status_prefix NUL", func(t *testing.T, v map[string]any) { v["status_prefix"] = "Status:\x00" }},
		{"superseded prefix empty", func(t *testing.T, v map[string]any) { v["superseded_by_prefix"] = "" }},
		{"superseded prefix spaces", func(t *testing.T, v map[string]any) { v["superseded_by_prefix"] = " Superseded:" }},
		{"prefixes equal", func(t *testing.T, v map[string]any) { v["superseded_by_prefix"] = v["status_prefix"] }},
		{"status prefix of superseded", func(t *testing.T, v map[string]any) { v["superseded_by_prefix"] = "**Статус:**x" }},
		{"superseded prefix of status", func(t *testing.T, v map[string]any) { v["status_prefix"] = "**Заменён:**x" }},
		{"vocabulary not object", func(t *testing.T, v map[string]any) { v["status_vocabulary"] = []any{} }},
		{"vocabulary empty", func(t *testing.T, v map[string]any) { v["status_vocabulary"] = map[string]any{} }},
		{"vocabulary missing draft", func(t *testing.T, v map[string]any) {
			delete(v["status_vocabulary"].(map[string]any), "предложено")
		}},
		{"vocabulary missing accepted", func(t *testing.T, v map[string]any) {
			delete(v["status_vocabulary"].(map[string]any), "принято")
		}},
		{"vocabulary missing superseded", func(t *testing.T, v map[string]any) {
			delete(v["status_vocabulary"].(map[string]any), "заменено")
		}},
		{"vocabulary bad class", func(t *testing.T, v map[string]any) {
			v["status_vocabulary"].(map[string]any)["принято"] = "approved"
		}},
		{"vocabulary bad class type", func(t *testing.T, v map[string]any) {
			v["status_vocabulary"].(map[string]any)["принято"] = 1
		}},
		{"vocabulary label leading space", func(t *testing.T, v map[string]any) {
			vocab := v["status_vocabulary"].(map[string]any)
			vocab[" принято"] = vocab["принято"]
			delete(vocab, "принято")
		}},
		{"vocabulary label trailing tab", func(t *testing.T, v map[string]any) {
			vocab := v["status_vocabulary"].(map[string]any)
			vocab["принято\t"] = vocab["принято"]
			delete(vocab, "принято")
		}},
		{"vocabulary label CR", func(t *testing.T, v map[string]any) {
			vocab := v["status_vocabulary"].(map[string]any)
			vocab["принято\r"] = vocab["принято"]
			delete(vocab, "принято")
		}},
		{"adrs not array", func(t *testing.T, v map[string]any) { v["adrs"] = map[string]any{} }},
		{"adrs empty", func(t *testing.T, v map[string]any) { v["adrs"] = []any{} }},
		{"adr not object", func(t *testing.T, v map[string]any) { v["adrs"] = []any{"ADR-0001"} }},
		{"adr missing field", func(t *testing.T, v map[string]any) { v["adrs"] = []any{map[string]any{"id": "ADR-0001"}} }},
		{"adr unknown field", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": "a.md", "extra": 1}}
		}},
		{"adr id empty", func(t *testing.T, v map[string]any) { v["adrs"] = []any{map[string]any{"id": "", "path": "a.md"}} }},
		{"adr id leading dot", func(t *testing.T, v map[string]any) { v["adrs"] = []any{map[string]any{"id": ".ADR", "path": "a.md"}} }},
		{"adr id leading hyphen", func(t *testing.T, v map[string]any) { v["adrs"] = []any{map[string]any{"id": "-ADR", "path": "a.md"}} }},
		{"adr id space", func(t *testing.T, v map[string]any) { v["adrs"] = []any{map[string]any{"id": "ADR 1", "path": "a.md"}} }},
		{"adr id slash", func(t *testing.T, v map[string]any) { v["adrs"] = []any{map[string]any{"id": "ADR/1", "path": "a.md"}} }},
		{"adr id non-ascii", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-Ä", "path": "a.md"}}
		}},
		{"adr duplicate id", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{
				map[string]any{"id": "ADR-0001", "path": "a.md"},
				map[string]any{"id": "ADR-0001", "path": "b.md"},
			}
		}},
		{"adr id is case-sensitive", func(t *testing.T, v map[string]any) {
			// Different case must be accepted as a distinct id.
			v["adrs"] = []any{
				map[string]any{"id": "ADR-0001", "path": "a.md"},
				map[string]any{"id": "adr-0001", "path": "b.md"},
			}
		}},
		{"adr duplicate path", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{
				map[string]any{"id": "ADR-0001", "path": "a.md"},
				map[string]any{"id": "ADR-0002", "path": "a.md"},
			}
		}},
		{"adr path leading slash", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": "/a.md"}}
		}},
		{"adr path trailing slash", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": "a.md/"}}
		}},
		{"adr path double slash", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": "a//b.md"}}
		}},
		{"adr path dot", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": "a/./b.md"}}
		}},
		{"adr path dotdot", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": "a/../b.md"}}
		}},
		{"adr path backslash", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": `a\b.md`}}
		}},
		{"adr path drive", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": "C:/a.md"}}
		}},
		{"adr path NUL", func(t *testing.T, v map[string]any) {
			v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": "a\x00b.md"}}
		}},
		{"adr path wrong type", func(t *testing.T, v map[string]any) { v["adrs"] = []any{map[string]any{"id": "ADR-0001", "path": 1}} }},
		{"registries not array", func(t *testing.T, v map[string]any) { v["registries"] = "x" }},
		{"registry not object", func(t *testing.T, v map[string]any) { v["registries"] = []any{"x"} }},
		{"registry missing field", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{map[string]any{"path": "a.md", "section": "S"}}
		}},
		{"registry unknown field", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{map[string]any{"path": "a.md", "section": "S", "entry_prefix": "- ", "extra": true}}
		}},
		{"registry path bad", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{map[string]any{"path": "../a.md", "section": "S", "entry_prefix": "- "}}
		}},
		{"registry section empty", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{map[string]any{"path": "a.md", "section": "", "entry_prefix": "- "}}
		}},
		{"registry section whitespace", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{map[string]any{"path": "a.md", "section": " \t ", "entry_prefix": "- "}}
		}},
		{"registry section CR", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{map[string]any{"path": "a.md", "section": "S\r", "entry_prefix": "- "}}
		}},
		{"registry entry_prefix empty", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{map[string]any{"path": "a.md", "section": "S", "entry_prefix": ""}}
		}},
		{"registry entry_prefix leading space", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{map[string]any{"path": "a.md", "section": "S", "entry_prefix": " - "}}
		}},
		{"registry entry_prefix trailing tab", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{map[string]any{"path": "a.md", "section": "S", "entry_prefix": "- \t"}}
		}},
		{"registry duplicate path section", func(t *testing.T, v map[string]any) {
			v["registries"] = []any{
				map[string]any{"path": "a.md", "section": "S", "entry_prefix": "- "},
				map[string]any{"path": "a.md", "section": "S", "entry_prefix": "* "},
			}
		}},
		{"status_claims not array", func(t *testing.T, v map[string]any) { v["status_claims"] = map[string]any{} }},
		{"claim not object", func(t *testing.T, v map[string]any) { v["status_claims"] = []any{"x"} }},
		{"claim missing field", func(t *testing.T, v map[string]any) {
			v["status_claims"] = []any{map[string]any{"adr_id": "ADR-0001", "path": "a.md"}}
		}},
		{"claim unknown field", func(t *testing.T, v map[string]any) {
			v["status_claims"] = []any{map[string]any{"adr_id": "ADR-0001", "path": "a.md", "template": "{status}", "extra": 1}}
		}},
		{"claim unknown adr_id", func(t *testing.T, v map[string]any) {
			v["status_claims"] = []any{map[string]any{"adr_id": "ADR-9999", "path": "a.md", "template": "{status}"}}
		}},
		{"claim bad path", func(t *testing.T, v map[string]any) {
			v["status_claims"] = []any{map[string]any{"adr_id": "ADR-0001", "path": "/a.md", "template": "{status}"}}
		}},
		{"claim empty template", func(t *testing.T, v map[string]any) {
			v["status_claims"] = []any{map[string]any{"adr_id": "ADR-0001", "path": "a.md", "template": ""}}
		}},
		{"claim template no placeholder", func(t *testing.T, v map[string]any) {
			v["status_claims"] = []any{map[string]any{"adr_id": "ADR-0001", "path": "a.md", "template": "status"}}
		}},
		{"claim template two placeholders", func(t *testing.T, v map[string]any) {
			v["status_claims"] = []any{map[string]any{"adr_id": "ADR-0001", "path": "a.md", "template": "{status} {status}"}}
		}},
		{"claim template LF", func(t *testing.T, v map[string]any) {
			v["status_claims"] = []any{map[string]any{"adr_id": "ADR-0001", "path": "a.md", "template": "{status}\n"}}
		}},
		{"claim duplicate triple", func(t *testing.T, v map[string]any) {
			claim := map[string]any{"adr_id": "ADR-0001", "path": "a.md", "template": "{status}"}
			v["status_claims"] = []any{claim, map[string]any{"adr_id": "ADR-0001", "path": "a.md", "template": "{status}"}}
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			value := cloneConfigMap(t, validConfigMap())
			test.mutate(t, value)
			data := encodeConfigMap(t, value)
			config, err := parseConfig(data)
			if test.name == "adr id is case-sensitive" {
				if err != nil {
					t.Fatalf("parseConfig returned error for distinct case ids: %v", err)
				}
				if len(config.ADRs) != 2 {
					t.Fatalf("adrs=%+v, want two entries", config.ADRs)
				}
				return
			}
			if err == nil {
				t.Fatal("parseConfig succeeded, want error")
			}
		})
	}
}

func TestParseConfigVocabularyErrorIsDeterministic(t *testing.T) {
	value := validConfigMap()
	value["status_vocabulary"] = map[string]any{
		"z bad":  "accepted",
		"a bad ": "draft",
		"b\t":    "superseded",
	}
	data := encodeConfigMap(t, value)
	first, err := parseConfig(data)
	if err == nil {
		t.Fatalf("parseConfig succeeded, want error: %+v", first)
	}
	for index := 0; index < 20; index++ {
		_, again := parseConfig(bytes.Clone(data))
		if again == nil || again.Error() != err.Error() {
			t.Fatalf("iteration %d error = %v, want %q", index, again, err.Error())
		}
	}
}
