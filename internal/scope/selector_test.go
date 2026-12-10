package scope

import "testing"

func TestSelectorMatch(t *testing.T) {
	tests := []struct {
		name     string
		selector string
		path     string
		want     bool
	}{
		{name: "exact", selector: "docs/a.md", path: "docs/a.md", want: true},
		{name: "exact mismatch", selector: "docs/a.md", path: "docs/b.md", want: false},
		{name: "star in component", selector: "docs/*.md", path: "docs/a.md", want: true},
		{name: "star matches empty", selector: "docs/*.md", path: "docs/.md", want: true},
		{name: "star does not cross component", selector: "docs/*.md", path: "docs/sub/a.md", want: false},
		{name: "question one rune", selector: "docs/?.md", path: "docs/a.md", want: true},
		{name: "question one unicode rune", selector: "docs/?.md", path: "docs/я.md", want: true},
		{name: "question not two", selector: "docs/?.md", path: "docs/ab.md", want: false},
		{name: "globstar zero components", selector: "docs/**/a.md", path: "docs/a.md", want: true},
		{name: "globstar many components", selector: "docs/**/a.md", path: "docs/x/y/a.md", want: true},
		{name: "leading globstar zero", selector: "**/*.md", path: "a.md", want: true},
		{name: "leading globstar many", selector: "**/*.md", path: "x/y/a.md", want: true},
		{name: "trailing globstar", selector: "docs/**", path: "docs/a/b.md", want: true},
		{name: "trailing globstar zero", selector: "docs/**", path: "docs", want: true},
		{name: "case sensitive", selector: "Docs/*.md", path: "docs/a.md", want: false},
		{name: "star hidden", selector: "*.md", path: ".hidden.md", want: true},
		{name: "literal brackets match", selector: "[abc].md", path: "[abc].md", want: true},
		{name: "literal brackets not class", selector: "[abc].md", path: "a.md", want: false},
		{name: "literal plus", selector: "a+b.md", path: "a+b.md", want: true},
		{name: "literal plus not regexp", selector: "a+b.md", path: "aaab.md", want: false},
		{name: "middle star empty", selector: "a*c", path: "ac", want: true},
		{name: "middle star text", selector: "a*c", path: "abc", want: true},
		{name: "middle question", selector: "a?c", path: "abc", want: true},
		{name: "too few components", selector: "docs/**/a.md", path: "docs", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			selector, err := CompileSelector(test.selector)
			if err != nil {
				t.Fatalf("CompileSelector(%q): %v", test.selector, err)
			}
			if got := selector.Match(test.path); got != test.want {
				t.Fatalf("selector %q match %q = %v, want %v", test.selector, test.path, got, test.want)
			}
		})
	}
}

func TestSelectorPreservesConfiguredForm(t *testing.T) {
	selector, err := CompileSelector("./docs//*.md")
	if err != nil {
		t.Fatalf("CompileSelector: %v", err)
	}
	if selector.Raw() != "./docs//*.md" {
		t.Fatalf("Raw() = %q, want configured form", selector.Raw())
	}
	if selector.Normalized() != "docs/*.md" {
		t.Fatalf("Normalized() = %q, want %q", selector.Normalized(), "docs/*.md")
	}
}

func TestSelectorRejectsInvalidConfiguration(t *testing.T) {
	for _, value := range []string{"", "/docs/*.md", `docs\*.md`, "../docs/*.md"} {
		if _, err := CompileSelector(value); err == nil {
			t.Fatalf("CompileSelector(%q) succeeded, want error", value)
		}
	}
}
