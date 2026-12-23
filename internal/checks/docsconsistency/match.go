package docsconsistency

import "sort"

// compiledRule is one retired entry compiled for byte-wise matching.
type compiledRule struct {
	term          []byte
	mode          MatchMode
	caseSensitive bool
}

func compileRule(entry RetiredEntry) compiledRule {
	return compiledRule{
		term:          []byte(entry.Term),
		mode:          entry.Match,
		caseSensitive: entry.CaseSensitive,
	}
}

// matchOffsets returns non-overlapping match offsets from left to right.
// A candidate rejected by the word boundary advances the search by one byte.
func (r compiledRule) matchOffsets(data []byte) []int {
	if len(r.term) == 0 || len(data) < len(r.term) {
		return nil
	}
	offsets := []int{}
	limit := len(data) - len(r.term)
	for index := 0; index <= limit; {
		if !r.matchesAt(data, index) {
			index++
			continue
		}
		end := index + len(r.term)
		if r.mode == MatchWord && !wordBoundary(data, index, end) {
			index++
			continue
		}
		offsets = append(offsets, index)
		index = end
	}
	return offsets
}

func (r compiledRule) matchesAny(data []byte) bool {
	return len(r.matchOffsets(data)) > 0
}

func (r compiledRule) matchesAt(data []byte, offset int) bool {
	for termIndex := 0; termIndex < len(r.term); termIndex++ {
		current := data[offset+termIndex]
		wanted := r.term[termIndex]
		if current == wanted {
			continue
		}
		if r.caseSensitive {
			return false
		}
		if asciiLower(current) != asciiLower(wanted) {
			return false
		}
	}
	return true
}

func asciiLower(value byte) byte {
	if value >= 'A' && value <= 'Z' {
		return value + ('a' - 'A')
	}
	return value
}

func wordBoundary(data []byte, start, end int) bool {
	if start > 0 && isWordByte(data[start-1]) {
		return false
	}
	if end < len(data) && isWordByte(data[end]) {
		return false
	}
	return true
}

func isWordByte(value byte) bool {
	return value >= 'A' && value <= 'Z' ||
		value >= 'a' && value <= 'z' ||
		value >= '0' && value <= '9' ||
		value == '_'
}

// lineIndex maps byte offsets to 1-based line and byte column positions.
// Only '\n' starts a new line; '\r' is counted as part of the current line.
type lineIndex struct {
	newlines []int
}

func newLineIndex(data []byte) lineIndex {
	newlines := []int{}
	for index, value := range data {
		if value == '\n' {
			newlines = append(newlines, index)
		}
	}
	return lineIndex{newlines: newlines}
}

func (idx lineIndex) position(offset int) (int, int) {
	count := sort.SearchInts(idx.newlines, offset)
	line := count + 1
	lineStart := 0
	if count > 0 {
		lineStart = idx.newlines[count-1] + 1
	}
	return line, offset - lineStart + 1
}
