package docsconsistency

import (
	"encoding/json"
	"strings"
	"testing"
)

func validConfigMap() map[string]any {
	return map[string]any{
		"schema_version": ConfigSchemaVersion,
		"root":           "..",
		"source_scope": map[string]any{
			"include_selectors": []string{"docs/**/*.md", "AGENTS.md"},
			"exclude_selectors": []any{
				map[string]any{
					"selector": "docs/archive/**",
					"reason":   "Historical snapshots are outside the live scope.",
				},
			},
		},
		"retired": []any{
			map[string]any{
				"id":             "old-agent-command",
				"term":           "old-command",
				"reason":         "Removed in favor of new-command.",
				"match":          "word",
				"case_sensitive": true,
				"probes":         []string{"old-command"},
			},
		},
		"exceptions": []any{
			map[string]any{
				"term_id": "old-agent-command",
				"path":    "docs/changelog.md",
				"reason":  "Historical release note must keep the old name.",
			},
		},
	}
}

func marshalConfig(t *testing.T, value map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	return data
}

func TestParseConfigValid(t *testing.T) {
	base := marshalConfig(t, validConfigMap())
	config, err := parseConfig(base)
	if err != nil {
		t.Fatalf("parseConfig(valid) error: %v", err)
	}
	if config.Root != ".." || len(config.SourceScope.IncludeSelectors) != 2 ||
		len(config.SourceScope.ExcludeSelectors) != 1 || len(config.Retired) != 1 || len(config.Exceptions) != 1 {
		t.Errorf("unexpected config: %+v", config)
	}
	if config.Retired[0].ID != "old-agent-command" || config.Retired[0].Match != MatchWord || !config.Retired[0].CaseSensitive {
		t.Errorf("unexpected retired entry: %+v", config.Retired[0])
	}
	if config.Exceptions[0].TermID != "old-agent-command" || config.Exceptions[0].Path != "docs/changelog.md" {
		t.Errorf("unexpected exception: %+v", config.Exceptions[0])
	}

	withoutExceptions := validConfigMap()
	delete(withoutExceptions, "exceptions")
	config, err = parseConfig(marshalConfig(t, withoutExceptions))
	if err != nil {
		t.Fatalf("parseConfig(without exceptions) error: %v", err)
	}
	if config.Exceptions == nil || len(config.Exceptions) != 0 {
		t.Errorf("exceptions=%v, want empty non-nil", config.Exceptions)
	}

	emptyExceptions := validConfigMap()
	emptyExceptions["exceptions"] = []any{}
	config, err = parseConfig(marshalConfig(t, emptyExceptions))
	if err != nil {
		t.Fatalf("parseConfig(empty exceptions) error: %v", err)
	}
	if len(config.Exceptions) != 0 {
		t.Errorf("exceptions=%v, want empty", config.Exceptions)
	}

	emptyExcludes := validConfigMap()
	emptyExcludes["source_scope"] = map[string]any{
		"include_selectors": []string{"docs/**/*.md"},
		"exclude_selectors": []any{},
	}
	if _, err := parseConfig(marshalConfig(t, emptyExcludes)); err != nil {
		t.Errorf("parseConfig(empty exclude_selectors) error: %v", err)
	}

	for _, root := range []string{".", "..", "a/./b", "a/../b", "project"} {
		candidate := validConfigMap()
		candidate["root"] = root
		if _, err := parseConfig(marshalConfig(t, candidate)); err != nil {
			t.Errorf("parseConfig(root=%q) error: %v", root, err)
		}
	}

	literalGlob := validConfigMap()
	literalGlob["source_scope"] = map[string]any{
		"include_selectors": []string{"docs/[ab]+.md", "./docs//guide.md"},
		"exclude_selectors": []any{},
	}
	if _, err := parseConfig(marshalConfig(t, literalGlob)); err != nil {
		t.Errorf("parseConfig(literal glob and denormalized selector) error: %v", err)
	}

	nonASCIIReason := validConfigMap()
	nonASCIIReason["retired"] = []any{
		map[string]any{
			"id":             "old-command",
			"term":           "старый-термин",
			"reason":         "Причина удаления.",
			"match":          "substring",
			"case_sensitive": false,
			"probes":         []string{"старый-термин", "STARYY"},
		},
	}
	delete(nonASCIIReason, "exceptions")
	if _, err := parseConfig(marshalConfig(t, nonASCIIReason)); err != nil {
		t.Errorf("parseConfig(non-ASCII term and reason) error: %v", err)
	}
}

func TestParseConfigInvalid(t *testing.T) {
	mutate := func(change func(map[string]any)) []byte {
		value := validConfigMap()
		change(value)
		return marshalConfig(t, value)
	}
	sourceScope := func(include any, exclude any) []byte {
		return mutate(func(value map[string]any) {
			value["source_scope"] = map[string]any{
				"include_selectors": include,
				"exclude_selectors": exclude,
			}
		})
	}
	retiredEntry := func(change func(map[string]any)) []byte {
		value := validConfigMap()
		entry := map[string]any{
			"id":             "old-agent-command",
			"term":           "old-command",
			"reason":         "Removed in favor of new-command.",
			"match":          "word",
			"case_sensitive": true,
			"probes":         []string{"old-command"},
		}
		change(entry)
		value["retired"] = []any{entry}
		delete(value, "exceptions")
		return marshalConfig(t, value)
	}
	exceptionEntry := func(change func(map[string]any)) []byte {
		value := validConfigMap()
		entry := map[string]any{
			"term_id": "old-agent-command",
			"path":    "docs/changelog.md",
			"reason":  "Historical release note must keep the old name.",
		}
		change(entry)
		value["exceptions"] = []any{entry}
		return marshalConfig(t, value)
	}

	tests := []struct {
		name string
		data []byte
	}{
		{"invalid UTF-8", []byte{0xff, 0xfe, '{', '}'}},
		{"UTF-8 BOM", append([]byte{0xEF, 0xBB, 0xBF}, marshalConfig(t, validConfigMap())...)},
		{"empty", []byte("")},
		{"not object", []byte(`[]`)},
		{"null object", []byte(`null`)},
		{"invalid JSON", []byte(`{"schema_version":`)},
		{"trailing data", append(marshalConfig(t, validConfigMap()), []byte(` {}`)...)},
		{"leading non-JSON whitespace", append([]byte("\u00a0"), marshalConfig(t, validConfigMap())...)},
		{"trailing non-JSON whitespace", append(marshalConfig(t, validConfigMap()), []byte("\u00a0")...)},
		{"duplicate top-level member", []byte(`{
			"schema_version":"groundwork-docs-consistency-config-v1",
			"root":"..",
			"root":".",
			"source_scope":{"include_selectors":["docs/**"],"exclude_selectors":[]},
			"retired":[{"id":"old","term":"old","reason":"r","match":"word","case_sensitive":true,"probes":["old"]}]
		}`)},
		{"duplicate source_scope member", []byte(`{
			"schema_version":"groundwork-docs-consistency-config-v1",
			"root":"..",
			"source_scope":{"include_selectors":["docs/**"],"include_selectors":["other/**"],"exclude_selectors":[]},
			"retired":[{"id":"old","term":"old","reason":"r","match":"word","case_sensitive":true,"probes":["old"]}]
		}`)},
		{"duplicate retired member", []byte(`{
			"schema_version":"groundwork-docs-consistency-config-v1",
			"root":"..",
			"source_scope":{"include_selectors":["docs/**"],"exclude_selectors":[]},
			"retired":[{"id":"old","id":"older","term":"old","reason":"r","match":"word","case_sensitive":true,"probes":["old"]}]
		}`)},
		{"duplicate exception member", []byte(`{
			"schema_version":"groundwork-docs-consistency-config-v1",
			"root":"..",
			"source_scope":{"include_selectors":["docs/**"],"exclude_selectors":[]},
			"retired":[{"id":"old","term":"old","reason":"r","match":"word","case_sensitive":true,"probes":["old"]}],
			"exceptions":[{"term_id":"old","term_id":"old","path":"docs/a.md","reason":"r"}]
		}`)},
		{"unknown top-level field", mutate(func(v map[string]any) { v["extra"] = true })},
		{"missing schema_version", mutate(func(v map[string]any) { delete(v, "schema_version") })},
		{"missing root", mutate(func(v map[string]any) { delete(v, "root") })},
		{"missing source_scope", mutate(func(v map[string]any) { delete(v, "source_scope") })},
		{"missing retired", mutate(func(v map[string]any) { delete(v, "retired") })},
		{"schema_version wrong", mutate(func(v map[string]any) { v["schema_version"] = "v2" })},
		{"schema_version not string", mutate(func(v map[string]any) { v["schema_version"] = 1 })},
		{"root not string", mutate(func(v map[string]any) { v["root"] = nil })},
		{"root empty", mutate(func(v map[string]any) { v["root"] = "" })},
		{"root absolute unix", mutate(func(v map[string]any) { v["root"] = "/project" })},
		{"root drive prefix", mutate(func(v map[string]any) { v["root"] = "C:/project" })},
		{"root UNC backslash", mutate(func(v map[string]any) { v["root"] = `\\server\share` })},
		{"root backslash", mutate(func(v map[string]any) { v["root"] = `a\b` })},
		{"root empty segment", mutate(func(v map[string]any) { v["root"] = "a//b" })},
		{"root trailing slash", mutate(func(v map[string]any) { v["root"] = "a/" })},
		{"root NUL", mutate(func(v map[string]any) { v["root"] = "a\x00b" })},
		{"source_scope not object", mutate(func(v map[string]any) { v["source_scope"] = []string{"docs/**"} })},
		{"source_scope unknown field", mutate(func(v map[string]any) {
			v["source_scope"] = map[string]any{"include_selectors": []string{"docs/**"}, "exclude_selectors": []any{}, "extra": true}
		})},
		{"source_scope missing include", mutate(func(v map[string]any) {
			v["source_scope"] = map[string]any{"exclude_selectors": []any{}}
		})},
		{"source_scope missing exclude", mutate(func(v map[string]any) {
			v["source_scope"] = map[string]any{"include_selectors": []string{"docs/**"}}
		})},
		{"include not array", sourceScope("docs/**", []any{})},
		{"include null", sourceScope(nil, []any{})},
		{"include empty", sourceScope([]string{}, []any{})},
		{"include wrong element type", sourceScope([]any{"docs/**", 1}, []any{})},
		{"include empty string", sourceScope([]string{""}, []any{})},
		{"include whitespace selector", sourceScope([]string{" \t"}, []any{})},
		{"include duplicate raw selector", sourceScope([]string{"docs/**", "docs/**"}, []any{})},
		{"include absolute selector", sourceScope([]string{"/docs/**"}, []any{})},
		{"include drive selector", sourceScope([]string{"C:/docs/**"}, []any{})},
		{"include drive relative selector", sourceScope([]string{"C:docs/**"}, []any{})},
		{"include backslash selector", sourceScope([]string{`docs\**`}, []any{})},
		{"include parent selector", sourceScope([]string{"../docs/**"}, []any{})},
		{"include parent inside selector", sourceScope([]string{"docs/../secret/**"}, []any{})},
		{"include NUL selector", sourceScope([]string{"docs/\x00/**"}, []any{})},
		{"exclude not array", sourceScope([]string{"docs/**"}, "docs/archive/**")},
		{"exclude null", sourceScope([]string{"docs/**"}, nil)},
		{"exclude wrong element type", sourceScope([]string{"docs/**"}, []any{"docs/archive/**"})},
		{"exclude missing selector", sourceScope([]string{"docs/**"}, []any{map[string]any{"reason": "r"}})},
		{"exclude missing reason", sourceScope([]string{"docs/**"}, []any{map[string]any{"selector": "docs/archive/**"}})},
		{"exclude unknown field", sourceScope([]string{"docs/**"}, []any{map[string]any{"selector": "docs/archive/**", "reason": "r", "extra": "x"}})},
		{"exclude selector not string", sourceScope([]string{"docs/**"}, []any{map[string]any{"selector": 1, "reason": "r"}})},
		{"exclude reason not string", sourceScope([]string{"docs/**"}, []any{map[string]any{"selector": "docs/archive/**", "reason": nil}})},
		{"exclude reason empty", sourceScope([]string{"docs/**"}, []any{map[string]any{"selector": "docs/archive/**", "reason": ""}})},
		{"exclude reason whitespace", sourceScope([]string{"docs/**"}, []any{map[string]any{"selector": "docs/archive/**", "reason": " \t\n"}})},
		{"exclude duplicate raw selector", sourceScope([]string{"docs/**"}, []any{
			map[string]any{"selector": "docs/archive/**", "reason": "r"},
			map[string]any{"selector": "docs/archive/**", "reason": "other"},
		})},
		{"exclude invalid selector", sourceScope([]string{"docs/**"}, []any{map[string]any{"selector": "../archive/**", "reason": "r"}})},
		{"exclude NUL selector", sourceScope([]string{"docs/**"}, []any{map[string]any{"selector": "docs/\x00/**", "reason": "r"}})},
		{"retired not array", mutate(func(v map[string]any) { v["retired"] = "old" })},
		{"retired null", mutate(func(v map[string]any) { v["retired"] = nil })},
		{"retired empty", mutate(func(v map[string]any) { v["retired"] = []any{} })},
		{"retired wrong element type", mutate(func(v map[string]any) { v["retired"] = []any{"old"} })},
		{"retired missing id", retiredEntry(func(v map[string]any) { delete(v, "id") })},
		{"retired missing term", retiredEntry(func(v map[string]any) { delete(v, "term") })},
		{"retired missing reason", retiredEntry(func(v map[string]any) { delete(v, "reason") })},
		{"retired missing match", retiredEntry(func(v map[string]any) { delete(v, "match") })},
		{"retired missing case_sensitive", retiredEntry(func(v map[string]any) { delete(v, "case_sensitive") })},
		{"retired missing probes", retiredEntry(func(v map[string]any) { delete(v, "probes") })},
		{"retired unknown field", retiredEntry(func(v map[string]any) { v["extra"] = true })},
		{"retired id not string", retiredEntry(func(v map[string]any) { v["id"] = 1 })},
		{"retired id empty", retiredEntry(func(v map[string]any) { v["id"] = "" })},
		{"retired id uppercase", retiredEntry(func(v map[string]any) { v["id"] = "Old" })},
		{"retired id starts dot", retiredEntry(func(v map[string]any) { v["id"] = ".old" })},
		{"retired id non-ASCII", retiredEntry(func(v map[string]any) { v["id"] = "старый" })},
		{"retired id forbidden character", retiredEntry(func(v map[string]any) { v["id"] = "old/name" })},
		{"retired duplicate id", mutate(func(v map[string]any) {
			v["retired"] = []any{
				map[string]any{"id": "old", "term": "one", "reason": "r", "match": "word", "case_sensitive": true, "probes": []string{"one"}},
				map[string]any{"id": "old", "term": "two", "reason": "r", "match": "word", "case_sensitive": true, "probes": []string{"two"}},
			}
		})},
		{"retired term not string", retiredEntry(func(v map[string]any) { v["term"] = 1 })},
		{"retired term empty", retiredEntry(func(v map[string]any) { v["term"] = "" })},
		{"retired term CR", retiredEntry(func(v map[string]any) { v["term"] = "old\r" })},
		{"retired term LF", retiredEntry(func(v map[string]any) { v["term"] = "old\n" })},
		{"retired term NUL", retiredEntry(func(v map[string]any) { v["term"] = "old\x00" })},
		{"retired duplicate term", mutate(func(v map[string]any) {
			v["retired"] = []any{
				map[string]any{"id": "one", "term": "same", "reason": "r", "match": "word", "case_sensitive": true, "probes": []string{"same"}},
				map[string]any{"id": "two", "term": "same", "reason": "r", "match": "substring", "case_sensitive": false, "probes": []string{"same"}},
			}
		})},
		{"retired reason not string", retiredEntry(func(v map[string]any) { v["reason"] = false })},
		{"retired reason empty", retiredEntry(func(v map[string]any) { v["reason"] = "" })},
		{"retired reason whitespace", retiredEntry(func(v map[string]any) { v["reason"] = " \t" })},
		{"retired match unknown", retiredEntry(func(v map[string]any) { v["match"] = "regex" })},
		{"retired match wrong case", retiredEntry(func(v map[string]any) { v["match"] = "Word" })},
		{"retired case_sensitive not boolean", retiredEntry(func(v map[string]any) { v["case_sensitive"] = "true" })},
		{"retired case_sensitive null", retiredEntry(func(v map[string]any) { v["case_sensitive"] = nil })},
		{"retired probes not array", retiredEntry(func(v map[string]any) { v["probes"] = "old" })},
		{"retired probes empty", retiredEntry(func(v map[string]any) { v["probes"] = []any{} })},
		{"retired probes wrong element type", retiredEntry(func(v map[string]any) { v["probes"] = []any{"old", 1} })},
		{"retired probes empty string", retiredEntry(func(v map[string]any) { v["probes"] = []string{""} })},
		{"retired probe CR", retiredEntry(func(v map[string]any) { v["probes"] = []string{"old\r"} })},
		{"retired probe LF", retiredEntry(func(v map[string]any) { v["probes"] = []string{"old\n"} })},
		{"retired probe NUL", retiredEntry(func(v map[string]any) { v["probes"] = []string{"old\x00"} })},
		{"retired duplicate probe", retiredEntry(func(v map[string]any) { v["probes"] = []string{"old", "old"} })},
		{"exceptions not array", mutate(func(v map[string]any) { v["exceptions"] = map[string]any{} })},
		{"exceptions null", mutate(func(v map[string]any) { v["exceptions"] = nil })},
		{"exceptions wrong element type", mutate(func(v map[string]any) { v["exceptions"] = []any{"old"} })},
		{"exception missing term_id", exceptionEntry(func(v map[string]any) { delete(v, "term_id") })},
		{"exception missing path", exceptionEntry(func(v map[string]any) { delete(v, "path") })},
		{"exception missing reason", exceptionEntry(func(v map[string]any) { delete(v, "reason") })},
		{"exception unknown field", exceptionEntry(func(v map[string]any) { v["extra"] = true })},
		{"exception term_id not string", exceptionEntry(func(v map[string]any) { v["term_id"] = 1 })},
		{"exception term_id unknown", exceptionEntry(func(v map[string]any) { v["term_id"] = "missing" })},
		{"exception path not string", exceptionEntry(func(v map[string]any) { v["path"] = 1 })},
		{"exception path empty", exceptionEntry(func(v map[string]any) { v["path"] = "" })},
		{"exception path absolute", exceptionEntry(func(v map[string]any) { v["path"] = "/docs/a.md" })},
		{"exception path trailing slash", exceptionEntry(func(v map[string]any) { v["path"] = "docs/a.md/" })},
		{"exception path empty segment", exceptionEntry(func(v map[string]any) { v["path"] = "docs//a.md" })},
		{"exception path dot", exceptionEntry(func(v map[string]any) { v["path"] = "docs/./a.md" })},
		{"exception path dotdot", exceptionEntry(func(v map[string]any) { v["path"] = "docs/../a.md" })},
		{"exception path backslash", exceptionEntry(func(v map[string]any) { v["path"] = `docs\a.md` })},
		{"exception path NUL", exceptionEntry(func(v map[string]any) { v["path"] = "docs/a\x00.md" })},
		{"exception path drive", exceptionEntry(func(v map[string]any) { v["path"] = "C:/docs/a.md" })},
		{"exception path UNC", exceptionEntry(func(v map[string]any) { v["path"] = `\\server\share\a.md` })},
		{"exception reason not string", exceptionEntry(func(v map[string]any) { v["reason"] = 1 })},
		{"exception reason empty", exceptionEntry(func(v map[string]any) { v["reason"] = "" })},
		{"exception reason whitespace", exceptionEntry(func(v map[string]any) { v["reason"] = "\t " })},
		{"exception duplicate pair", mutate(func(v map[string]any) {
			v["exceptions"] = []any{
				map[string]any{"term_id": "old-agent-command", "path": "docs/a.md", "reason": "first"},
				map[string]any{"term_id": "old-agent-command", "path": "docs/a.md", "reason": "second"},
			}
		})},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := parseConfig(test.data)
			if err == nil {
				t.Fatalf("parseConfig succeeded, want validation error for %s", test.name)
			}
			if err.selector != nil && strings.TrimSpace(*err.selector) == "" {
				t.Errorf("selector pointer is blank: %q", *err.selector)
			}
		})
	}
}

func TestParseConfigSelectorErrorsCarrySelector(t *testing.T) {
	tests := []struct {
		name     string
		mutate   func(map[string]any)
		selector string
	}{
		{
			name: "invalid include selector",
			mutate: func(value map[string]any) {
				value["source_scope"] = map[string]any{
					"include_selectors": []string{"../docs/**"},
					"exclude_selectors": []any{},
				}
			},
			selector: "../docs/**",
		},
		{
			name: "NUL include selector",
			mutate: func(value map[string]any) {
				value["source_scope"] = map[string]any{
					"include_selectors": []string{"docs/\x00/**"},
					"exclude_selectors": []any{},
				}
			},
			selector: "docs/\x00/**",
		},
		{
			name: "duplicate include selector",
			mutate: func(value map[string]any) {
				value["source_scope"] = map[string]any{
					"include_selectors": []string{"docs/**", "docs/**"},
					"exclude_selectors": []any{},
				}
			},
			selector: "docs/**",
		},
		{
			name: "invalid exclude selector",
			mutate: func(value map[string]any) {
				value["source_scope"] = map[string]any{
					"include_selectors": []string{"docs/**"},
					"exclude_selectors": []any{
						map[string]any{"selector": "/docs/archive/**", "reason": "r"},
					},
				}
			},
			selector: "/docs/archive/**",
		},
		{
			name: "duplicate exclude selector",
			mutate: func(value map[string]any) {
				value["source_scope"] = map[string]any{
					"include_selectors": []string{"docs/**"},
					"exclude_selectors": []any{
						map[string]any{"selector": "docs/archive/**", "reason": "r"},
						map[string]any{"selector": "docs/archive/**", "reason": "other"},
					},
				}
			},
			selector: "docs/archive/**",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value := validConfigMap()
			test.mutate(value)
			_, err := parseConfig(marshalConfig(t, value))
			if err == nil {
				t.Fatal("parseConfig succeeded, want error")
			}
			if err.selector == nil || *err.selector != test.selector {
				t.Fatalf("selector=%v, want %q", err.selector, test.selector)
			}
		})
	}

	blank := validConfigMap()
	blank["source_scope"] = map[string]any{
		"include_selectors": []string{""},
		"exclude_selectors": []any{},
	}
	_, err := parseConfig(marshalConfig(t, blank))
	if err == nil || err.selector != nil {
		t.Fatalf("blank selector err=%v selector=%v, want error with nil selector", err, err.selector)
	}
}

func TestInvalidConfigErrorMessageIsStable(t *testing.T) {
	value := validConfigMap()
	value["extra"] = true
	_, firstErr := parseConfig(marshalConfig(t, value))
	_, secondErr := parseConfig(marshalConfig(t, value))
	if firstErr == nil || secondErr == nil {
		t.Fatal("expected validation errors")
	}
	if firstErr.Error() != secondErr.Error() {
		t.Errorf("errors differ: %q vs %q", firstErr.Error(), secondErr.Error())
	}
	if strings.Contains(firstErr.Error(), "Users") || strings.Contains(firstErr.Error(), `:\`) {
		t.Errorf("error message looks like it contains a machine path: %q", firstErr.Error())
	}
}
