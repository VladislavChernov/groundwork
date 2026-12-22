package agentsstatic

import (
	"encoding/json"
	"strings"
	"testing"
)

func validConfigMap() map[string]any {
	return map[string]any{
		"schema_version":   ConfigSchemaVersion,
		"root":             "..",
		"canonical_source": "rules/canonical.md",
		"markers": map[string]any{
			"start": "<!-- managed:start -->",
			"end":   "<!-- managed:end -->",
		},
		"targets":    []string{"AGENTS.md"},
		"references": []string{"scripts/generate.sh"},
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
	if config.Root != ".." || config.CanonicalSource != "rules/canonical.md" {
		t.Errorf("unexpected config: %+v", config)
	}
	if len(config.Targets) != 1 || config.Targets[0] != "AGENTS.md" {
		t.Errorf("targets=%v, want [AGENTS.md]", config.Targets)
	}
	if len(config.References) != 1 || config.References[0] != "scripts/generate.sh" {
		t.Errorf("references=%v, want [scripts/generate.sh]", config.References)
	}

	withoutReferences := validConfigMap()
	delete(withoutReferences, "references")
	config, err = parseConfig(marshalConfig(t, withoutReferences))
	if err != nil {
		t.Fatalf("parseConfig(without references) error: %v", err)
	}
	if config.References == nil || len(config.References) != 0 {
		t.Errorf("references=%v, want empty non-nil", config.References)
	}

	for _, root := range []string{".", "..", "a/./b", "a/../b", "project"} {
		candidate := validConfigMap()
		candidate["root"] = root
		if _, err := parseConfig(marshalConfig(t, candidate)); err != nil {
			t.Errorf("parseConfig(root=%q) error: %v", root, err)
		}
	}

	emptyReferences := validConfigMap()
	emptyReferences["references"] = []string{}
	if _, err := parseConfig(marshalConfig(t, emptyReferences)); err != nil {
		t.Errorf("parseConfig(empty references) error: %v", err)
	}
}

func TestParseConfigInvalid(t *testing.T) {
	mutate := func(change func(map[string]any)) []byte {
		value := validConfigMap()
		change(value)
		return marshalConfig(t, value)
	}
	changeMarkers := func(markers map[string]any) []byte {
		return mutate(func(value map[string]any) { value["markers"] = markers })
	}

	tests := []struct {
		name string
		data []byte
	}{
		{"invalid UTF-8", []byte{0xff, 0xfe, '{', '}'}},
		{"empty", []byte("")},
		{"not object", []byte(`[]`)},
		{"null object", []byte(`null`)},
		{"invalid JSON", []byte(`{"schema_version":`)},
		{"trailing data", append(marshalConfig(t, validConfigMap()), []byte(` {}`)...)},
		{"leading non-JSON whitespace", append([]byte("\u00a0"), marshalConfig(t, validConfigMap())...)},
		{"trailing non-JSON whitespace", append(marshalConfig(t, validConfigMap()), []byte("\u00a0")...)},
		{"duplicate top-level member", []byte(`{
			"schema_version":"groundwork-agents-static-config-v1",
			"root":"..",
			"root":".",
			"canonical_source":"rules.md",
			"markers":{"start":"S","end":"E"},
			"targets":["AGENTS.md"]
		}`)},
		{"duplicate marker member", []byte(`{
			"schema_version":"groundwork-agents-static-config-v1",
			"root":"..",
			"canonical_source":"rules.md",
			"markers":{"start":"S","start":"X","end":"E"},
			"targets":["AGENTS.md"]
		}`)},
		{"unknown top-level field", mutate(func(v map[string]any) { v["extra"] = true })},
		{"unknown markers field", changeMarkers(map[string]any{"start": "S", "end": "E", "extra": "X"})},
		{"missing schema_version", mutate(func(v map[string]any) { delete(v, "schema_version") })},
		{"missing root", mutate(func(v map[string]any) { delete(v, "root") })},
		{"missing canonical_source", mutate(func(v map[string]any) { delete(v, "canonical_source") })},
		{"missing markers", mutate(func(v map[string]any) { delete(v, "markers") })},
		{"missing targets", mutate(func(v map[string]any) { delete(v, "targets") })},
		{"missing markers.start", changeMarkers(map[string]any{"end": "E"})},
		{"missing markers.end", changeMarkers(map[string]any{"start": "S"})},
		{"schema_version wrong", mutate(func(v map[string]any) { v["schema_version"] = "v2" })},
		{"schema_version not string", mutate(func(v map[string]any) { v["schema_version"] = 1 })},
		{"root not string", mutate(func(v map[string]any) { v["root"] = nil })},
		{"root empty", mutate(func(v map[string]any) { v["root"] = "" })},
		{"root absolute unix", mutate(func(v map[string]any) { v["root"] = "/project" })},
		{"root drive prefix", mutate(func(v map[string]any) { v["root"] = "C:/project" })},
		{"root backslash", mutate(func(v map[string]any) { v["root"] = `a\b` })},
		{"root empty segment", mutate(func(v map[string]any) { v["root"] = "a//b" })},
		{"root trailing slash", mutate(func(v map[string]any) { v["root"] = "a/" })},
		{"root NUL", mutate(func(v map[string]any) { v["root"] = "a\x00b" })},
		{"canonical not string", mutate(func(v map[string]any) { v["canonical_source"] = 1 })},
		{"canonical null", mutate(func(v map[string]any) { v["canonical_source"] = nil })},
		{"canonical absolute", mutate(func(v map[string]any) { v["canonical_source"] = "/rules.md" })},
		{"canonical drive", mutate(func(v map[string]any) { v["canonical_source"] = "C:/rules.md" })},
		{"canonical backslash", mutate(func(v map[string]any) { v["canonical_source"] = `rules\x.md` })},
		{"canonical dot segment", mutate(func(v map[string]any) { v["canonical_source"] = "a/./rules.md" })},
		{"canonical dotdot segment", mutate(func(v map[string]any) { v["canonical_source"] = "a/../rules.md" })},
		{"canonical trailing slash", mutate(func(v map[string]any) { v["canonical_source"] = "rules/" })},
		{"canonical empty segment", mutate(func(v map[string]any) { v["canonical_source"] = "rules//x.md" })},
		{"canonical empty", mutate(func(v map[string]any) { v["canonical_source"] = "" })},
		{"markers not object", mutate(func(v map[string]any) { v["markers"] = []string{"S", "E"} })},
		{"markers.start not string", changeMarkers(map[string]any{"start": 1, "end": "E"})},
		{"markers.end null", changeMarkers(map[string]any{"start": "S", "end": nil})},
		{"markers.start empty", changeMarkers(map[string]any{"start": "", "end": "E"})},
		{"markers.start CR", changeMarkers(map[string]any{"start": "S\r", "end": "E"})},
		{"markers.start LF", changeMarkers(map[string]any{"start": "S\n", "end": "E"})},
		{"markers.start leading space", changeMarkers(map[string]any{"start": " S", "end": "E"})},
		{"markers.start leading tab", changeMarkers(map[string]any{"start": "\tS", "end": "E"})},
		{"markers.end trailing space", changeMarkers(map[string]any{"start": "S", "end": "E "})},
		{"markers.end trailing tab", changeMarkers(map[string]any{"start": "S", "end": "E\t"})},
		{"markers equal", changeMarkers(map[string]any{"start": "M", "end": "M"})},
		{"targets not array", mutate(func(v map[string]any) { v["targets"] = "AGENTS.md" })},
		{"targets null", mutate(func(v map[string]any) { v["targets"] = nil })},
		{"targets empty", mutate(func(v map[string]any) { v["targets"] = []string{} })},
		{"targets wrong element type", mutate(func(v map[string]any) { v["targets"] = []any{"AGENTS.md", 1} })},
		{"targets duplicate", mutate(func(v map[string]any) { v["targets"] = []string{"AGENTS.md", "AGENTS.md"} })},
		{"targets invalid path", mutate(func(v map[string]any) { v["targets"] = []string{"../AGENTS.md"} })},
		{"references not array", mutate(func(v map[string]any) { v["references"] = "scripts/x.sh" })},
		{"references null", mutate(func(v map[string]any) { v["references"] = nil })},
		{"references wrong element type", mutate(func(v map[string]any) { v["references"] = []any{1} })},
		{"references duplicate", mutate(func(v map[string]any) { v["references"] = []string{"a.sh", "a.sh"} })},
		{"references dot segment", mutate(func(v map[string]any) { v["references"] = []string{"./a.sh"} })},
		{"references absolute", mutate(func(v map[string]any) { v["references"] = []string{"/a.sh"} })},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseConfig(test.data); err == nil {
				t.Fatalf("parseConfig succeeded, want validation error for %s", test.name)
			}
		})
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
		t.Errorf("errors differ: %q vs %q", firstErr, secondErr)
	}
	if strings.Contains(firstErr.Error(), "Users") || strings.Contains(firstErr.Error(), ":\\") {
		t.Errorf("error message looks like it contains a machine path: %q", firstErr)
	}
}
