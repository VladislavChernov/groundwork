package docslinks

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
	"github.com/VladislavChernov/groundwork/internal/links"
)

const (
	catalogTestReferenceValue = "syntax.pattern.captures.reference_value"
	catalogTestTargetValue    = "target_catalog.identifier_field"
	catalogTestMatch          = "exact"
	catalogTestCardinality    = "exactly_one"
)

// catalogTestExtractor maps a raw reference to the reference value the syntax
// would extract from it.
type catalogTestExtractor map[string]string

func (e catalogTestExtractor) value(raw string) (string, bool) {
	value, ok := e[raw]
	return value, ok
}

// catalogTestFailingExtractor reports that no value can be extracted.
type catalogTestFailingExtractor struct{}

func (catalogTestFailingExtractor) value(string) (string, bool) {
	return "", false
}

func catalogTestDeclaration(source, format, identifierField string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(
		`{"source":%q,"format":%q,"identifier_field":%q}`,
		source,
		format,
		identifierField,
	))
}

func catalogTestValidDeclaration() json.RawMessage {
	return catalogTestDeclaration("docs/catalog.json", "records", "id")
}

func catalogTestResolution(referenceValue, targetValue, match, cardinality string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(
		`{"reference_value":%q,"target_value":%q,"match":%q,"cardinality":%q}`,
		referenceValue,
		targetValue,
		match,
		cardinality,
	))
}

func catalogTestValidResolution() json.RawMessage {
	return catalogTestResolution(
		catalogTestReferenceValue,
		catalogTestTargetValue,
		catalogTestMatch,
		catalogTestCardinality,
	)
}

func catalogTestWriteFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create parent directory for %q: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %q: %v", rel, err)
	}
}

func catalogTestCompile(t *testing.T, root string, extractor referenceExtractor) links.Resolver {
	t.Helper()
	resolver, err := compileResolver(root, catalogTestValidDeclaration(), catalogTestValidResolution(), extractor)
	if err != nil {
		t.Fatalf("compileResolver(): %v", err)
	}
	return resolver
}

func catalogTestResolve(t *testing.T, resolver links.Resolver, raw string) links.Resolution {
	t.Helper()
	resolution, err := resolver.Resolve(links.Candidate{Raw: raw})
	if err != nil {
		t.Fatalf("Resolve(%q): %v", raw, err)
	}
	return resolution
}

func catalogTestAssertKind(t *testing.T, err error, want contract.ErrorKind) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want *compileError with kind %q", want)
	}
	var compileErr *compileError
	if !errors.As(err, &compileErr) {
		t.Fatalf("error = %T (%v), want *compileError", err, err)
	}
	if compileErr.Kind != want {
		t.Fatalf("compile error kind = %q, want %q (message: %s)", compileErr.Kind, want, compileErr.Message)
	}
}

func TestCompileResolverResolvesExactMatch(t *testing.T) {
	root := t.TempDir()
	catalogTestWriteFile(t, root, "docs/catalog.json",
		`{"records":[{"id":"REQ-100"},{"id":"REQ-200"},{"id":"REQ-300"}]}`)
	resolver := catalogTestCompile(t, root, catalogTestExtractor{"REQ-200": "REQ-200"})

	resolution := catalogTestResolve(t, resolver, "REQ-200")
	want := []links.Target{{Path: "docs/catalog.json#records[1]", ID: "REQ-200"}}
	if !reflect.DeepEqual(resolution.Targets, want) {
		t.Fatalf("targets = %#v, want %#v", resolution.Targets, want)
	}
	if resolution.UnscannedReason != "" {
		t.Fatalf("unscanned reason = %q, want empty", resolution.UnscannedReason)
	}
}

func TestCompileResolverUsesExtractedValue(t *testing.T) {
	root := t.TempDir()
	catalogTestWriteFile(t, root, "docs/catalog.json", `{"records":[{"id":"100"}]}`)
	resolver := catalogTestCompile(t, root, catalogTestExtractor{"REQ-100": "100"})

	resolution := catalogTestResolve(t, resolver, "REQ-100")
	want := []links.Target{{Path: "docs/catalog.json#records[0]", ID: "100"}}
	if !reflect.DeepEqual(resolution.Targets, want) {
		t.Fatalf("targets = %#v, want %#v", resolution.Targets, want)
	}
}

func TestCompileResolverZeroMatches(t *testing.T) {
	root := t.TempDir()
	catalogTestWriteFile(t, root, "docs/catalog.json",
		`{"records":[{"id":"REQ-100"},{"id":"REQ-200"}]}`)
	resolver := catalogTestCompile(t, root, catalogTestExtractor{
		"REQ-999": "REQ-999",
		"REQ-100": "req-100",
	})

	for _, raw := range []string{"REQ-999", "REQ-100"} {
		resolution := catalogTestResolve(t, resolver, raw)
		if resolution.Targets != nil {
			t.Fatalf("Resolve(%q) targets = %#v, want nil", raw, resolution.Targets)
		}
	}
}

func TestCompileResolverPreservesDuplicateIDsInCatalogOrder(t *testing.T) {
	root := t.TempDir()
	catalogTestWriteFile(t, root, "docs/catalog.json",
		`{"records":[{"id":"REQ-100"},{"id":"REQ-200"},{"id":"REQ-100"}]}`)
	resolver := catalogTestCompile(t, root, catalogTestExtractor{"REQ-100": "REQ-100"})

	resolution := catalogTestResolve(t, resolver, "REQ-100")
	want := []links.Target{
		{Path: "docs/catalog.json#records[0]", ID: "REQ-100"},
		{Path: "docs/catalog.json#records[2]", ID: "REQ-100"},
	}
	if !reflect.DeepEqual(resolution.Targets, want) {
		t.Fatalf("targets = %#v, want %#v", resolution.Targets, want)
	}
}

func TestCompileResolverEmptyCatalog(t *testing.T) {
	root := t.TempDir()
	catalogTestWriteFile(t, root, "docs/catalog.json", `{"records":[]}`)
	resolver := catalogTestCompile(t, root, catalogTestExtractor{"REQ-100": "REQ-100"})

	resolution := catalogTestResolve(t, resolver, "REQ-100")
	if resolution.Targets != nil {
		t.Fatalf("targets = %#v, want nil", resolution.Targets)
	}
}

func TestCompileResolverNormalizesSourcePath(t *testing.T) {
	root := t.TempDir()
	catalogTestWriteFile(t, root, "docs/catalog.json", `{"records":[{"id":"REQ-100"}]}`)

	resolver, err := compileResolver(
		root,
		catalogTestDeclaration("./docs//catalog.json", "records", "id"),
		catalogTestValidResolution(),
		catalogTestExtractor{"REQ-100": "REQ-100"},
	)
	if err != nil {
		t.Fatalf("compileResolver(): %v", err)
	}

	resolution := catalogTestResolve(t, resolver, "REQ-100")
	want := []links.Target{{Path: "docs/catalog.json#records[0]", ID: "REQ-100"}}
	if !reflect.DeepEqual(resolution.Targets, want) {
		t.Fatalf("targets = %#v, want %#v", resolution.Targets, want)
	}
}

func TestCompileResolverReadsCatalogOnce(t *testing.T) {
	root := t.TempDir()
	catalogTestWriteFile(t, root, "docs/catalog.json", `{"records":[{"id":"REQ-100"}]}`)
	resolver := catalogTestCompile(t, root, catalogTestExtractor{"REQ-100": "REQ-100"})

	if err := os.Remove(filepath.Join(root, "docs", "catalog.json")); err != nil {
		t.Fatalf("remove catalog: %v", err)
	}

	resolution := catalogTestResolve(t, resolver, "REQ-100")
	if len(resolution.Targets) != 1 {
		t.Fatalf("targets = %#v, want one target", resolution.Targets)
	}
}

func TestCompileResolverMissingCatalog(t *testing.T) {
	root := t.TempDir()

	resolver, err := compileResolver(root, catalogTestValidDeclaration(), catalogTestValidResolution(), catalogTestExtractor{})
	if resolver != nil {
		t.Fatalf("resolver = %v, want nil", resolver)
	}
	catalogTestAssertKind(t, err, contract.ErrorKindMissingRegistry)
}

func TestCompileResolverInvalidCatalogJSON(t *testing.T) {
	root := t.TempDir()
	catalogTestWriteFile(t, root, "docs/catalog.json", `{"records":[`)

	resolver, err := compileResolver(root, catalogTestValidDeclaration(), catalogTestValidResolution(), catalogTestExtractor{})
	if resolver != nil {
		t.Fatalf("resolver = %v, want nil", resolver)
	}
	catalogTestAssertKind(t, err, contract.ErrorKindInvalidRegistry)
}

func TestCompileResolverInvalidCatalogShape(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{name: "top-level array", content: `[]`},
		{name: "top-level string", content: `"records"`},
		{name: "missing records", content: `{}`},
		{name: "null records", content: `{"records":null}`},
		{name: "records object", content: `{"records":{}}`},
		{name: "records string", content: `{"records":"REQ-100"}`},
		{name: "empty id", content: `{"records":[{"id":""}]}`},
		{name: "missing id", content: `{"records":[{"name":"REQ-100"}]}`},
		{name: "non-string id", content: `{"records":[{"id":100}]}`},
		{name: "null record", content: `{"records":[null]}`},
		{name: "non-object record", content: `{"records":["REQ-100"]}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			catalogTestWriteFile(t, root, "docs/catalog.json", test.content)

			resolver, err := compileResolver(root, catalogTestValidDeclaration(), catalogTestValidResolution(), catalogTestExtractor{})
			if resolver != nil {
				t.Fatalf("resolver = %v, want nil", resolver)
			}
			catalogTestAssertKind(t, err, contract.ErrorKindInvalidRegistry)
		})
	}
}

func TestCompileResolverRejectsUnsupportedCatalogDeclaration(t *testing.T) {
	tests := []struct {
		name        string
		declaration json.RawMessage
	}{
		{name: "wrong format", declaration: catalogTestDeclaration("docs/catalog.json", "list", "id")},
		{name: "wrong identifier field", declaration: catalogTestDeclaration("docs/catalog.json", "records", "key")},
		{name: "missing source", declaration: json.RawMessage(`{"format":"records","identifier_field":"id"}`)},
		{name: "missing format", declaration: json.RawMessage(`{"source":"docs/catalog.json","identifier_field":"id"}`)},
		{name: "missing identifier field", declaration: json.RawMessage(`{"source":"docs/catalog.json","format":"records"}`)},
		{name: "invalid json", declaration: json.RawMessage(`{`)},
		{name: "null", declaration: json.RawMessage(`null`)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			catalogTestWriteFile(t, root, "docs/catalog.json", `{"records":[]}`)

			resolver, err := compileResolver(root, test.declaration, catalogTestValidResolution(), catalogTestExtractor{})
			if resolver != nil {
				t.Fatalf("resolver = %v, want nil", resolver)
			}
			catalogTestAssertKind(t, err, contract.ErrorKindInvalidProfile)
		})
	}
}

func TestCompileResolverRejectsUnsafeSource(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "parent traversal", source: "../x"},
		{name: "nested traversal", source: "docs/../../x"},
		{name: "backslash", source: `a\b`},
		{name: "absolute", source: "/abs"},
		{name: "drive absolute", source: "C:/x"},
		{name: "empty", source: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()

			resolver, err := compileResolver(
				root,
				catalogTestDeclaration(test.source, "records", "id"),
				catalogTestValidResolution(),
				catalogTestExtractor{},
			)
			if resolver != nil {
				t.Fatalf("resolver = %v, want nil", resolver)
			}
			catalogTestAssertKind(t, err, contract.ErrorKindInvalidProfile)
		})
	}
}

func TestCompileResolverRejectsUnsupportedResolution(t *testing.T) {
	wrongReferenceValue := catalogTestResolution(
		"syntax.pattern.captures.other",
		catalogTestTargetValue,
		catalogTestMatch,
		catalogTestCardinality,
	)
	wrongTargetValue := catalogTestResolution(
		catalogTestReferenceValue,
		"target_catalog.other",
		catalogTestMatch,
		catalogTestCardinality,
	)
	wrongMatch := catalogTestResolution(
		catalogTestReferenceValue,
		catalogTestTargetValue,
		"prefix",
		catalogTestCardinality,
	)
	wrongCardinality := catalogTestResolution(
		catalogTestReferenceValue,
		catalogTestTargetValue,
		catalogTestMatch,
		"zero_or_more",
	)

	tests := []struct {
		name       string
		resolution json.RawMessage
	}{
		{"wrong reference value", wrongReferenceValue},
		{"wrong target value", wrongTargetValue},
		{"wrong match", wrongMatch},
		{"wrong cardinality", wrongCardinality},
		{"missing fields", json.RawMessage(`{}`)},
		{"invalid json", json.RawMessage(`{`)},
		{"null", json.RawMessage(`null`)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			catalogTestWriteFile(t, root, "docs/catalog.json", `{"records":[]}`)

			resolver, err := compileResolver(root, catalogTestValidDeclaration(), test.resolution, catalogTestExtractor{})
			if resolver != nil {
				t.Fatalf("resolver = %v, want nil", resolver)
			}
			catalogTestAssertKind(t, err, contract.ErrorKindInvalidProfile)
		})
	}
}

func TestCompileResolverExtractorFailure(t *testing.T) {
	root := t.TempDir()
	catalogTestWriteFile(t, root, "docs/catalog.json", `{"records":[{"id":"REQ-100"}]}`)
	resolver := catalogTestCompile(t, root, catalogTestFailingExtractor{})

	resolution, err := resolver.Resolve(links.Candidate{Raw: "REQ-100"})
	if err == nil {
		t.Fatalf("Resolve() error = nil, want extractor failure (resolution: %#v)", resolution)
	}
	var compileErr *compileError
	if errors.As(err, &compileErr) {
		t.Fatalf("Resolve() error = %v, want a runtime error, not a compile error", err)
	}
}
