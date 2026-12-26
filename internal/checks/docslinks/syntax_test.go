package docslinks

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
	"github.com/VladislavChernov/groundwork/internal/links"
)

// templateSyntaxJSON builds a template-v1 syntax payload for a test.
func templateSyntaxJSON(t *testing.T, expression, referenceValue string) json.RawMessage {
	t.Helper()

	var payload templateSyntaxPayload
	payload.Pattern.Notation = "template-v1"
	payload.Pattern.Expression = expression
	payload.Pattern.Captures.ReferenceValue = referenceValue

	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal syntax payload: %v", err)
	}
	return raw
}

func TestCompiledSyntaxDetect(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		reference  string
		content    string
		want       []links.Candidate
		wantValues []string
	}{
		{name: "digits", expression: "REQ-{digits}", reference: "digits", content: "REQ-123", want: []links.Candidate{{Raw: "REQ-123", Source: contract.SourceLocation{Line: 1}}}, wantValues: []string{"123"}},
		{name: "slug", expression: "TERM-{slug}", reference: "slug", content: "TERM-foo-bar", want: []links.Candidate{{Raw: "TERM-foo-bar", Source: contract.SourceLocation{Line: 1}}}, wantValues: []string{"foo-bar"}},
		{name: "hex", expression: "V{hex}", reference: "hex", content: "V1a2F", want: []links.Candidate{{Raw: "V1a2F", Source: contract.SourceLocation{Line: 1}}}, wantValues: []string{"1a2F"}},
		{name: "literal dot", expression: "A.B-{digits}", reference: "digits", content: "AXB-42\nA.B-7", want: []links.Candidate{{Raw: "A.B-7", Source: contract.SourceLocation{Line: 2}}}, wantValues: []string{"7"}},
		{name: "crlf lines", expression: "REQ-{digits}", reference: "digits", content: "intro\r\nREQ-1\r\nmiddle\r\nREQ-22\r\n", want: []links.Candidate{{Raw: "REQ-1", Source: contract.SourceLocation{Line: 2}}, {Raw: "REQ-22", Source: contract.SourceLocation{Line: 4}}}, wantValues: []string{"1", "22"}},
		{name: "multiple matches one line", expression: "REQ-{digits}", reference: "digits", content: "REQ-1 and REQ-22, then REQ-333", want: []links.Candidate{{Raw: "REQ-1", Source: contract.SourceLocation{Line: 1}}, {Raw: "REQ-22", Source: contract.SourceLocation{Line: 1}}, {Raw: "REQ-333", Source: contract.SourceLocation{Line: 1}}}, wantValues: []string{"1", "22", "333"}},
		{name: "two tokens digits", expression: "{slug}-{digits}", reference: "digits", content: "abc-123", want: []links.Candidate{{Raw: "abc-123", Source: contract.SourceLocation{Line: 1}}}, wantValues: []string{"123"}},
		{name: "two tokens slug", expression: "{slug}-{digits}", reference: "slug", content: "abc-123", want: []links.Candidate{{Raw: "abc-123", Source: contract.SourceLocation{Line: 1}}}, wantValues: []string{"abc"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			syntax, err := compileSyntax(templateSyntaxJSON(t, tt.expression, tt.reference))
			if err != nil {
				t.Fatalf("compileSyntax: %v", err)
			}

			got := syntax.detect(links.Source{Path: "docs/source.md", Content: []byte(tt.content)})
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("detect() = %#v, want %#v", got, tt.want)
			}

			for index, candidate := range got {
				if candidate.Family != "" {
					t.Errorf("candidate %d Family = %q, want empty", index, candidate.Family)
				}
				if candidate.Source.Path != "" {
					t.Errorf("candidate %d Source.Path = %q, want empty", index, candidate.Source.Path)
				}
				value, ok := syntax.value(candidate.Raw)
				if !ok {
					t.Fatalf("value(%q) returned ok=false", candidate.Raw)
				}
				if value != tt.wantValues[index] {
					t.Errorf("value(%q) = %q, want %q", candidate.Raw, value, tt.wantValues[index])
				}
			}

			if _, ok := syntax.value(""); ok {
				t.Errorf("value(%q) returned ok=true, want false", "")
			}
		})
	}
}

func TestCompileSyntaxErrors(t *testing.T) {
	tests := []struct {
		name string
		raw  json.RawMessage
	}{
		{name: "empty payload", raw: json.RawMessage("")},
		{name: "empty expression", raw: json.RawMessage(`{"pattern":{"expression":"","captures":{"reference_value":"digits"}}}`)},
		{name: "no placeholders", raw: json.RawMessage(`{"pattern":{"expression":"REQ","captures":{"reference_value":"digits"}}}`)},
		{name: "unknown token", raw: json.RawMessage(`{"pattern":{"expression":"REQ-{number}","captures":{"reference_value":"number"}}}`)},
		{name: "unclosed placeholder", raw: json.RawMessage(`{"pattern":{"expression":"REQ-{digits","captures":{"reference_value":"digits"}}}`)},
		{name: "stray closing brace", raw: json.RawMessage(`{"pattern":{"expression":"REQ-}digits","captures":{"reference_value":"digits"}}}`)},
		{name: "empty placeholder", raw: json.RawMessage(`{"pattern":{"expression":"REQ-{}","captures":{"reference_value":"digits"}}}`)},
		{name: "adjacent placeholders", raw: json.RawMessage(`{"pattern":{"expression":"{digits}{slug}","captures":{"reference_value":"digits"}}}`)},
		{name: "missing reference value", raw: json.RawMessage(`{"pattern":{"expression":"REQ-{digits}","captures":{}}}`)},
		{name: "empty reference value", raw: json.RawMessage(`{"pattern":{"expression":"REQ-{digits}","captures":{"reference_value":""}}}`)},
		{name: "absent reference token", raw: json.RawMessage(`{"pattern":{"expression":"REQ-{digits}","captures":{"reference_value":"slug"}}}`)},
		{name: "duplicate reference token", raw: json.RawMessage(`{"pattern":{"expression":"{digits}-{digits}","captures":{"reference_value":"digits"}}}`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			syntax, err := compileSyntax(tt.raw)
			if err == nil {
				t.Fatalf("compileSyntax() = %#v, want error", syntax)
			}
			if syntax != nil {
				t.Fatalf("compileSyntax() syntax = %#v, want nil", syntax)
			}

			var compileErr *compileError
			if !errors.As(err, &compileErr) {
				t.Fatalf("compileSyntax() error = %T %v, want *compileError", err, err)
			}
			if compileErr.Kind != contract.ErrorKindInvalidProfile {
				t.Fatalf("compileError.Kind = %q, want %q", compileErr.Kind, contract.ErrorKindInvalidProfile)
			}
			if compileErr.Message == "" {
				t.Fatal("compileError.Message is empty")
			}
		})
	}
}

func TestCompiledSyntaxBoundary(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		boundary   string
		content    string
		wantRaw    []string
	}{
		{
			name:       "defaults preserve partial match",
			expression: "REF-{digits}",
			content:    "REF-30XZ REF-31",
			wantRaw:    []string{"REF-30", "REF-31"},
		},
		{
			name:       "empty boundary preserves partial match",
			expression: "REF-{digits}",
			boundary:   `,"boundary":{}`,
			content:    "REF-30XZ REF-31",
			wantRaw:    []string{"REF-30", "REF-31"},
		},
		{
			name:       "word after rejects word bytes but accepts punctuation and end",
			expression: "REF-{digits}",
			boundary:   `,"boundary":{"after":{"kind":"word"}}`,
			content:    "REF-30XZ REF-31_ REF-32a REF-33. REF-34) REF-35, REF-36\r\nREF-37",
			wantRaw:    []string{"REF-33", "REF-34", "REF-35", "REF-36", "REF-37"},
		},
		{
			name:       "word before and after",
			expression: "REF-{digits}",
			boundary:   `,"boundary":{"before":{"kind":"word"},"after":{"kind":"word"}}`,
			content:    "XREF-1 REF-2Z (REF-3) XREF-4Z",
			wantRaw:    []string{"REF-3"},
		},
		{
			name:       "custom chars include hyphen",
			expression: "REF-{digits}",
			boundary:   `,"boundary":{"after":{"chars":"-"}}`,
			content:    "REF-1-2 REF-3. REF-4",
			wantRaw:    []string{"REF-3", "REF-4"},
		},
		{
			name:       "custom chars before",
			expression: "REF-{digits}",
			boundary:   `,"boundary":{"before":{"chars":"-"}}`,
			content:    "-REF-1 REF-2",
			wantRaw:    []string{"REF-2"},
		},
		{
			name:       "word plus custom punctuation",
			expression: "REF-{digits}",
			boundary:   `,"boundary":{"after":{"kind":"word","chars":"-"}}`,
			content:    "REF-1-2 REF-3. REF-4X",
			wantRaw:    []string{"REF-3"},
		},
		{
			name:       "rejected match does not hide later valid match",
			expression: "REF-{digits}",
			boundary:   `,"boundary":{"after":{"kind":"word"}}`,
			content:    "REF-30XZ REF-31.",
			wantRaw:    []string{"REF-31"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := json.RawMessage(`{"pattern":{"expression":"` + tt.expression + `","captures":{"reference_value":"digits"}` + tt.boundary + `}}`)
			syntax, err := compileSyntax(raw)
			if err != nil {
				t.Fatalf("compileSyntax: %v", err)
			}
			got := syntax.detect(links.Source{Content: []byte(tt.content)})
			gotRaw := make([]string, len(got))
			for i, candidate := range got {
				gotRaw[i] = candidate.Raw
				value, ok := syntax.value(candidate.Raw)
				if !ok || !strings.HasPrefix(candidate.Raw, "REF-") || value == "" {
					t.Errorf("candidate raw/value = %q/%q (ok=%t), want full raw and captured digits", candidate.Raw, value, ok)
				}
			}
			if !reflect.DeepEqual(gotRaw, tt.wantRaw) {
				t.Errorf("detected raw values = %v, want %v", gotRaw, tt.wantRaw)
			}
		})
	}
}

func TestCompiledSyntaxBoundaryStrictValidation(t *testing.T) {
	base := `{"pattern":{"expression":"REF-{digits}","captures":{"reference_value":"digits"},"boundary":%s}}`
	tests := []struct {
		name  string
		value string
	}{
		{name: "boundary is not object", value: `"word"`},
		{name: "side is not object", value: `{"after":"word"}`},
		{name: "unknown side", value: `{"around":{}}`},
		{name: "unknown side key", value: `{"after":{"extra":true}}`},
		{name: "unknown kind", value: `{"after":{"kind":"token"}}`},
		{name: "wrong kind type", value: `{"after":{"kind":true}}`},
		{name: "null kind", value: `{"after":{"kind":null}}`},
		{name: "wrong chars type", value: `{"after":{"chars":12}}`},
		{name: "null chars", value: `{"after":{"chars":null}}`},
		{name: "control char", value: `{"after":{"chars":"\n"}}`},
		{name: "non ascii char", value: `{"after":{"chars":"é"}}`},
		{name: "duplicate chars", value: `{"after":{"chars":"--"}}`},
		{name: "too many chars", value: `{"after":{"chars":" !\"#$%&'()*+,-./0123456789:;<=>?@"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compileSyntax(json.RawMessage(fmt.Sprintf(base, tt.value)))
			assertInvalidSyntax(t, err)
		})
	}
}

func TestCompiledSyntaxCaseFolding(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		folding    string
		content    string
		wantRaw    string
		wantValue  string
	}{
		{name: "none remains case sensitive", expression: "REF-{slug}", folding: `,"case_folding":"none"`, content: "ref-Mixed", wantRaw: "", wantValue: ""},
		{name: "absent folding keeps old case-sensitive behavior", expression: "REF-{slug}", content: "ref-Mixed", wantRaw: "", wantValue: ""},
		{name: "ascii folds literals and slug but preserves raw and value", expression: "REF-{slug}", folding: `,"case_folding":"ascii"`, content: "ref-MiXeD", wantRaw: "ref-MiXeD", wantValue: "MiXeD"},
		{name: "ascii does not fold non ascii literal", expression: "CAFÉ-{slug}", folding: `,"case_folding":"ascii"`, content: "café-test", wantRaw: "", wantValue: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := json.RawMessage(`{"pattern":{"expression":"` + tt.expression + `","captures":{"reference_value":"slug"}` + tt.folding + `}}`)
			syntax, err := compileSyntax(raw)
			if err != nil {
				t.Fatalf("compileSyntax: %v", err)
			}
			got := syntax.detect(links.Source{Content: []byte(tt.content)})
			if tt.wantRaw == "" {
				if len(got) != 0 {
					t.Fatalf("detect() = %#v, want no matches", got)
				}
				return
			}
			if len(got) != 1 || got[0].Raw != tt.wantRaw {
				t.Fatalf("detect() = %#v, want raw %q", got, tt.wantRaw)
			}
			value, ok := syntax.value(got[0].Raw)
			if !ok || value != tt.wantValue {
				t.Fatalf("value(%q) = %q, %t; want %q", got[0].Raw, value, ok, tt.wantValue)
			}
		})
	}
}

func TestCompiledSyntaxCaseFoldingValidation(t *testing.T) {
	for _, value := range []string{`"unicode"`, `true`, `null`, `1`} {
		t.Run(value, func(t *testing.T) {
			raw := json.RawMessage(`{"pattern":{"expression":"REF-{digits}","captures":{"reference_value":"digits"},"case_folding":` + value + `}}`)
			_, err := compileSyntax(raw)
			assertInvalidSyntax(t, err)
		})
	}
}

func assertInvalidSyntax(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("compileSyntax() error = nil, want invalid_profile")
	}
	var compileErr *compileError
	if !errors.As(err, &compileErr) || compileErr.Kind != contract.ErrorKindInvalidProfile {
		t.Fatalf("compileSyntax() error = %T %v, want invalid_profile compileError", err, err)
	}
}

func TestCompiledSyntaxDetectSkippedRangesWithCRLF(t *testing.T) {
	syntax, err := compileSyntax(templateSyntaxJSON(t, "REQ-{digits}", "digits"))
	if err != nil {
		t.Fatalf("compileSyntax: %v", err)
	}

	content := []byte("intro\r\nREQ-1\r\nskip REQ-2\r\nREQ-3\r\n")
	skippedStart := strings.Index(string(content), "REQ-2")
	if skippedStart < 0 {
		t.Fatal("test fixture does not contain skipped reference")
	}
	got := syntax.detect(links.Source{
		Content: content,
		SkippedRanges: []links.ByteRange{{
			Start: skippedStart,
			End:   skippedStart + len("REQ-2"),
		}},
	})
	want := []links.Candidate{
		{Raw: "REQ-1", Source: contract.SourceLocation{Line: 2}},
		{Raw: "REQ-3", Source: contract.SourceLocation{Line: 4}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("detect() = %#v, want %#v", got, want)
	}
}

func BenchmarkCompiledSyntaxDetectManyLines(b *testing.B) {
	syntax, err := compileSyntax(json.RawMessage(`{"pattern":{"expression":"REQ-{digits}","captures":{"reference_value":"digits"}}}`))
	if err != nil {
		b.Fatalf("compileSyntax: %v", err)
	}
	source := links.Source{Content: []byte(strings.Repeat("REQ-123\r\n", 2000))}
	b.ReportAllocs()
	b.SetBytes(int64(len(source.Content)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		syntax.detect(source)
	}
}
