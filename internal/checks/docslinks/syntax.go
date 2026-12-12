package docslinks

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/contract"
	"github.com/VladislavChernov/groundwork/internal/links"
)

// templateV1TokenPatterns maps every template-v1 placeholder token to its
// regular expression.
var templateV1TokenPatterns = map[string]string{
	"digits": `[0-9]+`,
	"slug":   `[a-z0-9]+(?:-[a-z0-9]+)*`,
	"word":   `[A-Za-z0-9_]+`,
	"alnum":  `[A-Za-z0-9]+`,
	"hex":    `[0-9A-Fa-f]+`,
}

// compiledSyntax is a compiled template-v1 reference expression.
type compiledSyntax struct {
	pattern  *regexp.Regexp
	valueSub int
}

// templateSyntaxPayload is the JSON shape of a template-v1 syntax declaration.
//
// Notation is informational only and never selects the grammar.
type templateSyntaxPayload struct {
	Pattern templateSyntaxPattern `json:"pattern"`
}

// templateSyntaxPattern is the pattern block of a template-v1 syntax
// declaration.
type templateSyntaxPattern struct {
	Notation   string                 `json:"notation"`
	Expression string                 `json:"expression"`
	Captures   templateSyntaxCaptures `json:"captures"`
}

// templateSyntaxCaptures names the token whose occurrence is the reference value.
type templateSyntaxCaptures struct {
	ReferenceValue string `json:"reference_value"`
}

// templateSyntaxPart is one parsed piece of an expression: either literal text
// or a placeholder token.
type templateSyntaxPart struct {
	literal string
	token   string
}

// compileSyntax compiles one template-v1 syntax payload into a detector.
//
// Every grammar problem is reported as a *compileError with
// contract.ErrorKindInvalidProfile so the pipeline can stop before scanning.
func compileSyntax(raw json.RawMessage) (*compiledSyntax, error) {
	if len(raw) == 0 {
		return nil, newTemplateSyntaxError("syntax payload is empty")
	}

	var payload templateSyntaxPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, newTemplateSyntaxError("decode syntax payload: %v", err)
	}

	expression := payload.Pattern.Expression
	if expression == "" {
		return nil, newTemplateSyntaxError("syntax.pattern.expression is required")
	}

	parts, counts, err := parseTemplateV1Expression(expression)
	if err != nil {
		return nil, err
	}
	if len(counts) == 0 {
		return nil, newTemplateSyntaxError("syntax.pattern.expression %q has no placeholders", expression)
	}

	referenceValue := payload.Pattern.Captures.ReferenceValue
	if referenceValue == "" {
		return nil, newTemplateSyntaxError("syntax.pattern.captures.reference_value is required")
	}
	switch counts[referenceValue] {
	case 0:
		return nil, newTemplateSyntaxError("reference_value token %q does not occur in expression %q",
			referenceValue, expression)
	case 1:
		// Exactly one occurrence is the reference value.
	default:
		return nil, newTemplateSyntaxError("reference_value token %q occurs %d times in expression %q, want exactly once",
			referenceValue, counts[referenceValue], expression)
	}

	var builder strings.Builder
	for _, part := range parts {
		if part.token == "" {
			builder.WriteString(regexp.QuoteMeta(part.literal))
			continue
		}
		tokenPattern := templateV1TokenPatterns[part.token]
		if part.token == referenceValue {
			builder.WriteString("(")
			builder.WriteString(tokenPattern)
			builder.WriteString(")")
			continue
		}
		builder.WriteString("(?:")
		builder.WriteString(tokenPattern)
		builder.WriteString(")")
	}

	pattern, err := regexp.Compile(builder.String())
	if err != nil {
		return nil, newTemplateSyntaxError("compile syntax expression %q: %v", expression, err)
	}

	return &compiledSyntax{pattern: pattern, valueSub: 1}, nil
}

// parseTemplateV1Expression splits expression into literal and placeholder parts
// and counts each placeholder token.
func parseTemplateV1Expression(expression string) ([]templateSyntaxPart, map[string]int, error) {
	var parts []templateSyntaxPart
	counts := make(map[string]int)
	literalStart := 0

	for i := 0; i < len(expression); i++ {
		switch expression[i] {
		case '{':
			if literalStart < i {
				parts = append(parts, templateSyntaxPart{literal: expression[literalStart:i]})
			}
			end := strings.IndexByte(expression[i+1:], '}')
			if end < 0 {
				return nil, nil, newTemplateSyntaxError("unclosed placeholder in expression %q", expression)
			}
			end += i + 1
			token := expression[i+1 : end]
			if token == "" {
				return nil, nil, newTemplateSyntaxError("empty placeholder in expression %q", expression)
			}
			if _, ok := templateV1TokenPatterns[token]; !ok {
				return nil, nil, newTemplateSyntaxError("unknown placeholder token %q in expression %q", token, expression)
			}
			if len(parts) > 0 && parts[len(parts)-1].token != "" {
				return nil, nil, newTemplateSyntaxError("adjacent placeholders in expression %q", expression)
			}
			parts = append(parts, templateSyntaxPart{token: token})
			counts[token]++
			i = end
			literalStart = end + 1
		case '}':
			return nil, nil, newTemplateSyntaxError("literal %q outside placeholder in expression %q", '}', expression)
		}
	}

	if literalStart < len(expression) {
		parts = append(parts, templateSyntaxPart{literal: expression[literalStart:]})
	}
	return parts, counts, nil
}

// detect returns every non-overlapping template match in source, in line order
// and left-to-right within each line.
//
// Source.Path and Candidate.Family are intentionally left empty; the engine
// fills them in.
func (s *compiledSyntax) detect(source links.Source) []links.Candidate {
	lines := strings.Split(string(source.Content), "\n")
	var candidates []links.Candidate
	for index, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		for _, match := range s.pattern.FindAllString(line, -1) {
			candidates = append(candidates, links.Candidate{
				Raw: match,
				Source: contract.SourceLocation{
					Line: index + 1,
				},
			})
		}
	}
	return candidates
}

// value extracts the designated reference value from a full match.
//
// It returns false when raw is not a complete match or the designated capture
// is unavailable.
func (s *compiledSyntax) value(raw string) (string, bool) {
	match := s.pattern.FindStringSubmatch(raw)
	if match == nil || match[0] != raw {
		return "", false
	}
	if s.valueSub >= len(match) {
		return "", false
	}
	return match[s.valueSub], true
}

// newTemplateSyntaxError builds an invalid_profile compile error with a clear message.
func newTemplateSyntaxError(format string, args ...any) error {
	return &compileError{
		Kind:    contract.ErrorKindInvalidProfile,
		Message: fmt.Sprintf("docs.links: "+format, args...),
	}
}
