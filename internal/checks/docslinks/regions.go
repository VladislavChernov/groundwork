package docslinks

import "github.com/VladislavChernov/groundwork/internal/links"

// markdownSkippedRanges returns fenced-code and same-line inline-code ranges.
// It deliberately implements only the documented deterministic subset.
func markdownSkippedRanges(content []byte) []links.ByteRange {
	var ranges []links.ByteRange
	lineStart := 0
	inFence := false
	fenceChar := byte(0)
	fenceLength := 0
	fenceStart := 0
	for lineStart <= len(content) {
		lineEnd := lineStart
		for lineEnd < len(content) && content[lineEnd] != '\n' {
			lineEnd++
		}
		line := content[lineStart:lineEnd]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		indent, char, run := fenceMarker(line)
		if inFence {
			if char == fenceChar && run >= fenceLength && onlySpaceTab(line[indent+run:]) {
				ranges = append(ranges, links.ByteRange{Start: fenceStart, End: lineEnd + newlineLength(content, lineEnd)})
				inFence = false
			}
		} else if run >= 3 && (char == '`' || char == '~') {
			inFence = true
			fenceChar = char
			fenceLength = run
			fenceStart = lineStart
		}
		if lineEnd == len(content) {
			break
		}
		lineStart = lineEnd + 1
	}
	if inFence {
		ranges = append(ranges, links.ByteRange{Start: fenceStart, End: len(content)})
	}

	for _, line := range nonFenceLines(content, ranges) {
		ranges = append(ranges, inlineCodeRanges(content[line.start:line.end], line.start)...)
	}
	return mergeRanges(ranges)
}

type sourceLine struct{ start, end int }

func nonFenceLines(content []byte, fences []links.ByteRange) []sourceLine {
	var lines []sourceLine
	start := 0
	for start <= len(content) {
		end := start
		for end < len(content) && content[end] != '\n' {
			end++
		}
		inside := false
		for _, fence := range fences {
			if start < fence.End && fence.Start < end+newlineLength(content, end) {
				inside = true
				break
			}
		}
		if !inside {
			lines = append(lines, sourceLine{start: start, end: end - carriageReturn(content, start, end)})
		}
		if end == len(content) {
			break
		}
		start = end + 1
	}
	return lines
}

func inlineCodeRanges(line []byte, offset int) []links.ByteRange {
	var result []links.ByteRange
	for i := 0; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		start := i
		for i < len(line) && line[i] == '`' {
			i++
		}
		length := i - start
		j := i
		for j < len(line) {
			if line[j] != '`' {
				j++
				continue
			}
			closeStart := j
			for j < len(line) && line[j] == '`' {
				j++
			}
			if j-closeStart == length {
				result = append(result, links.ByteRange{Start: offset + start, End: offset + j})
				i = j
				break
			}
		}
	}
	return result
}

func fenceMarker(line []byte) (int, byte, int) {
	indent := 0
	for indent < len(line) && indent < 3 && line[indent] == ' ' {
		indent++
	}
	if indent == len(line) {
		return indent, 0, 0
	}
	char := line[indent]
	run := 0
	for indent+run < len(line) && line[indent+run] == char {
		run++
	}
	return indent, char, run
}

func onlySpaceTab(value []byte) bool {
	for _, item := range value {
		if item != ' ' && item != '\t' {
			return false
		}
	}
	return true
}

func newlineLength(content []byte, end int) int {
	if end < len(content) && content[end] == '\n' {
		return 1
	}
	return 0
}

func carriageReturn(content []byte, start, end int) int {
	if end > start && content[end-1] == '\r' {
		return 1
	}
	return 0
}

func mergeRanges(values []links.ByteRange) []links.ByteRange {
	if len(values) == 0 {
		return nil
	}
	for i := range values {
		if values[i].Start < 0 {
			values[i].Start = 0
		}
	}
	// Ranges are small; insertion sort keeps this dependency-free and stable.
	for i := 1; i < len(values); i++ {
		current := values[i]
		j := i
		for j > 0 && values[j-1].Start > current.Start {
			values[j] = values[j-1]
			j--
		}
		values[j] = current
	}
	out := []links.ByteRange{values[0]}
	for _, value := range values[1:] {
		last := &out[len(out)-1]
		if value.Start <= last.End {
			if value.End > last.End {
				last.End = value.End
			}
		} else {
			out = append(out, value)
		}
	}
	return out
}
