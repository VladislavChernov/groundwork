package profile

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestNormalizeSelector(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "leading dot", input: "./docs/**/*.md", want: "docs/**/*.md"},
		{name: "repeated separators", input: "docs//guides///intro.md", want: "docs/guides/intro.md"},
		{name: "internal dot segment", input: "docs/./guides/intro.md", want: "docs/guides/intro.md"},
		{name: "trailing separator", input: "docs/guides/", want: "docs/guides"},
		{name: "case preserved", input: "Docs/Guide.MD", want: "Docs/Guide.MD"},
		{name: "glob preserved", input: "docs/**/*.md", want: "docs/**/*.md"},
		{name: "empty", input: "", wantErr: true},
		{name: "root only", input: ".", wantErr: true},
		{name: "absolute", input: "/docs/a.md", wantErr: true},
		{name: "drive path", input: "C:/docs/a.md", wantErr: true},
		{name: "backslash", input: `docs\a.md`, wantErr: true},
		{name: "parent segment", input: "docs/../secret.md", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizeSelector(test.input)
			if test.wantErr {
				if err == nil {
					t.Fatalf("NormalizeSelector(%q)=%q, want error", test.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeSelector(%q): %v", test.input, err)
			}
			if got != test.want {
				t.Fatalf("NormalizeSelector(%q)=%q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestNormalizeScopeBinding(t *testing.T) {
	root := contract.RootSelection{ConfiguredPath: "./."}
	scope := contract.SourceScope{
		IncludeSelectors: []string{"docs//**/*.md", "README.md", "README.md"},
		ExcludeSelectors: []contract.ExcludeSelector{
			{Selector: "./docs//archive/**", Reason: "first reason"},
			{Selector: "docs/archive/**", Reason: "second reason"},
		},
	}

	binding, errs := NormalizeScopeBinding(root, scope)
	assertNoErrors(t, errs)

	if binding.Root.ConfiguredPath != "." {
		t.Fatalf("root=%q, want %q", binding.Root.ConfiguredPath, ".")
	}
	if want := []string{"README.md", "docs/**/*.md"}; !slices.Equal(binding.IncludeSelectors, want) {
		t.Fatalf("includes=%v, want %v", binding.IncludeSelectors, want)
	}
	if want := []string{"docs/archive/**"}; !slices.Equal(binding.ExcludeSelectors, want) {
		t.Fatalf("excludes=%v, want %v", binding.ExcludeSelectors, want)
	}
}

func TestNormalizeScopeBindingRejectsInvalidSelector(t *testing.T) {
	_, errs := NormalizeScopeBinding(contract.RootSelection{}, contract.SourceScope{
		IncludeSelectors: []string{"/absolute.md"},
	})

	item := assertErrorKind(t, errs, contract.ErrorKindInvalidConfiguration)
	if item.Selector == nil || *item.Selector != "/absolute.md" {
		t.Fatalf("selector=%v, want %q", item.Selector, "/absolute.md")
	}
}

func TestNormalizeScopeBindingRejectsAbsoluteRoot(t *testing.T) {
	_, errs := NormalizeScopeBinding(contract.RootSelection{ConfiguredPath: "/absolute"}, contract.SourceScope{})
	assertErrorKind(t, errs, contract.ErrorKindInvalidConfiguration)
}

func TestNormalizeScopeBindingAcceptsParentSegmentsInRoot(t *testing.T) {
	binding, errs := NormalizeScopeBinding(contract.RootSelection{ConfiguredPath: "../../clean"}, contract.SourceScope{})
	assertNoErrors(t, errs)
	if binding.Root.ConfiguredPath != "../../clean" {
		t.Fatalf("root=%q, want %q", binding.Root.ConfiguredPath, "../../clean")
	}
}

func TestNormalizeScopeBindingCleansRootLexically(t *testing.T) {
	binding, errs := NormalizeScopeBinding(contract.RootSelection{ConfiguredPath: "./docs/../root//"}, contract.SourceScope{})
	assertNoErrors(t, errs)
	if binding.Root.ConfiguredPath != "root" {
		t.Fatalf("root=%q, want %q", binding.Root.ConfiguredPath, "root")
	}
}

func TestNormalizeScopeBindingNormalizesDiscovery(t *testing.T) {
	root := contract.RootSelection{
		Discovery: &contract.RootDiscovery{
			SearchBase: "./search",
			Markers:    []string{"marker-b", "marker-a", "marker-b"},
		},
	}

	binding, errs := NormalizeScopeBinding(root, contract.SourceScope{})
	assertNoErrors(t, errs)
	if binding.Root.Discovery == nil {
		t.Fatal("discovery binding is nil")
	}
	if binding.Root.Discovery.SearchBase != "search" {
		t.Fatalf("search base=%q, want %q", binding.Root.Discovery.SearchBase, "search")
	}
	if want := []string{"marker-a", "marker-b"}; !slices.Equal(binding.Root.Discovery.Markers, want) {
		t.Fatalf("markers=%v, want %v", binding.Root.Discovery.Markers, want)
	}
}

func TestNormalizeScopeBindingRequiresDiscoverySearchBase(t *testing.T) {
	root := contract.RootSelection{
		Discovery: &contract.RootDiscovery{Markers: []string{"marker"}},
	}
	_, errs := NormalizeScopeBinding(root, contract.SourceScope{})
	assertErrorKind(t, errs, contract.ErrorKindInvalidProfile)
}

func TestFamilyBindingCanonicalizesJSON(t *testing.T) {
	first := Family{
		ID:            "custom",
		Mode:          contract.FamilyModeEnabled,
		Syntax:        json.RawMessage(`{"b": 2, "a": 1}`),
		TargetCatalog: json.RawMessage(`{"source":"catalog.json"}`),
		Resolution:    json.RawMessage(`{"match":"exact"}`),
	}
	second := Family{
		ID:            "custom",
		Mode:          contract.FamilyModeEnabled,
		Syntax:        json.RawMessage(`{ "a": 1, "b": 2 }`),
		TargetCatalog: json.RawMessage(`{"source":"catalog.json"}`),
		Resolution:    json.RawMessage(`{"match":"exact"}`),
	}

	firstBinding, err := first.Binding()
	if err != nil {
		t.Fatalf("first Binding: %v", err)
	}
	secondBinding, err := second.Binding()
	if err != nil {
		t.Fatalf("second Binding: %v", err)
	}
	if firstBinding != secondBinding {
		t.Fatalf("bindings differ:\nfirst=%+v\nsecond=%+v", firstBinding, secondBinding)
	}
}

func TestFamilyBindingTreatsNullAsAbsent(t *testing.T) {
	family := Family{
		ID:            "custom",
		Mode:          contract.FamilyModeDisabled,
		Syntax:        json.RawMessage(`{"pattern":"CUSTOM-{n}"}`),
		TargetCatalog: json.RawMessage(`null`),
		Resolution:    nil,
	}

	binding, err := family.Binding()
	if err != nil {
		t.Fatalf("Binding: %v", err)
	}
	if binding.TargetCatalog != "" {
		t.Fatalf("target catalog=%q, want empty", binding.TargetCatalog)
	}
	if binding.Resolution != "" {
		t.Fatalf("resolution=%q, want empty", binding.Resolution)
	}
}
