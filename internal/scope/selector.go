package scope

import "strings"

// Selector is a compiled root-relative path or glob.
//
// Matching is case-sensitive. Within one path component '*' matches zero or
// more characters and '?' matches exactly one character. A component that is
// exactly "**" matches zero or more whole path components. Every other
// character, including '[', ']' and '+', is matched literally. Backslashes are
// rejected by selector validation rather than treated as separators.
type Selector struct {
	raw        string
	normalized string
	segments   []string
}

// CompileSelector validates raw and compiles it for matching.
func CompileSelector(raw string) (Selector, error) {
	normalized, err := NormalizeSelector(raw)
	if err != nil {
		return Selector{}, err
	}
	return Selector{
		raw:        raw,
		normalized: normalized,
		segments:   strings.Split(normalized, "/"),
	}, nil
}

// Raw returns the selector exactly as configured. Results and diagnostics use
// this form so a profile can be matched back to its declaration.
func (s Selector) Raw() string {
	return s.raw
}

// Normalized returns the selector after path normalization.
func (s Selector) Normalized() string {
	return s.normalized
}

// Match reports whether value is selected. value is normalized with
// NormalizePath first; invalid paths never match.
func (s Selector) Match(value string) bool {
	normalized, err := NormalizePath(value)
	if err != nil {
		return false
	}
	return s.MatchNormalized(normalized)
}

// MatchNormalized reports whether an already normalized root-relative path is
// selected.
func (s Selector) MatchNormalized(value string) bool {
	if value == "" {
		return false
	}
	return matchSegments(s.segments, strings.Split(value, "/"))
}

func matchSegments(pattern, value []string) bool {
	type memoKey struct {
		pattern int
		value   int
	}
	memo := make(map[memoKey]bool, len(pattern)*len(value)+1)

	var match func(patternIndex, valueIndex int) bool
	match = func(patternIndex, valueIndex int) bool {
		key := memoKey{pattern: patternIndex, value: valueIndex}
		if result, ok := memo[key]; ok {
			return result
		}

		var result bool
		switch {
		case patternIndex == len(pattern):
			result = valueIndex == len(value)
		case pattern[patternIndex] == "**":
			result = match(patternIndex+1, valueIndex)
			if !result && valueIndex < len(value) {
				result = match(patternIndex, valueIndex+1)
			}
		case valueIndex == len(value):
			result = false
		default:
			result = matchComponent(pattern[patternIndex], value[valueIndex]) &&
				match(patternIndex+1, valueIndex+1)
		}

		memo[key] = result
		return result
	}

	return match(0, 0)
}

func matchComponent(pattern, value string) bool {
	patternRunes := []rune(pattern)
	valueRunes := []rune(value)

	previous := make([]bool, len(valueRunes)+1)
	previous[0] = true

	for _, patternRune := range patternRunes {
		current := make([]bool, len(valueRunes)+1)
		switch patternRune {
		case '*':
			current[0] = previous[0]
			for index := 1; index <= len(valueRunes); index++ {
				current[index] = previous[index] || current[index-1]
			}
		case '?':
			for index := 1; index <= len(valueRunes); index++ {
				current[index] = previous[index-1]
			}
		default:
			for index := 1; index <= len(valueRunes); index++ {
				current[index] = previous[index-1] && valueRunes[index-1] == patternRune
			}
		}
		previous = current
	}

	return previous[len(valueRunes)]
}
