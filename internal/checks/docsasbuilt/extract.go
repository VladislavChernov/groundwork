package docsasbuilt

import (
	"bytes"
	"strings"
)

type candidate struct {
	Path        string
	RangeRaw    string
	StartDigits string
	EndDigits   string
	Line        int
	Column      int
}

// extractCandidates lexically scans document bytes for as-built candidates.
// Lines are split by '\n', numbered from 1, and columns are 1-based byte
// offsets from the start of each line.
func extractCandidates(data []byte, suffixes []string) []candidate {
	candidates := []candidate{}
	lines := bytes.Split(data, []byte{'\n'})
	for index, line := range lines {
		scanLine(line, index+1, suffixes, &candidates)
	}
	return candidates
}

func scanLine(line []byte, lineNumber int, suffixes []string, out *[]candidate) {
	position := 0
	for position < len(line) {
		if !isPathByte(line[position]) {
			position++
			continue
		}
		start := position
		for position < len(line) && isPathByte(line[position]) {
			position++
		}
		end := position
		if line[start] == '/' {
			continue
		}
		if start > 0 && isBoundaryByte(line[start-1]) {
			continue
		}
		path := string(line[start:end])
		if !hasDeclaredSuffix(path, suffixes) {
			continue
		}
		if end >= len(line) || line[end] != ':' {
			continue
		}
		rangeEnd, startDigits, endDigits, ok := parseRange(line, end+1)
		if !ok {
			continue
		}
		*out = append(*out, candidate{
			Path:        path,
			RangeRaw:    string(line[end+1 : rangeEnd]),
			StartDigits: startDigits,
			EndDigits:   endDigits,
			Line:        lineNumber,
			Column:      start + 1,
		})
		position = rangeEnd
	}
}

func parseRange(line []byte, start int) (end int, startDigits, endDigits string, ok bool) {
	position := start
	digitStart := position
	for position < len(line) && isDigit(line[position]) {
		position++
	}
	if position == digitStart {
		return 0, "", "", false
	}
	first := string(line[digitStart:position])
	last := first
	if position < len(line) && line[position] == '-' {
		position++
		secondStart := position
		for position < len(line) && isDigit(line[position]) {
			position++
		}
		if position == secondStart {
			return 0, "", "", false
		}
		last = string(line[secondStart:position])
	}
	if position < len(line) && isBoundaryByte(line[position]) {
		return 0, "", "", false
	}
	return position, first, last, true
}

func hasDeclaredSuffix(path string, suffixes []string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

func isPathByte(value byte) bool {
	return value >= 'A' && value <= 'Z' ||
		value >= 'a' && value <= 'z' ||
		value >= '0' && value <= '9' ||
		value == '.' || value == '_' || value == '/' || value == '-'
}

func isBoundaryByte(value byte) bool {
	return isPathByte(value) || value == '\\' || value == ':'
}

func isDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

// normalizeTarget resolves a candidate path lexically against the effective
// root. Empty segments and "." are ignored, ".." pops the previous segment,
// and escaping the root or normalizing to an empty path is invalid.
func normalizeTarget(path string) (string, bool) {
	segments := strings.Split(path, "/")
	stack := make([]string, 0, len(segments))
	for _, segment := range segments {
		switch segment {
		case "", ".":
			continue
		case "..":
			if len(stack) == 0 {
				return "", false
			}
			stack = stack[:len(stack)-1]
		default:
			stack = append(stack, segment)
		}
	}
	if len(stack) == 0 {
		return "", false
	}
	return strings.Join(stack, "/"), true
}
