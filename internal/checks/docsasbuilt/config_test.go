package docsasbuilt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validConfigMap() map[string]any {
	return map[string]any{
		"schema_version":  ConfigSchemaVersion,
		"root":            "..",
		"documents":       []any{"docs/guide.md", "docs/second.md"},
		"source_suffixes": []any{".go", ".sh"},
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
		if config.SchemaVersion != ConfigSchemaVersion || config.Root != ".." {
			t.Errorf("unexpected config header: %+v", config)
		}
		if len(config.Documents) != 2 || config.Documents[0] != "docs/guide.md" || config.Documents[1] != "docs/second.md" {
			t.Errorf("unexpected documents: %+v", config.Documents)
		}
		if len(config.SourceSuffixes) != 2 || config.SourceSuffixes[0] != ".go" || config.SourceSuffixes[1] != ".sh" {
			t.Errorf("unexpected source_suffixes: %+v", config.SourceSuffixes)
		}
	})

	t.Run("root dot and dotdot segments are allowed", func(t *testing.T) {
		for _, root := range []string{".", "..", "./project", "a/../b", "../project", "a/./b"} {
			value := validConfigMap()
			value["root"] = root
			if _, err := parseConfig(encodeConfigMap(t, value)); err != nil {
				t.Errorf("parseConfig(root=%q) error: %v", root, err)
			}
		}
	})

	t.Run("case-sensitive distinct values and literal glob characters", func(t *testing.T) {
		value := validConfigMap()
		value["documents"] = []any{"docs/A.md", "docs/a.md", "docs/[ab]+.md", "docs/file?.md"}
		value["source_suffixes"] = []any{".go", ".GO", ".tar.gz", "._-"}
		if _, err := parseConfig(encodeConfigMap(t, value)); err != nil {
			t.Errorf("parseConfig returned error: %v", err)
		}
	})

	t.Run("surrounding whitespace is allowed", func(t *testing.T) {
		data := append([]byte(" \n\t"), encodeConfigMap(t, validConfigMap())...)
		data = append(data, []byte("\r\n ")...)
		if _, err := parseConfig(data); err != nil {
			t.Errorf("parseConfig returned error: %v", err)
		}
	})

	t.Run("fixture configs parse", func(t *testing.T) {
		names := []string{"clean", "findings", "errors"}
		for _, name := range names {
			data, err := os.ReadFile(filepath.Join("testdata", name, ".groundwork", "docs-asbuilt.json"))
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
		{"whitespace", []byte(" \n\t"), "single JSON object"},
		{"array", []byte("[]"), "single JSON object"},
		{"string", []byte(`"text"`), "single JSON object"},
		{"null", []byte("null"), "single JSON object"},
		{"invalid UTF-8", []byte{0xff, 0xfe}, "valid UTF-8"},
		{"BOM", append([]byte{0xEF, 0xBB, 0xBF}, valid...), "BOM"},
		{"trailing garbage", append(append([]byte{}, valid...), []byte(" {}")...), "trailing data"},
		{"trailing token", append(append([]byte{}, valid...), []byte("true")...), "trailing data"},
		{"invalid JSON", []byte("{invalid"), "not valid JSON"},
		{"truncated object", []byte(`{"schema_version":"groundwork-docs-asbuilt-config-v1"`), "not valid JSON"},
		{"duplicate top-level member", []byte(`{"schema_version":"groundwork-docs-asbuilt-config-v1","schema_version":"groundwork-docs-asbuilt-config-v1"}`), "duplicate object member"},
		{"duplicate escaped member", []byte(`{"root":"a","\u0072oot":"b"}`), "duplicate object member"},
		{"duplicate nested member in array object", []byte(`{"schema_version":"groundwork-docs-asbuilt-config-v1","root":"..","documents":[{"a":1,"a":2}],"source_suffixes":[".go"]}`), "duplicate object member"},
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
		{"missing schema_version", func(t *testing.T, v map[string]any) { delete(v, "schema_version") }},
		{"missing root", func(t *testing.T, v map[string]any) { delete(v, "root") }},
		{"missing documents", func(t *testing.T, v map[string]any) { delete(v, "documents") }},
		{"missing source_suffixes", func(t *testing.T, v map[string]any) { delete(v, "source_suffixes") }},
		{"unknown field", func(t *testing.T, v map[string]any) { v["extra"] = true }},
		{"schema_version wrong", func(t *testing.T, v map[string]any) { v["schema_version"] = "groundwork-docs-asbuilt-config-v2" }},
		{"schema_version empty", func(t *testing.T, v map[string]any) { v["schema_version"] = "" }},
		{"schema_version wrong type number", func(t *testing.T, v map[string]any) { v["schema_version"] = 1 }},
		{"schema_version null", func(t *testing.T, v map[string]any) { v["schema_version"] = nil }},
		{"root empty", func(t *testing.T, v map[string]any) { v["root"] = "" }},
		{"root absolute", func(t *testing.T, v map[string]any) { v["root"] = "/abs" }},
		{"root drive", func(t *testing.T, v map[string]any) { v["root"] = "C:/project" }},
		{"root lowercase drive", func(t *testing.T, v map[string]any) { v["root"] = "c:/project" }},
		{"root UNC slash", func(t *testing.T, v map[string]any) { v["root"] = "//server/share" }},
		{"root UNC backslash", func(t *testing.T, v map[string]any) { v["root"] = `\\server\share` }},
		{"root backslash", func(t *testing.T, v map[string]any) { v["root"] = `a\b` }},
		{"root empty segment", func(t *testing.T, v map[string]any) { v["root"] = "a//b" }},
		{"root trailing slash", func(t *testing.T, v map[string]any) { v["root"] = "a/" }},
		{"root NUL", func(t *testing.T, v map[string]any) { v["root"] = "a\x00b" }},
		{"root wrong type number", func(t *testing.T, v map[string]any) { v["root"] = 5 }},
		{"root wrong type array", func(t *testing.T, v map[string]any) { v["root"] = []any{"a"} }},
		{"root null", func(t *testing.T, v map[string]any) { v["root"] = nil }},
		{"documents wrong type object", func(t *testing.T, v map[string]any) { v["documents"] = map[string]any{} }},
		{"documents wrong type string", func(t *testing.T, v map[string]any) { v["documents"] = "docs/guide.md" }},
		{"documents null", func(t *testing.T, v map[string]any) { v["documents"] = nil }},
		{"documents empty", func(t *testing.T, v map[string]any) { v["documents"] = []any{} }},
		{"documents item number", func(t *testing.T, v map[string]any) { v["documents"] = []any{5} }},
		{"documents item null", func(t *testing.T, v map[string]any) { v["documents"] = []any{nil} }},
		{"documents item object", func(t *testing.T, v map[string]any) { v["documents"] = []any{map[string]any{"path": "docs/guide.md"}} }},
		{"document empty", func(t *testing.T, v map[string]any) { v["documents"] = []any{""} }},
		{"document leading slash", func(t *testing.T, v map[string]any) { v["documents"] = []any{"/docs/guide.md"} }},
		{"document trailing slash", func(t *testing.T, v map[string]any) { v["documents"] = []any{"docs/guide.md/"} }},
		{"document empty segment", func(t *testing.T, v map[string]any) { v["documents"] = []any{"docs//guide.md"} }},
		{"document dot segment", func(t *testing.T, v map[string]any) { v["documents"] = []any{"docs/./guide.md"} }},
		{"document dot only", func(t *testing.T, v map[string]any) { v["documents"] = []any{"."} }},
		{"document dotdot segment", func(t *testing.T, v map[string]any) { v["documents"] = []any{"docs/../guide.md"} }},
		{"document dotdot only", func(t *testing.T, v map[string]any) { v["documents"] = []any{".."} }},
		{"document backslash", func(t *testing.T, v map[string]any) { v["documents"] = []any{`docs\guide.md`} }},
		{"document NUL", func(t *testing.T, v map[string]any) { v["documents"] = []any{"docs/guide\x00.md"} }},
		{"document drive", func(t *testing.T, v map[string]any) { v["documents"] = []any{"C:/docs/guide.md"} }},
		{"document UNC slash", func(t *testing.T, v map[string]any) { v["documents"] = []any{"//server/docs/guide.md"} }},
		{"documents duplicate exact", func(t *testing.T, v map[string]any) { v["documents"] = []any{"docs/guide.md", "docs/guide.md"} }},
		{"source_suffixes wrong type object", func(t *testing.T, v map[string]any) { v["source_suffixes"] = map[string]any{} }},
		{"source_suffixes wrong type string", func(t *testing.T, v map[string]any) { v["source_suffixes"] = ".go" }},
		{"source_suffixes null", func(t *testing.T, v map[string]any) { v["source_suffixes"] = nil }},
		{"source_suffixes empty", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{} }},
		{"suffix item number", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{5} }},
		{"suffix item null", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{nil} }},
		{"suffix empty", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{""} }},
		{"suffix dot only", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{"."} }},
		{"suffix missing dot", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{"go"} }},
		{"suffix space", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{".g o"} }},
		{"suffix leading space", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{" .go"} }},
		{"suffix CR", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{".go\r"} }},
		{"suffix LF", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{".go\n"} }},
		{"suffix NUL", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{".go\x00"} }},
		{"suffix non-ASCII", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{".gö"} }},
		{"source_suffixes duplicate exact", func(t *testing.T, v map[string]any) { v["source_suffixes"] = []any{".go", ".go"} }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			value := cloneConfigMap(t, validConfigMap())
			test.mutate(t, value)
			if _, err := parseConfig(encodeConfigMap(t, value)); err == nil {
				t.Fatal("parseConfig succeeded, want error")
			}
		})
	}
}
