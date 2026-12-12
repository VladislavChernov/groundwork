package docslinks

import (
	"encoding/json"
	"errors"
	"reflect"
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
