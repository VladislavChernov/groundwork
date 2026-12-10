package scope

import "testing"

func TestNormalizePath(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "simple", input: "docs/a.md", want: "docs/a.md"},
		{name: "leading dot", input: "./docs/a.md", want: "docs/a.md"},
		{name: "inner dot", input: "docs/./a.md", want: "docs/a.md"},
		{name: "repeated slash", input: "./docs//a.md", want: "docs/a.md"},
		{name: "trailing slash", input: "docs/a.md/", want: "docs/a.md"},
		{name: "unicode", input: "docs/я.md", want: "docs/я.md"},
		{name: "literal dots", input: "docs/.../a.md", want: "docs/.../a.md"},
		{name: "empty", input: "", wantErr: true},
		{name: "only dot", input: ".", wantErr: true},
		{name: "absolute slash", input: "/docs/a.md", wantErr: true},
		{name: "drive absolute", input: "C:/docs/a.md", wantErr: true},
		{name: "normalized drive absolute", input: "./C:/docs/a.md", wantErr: true},
		{name: "backslash", input: `docs\a.md`, wantErr: true},
		{name: "parent traversal", input: "docs/../a.md", wantErr: true},
		{name: "unc", input: "//server/share/a.md", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizePath(test.input)
			if test.wantErr {
				if err == nil {
					t.Fatalf("NormalizePath(%q) = %q, want error", test.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizePath(%q): %v", test.input, err)
			}
			if got != test.want {
				t.Fatalf("NormalizePath(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestNormalizeSelector(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "glob", input: "docs/**/*.md", want: "docs/**/*.md"},
		{name: "normalized", input: "./docs//*.md", want: "docs/*.md"},
		{name: "question", input: "docs/?.md", want: "docs/?.md"},
		{name: "literal brackets", input: "docs/[a].md", want: "docs/[a].md"},
		{name: "empty", input: "", wantErr: true},
		{name: "spaces", input: "   ", wantErr: true},
		{name: "absolute", input: "/docs/*.md", wantErr: true},
		{name: "normalized absolute", input: "./C:/docs/*.md", wantErr: true},
		{name: "backslash", input: `docs\*.md`, wantErr: true},
		{name: "traversal", input: "../docs/*.md", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizeSelector(test.input)
			if test.wantErr {
				if err == nil {
					t.Fatalf("NormalizeSelector(%q) = %q, want error", test.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeSelector(%q): %v", test.input, err)
			}
			if got != test.want {
				t.Fatalf("NormalizeSelector(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}
