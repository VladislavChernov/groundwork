package docsasbuilt

import (
	"reflect"
	"testing"
)

func TestExtractCandidatesGrammarAndPositions(t *testing.T) {
	data := []byte("see foo.go:10 and bar.sh:2-3\nпривет a.go:01-003, b.go:0\r\nlast c.go:004")
	got := extractCandidates(data, []string{".go", ".sh"})
	want := []candidate{
		{Path: "foo.go", RangeRaw: "10", StartDigits: "10", EndDigits: "10", Line: 1, Column: 5},
		{Path: "bar.sh", RangeRaw: "2-3", StartDigits: "2", EndDigits: "3", Line: 1, Column: 19},
		{Path: "a.go", RangeRaw: "01-003", StartDigits: "01", EndDigits: "003", Line: 2, Column: 14},
		{Path: "b.go", RangeRaw: "0", StartDigits: "0", EndDigits: "0", Line: 2, Column: 27},
		{Path: "c.go", RangeRaw: "004", StartDigits: "004", EndDigits: "004", Line: 3, Column: 6},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("candidates=%+v, want %+v", got, want)
	}
}

func TestExtractCandidatesAllowedNeighbours(t *testing.T) {
	cases := []struct {
		name string
		line string
		want []candidate
	}{
		{
			name: "backtick",
			line: "`a.go:1`",
			want: []candidate{{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 2}},
		},
		{
			name: "parentheses",
			line: "(a.go:1)",
			want: []candidate{{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 2}},
		},
		{
			name: "brackets",
			line: "[a.go:1]",
			want: []candidate{{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 2}},
		},
		{
			name: "leading comma",
			line: "prefix,a.go:1",
			want: []candidate{{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 8}},
		},
		{
			name: "trailing comma",
			line: "a.go:1,",
			want: []candidate{{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 1}},
		},
		{
			name: "trailing tab",
			line: "a.go:1\tb",
			want: []candidate{{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 1}},
		},
		{
			name: "line end",
			line: "a.go:1",
			want: []candidate{{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 1}},
		},
		{
			name: "two candidates separated by comma",
			line: "a.go:1,b.go:2",
			want: []candidate{
				{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 1},
				{Path: "b.go", RangeRaw: "2", StartDigits: "2", EndDigits: "2", Line: 1, Column: 8},
			},
		},
		{
			name: "two candidates separated by slash-free punctuation",
			line: "a.go:1+(b.go:2)",
			want: []candidate{
				{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 1},
				{Path: "b.go", RangeRaw: "2", StartDigits: "2", EndDigits: "2", Line: 1, Column: 9},
			},
		},
		{
			name: "candidate after non-candidate",
			line: "bad.txt:1 a.sh:2",
			want: []candidate{
				{Path: "a.sh", RangeRaw: "2", StartDigits: "2", EndDigits: "2", Line: 1, Column: 11},
			},
		},
		{
			name: "repeated references are independent",
			line: "a.go:1 a.go:2 a.go:1",
			want: []candidate{
				{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 1},
				{Path: "a.go", RangeRaw: "2", StartDigits: "2", EndDigits: "2", Line: 1, Column: 8},
				{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 15},
			},
		},
		{
			name: "relative and repeated slash path forms",
			line: "./a//b-.go:1-1",
			want: []candidate{{Path: "./a//b-.go", RangeRaw: "1-1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 1}},
		},
		{
			name: "path with dot segments",
			line: "../a.go:0",
			want: []candidate{{Path: "../a.go", RangeRaw: "0", StartDigits: "0", EndDigits: "0", Line: 1, Column: 1}},
		},
		{
			name: "line boundary does not join candidates",
			line: "a.go:1\nb.go:2",
			want: []candidate{
				{Path: "a.go", RangeRaw: "1", StartDigits: "1", EndDigits: "1", Line: 1, Column: 1},
				{Path: "b.go", RangeRaw: "2", StartDigits: "2", EndDigits: "2", Line: 2, Column: 1},
			},
		},
	}
	suffixes := []string{".go", ".sh"}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := extractCandidates([]byte(test.line), suffixes)
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("candidates=%+v, want %+v", got, test.want)
			}
		})
	}
}

func TestExtractCandidatesRejectInvalidForms(t *testing.T) {
	lines := []string{
		"/foo.go:1",
		"//server/share/foo.go:1",
		`\foo.go:1`,
		":foo.go:1",
		`C:\dir\foo.go:1`,
		"C:/dir/foo.go:1",
		"https://example.com/foo.go:1",
		"https://example.com/foo.go:1-2",
		"foo.go:10-20-30",
		"foo.go:1-2-3",
		"foo.go:1x",
		"foo.go:01x",
		"foo.go:1_2",
		"foo.go:1.2",
		"foo.go:1/2",
		`foo.go:1\2`,
		"foo.go:1:2",
		"foo.go:1-",
		"foo.go:-1",
		"foo.go:",
		"foo.go:abc",
		"foo.txt:1",
		"foo.GO:1",
		"foo.go.bak:1",
		"foo.go.1:1",
		"foo.go :1",
		"foo.go\t:1",
		"foo.go\n:1",
		"a.go:1b.go:2",
		"foo.go:1.0",
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			if got := extractCandidates([]byte(line), []string{".go", ".sh"}); len(got) != 0 {
				t.Errorf("extractCandidates(%q)=%+v, want none", line, got)
			}
		})
	}
}

func TestExtractCandidatesSuffixRules(t *testing.T) {
	if got := extractCandidates([]byte("a.GO:1 a.go:1 b.sh:1 b.go:1"), []string{".go", ".sh"}); len(got) != 3 ||
		got[0].Path != "a.go" || got[1].Path != "b.sh" || got[2].Path != "b.go" {
		t.Errorf("case-sensitive suffix candidate extraction=%+v, want a.go, b.sh, b.go", got)
	}
	if got := extractCandidates([]byte("a.go:1"), nil); len(got) != 0 {
		t.Errorf("empty suffix list produced %+v, want none", got)
	}
	if got := extractCandidates([]byte("a.tar.gz:1 b.gz:1"), []string{".tar.gz"}); len(got) != 1 || got[0].Path != "a.tar.gz" {
		t.Errorf("compound suffix extraction=%+v, want a.tar.gz", got)
	}
}

func TestNormalizeTarget(t *testing.T) {
	valid := []struct {
		path string
		want string
	}{
		{"foo.go", "foo.go"},
		{"./foo.go", "foo.go"},
		{"a//b/./c.go", "a/b/c.go"},
		{"a/b/../c.go", "a/c.go"},
		{"a/../b.go", "b.go"},
		{"a/./../b.go", "b.go"},
		{"a/b/../../c.go", "c.go"},
		{"A/B.GO", "A/B.GO"},
		{"a/.../b.go", "a/.../b.go"},
		{"a/..hidden/b.go", "a/..hidden/b.go"},
		{`a\b.go`, `a\b.go`},
		{"a%2Fb.go", "a%2Fb.go"},
		{"a.go?x=1", "a.go?x=1"},
		{"a.go#frag", "a.go#frag"},
		{"a@rev.go", "a@rev.go"},
		{"a/*/b.go", "a/*/b.go"},
	}
	for _, test := range valid {
		got, ok := normalizeTarget(test.path)
		if !ok || got != test.want {
			t.Errorf("normalizeTarget(%q)=(%q, %v), want (%q, true)", test.path, got, ok, test.want)
		}
	}

	invalid := []string{
		"",
		".",
		"./.",
		"/",
		"../a.go",
		"a/../../b.go",
		"a/..",
		"a/../..",
		"..",
		"./../a.go",
		"a/b/../../../c.go",
	}
	for _, path := range invalid {
		if got, ok := normalizeTarget(path); ok || got != "" {
			t.Errorf("normalizeTarget(%q)=(%q, %v), want (\"\", false)", path, got, ok)
		}
	}
}
