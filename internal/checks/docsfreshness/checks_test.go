package docsfreshness

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestComputeSourceValueTrimmedFile(t *testing.T) {
	valid := []struct {
		name string
		data string
		want string
	}{
		{name: "plain", data: "0.4.0", want: "0.4.0"},
		{name: "ascii surrounding whitespace", data: " \t\r\n  0.4.0 \t\r\n", want: "0.4.0"},
		{name: "crlf and trailing newline", data: "0.4.0\r\n", want: "0.4.0"},
		{name: "unicode and punctuation preserved", data: " \t версия-0.4.0/β \n", want: "версия-0.4.0/β"},
		{name: "non listed whitespace is preserved", data: "\vvalue\f", want: "\vvalue\f"},
		{name: "internal spaces preserved", data: "  a b  ", want: "a b"},
	}
	for _, test := range valid {
		t.Run(test.name, func(t *testing.T) {
			got, err := computeSourceValue(Source{ID: "version", Kind: SourceTrimmedFile, Path: "VERSION"}, []byte(test.data))
			if err != nil {
				t.Fatalf("computeSourceValue(%q) error: %v", test.data, err)
			}
			if got != test.want {
				t.Errorf("value=%q, want %q", got, test.want)
			}
		})
	}

	invalid := []struct {
		name string
		data string
	}{
		{name: "empty", data: ""},
		{name: "only whitespace", data: " \t\r\n\r\n\t "},
		{name: "internal newline", data: "a\nb"},
		{name: "internal CR", data: "a\rb"},
		{name: "internal LF after trim", data: "a\nb\n"},
		{name: "NUL", data: "a\x00b"},
		{name: "only NUL", data: "\x00"},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			if _, err := computeSourceValue(Source{ID: "version", Kind: SourceTrimmedFile, Path: "VERSION"}, []byte(test.data)); err == nil {
				t.Fatalf("computeSourceValue(%q) succeeded, want error", test.data)
			}
		})
	}
}

func TestComputeSourceValueFirstHeadingDate(t *testing.T) {
	cases := []struct {
		name    string
		data    string
		want    string
		wantErr bool
	}{
		{name: "simple heading", data: "# 2026-12-24\n", want: "2026-12-24"},
		{name: "no trailing newline", data: "## Release 2026-12-24", want: "2026-12-24"},
		{name: "CRLF", data: "# 2026-12-24\r\n", want: "2026-12-24"},
		{name: "tab separator", data: "#\t2024-02-29\r\n", want: "2024-02-29"},
		{name: "non heading date skipped", data: "2020-01-01\n## 2026-02-28\n", want: "2026-02-28"},
		{name: "first heading without date skipped", data: "# History\n### 2026-12-24\n", want: "2026-12-24"},
		{name: "invalid date skipped in heading", data: "# 2023-02-29\n## 2024-02-29\n", want: "2024-02-29"},
		{name: "first valid date in heading wins", data: "# 2026-13-01 2026-01-02 2025-05-05\n", want: "2026-01-02"},
		{name: "year zero invalid", data: "# 0000-01-01\n# 0001-01-01\n", want: "0001-01-01"},
		{name: "century non leap", data: "# 1900-02-29\n# 2000-02-29\n", want: "2000-02-29"},
		{name: "closing hashes do not matter", data: "# 2026-12-24 #\n", want: "2026-12-24"},
		{name: "date inside longer digits still matched", data: "# 12026-12-24\n", want: "2026-12-24"},
		{name: "heading in fence counts", data: "```\n# 2026-12-24\n```\n", want: "2026-12-24"},
		{name: "h1 through h6", data: "###### 2026-01-01\n", want: "2026-01-01"},
		{name: "seven hashes not heading", data: "####### 2026-12-24\n", wantErr: true},
		{name: "leading space not heading", data: " # 2026-12-24\n", wantErr: true},
		{name: "missing separator", data: "#2026-12-24\n", wantErr: true},
		{name: "no heading", data: "text 2026-12-24\n", wantErr: true},
		{name: "empty", data: "", wantErr: true},
		{name: "no valid date", data: "# 2026-02-30\n# 2026-13-01\n# 2026-00-10\n", wantErr: true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, err := computeSourceValue(Source{ID: "date", Kind: SourceFirstHeadingDate, Path: "CHANGELOG.md"}, []byte(test.data))
			if test.wantErr {
				if err == nil {
					t.Fatalf("value=%q, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("computeSourceValue error: %v", err)
			}
			if got != test.want {
				t.Errorf("value=%q, want %q", got, test.want)
			}
		})
	}
}

func TestComputeSourceValueMatchingLineCount(t *testing.T) {
	cases := []struct {
		name  string
		data  string
		match string
		want  string
	}{
		{name: "zero", data: "nothing\n", match: "needle", want: "0"},
		{name: "empty file", data: "", match: "needle", want: "0"},
		{name: "case sensitive exact bytes", data: "a\nb a\nA\na\n", match: "a", want: "3"},
		{name: "line counted once despite repeats", data: "x x x\n", match: "x", want: "1"},
		{name: "two matches", data: "- [ADR-1]\nno\n- [ADR-2]\n", match: "- [ADR-", want: "2"},
		{name: "CRLF line still contains match", data: "match\r\nother\r\nmatch\r\n", match: "match", want: "2"},
		{name: "trailing newline adds no match", data: "needle\n", match: "needle", want: "1"},
		{name: "no trailing newline", data: "a\nneedle", match: "needle", want: "1"},
		{name: "unicode literal", data: "да\nнет\nда ещё\n", match: "да", want: "2"},
		{name: "regex characters are literal", data: "a.c\nabc\n", match: "a.c", want: "1"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, err := computeSourceValue(Source{ID: "count", Kind: SourceMatchingLineCount, Path: "NOTES.md", Match: test.match}, []byte(test.data))
			if err != nil {
				t.Fatalf("computeSourceValue error: %v", err)
			}
			if got != test.want {
				t.Errorf("value=%q, want %q", got, test.want)
			}
		})
	}
}

func TestComputeSourceValueUnknownKind(t *testing.T) {
	if _, err := computeSourceValue(Source{ID: "x", Kind: SourceKind("git_log"), Path: "x"}, []byte("x")); err == nil {
		t.Fatal("computeSourceValue accepted unknown kind")
	}
}

func TestHeaderClaimMatches(t *testing.T) {
	cases := []struct {
		name     string
		data     string
		rendered string
		want     bool
	}{
		{name: "exact line", data: "intro\n**Дата:** 2026-12-24.\noutro\n", rendered: "**Дата:** 2026-12-24.", want: true},
		{name: "spaces and tabs trimmed", data: " \t**Дата:** 2026-12-24.\t \r\n", rendered: "**Дата:** 2026-12-24.", want: true},
		{name: "CRLF line", data: "**Дата:** 2026-12-24.\r\n", rendered: "**Дата:** 2026-12-24.", want: true},
		{name: "only CR trimmed once", data: "**Дата:** 2026-12-24.\r\r\n", rendered: "**Дата:** 2026-12-24.\r", want: true},
		{name: "leading space mismatch when rendered lacks it", data: "  **Дата:** 2026-12-24.\r\n", rendered: " **Дата:** 2026-12-24.", want: false},
		{name: "stale value", data: "**Дата:** 2026-12-23.\n", rendered: "**Дата:** 2026-12-24.", want: false},
		{name: "substring line does not match", data: "prefix **Дата:** 2026-12-24.\n", rendered: "**Дата:** 2026-12-24.", want: false},
		{name: "suffix line does not match", data: "**Дата:** 2026-12-24. suffix\n", rendered: "**Дата:** 2026-12-24.", want: false},
		{name: "unicode byte value", data: "**Версия:** 0.4.0-β\n", rendered: "**Версия:** 0.4.0-β", want: true},
		{name: "dollar sign literal", data: "**Цена:** $1 $1\n", rendered: "**Цена:** $1 $1", want: true},
		{name: "internal spaces exact", data: "**Дата:**  2026-12-24.\n", rendered: "**Дата:** 2026-12-24.", want: false},
		{name: "empty file", data: "", rendered: "x", want: false},
		{name: "line anywhere including fence", data: "```\n**Дата:** 2026-12-24.\n```\n", rendered: "**Дата:** 2026-12-24.", want: true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := headerClaimMatches([]byte(test.data), test.rendered); got != test.want {
				t.Errorf("headerClaimMatches=%v, want %v", got, test.want)
			}
		})
	}
}

func TestParseNavigationTableValid(t *testing.T) {
	data := "# Top\n\n## Навигация\n\n| Документ | Путь |\n| --- | :---: |\n| Первый | `docs/a.md` |\n| Второй | docs/b.md |\n\ntext\n"
	rows, err := parseNavigationTable([]byte(data), "Навигация", 2)
	if err != nil {
		t.Fatalf("parseNavigationTable error: %v", err)
	}
	want := []navigationRow{
		{line: 7, cells: []string{"Первый", "`docs/a.md`"}},
		{line: 8, cells: []string{"Второй", "docs/b.md"}},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("rows=%+v, want %+v", rows, want)
	}

	t.Run("CRLF and heading whitespace", func(t *testing.T) {
		crlf := "# Top\r\n##\tНавигация \t\r\n| H | P |\r\n|:---|---:|\r\n| a | b |\r\n"
		rows, err := parseNavigationTable([]byte(crlf), "Навигация", 1)
		if err != nil {
			t.Fatalf("parseNavigationTable(CRLF) error: %v", err)
		}
		wantRows := []navigationRow{{line: 5, cells: []string{"a", "b"}}}
		if !reflect.DeepEqual(rows, wantRows) {
			t.Errorf("rows=%+v, want %+v", rows, wantRows)
		}
	})

	t.Run("no data rows", func(t *testing.T) {
		table := "## N\n| H |\n|---|\n## Next\n"
		rows, err := parseNavigationTable([]byte(table), "N", 1)
		if err != nil {
			t.Fatalf("parseNavigationTable(no rows) error: %v", err)
		}
		if rows == nil || len(rows) != 0 {
			t.Errorf("rows=%#v, want empty non-nil rows", rows)
		}
	})

	t.Run("table immediately after heading", func(t *testing.T) {
		table := "## N\n| H | P |\n|---|---|\n| a | b |\n"
		rows, err := parseNavigationTable([]byte(table), "N", 2)
		if err != nil || len(rows) != 1 || rows[0].line != 4 {
			t.Fatalf("rows=%+v err=%v, want one row at line 4", rows, err)
		}
	})

	t.Run("table ends at first non pipe line", func(t *testing.T) {
		table := "## N\n| H | P |\n|---|---|\n| a | b |\n| c | d |\nplain\n| e | f |\n"
		rows, err := parseNavigationTable([]byte(table), "N", 2)
		if err != nil {
			t.Fatalf("parseNavigationTable error: %v", err)
		}
		if len(rows) != 2 || rows[0].line != 4 || rows[1].line != 5 {
			t.Errorf("rows=%+v, want rows at lines 4 and 5 only", rows)
		}
	})

	t.Run("header cell may be empty with one cell", func(t *testing.T) {
		table := "## N\n||\n|---|\n||\n"
		rows, err := parseNavigationTable([]byte(table), "N", 1)
		if err != nil {
			t.Fatalf("parseNavigationTable error: %v", err)
		}
		if len(rows) != 1 || len(rows[0].cells) != 1 || rows[0].cells[0] != "" {
			t.Errorf("rows=%+v, want one row with one empty cell", rows)
		}
	})

	t.Run("all separator forms", func(t *testing.T) {
		for _, separator := range []string{"---", ":---", "---:", ":---:", "----"} {
			table := "## N\n| H |\n|" + separator + "|\n"
			if _, err := parseNavigationTable([]byte(table), "N", 1); err != nil {
				t.Errorf("separator %q rejected: %v", separator, err)
			}
		}
	})

	t.Run("section inside fence counts", func(t *testing.T) {
		table := "```\n## N\n```\n## N\n| H |\n|---|\n"
		if _, err := parseNavigationTable([]byte(table), "N", 1); err == nil {
			t.Error("parseNavigationTable accepted duplicate section heading in fence")
		}
	})
}

func TestParseNavigationTableInvalid(t *testing.T) {
	cases := []struct {
		name    string
		data    []byte
		section string
		column  int
	}{
		{name: "invalid UTF-8", data: []byte("## N\n| H |\n|---|\n\xff\n"), section: "N", column: 1},
		{name: "missing section", data: []byte("## Other\n| H |\n|---|\n"), section: "N", column: 1},
		{name: "duplicate section", data: []byte("## N\n| H |\n|---|\n## N\n"), section: "N", column: 1},
		{name: "closing hashes are part of text", data: []byte("## N ##\n| H |\n|---|\n"), section: "N", column: 1},
		{name: "heading requires separator", data: []byte("##N\n| H |\n|---|\n"), section: "N", column: 1},
		{name: "no table after section", data: []byte("## N\n\ntext\n"), section: "N", column: 1},
		{name: "table ends before header", data: []byte("## N\n"), section: "N", column: 1},
		{name: "malformed header missing trailing pipe", data: []byte("## N\n| H\n|---|\n"), section: "N", column: 1},
		{name: "malformed header single pipe", data: []byte("## N\n|\n|---|\n"), section: "N", column: 1},
		{name: "missing separator", data: []byte("## N\n| H |\n"), section: "N", column: 1},
		{name: "separator not pipe row", data: []byte("## N\n| H |\ntext\n"), section: "N", column: 1},
		{name: "separator wrong cell count", data: []byte("## N\n| H | P |\n|---|\n"), section: "N", column: 1},
		{name: "separator too short", data: []byte("## N\n| H |\n|--|\n"), section: "N", column: 1},
		{name: "separator colon only", data: []byte("## N\n| H |\n|:|\n"), section: "N", column: 1},
		{name: "separator wrong characters", data: []byte("## N\n| H |\n|:--x|\n"), section: "N", column: 1},
		{name: "column zero", data: []byte("## N\n| H |\n|---|\n"), section: "N", column: 0},
		{name: "column negative", data: []byte("## N\n| H |\n|---|\n"), section: "N", column: -1},
		{name: "column too large", data: []byte("## N\n| H |\n|---|\n"), section: "N", column: 2},
		{name: "data row missing trailing pipe", data: []byte("## N\n| H |\n|---|\n| a\n"), section: "N", column: 1},
		{name: "data row wrong cell count", data: []byte("## N\n| H | P |\n|---|---|\n| a |\n"), section: "N", column: 1},
		{name: "data row extra cell", data: []byte("## N\n| H |\n|---|\n| a | b |\n"), section: "N", column: 1},
		{name: "escaped pipe is still a separator", data: []byte("## N\n| H | P |\n|---|---|\n| a \\| b | c |\n"), section: "N", column: 1},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if rows, err := parseNavigationTable(test.data, test.section, test.column); err == nil {
				t.Errorf("parseNavigationTable succeeded with rows=%+v, want error", rows)
			}
		})
	}
}

func TestExtractNavigationTarget(t *testing.T) {
	cases := []struct {
		cell string
		want string
		ok   bool
	}{
		{cell: "", ok: false},
		{cell: " \t ", ok: false},
		{cell: "[Guide](docs/guide.md)", want: "docs/guide.md", ok: true},
		{cell: "[Guide](./docs//sub/../guide.md)", want: "docs/guide.md", ok: true},
		{cell: "[a [b]](docs/guide.md)", want: "docs/guide.md", ok: true},
		{cell: "[](docs/guide.md)", want: "docs/guide.md", ok: true},
		{cell: "[Guide]()", ok: false},
		{cell: "[Guide](docs/a b.md)", ok: false},
		{cell: "[Guide](docs/a\tb.md)", ok: false},
		{cell: "[Guide](docs/a\x00b.md)", ok: false},
		{cell: "[Guide](docs/a\x7fb.md)", ok: false},
		{cell: "[Guide](docs/[a].md)", ok: false},
		{cell: "[Guide](docs/(a).md)", ok: false},
		{cell: "[Guide](docs/a]b.md)", ok: false},
		{cell: "[Guide](docs/a)b.md)", ok: false},
		{cell: "[Guide](docs/a(b.md)", ok: false},
		{cell: "[Guide] (docs/guide.md)", ok: false},
		{cell: "[a](b)(c)", ok: false},
		{cell: "`docs/guide.md`", want: "docs/guide.md", ok: true},
		{cell: "` docs/./guide.md `", want: "docs/guide.md", ok: true},
		{cell: "`docs/guide.md", ok: false},
		{cell: "docs/guide.md`", ok: false},
		{cell: "``", ok: false},
		{cell: "`  `", ok: false},
		{cell: "`docs/`a.md`", ok: false},
		{cell: "docs/guide.md", want: "docs/guide.md", ok: true},
		{cell: "  ./docs//sub/../guide.md  ", want: "docs/guide.md", ok: true},
		{cell: "docs//guide.md", want: "docs/guide.md", ok: true},
		{cell: "a/b/../c", want: "a/c", ok: true},
		{cell: ".", ok: false},
		{cell: "./", ok: false},
		{cell: "..", ok: false},
		{cell: "../x.md", ok: false},
		{cell: "a/../..", ok: false},
		{cell: "a/..", ok: false},
		{cell: "a/../../b", ok: false},
		{cell: "/docs/guide.md", ok: false},
		{cell: "//server/share", ok: false},
		{cell: "C:/docs.md", ok: false},
		{cell: "C:docs.md", ok: false},
		{cell: `docs\guide.md`, ok: false},
		{cell: "https://example.com/docs", ok: false},
		{cell: "mailto:x@example.com", ok: false},
		{cell: "docs/guide.md#anchor", ok: false},
		{cell: "docs/guide.md?q=1", ok: false},
		{cell: "docs:guide.md", ok: false},
		{cell: "docs/a b.md", ok: false},
		{cell: "docs/a\x00b.md", ok: false},
		{cell: "docs/a\x1fb.md", ok: false},
		{cell: "docs/a\x7fb.md", ok: false},
		{cell: "docs /guide.md", ok: false},
		{cell: "docs/руководство.md", want: "docs/руководство.md", ok: true},
		{cell: "[Guide](docs/guide.md) ", want: "docs/guide.md", ok: true},
		{cell: " `https://example.com` ", ok: false},
		{cell: "`../outside.md`", ok: false},
	}
	for _, test := range cases {
		t.Run(test.cell, func(t *testing.T) {
			got, ok := extractNavigationTarget(test.cell)
			if ok != test.ok || (ok && got != test.want) {
				t.Errorf("extractNavigationTarget(%q)=(%q, %v), want (%q, %v)", test.cell, got, ok, test.want, test.ok)
			}
		})
	}
}

func TestTargetExists(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/guide.md", "guide\n")
	if err := os.MkdirAll(filepath.Join(base, "empty-dir"), 0o755); err != nil {
		t.Fatalf("mkdir empty-dir: %v", err)
	}

	if !targetExists(base, "docs/guide.md") {
		t.Error("targetExists(docs/guide.md)=false, want true")
	}
	if !targetExists(base, "docs") {
		t.Error("targetExists(docs)=false, want true for directory")
	}
	if !targetExists(base, "empty-dir") {
		t.Error("targetExists(empty-dir)=false, want true for directory")
	}
	if targetExists(base, "docs/missing.md") {
		t.Error("targetExists(missing)=true, want false")
	}
	if targetExists(base, "docs/guide.md/extra") {
		t.Error("targetExists(path below file)=true, want false")
	}

	linkErr := os.Symlink(filepath.Join(base, "docs", "guide.md"), filepath.Join(base, "docs", "link.md"))
	if linkErr != nil {
		t.Skipf("symlink creation unsupported: %v", linkErr)
	}
	if err := os.Symlink(filepath.Join(base, "docs"), filepath.Join(base, "linkdir")); err != nil {
		t.Fatalf("create directory symlink: %v", err)
	}
	if targetExists(base, "docs/link.md") {
		t.Error("targetExists(symlink file)=true, want false")
	}
	if targetExists(base, "linkdir") {
		t.Error("targetExists(symlink directory)=true, want false")
	}
	if targetExists(base, "linkdir/guide.md") {
		t.Error("targetExists(path through symlink directory)=true, want false")
	}
}

func TestNavigationRowHelpers(t *testing.T) {
	// Guard the table row parser against silent acceptance of malformed rows.
	for _, line := range []string{"", "|", "| a | b", "a | b |"} {
		if _, ok := parsePipeRow(line); ok && strings.TrimSpace(line) != "" && !strings.HasSuffix(strings.TrimSpace(line), "|") {
			t.Errorf("parsePipeRow(%q) accepted missing trailing pipe", line)
		}
	}
	if _, ok := parsePipeRow("|"); ok {
		t.Error("parsePipeRow accepted single pipe as a row")
	}
}
