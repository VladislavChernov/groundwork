package docsfreshness

import (
	"encoding/json"
	"strings"
	"testing"
)

func freshnessBaseConfigMap() map[string]any {
	return map[string]any{
		"schema_version": ConfigSchemaVersion,
		"root":           "..",
		"sources": []any{
			map[string]any{"id": "version", "kind": "trimmed_file", "path": "VERSION"},
			map[string]any{"id": "date", "kind": "first_heading_date", "path": "CHANGELOG.md"},
			map[string]any{"id": "count", "kind": "matching_line_count", "path": "NOTES.md", "match": "- "},
		},
		"header_claims": []any{
			map[string]any{"path": "PROJECT.md", "template": "**Дата:** {value}.", "source": "date"},
			map[string]any{"path": "docs/guide.md", "template": "**Версия:** {value}", "source": "version"},
			map[string]any{"path": "README.md", "template": "**Пунктов:** {value}", "source": "count"},
		},
		"navigation_tables": []any{
			map[string]any{"path": "docs/guide.md", "section": "Навигация", "column": 2},
		},
	}
}

func cloneFreshnessConfig(t *testing.T, value map[string]any) map[string]any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	var cloned map[string]any
	if err := json.Unmarshal(data, &cloned); err != nil {
		t.Fatalf("unmarshal config: %v", err)
	}
	return cloned
}

func encodeFreshnessConfig(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	return data
}

func sourcesList(value map[string]any) []any {
	return value["sources"].([]any)
}

func claimsList(value map[string]any) []any {
	return value["header_claims"].([]any)
}

func tablesList(value map[string]any) []any {
	return value["navigation_tables"].([]any)
}

func TestParseConfigValid(t *testing.T) {
	config, err := parseConfig(encodeFreshnessConfig(t, freshnessBaseConfigMap()))
	if err != nil {
		t.Fatalf("parseConfig valid base: %v", err)
	}
	if config.SchemaVersion != ConfigSchemaVersion || config.Root != ".." {
		t.Errorf("header=(%q, %q), want version and root", config.SchemaVersion, config.Root)
	}
	if len(config.Sources) != 3 || len(config.HeaderClaims) != 3 || len(config.NavigationTables) != 1 {
		t.Fatalf("counts=(%d, %d, %d), want 3/3/1", len(config.Sources), len(config.HeaderClaims), len(config.NavigationTables))
	}
	if config.Sources[2].Kind != SourceMatchingLineCount || config.Sources[2].Match != "- " {
		t.Errorf("count source=%+v, want matching_line_count with match", config.Sources[2])
	}
	if config.NavigationTables[0] != (NavigationTable{Path: "docs/guide.md", Section: "Навигация", Column: 2}) {
		t.Errorf("navigation table=%+v", config.NavigationTables[0])
	}

	for _, root := range []string{".", "..", "./project", "../project", "a/../b"} {
		t.Run("root "+root, func(t *testing.T) {
			value := freshnessBaseConfigMap()
			value["root"] = root
			if _, err := parseConfig(encodeFreshnessConfig(t, value)); err != nil {
				t.Errorf("parseConfig root %q: %v", root, err)
			}
		})
	}

	t.Run("navigation only with empty sources and claims", func(t *testing.T) {
		value := freshnessBaseConfigMap()
		value["sources"] = []any{}
		value["header_claims"] = []any{}
		config, err := parseConfig(encodeFreshnessConfig(t, value))
		if err != nil {
			t.Fatalf("parseConfig: %v", err)
		}
		if len(config.Sources) != 0 || len(config.HeaderClaims) != 0 || len(config.NavigationTables) != 1 {
			t.Errorf("config=%+v", config)
		}
	})

	t.Run("claims only with empty navigation tables", func(t *testing.T) {
		value := freshnessBaseConfigMap()
		value["navigation_tables"] = []any{}
		config, err := parseConfig(encodeFreshnessConfig(t, value))
		if err != nil {
			t.Fatalf("parseConfig: %v", err)
		}
		if len(config.NavigationTables) != 0 || len(config.HeaderClaims) != 3 {
			t.Errorf("config=%+v", config)
		}
	})
}

func TestParseConfigRejectsInvalidDocuments(t *testing.T) {
	valid := encodeFreshnessConfig(t, freshnessBaseConfigMap())
	withPrefix := func(prefix []byte) []byte {
		return append(append([]byte{}, prefix...), valid...)
	}
	cases := []struct {
		name string
		data []byte
	}{
		{name: "empty", data: []byte("")},
		{name: "whitespace", data: []byte(" \n\t")},
		{name: "invalid UTF-8", data: []byte{0xff, 0xfe}},
		{name: "UTF-8 BOM", data: withPrefix([]byte{0xEF, 0xBB, 0xBF})},
		{name: "top-level array", data: []byte("[]")},
		{name: "top-level string", data: []byte(`"value"`)},
		{name: "top-level null", data: []byte("null")},
		{name: "malformed object", data: []byte(`{"schema_version":`)},
		{name: "trailing JSON value", data: append(append([]byte{}, valid...), []byte(" {}")...)},
		{name: "trailing garbage", data: append(append([]byte{}, valid...), []byte("x")...)},
		{name: "duplicate top-level member", data: []byte(`{"sources":[],"sources":[]}`)},
		{name: "duplicate nested member", data: []byte(`{"sources":[{"id":"a","id":"b"}]}`)},
		{name: "duplicate member with escape", data: []byte(`{"sources":[],"\u0073ources":[]}`)},
		{name: "trailing comma", data: []byte(`{"sources":[],"header_claims":[],}`)},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseConfig(test.data); err == nil {
				t.Fatalf("parseConfig(%q) succeeded, want invalid_configuration", test.data)
			} else if err.message == "" {
				t.Error("config error message is empty")
			}
		})
	}
}

func TestParseConfigRejectsFieldViolations(t *testing.T) {
	mutations := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{name: "missing schema_version", mutate: func(v map[string]any) { delete(v, "schema_version") }},
		{name: "missing root", mutate: func(v map[string]any) { delete(v, "root") }},
		{name: "missing sources", mutate: func(v map[string]any) { delete(v, "sources") }},
		{name: "missing header_claims", mutate: func(v map[string]any) { delete(v, "header_claims") }},
		{name: "missing navigation_tables", mutate: func(v map[string]any) { delete(v, "navigation_tables") }},
		{name: "unknown top-level field", mutate: func(v map[string]any) { v["extra"] = true }},
		{name: "wrong schema_version", mutate: func(v map[string]any) { v["schema_version"] = "other-v1" }},
		{name: "non-string schema_version", mutate: func(v map[string]any) { v["schema_version"] = 1 }},
		{name: "empty root", mutate: func(v map[string]any) { v["root"] = "" }},
		{name: "non-string root", mutate: func(v map[string]any) { v["root"] = []any{} }},
		{name: "absolute root", mutate: func(v map[string]any) { v["root"] = "/project" }},
		{name: "drive root", mutate: func(v map[string]any) { v["root"] = "C:/project" }},
		{name: "UNC backslash root", mutate: func(v map[string]any) { v["root"] = `\\server\share` }},
		{name: "backslash root", mutate: func(v map[string]any) { v["root"] = `project\sub` }},
		{name: "empty segment root", mutate: func(v map[string]any) { v["root"] = "project//sub" }},
		{name: "trailing slash root", mutate: func(v map[string]any) { v["root"] = "project/" }},
		{name: "NUL root", mutate: func(v map[string]any) { v["root"] = "project\x00sub" }},
		{name: "sources not array", mutate: func(v map[string]any) { v["sources"] = map[string]any{} }},
		{name: "sources null", mutate: func(v map[string]any) { v["sources"] = nil }},
		{name: "source item not object", mutate: func(v map[string]any) { sourcesList(v)[0] = "source" }},
		{name: "source missing id", mutate: func(v map[string]any) { delete(sourcesList(v)[0].(map[string]any), "id") }},
		{name: "source missing kind", mutate: func(v map[string]any) { delete(sourcesList(v)[0].(map[string]any), "kind") }},
		{name: "source missing path", mutate: func(v map[string]any) { delete(sourcesList(v)[0].(map[string]any), "path") }},
		{name: "source empty id", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["id"] = "" }},
		{name: "source uppercase id", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["id"] = "Version" }},
		{name: "source colon id", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["id"] = "a:b" }},
		{name: "source non-ASCII id", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["id"] = "версия" }},
		{name: "source duplicate id", mutate: func(v map[string]any) { sourcesList(v)[1].(map[string]any)["id"] = "version" }},
		{name: "source unknown kind", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["kind"] = "git_log" }},
		{name: "source non-string kind", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["kind"] = 1 }},
		{name: "source unknown field", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["extra"] = true }},
		{name: "source empty path", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["path"] = "" }},
		{name: "source leading slash path", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["path"] = "/VERSION" }},
		{name: "source trailing slash path", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["path"] = "docs/" }},
		{name: "source double slash path", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["path"] = "docs//guide.md" }},
		{name: "source dot path", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["path"] = "./VERSION" }},
		{name: "source dotdot path", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["path"] = "../VERSION" }},
		{name: "source backslash path", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["path"] = `docs\guide.md` }},
		{name: "source drive path", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["path"] = "C:/VERSION" }},
		{name: "source NUL path", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["path"] = "docs/\x00guide.md" }},
		{name: "matching count missing match", mutate: func(v map[string]any) { delete(sourcesList(v)[2].(map[string]any), "match") }},
		{name: "matching count empty match", mutate: func(v map[string]any) { sourcesList(v)[2].(map[string]any)["match"] = "" }},
		{name: "matching count newline match", mutate: func(v map[string]any) { sourcesList(v)[2].(map[string]any)["match"] = "a\nb" }},
		{name: "matching count CR match", mutate: func(v map[string]any) { sourcesList(v)[2].(map[string]any)["match"] = "a\rb" }},
		{name: "matching count NUL match", mutate: func(v map[string]any) { sourcesList(v)[2].(map[string]any)["match"] = "a\x00b" }},
		{name: "matching count non-string match", mutate: func(v map[string]any) { sourcesList(v)[2].(map[string]any)["match"] = 1 }},
		{name: "trimmed file has match", mutate: func(v map[string]any) { sourcesList(v)[0].(map[string]any)["match"] = "x" }},
		{name: "heading date has match", mutate: func(v map[string]any) { sourcesList(v)[1].(map[string]any)["match"] = "x" }},
		{name: "unused source", mutate: func(v map[string]any) { claimsList(v)[2].(map[string]any)["source"] = "version" }},
		{name: "header_claims not array", mutate: func(v map[string]any) { v["header_claims"] = map[string]any{} }},
		{name: "header claim item not object", mutate: func(v map[string]any) { claimsList(v)[0] = 1 }},
		{name: "header claim missing path", mutate: func(v map[string]any) { delete(claimsList(v)[0].(map[string]any), "path") }},
		{name: "header claim missing template", mutate: func(v map[string]any) { delete(claimsList(v)[0].(map[string]any), "template") }},
		{name: "header claim missing source", mutate: func(v map[string]any) { delete(claimsList(v)[0].(map[string]any), "source") }},
		{name: "header claim unknown field", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["extra"] = true }},
		{name: "header claim invalid path", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["path"] = "../PROJECT.md" }},
		{name: "header claim empty template", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["template"] = "" }},
		{name: "header claim template no placeholder", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["template"] = "**Дата:** 2026." }},
		{name: "header claim template two placeholders", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["template"] = "{value} {value}" }},
		{name: "header claim template newline", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["template"] = "x\n{value}" }},
		{name: "header claim template CR", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["template"] = "x\r{value}" }},
		{name: "header claim template NUL", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["template"] = "x\x00{value}" }},
		{name: "header claim template non-string", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["template"] = 1 }},
		{name: "header claim unknown source", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["source"] = "missing" }},
		{name: "header claim non-string source", mutate: func(v map[string]any) { claimsList(v)[0].(map[string]any)["source"] = 1 }},
		{name: "duplicate header claim", mutate: func(v map[string]any) { claimsList(v)[1] = cloneConfigValue(claimsList(v)[0]) }},
		{name: "navigation_tables not array", mutate: func(v map[string]any) { v["navigation_tables"] = map[string]any{} }},
		{name: "navigation table item not object", mutate: func(v map[string]any) { tablesList(v)[0] = "table" }},
		{name: "navigation table missing path", mutate: func(v map[string]any) { delete(tablesList(v)[0].(map[string]any), "path") }},
		{name: "navigation table missing section", mutate: func(v map[string]any) { delete(tablesList(v)[0].(map[string]any), "section") }},
		{name: "navigation table missing column", mutate: func(v map[string]any) { delete(tablesList(v)[0].(map[string]any), "column") }},
		{name: "navigation table unknown field", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["extra"] = true }},
		{name: "navigation table invalid path", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["path"] = "docs/./guide.md" }},
		{name: "navigation table empty section", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["section"] = "" }},
		{name: "navigation table whitespace section", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["section"] = " \t " }},
		{name: "navigation table newline section", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["section"] = "A\nB" }},
		{name: "navigation table CR section", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["section"] = "A\rB" }},
		{name: "navigation table NUL section", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["section"] = "A\x00B" }},
		{name: "navigation table non-string section", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["section"] = 1 }},
		{name: "navigation table zero column", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["column"] = 0 }},
		{name: "navigation table negative column", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["column"] = -1 }},
		{name: "navigation table fractional column", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["column"] = 1.5 }},
		{name: "navigation table string column", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["column"] = "2" }},
		{name: "navigation table boolean column", mutate: func(v map[string]any) { tablesList(v)[0].(map[string]any)["column"] = true }},
		{name: "both claims and tables empty", mutate: func(v map[string]any) {
			v["sources"] = []any{}
			v["header_claims"] = []any{}
			v["navigation_tables"] = []any{}
		}},
		{name: "both claims and tables empty with unused source", mutate: func(v map[string]any) {
			v["header_claims"] = []any{}
			v["navigation_tables"] = []any{}
		}},
	}
	for _, test := range mutations {
		t.Run(test.name, func(t *testing.T) {
			value := cloneFreshnessConfig(t, freshnessBaseConfigMap())
			test.mutate(value)
			if _, err := parseConfig(encodeFreshnessConfig(t, value)); err == nil {
				t.Fatalf("parseConfig succeeded for %s", test.name)
			}
		})
	}

	t.Run("duplicate navigation table exact record", func(t *testing.T) {
		value := freshnessBaseConfigMap()
		value["navigation_tables"] = []any{
			map[string]any{"path": "docs/guide.md", "section": "Навигация", "column": 2},
			map[string]any{"path": "docs/guide.md", "section": "Навигация", "column": 2},
		}
		if _, err := parseConfig(encodeFreshnessConfig(t, value)); err == nil {
			t.Fatal("parseConfig accepted duplicate navigation table")
		}
	})

	t.Run("column integer overflow", func(t *testing.T) {
		data := []byte(`{"schema_version":"groundwork-docs-freshness-config-v1","root":"..","sources":[],"header_claims":[],"navigation_tables":[{"path":"docs/guide.md","section":"Навигация","column":999999999999999999999999999999}]}`)
		if _, err := parseConfig(data); err == nil {
			t.Fatal("parseConfig accepted overflowing column")
		}
	})
}

func cloneConfigValue(value any) any {
	if value == nil {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	var cloned any
	if err := json.Unmarshal(data, &cloned); err != nil {
		panic(err)
	}
	return cloned
}

func TestValidateConfigPathSyntax(t *testing.T) {
	validExact := []string{"a", "a/b", ".hidden", "a/..b", "docs/guide.md", "*.md", "a?b", "docs/a:b.md"}
	for _, value := range validExact {
		if err := validateExactPath(value); err != nil {
			t.Errorf("validateExactPath(%q) error=%v, want valid", value, err)
		}
	}
	invalidExact := []string{"", "/a", "a/", "a//b", ".", "..", "a/./b", "a/../b", "a/..", `a\b`, "C:/a", "C:a", "\x00", "//server/share", "a/\x00"}
	for _, value := range invalidExact {
		if err := validateExactPath(value); err == nil {
			t.Errorf("validateExactPath(%q) succeeded, want error", value)
		}
	}

	validRoots := []string{".", "..", "./project", "../project", "project", "a/b", "a/../b"}
	for _, value := range validRoots {
		if err := validateConfigRoot(value); err != nil {
			t.Errorf("validateConfigRoot(%q) error=%v, want valid", value, err)
		}
	}
	invalidRoots := []string{"", "/project", "project/", "project//sub", `project\sub`, "C:/project", "C:project", "\x00", "//server/share"}
	for _, value := range invalidRoots {
		if err := validateConfigRoot(value); err == nil {
			t.Errorf("validateConfigRoot(%q) succeeded, want error", value)
		}
	}

	validIDs := []string{"a", "0", "release-version", "a.b_c-1", "z9"}
	for _, value := range validIDs {
		if err := validateSourceID(value); err != nil {
			t.Errorf("validateSourceID(%q) error=%v, want valid", value, err)
		}
	}
	invalidIDs := []string{"", "A", "_a", ".a", "-a", "a b", "a:b", "версия", "a\n", "a\x00"}
	for _, value := range invalidIDs {
		if err := validateSourceID(value); err == nil {
			t.Errorf("validateSourceID(%q) succeeded, want error", value)
		}
	}
}

func TestConfigErrorMessagesAreGeneric(t *testing.T) {
	value := freshnessBaseConfigMap()
	value["root"] = "/absolute/project/path"
	_, err := parseConfig(encodeFreshnessConfig(t, value))
	if err == nil {
		t.Fatal("parseConfig accepted absolute root")
	}
	if strings.Contains(err.Error(), "/absolute/project/path") {
		t.Errorf("config error leaks rejected value: %q", err.Error())
	}
}
