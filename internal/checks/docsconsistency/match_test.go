package docsconsistency

import (
	"reflect"
	"testing"
)

func testRule(term string, mode MatchMode, caseSensitive bool) compiledRule {
	return compileRule(RetiredEntry{
		Term:          term,
		Match:         mode,
		CaseSensitive: caseSensitive,
	})
}

func TestMatchOffsetsSubstring(t *testing.T) {
	tests := []struct {
		name          string
		term          string
		caseSensitive bool
		data          string
		want          []int
	}{
		{
			name:          "case-sensitive exact bytes",
			term:          "foo",
			caseSensitive: true,
			data:          "Foo foo FOO foo",
			want:          []int{4, 12},
		},
		{
			name:          "case-insensitive ASCII bytes",
			term:          "foo",
			caseSensitive: false,
			data:          "Foo foo FOO foo",
			want:          []int{0, 4, 8, 12},
		},
		{
			name:          "non-overlapping adjacent matches",
			term:          "aa",
			caseSensitive: true,
			data:          "aaaaa",
			want:          []int{0, 2},
		},
		{
			name:          "substring ignores word boundaries",
			term:          "cat",
			caseSensitive: true,
			data:          "cats scatter _cat_",
			want:          []int{0, 6, 14},
		},
		{
			name:          "no match",
			term:          "missing",
			caseSensitive: true,
			data:          "nothing to see",
			want:          []int{},
		},
		{
			name:          "term longer than data",
			term:          "longer-term",
			caseSensitive: true,
			data:          "short",
			want:          []int{},
		},
		{
			name:          "non-ASCII bytes compared exactly",
			term:          "Ä",
			caseSensitive: false,
			data:          "ä Ä",
			want:          []int{3},
		},
		{
			name:          "no Unicode case folding",
			term:          "straße",
			caseSensitive: false,
			data:          "STRASSE straße",
			want:          []int{8},
		},
		{
			name:          "ASCII folding alongside exact non-ASCII",
			term:          "aä",
			caseSensitive: false,
			data:          "Aä AÄ",
			want:          []int{0},
		},
		{
			name:          "non-ASCII term exact bytes",
			term:          "старый",
			caseSensitive: true,
			data:          "x старый y",
			want:          []int{2},
		},
		{
			name:          "adjacent non-ASCII term",
			term:          "кот",
			caseSensitive: true,
			data:          "коткот",
			want:          []int{0, 6},
		},
		{
			name:          "multi-byte overlap consumes whole match",
			term:          "ab",
			caseSensitive: true,
			data:          "abababa",
			want:          []int{0, 2, 4},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rule := testRule(test.term, MatchSubstring, test.caseSensitive)
			got := rule.matchOffsets([]byte(test.data))
			if want := test.want; len(want) == 0 {
				if len(got) != 0 {
					t.Fatalf("matchOffsets(%q) = %v, want none", test.data, got)
				}
				return
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("matchOffsets(%q) = %v, want %v", test.data, got, test.want)
			}
		})
	}
}

func TestMatchOffsetsWordBoundaries(t *testing.T) {
	tests := []struct {
		name          string
		term          string
		caseSensitive bool
		data          string
		want          []int
	}{
		{"start and end of file are boundaries", "cat", true, "cat", []int{0}},
		{"spaces are boundaries", "cat", true, " cat ", []int{1}},
		{"hyphen is a boundary", "cat", true, "cat-dog", []int{0}},
		{"dot is a boundary", "cat", true, "cat.dog", []int{0}},
		{"punctuation is a boundary", "cat", true, "(cat)!", []int{1}},
		{"newlines and CR are boundaries", "cat", true, "\r\ncat\n", []int{2}},
		{"non-ASCII prefix is a boundary", "cat", true, "котcat", []int{6}},
		{"non-ASCII suffix is a boundary", "cat", true, "catкот", []int{0}},
		{"UTF-8 accented prefix is a boundary", "cat", true, "écat", []int{2}},
		{"UTF-8 accented suffix is a boundary", "cat", true, "caté", []int{0}},
		{"leading digit rejects", "cat", true, "9cat", []int{}},
		{"trailing digit rejects", "cat", true, "cat9", []int{}},
		{"leading underscore rejects", "cat", true, "_cat", []int{}},
		{"trailing underscore rejects", "cat", true, "cat_", []int{}},
		{"leading letter rejects", "cat", true, "xcat", []int{}},
		{"trailing letter rejects", "cat", true, "catx", []int{}},
		{"leading uppercase letter rejects", "cat", true, "Xcat", []int{}},
		{"trailing uppercase letter rejects", "cat", true, "catX", []int{}},
		{"case-insensitive accepts whole word", "cat", false, "Cat!", []int{0}},
		{"case-sensitive rejects different case", "cat", true, "Cat!", []int{}},
		{"case-insensitive rejects joined words", "cat", false, "catCat", []int{}},
		{"multiple whole words", "cat", true, "cat cat", []int{0, 4}},
		{"embedded word is skipped", "cat", true, "cats cat", []int{5}},
		{"joined repetitions are skipped", "cat", true, "catcat", []int{}},
		{"boundary rejection advances one byte", "cat", true, "ccat cat", []int{5}},
		{"non-overlapping whole words", "aa", true, "aa aa aa", []int{0, 3, 6}},
		{"overlapping word match rejected on both sides", "aa", true, "aaa aa", []int{4}},
		{"term with punctuation respects edges", "old-name", true, "old-name", []int{0}},
		{"term with punctuation rejects left word byte", "old-name", true, "xold-name", []int{}},
		{"term with punctuation rejects right word byte", "old-name", true, "old-namex", []int{}},
		{"term with punctuation accepts punctuation neighbor", "old-name", true, "old-name!", []int{0}},
		{"line start boundary", "cat", true, "dog\ncat\ndog", []int{4}},
		{"hyphenated term does not match inside longer hyphenated word", "legacy-name", true, "legacy-name-old", []int{0}},
		{"hyphenated term inside longer word rejects", "legacy-name", true, "xlegacy-name", []int{}},
		{"underscore inside term is exact", "a_b", true, "a_b ab", []int{0}},
		{"underscore-adjacent term rejects", "a_b", true, "xa_b a_bx", []int{}},
		{"empty data", "cat", true, "", []int{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rule := testRule(test.term, MatchWord, test.caseSensitive)
			got := rule.matchOffsets([]byte(test.data))
			if len(test.want) == 0 {
				if len(got) != 0 {
					t.Fatalf("matchOffsets(%q) = %v, want none", test.data, got)
				}
				return
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("matchOffsets(%q) = %v, want %v", test.data, got, test.want)
			}
		})
	}
}

func TestMatchesAnyUsesBoundaries(t *testing.T) {
	if testRule("cat", MatchWord, true).matchesAny([]byte("scatter")) {
		t.Error("matchesAny(scatter) = true, want false")
	}
	if !testRule("cat", MatchWord, true).matchesAny([]byte("a cat!")) {
		t.Error("matchesAny(a cat!) = false, want true")
	}
	if !testRule("cat", MatchWord, false).matchesAny([]byte("CAT")) {
		t.Error("matchesAny(CAT) = false, want true for case-insensitive rule")
	}
	if testRule("cat", MatchWord, true).matchesAny([]byte("CAT")) {
		t.Error("matchesAny(CAT) = true, want false for case-sensitive rule")
	}
}

func TestLineIndexPositions(t *testing.T) {
	data := []byte("line1\nline2\n\nline4")
	index := newLineIndex(data)
	tests := []struct {
		offset int
		line   int
		column int
	}{
		{0, 1, 1},
		{4, 1, 5},
		{5, 1, 6},
		{6, 2, 1},
		{10, 2, 5},
		{11, 2, 6},
		{12, 3, 1},
		{13, 4, 1},
		{17, 4, 5},
	}
	for _, test := range tests {
		line, column := index.position(test.offset)
		if line != test.line || column != test.column {
			t.Errorf("position(%d) = (%d, %d), want (%d, %d)", test.offset, line, column, test.line, test.column)
		}
	}
}

func TestLineIndexCRLFAndUTF8ByteColumns(t *testing.T) {
	index := newLineIndex([]byte("ab\r\ncd"))
	if line, column := index.position(2); line != 1 || column != 3 {
		t.Errorf("CR position = (%d, %d), want (1, 3)", line, column)
	}
	if line, column := index.position(3); line != 1 || column != 4 {
		t.Errorf("LF position = (%d, %d), want (1, 4)", line, column)
	}
	if line, column := index.position(4); line != 2 || column != 1 {
		t.Errorf("line after CRLF = (%d, %d), want (2, 1)", line, column)
	}

	utf8Index := newLineIndex([]byte("éa\nx"))
	if line, column := utf8Index.position(2); line != 1 || column != 3 {
		t.Errorf("byte column after 2-byte rune = (%d, %d), want (1, 3)", line, column)
	}
	if line, column := utf8Index.position(4); line != 2 || column != 1 {
		t.Errorf("line after UTF-8 = (%d, %d), want (2, 1)", line, column)
	}
}
