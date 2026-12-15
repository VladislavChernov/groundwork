package docslinks

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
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
	pattern     *regexp.Regexp
	valueSub    int
	beforeWord  bool
	afterWord   bool
	beforeChars string
	afterChars  string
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
	Notation    string                 `json:"notation"`
	Expression  string                 `json:"expression"`
	Captures    templateSyntaxCaptures `json:"captures"`
	Boundary    json.RawMessage        `json:"boundary,omitempty"`
	CaseFolding json.RawMessage        `json:"case_folding,omitempty"`
}

const maxBoundaryChars = 32

type compiledBoundarySide struct {
	word  bool
	chars string
}

type compiledBoundary struct {
	before compiledBoundarySide
	after  compiledBoundarySide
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
	caseFolding, err := parseCaseFolding(payload.Pattern.CaseFolding)
	if err != nil {
		return nil, err
	}
	boundary, err := parseTemplateSyntaxBoundary(payload.Pattern.Boundary)
	if err != nil {
		return nil, err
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
			builder.WriteString(templateLiteralPattern(part.literal, caseFolding == "ascii"))
			continue
		}
		tokenPattern := templateV1TokenPatterns[part.token]
		if caseFolding == "ascii" && part.token == "slug" {
			tokenPattern = `[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*`
		}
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

	return &compiledSyntax{
		pattern:     pattern,
		valueSub:    1,
		beforeWord:  boundary.before.word,
		afterWord:   boundary.after.word,
		beforeChars: boundary.before.chars,
		afterChars:  boundary.after.chars,
	}, nil
}

func parseCaseFolding(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "none", nil
	}
	if strings.TrimSpace(string(raw)) == "null" {
		return "", newTemplateSyntaxError("syntax.pattern.case_folding must be \"none\" or \"ascii\"")
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", newTemplateSyntaxError("decode syntax.pattern.case_folding: %v", err)
	}
	if value != "none" && value != "ascii" {
		return "", newTemplateSyntaxError("syntax.pattern.case_folding %q must be \"none\" or \"ascii\"", value)
	}
	return value, nil
}

func parseTemplateSyntaxBoundary(raw json.RawMessage) (compiledBoundary, error) {
	var result compiledBoundary
	if len(raw) == 0 {
		return result, nil
	}
	if strings.TrimSpace(string(raw)) == "null" {
		return result, newTemplateSyntaxError("syntax.pattern.boundary must be an object")
	}
	var sides map[string]json.RawMessage
	if err := json.Unmarshal(raw, &sides); err != nil || sides == nil {
		if err == nil {
			err = fmt.Errorf("must be an object")
		}
		return result, newTemplateSyntaxError("decode syntax.pattern.boundary: %v", err)
	}
	for _, name := range sortedRawKeys(sides) {
		if name != "before" && name != "after" {
			return result, newTemplateSyntaxError("unknown syntax.pattern.boundary member %q", name)
		}
	}
	for _, name := range []string{"before", "after"} {
		rawSide, ok := sides[name]
		if !ok {
			continue
		}
		side, err := parseTemplateSyntaxBoundarySide(name, rawSide)
		if err != nil {
			return result, err
		}
		if name == "before" {
			result.before = side
		} else {
			result.after = side
		}
	}
	return result, nil
}

func parseTemplateSyntaxBoundarySide(name string, raw json.RawMessage) (compiledBoundarySide, error) {
	var result compiledBoundarySide
	if strings.TrimSpace(string(raw)) == "null" {
		return result, newTemplateSyntaxError("syntax.pattern.boundary.%s must be an object", name)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		if err == nil {
			err = fmt.Errorf("must be an object")
		}
		return result, newTemplateSyntaxError("decode syntax.pattern.boundary.%s: %v", name, err)
	}
	for _, field := range sortedRawKeys(fields) {
		if field != "kind" && field != "chars" {
			return result, newTemplateSyntaxError("unknown syntax.pattern.boundary.%s member %q", name, field)
		}
	}

	kind := "none"
	if rawKind, ok := fields["kind"]; ok {
		if strings.TrimSpace(string(rawKind)) == "null" {
			return result, newTemplateSyntaxError("syntax.pattern.boundary.%s.kind must be \"none\" or \"word\"", name)
		}
		if err := json.Unmarshal(rawKind, &kind); err != nil {
			return result, newTemplateSyntaxError("decode syntax.pattern.boundary.%s.kind: %v", name, err)
		}
	}
	switch kind {
	case "none":
	case "word":
		result.word = true
	default:
		return result, newTemplateSyntaxError("syntax.pattern.boundary.%s.kind %q must be \"none\" or \"word\"", name, kind)
	}

	if rawChars, ok := fields["chars"]; ok {
		if strings.TrimSpace(string(rawChars)) == "null" {
			return result, newTemplateSyntaxError("syntax.pattern.boundary.%s.chars must be a string", name)
		}
		if err := json.Unmarshal(rawChars, &result.chars); err != nil {
			return result, newTemplateSyntaxError("decode syntax.pattern.boundary.%s.chars: %v", name, err)
		}
	}
	if len(result.chars) > maxBoundaryChars {
		return result, newTemplateSyntaxError("syntax.pattern.boundary.%s.chars exceeds the %d-character limit", name, maxBoundaryChars)
	}
	seen := make(map[byte]struct{}, len(result.chars))
	for i := 0; i < len(result.chars); i++ {
		char := result.chars[i]
		if char < 0x20 || char > 0x7e {
			return result, newTemplateSyntaxError("syntax.pattern.boundary.%s.chars must contain printable ASCII only", name)
		}
		if _, ok := seen[char]; ok {
			return result, newTemplateSyntaxError("syntax.pattern.boundary.%s.chars must not contain duplicates", name)
		}
		seen[char] = struct{}{}
	}
	return result, nil
}

func sortedRawKeys(values map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func templateLiteralPattern(literal string, foldASCII bool) string {
	if !foldASCII {
		return regexp.QuoteMeta(literal)
	}
	var builder strings.Builder
	for _, char := range literal {
		if char >= 'A' && char <= 'Z' {
			builder.WriteByte('[')
			builder.WriteByte(byte(char + ('a' - 'A')))
			builder.WriteByte(byte(char))
			builder.WriteByte(']')
			continue
		}
		if char >= 'a' && char <= 'z' {
			builder.WriteByte('[')
			builder.WriteByte(byte(char))
			builder.WriteByte(byte(char - ('a' - 'A')))
			builder.WriteByte(']')
			continue
		}
		builder.WriteString(regexp.QuoteMeta(string(char)))
	}
	return builder.String()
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
		for _, match := range s.pattern.FindAllStringIndex(line, -1) {
			start := lineOffset(source.Content, index) + match[0]
			end := lineOffset(source.Content, index) + match[1]
			if intersectsSkippedRanges(start, end, source.SkippedRanges) {
				continue
			}
			if match[0] > 0 && (s.beforeWord && isWordByte(line[match[0]-1]) ||
				strings.IndexByte(s.beforeChars, line[match[0]-1]) >= 0) {
				continue
			}
			if match[1] < len(line) && (s.afterWord && isWordByte(line[match[1]]) ||
				strings.IndexByte(s.afterChars, line[match[1]]) >= 0) {
				continue
			}
			candidates = append(candidates, links.Candidate{
				Raw: line[match[0]:match[1]],
				Source: contract.SourceLocation{
					Line: index + 1,
				},
			})
		}
	}
	return candidates
}

func lineOffset(content []byte, line int) int {
	current := 0
	for i, value := range content {
		if value == '\n' {
			if current == line {
				return i + 1
			}
			current++
		}
	}
	if current == line {
		return len(content)
	}
	return len(content)
}

func intersectsSkippedRanges(start, end int, ranges []links.ByteRange) bool {
	for _, skipped := range ranges {
		if skipped.Start >= end {
			return false
		}
		if start < skipped.End && skipped.Start < end {
			return true
		}
	}
	return false
}

func isWordByte(value byte) bool {
	return (value >= 'A' && value <= 'Z') || (value >= 'a' && value <= 'z') ||
		(value >= '0' && value <= '9') || value == '_'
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
