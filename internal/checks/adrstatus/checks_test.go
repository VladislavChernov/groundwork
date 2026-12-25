package adrstatus

import (
	"reflect"
	"testing"
)

func TestSplitLines(t *testing.T) {
	cases := []struct {
		name string
		data string
		want []string
	}{
		{"empty", "", []string{""}},
		{"single line no newline", "alpha", []string{"alpha"}},
		{"lf", "a\nb\n", []string{"a", "b", ""}},
		{"crlf", "a\r\nb\r\n", []string{"a", "b", ""}},
		{"removes only one trailing cr", "a\r\r\n", []string{"a\r", ""}},
		{"keeps inner cr", "a\rb\nc", []string{"a\rb", "c"}},
		{"lone cr line", "a\n\r\nb", []string{"a", "", "b"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := splitLines([]byte(test.data))
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("splitLines(%q) = %#v, want %#v", test.data, got, test.want)
			}
		})
	}
}

func TestATXHeadingText(t *testing.T) {
	cases := []struct {
		name   string
		line   string
		text   string
		wantOK bool
	}{
		{"h1", "# Title", "Title", true},
		{"h6", "###### Title", "Title", true},
		{"tab separator", "#\tTitle", "Title", true},
		{"multiple spaces separator", "#   Title", "Title", true},
		{"trim surrounding tabs", "#\t Title \t", "Title", true},
		{"empty after hash", "# ", "", true},
		{"hash only title", "#Title", "", false},
		{"seven hashes", "####### Title", "", false},
		{"leading space", " # Title", "", false},
		{"leading zero", "#", "", false},
		{"closing hashes kept", "## Title ##", "Title ##", true},
		{"no separator after one hash", "##", "", false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			text, ok := atxHeadingText(test.line)
			if ok != test.wantOK || text != test.text {
				t.Errorf("atxHeadingText(%q) = (%q, %v), want (%q, %v)", test.line, text, ok, test.text, test.wantOK)
			}
		})
	}
}

func TestParseSuccessors(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		successors, message := parseSuccessors("ADR-0001, ADR-0002.1, x_y")
		if message != "" {
			t.Fatalf("parseSuccessors message=%q, want empty", message)
		}
		want := []string{"ADR-0001", "ADR-0002.1", "x_y"}
		if !reflect.DeepEqual(successors, want) {
			t.Errorf("successors=%#v, want %#v", successors, want)
		}
	})

	t.Run("single with tabs", func(t *testing.T) {
		successors, message := parseSuccessors("\tADR-0001\t")
		if message != "" || !reflect.DeepEqual(successors, []string{"ADR-0001"}) {
			t.Errorf("successors=%#v message=%q, want [ADR-0001]", successors, message)
		}
	})

	cases := []struct {
		name string
		rest string
	}{
		{"empty", ""},
		{"only spaces", "   "},
		{"leading comma", ",ADR-0001"},
		{"trailing comma", "ADR-0001,"},
		{"empty element", "ADR-0001,,ADR-0002"},
		{"space element", "ADR-0001, ,ADR-0002"},
		{"leading dot", ".ADR-0001"},
		{"leading hyphen", "-ADR-0001"},
		{"space inside", "ADR 0001"},
		{"slash", "ADR/0001"},
		{"non-ascii", "ADR-Ä"},
		{"duplicate", "ADR-0001,ADR-0001"},
		{"duplicate spaced", "ADR-0001, ADR-0001"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			successors, message := parseSuccessors(test.rest)
			if message == "" {
				t.Errorf("parseSuccessors(%q) successors=%#v, want error", test.rest, successors)
			}
		})
	}
}

func TestExtractEntryToken(t *testing.T) {
	cases := []struct {
		rest string
		want string
		ok   bool
	}{
		{"ADR-0001: Title", "ADR-0001", true},
		{"a", "a", true},
		{"ADR-0002.md rest", "ADR-0002.md", true},
		{"", "", false},
		{": no id", "", false},
		{" [ADR-1]", "", false},
		{".dot-first", "", false},
		{"-dash-first", "", false},
	}
	for _, test := range cases {
		token, ok := extractEntryToken(test.rest)
		if token != test.want || ok != test.ok {
			t.Errorf("extractEntryToken(%q) = (%q, %v), want (%q, %v)", test.rest, token, ok, test.want, test.ok)
		}
	}
}

func TestExtractEntryLink(t *testing.T) {
	cases := []struct {
		name   string
		line   string
		target string
		ok     bool
	}{
		{"simple", "- [ADR-0001: One](0001-one.md)", "0001-one.md", true},
		{"trailing text ignored", "- [ADR-0001: One](0001-one.md) trailing", "0001-one.md", true},
		{"dot target", "- [A](./a.md)", "./a.md", true},
		{"target with fragment is form-valid", "- [A](a.md#x)", "a.md#x", true},
		{"no link", "- ADR-0001", "", false},
		{"two links", "- [A](a.md) [B](b.md)", "", false},
		{"no opening bracket", "- A](a.md)", "", false},
		{"no closing paren", "- [A](a.md", "", false},
		{"empty target", "- [A]()", "", false},
		{"space in target", "- [A](a b.md)", "", false},
		{"control in target", "- [A](a\tb.md)", "", false},
		{"nul in target", "- [A](a\x00b.md)", "", false},
		{"del in target", "- [A](a\x7fb.md)", "", false},
		{"bracket in target", "- [A](a[b.md)", "", false},
		{"close bracket in target", "- [A](a]b.md)", "", false},
		{"open paren in target", "- [A](a(b.md)", "", false},
		{"nested parens", "- [A](a(b).md)", "", false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			target, ok := extractEntryLink(test.line)
			if target != test.target || ok != test.ok {
				t.Errorf("extractEntryLink(%q) = (%q, %v), want (%q, %v)", test.line, target, ok, test.target, test.ok)
			}
		})
	}
}

func TestNormalizeRegistryTarget(t *testing.T) {
	cases := []struct {
		name         string
		registryPath string
		target       string
		want         string
		ok           bool
	}{
		{"sibling", "docs/decisions/README.md", "0001-first.md", "docs/decisions/0001-first.md", true},
		{"same directory dot", "docs/decisions/README.md", "./0001-first.md", "docs/decisions/0001-first.md", true},
		{"dotdot stays in root", "docs/decisions/README.md", "../second.md", "docs/second.md", true},
		{"dotdot to root file", "docs/decisions/README.md", "../../README.md", "README.md", true},
		{"empty segments ignored", "docs/decisions/README.md", "./sub//../0001-first.md", "docs/decisions/0001-first.md", true},
		{"trailing slash ignored", "docs/decisions/README.md", "sub/", "docs/decisions/sub", true},
		{"registry at root", "README.md", "docs/a.md", "docs/a.md", true},
		{"registry at root dot", "README.md", "./docs/./a.md", "docs/a.md", true},
		{"escape above root", "docs/decisions/README.md", "../../../x.md", "", false},
		{"escape above root file", "README.md", "../x.md", "", false},
		{"root only", "README.md", ".", "", false},
		{"root only slash", "README.md", "/", "", false},
		{"leading slash", "docs/README.md", "/x.md", "", false},
		{"empty target", "docs/README.md", "", "", false},
		{"backslash", "docs/README.md", `sub\x.md`, "", false},
		{"colon", "docs/README.md", "C:/x.md", "", false},
		{"hash", "docs/README.md", "x.md#frag", "", false},
		{"query", "docs/README.md", "x.md?q=1", "", false},
		{"space", "docs/README.md", "x y.md", "", false},
		{"control", "docs/README.md", "x\x01y.md", "", false},
		{"del", "docs/README.md", "x\x7fy.md", "", false},
		{"nul", "docs/README.md", "x\x00y.md", "", false},
		{"external scheme", "docs/README.md", "https://example.com/x.md", "", false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, ok := normalizeRegistryTarget(test.registryPath, test.target)
			if got != test.want || ok != test.ok {
				t.Errorf("normalizeRegistryTarget(%q, %q) = (%q, %v), want (%q, %v)",
					test.registryPath, test.target, got, ok, test.want, test.ok)
			}
		})
	}
}

func TestClaimSatisfied(t *testing.T) {
	cases := []struct {
		name     string
		data     []byte
		rendered string
		want     bool
	}{
		{"exact", []byte("Status: принято\n"), "Status: принято", true},
		{"crlf", []byte("Status: принято\r\n"), "Status: принято", true},
		{"surrounding spaces and tabs", []byte(" \tStatus: принято\t \n"), "Status: принято", true},
		{"inner whitespace differs", []byte("Status:  принято\n"), "Status: принято", false},
		{"no trailing newline", []byte("Status: принято"), "Status: принято", true},
		{"multiple lines match later", []byte("one\ntwo\nStatus: принято\n"), "Status: принято", true},
		{"template leading space is not trimmed", []byte("Status: принято\n"), " Status: принято", false},
		{"invalid UTF-8 does not match", []byte("Status: \xff\n"), "Status: принято", false},
		{"empty data", []byte(""), "Status: принято", false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := claimSatisfied(test.data, test.rendered)
			if got != test.want {
				t.Errorf("claimSatisfied(%q, %q) = %v, want %v", test.data, test.rendered, got, test.want)
			}
		})
	}
}

func TestNodeOnCycle(t *testing.T) {
	t.Run("acyclic", func(t *testing.T) {
		graph := map[string][]string{
			"A": {"B"},
			"B": {"C"},
			"C": nil,
		}
		for _, node := range []string{"A", "B", "C"} {
			if nodeOnCycle(node, graph) {
				t.Errorf("nodeOnCycle(%q) = true, want false", node)
			}
		}
	})

	t.Run("cycle of two", func(t *testing.T) {
		graph := map[string][]string{
			"A": {"B"},
			"B": {"A"},
			"C": {"A"},
		}
		if !nodeOnCycle("A", graph) || !nodeOnCycle("B", graph) {
			t.Error("A and B must be on the cycle")
		}
		if nodeOnCycle("C", graph) {
			t.Error("C reaches the cycle but is not on it")
		}
	})

	t.Run("cycle of three and tail", func(t *testing.T) {
		graph := map[string][]string{
			"T": {"A"},
			"A": {"B"},
			"B": {"C"},
			"C": {"A"},
			"D": {"B"},
			"E": nil,
		}
		for _, node := range []string{"A", "B", "C"} {
			if !nodeOnCycle(node, graph) {
				t.Errorf("nodeOnCycle(%q) = false, want true", node)
			}
		}
		for _, node := range []string{"T", "D", "E"} {
			if nodeOnCycle(node, graph) {
				t.Errorf("nodeOnCycle(%q) = true, want false", node)
			}
		}
	})

	t.Run("intersecting cycles reported per node", func(t *testing.T) {
		graph := map[string][]string{
			"A": {"B", "C"},
			"B": {"A"},
			"C": {"D"},
			"D": {"C"},
		}
		for _, node := range []string{"A", "B", "C", "D"} {
			if !nodeOnCycle(node, graph) {
				t.Errorf("nodeOnCycle(%q) = false, want true", node)
			}
		}
	})

	t.Run("shared entry to two cycles", func(t *testing.T) {
		graph := map[string][]string{
			"X": {"A", "C"},
			"A": {"B"},
			"B": {"A"},
			"C": {"D"},
			"D": {"C"},
		}
		if nodeOnCycle("X", graph) {
			t.Error("nodeOnCycle(X) = true, want false: X is not on either cycle")
		}
	})
}
