package docsfreshness

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

func computeSourceValue(source Source, data []byte) (string, error) {
	switch source.Kind {
	case SourceTrimmedFile:
		trimmed := bytes.Trim(data, " \t\r\n")
		if len(trimmed) == 0 {
			return "", errors.New("trimmed_file source value is empty")
		}
		if bytes.IndexByte(trimmed, '\r') >= 0 || bytes.IndexByte(trimmed, '\n') >= 0 || bytes.IndexByte(trimmed, 0) >= 0 {
			return "", errors.New("trimmed_file source value contains a line break or NUL")
		}
		return string(trimmed), nil
	case SourceFirstHeadingDate:
		date, ok := firstHeadingDate(data)
		if !ok {
			return "", errors.New("first_heading_date source has no valid heading date")
		}
		return date, nil
	case SourceMatchingLineCount:
		count := 0
		for _, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, source.Match) {
				count++
			}
		}
		return strconv.Itoa(count), nil
	default:
		return "", errors.New("source kind is not supported")
	}
}

func firstHeadingDate(data []byte) (string, bool) {
	for _, line := range splitByteLines(data) {
		body, ok := atxHeadingBody(line)
		if !ok {
			continue
		}
		if date, ok := firstDateInText(body); ok {
			return date, true
		}
	}
	return "", false
}

func splitByteLines(data []byte) []string {
	lines := strings.Split(string(data), "\n")
	for index := range lines {
		lines[index] = strings.TrimSuffix(lines[index], "\r")
	}
	return lines
}

func atxHeadingBody(line string) (string, bool) {
	hashes := 0
	for hashes < len(line) && line[hashes] == '#' {
		hashes++
	}
	if hashes < 1 || hashes > 6 {
		return "", false
	}
	if hashes >= len(line) || (line[hashes] != ' ' && line[hashes] != '\t') {
		return "", false
	}
	return line[hashes+1:], true
}

func atxHeadingText(line string) (string, bool) {
	body, ok := atxHeadingBody(line)
	if !ok {
		return "", false
	}
	return strings.Trim(body, " \t"), true
}

func firstDateInText(text string) (string, bool) {
	for index := 0; index+10 <= len(text); index++ {
		candidate := text[index : index+10]
		if validGregorianDate(candidate) {
			return candidate, true
		}
	}
	return "", false
}

func validGregorianDate(value string) bool {
	if len(value) != 10 || value[4] != '-' || value[7] != '-' {
		return false
	}
	for _, index := range []int{0, 1, 2, 3, 5, 6, 8, 9} {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	year := decimalDigits(value[0:4])
	month := decimalDigits(value[5:7])
	day := decimalDigits(value[8:10])
	if year < 1 || year > 9999 || month < 1 || month > 12 {
		return false
	}
	return day >= 1 && day <= daysInMonth(year, month)
}

func decimalDigits(value string) int {
	result := 0
	for index := 0; index < len(value); index++ {
		result = result*10 + int(value[index]-'0')
	}
	return result
}

func daysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isLeapYear(year) {
			return 29
		}
		return 28
	default:
		return 0
	}
}

func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

func headerClaimMatches(data []byte, rendered string) bool {
	for _, line := range splitByteLines(data) {
		if strings.Trim(line, " \t") == rendered {
			return true
		}
	}
	return false
}

type navigationRow struct {
	line  int
	cells []string
}

var separatorCellPattern = regexp.MustCompile(`^:?-{3,}:?$`)

func parseNavigationTable(data []byte, section string, column int) ([]navigationRow, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("navigation table file is not valid UTF-8")
	}
	lines := splitByteLines(data)
	headingIndex := -1
	for index, line := range lines {
		text, ok := atxHeadingText(line)
		if !ok || text != section {
			continue
		}
		if headingIndex >= 0 {
			return nil, errors.New("navigation table section heading is duplicated")
		}
		headingIndex = index
	}
	if headingIndex < 0 {
		return nil, errors.New("navigation table section heading is missing")
	}

	headerIndex := headingIndex + 1
	for headerIndex < len(lines) && strings.Trim(lines[headerIndex], " \t") == "" {
		headerIndex++
	}
	if headerIndex >= len(lines) {
		return nil, errors.New("navigation table is missing after section heading")
	}
	headerCells, ok := parsePipeRow(lines[headerIndex])
	if !ok {
		return nil, errors.New("navigation table header row is missing or malformed")
	}
	if headerIndex+1 >= len(lines) {
		return nil, errors.New("navigation table separator row is missing")
	}
	separatorCells, ok := parsePipeRow(lines[headerIndex+1])
	if !ok || len(separatorCells) != len(headerCells) {
		return nil, errors.New("navigation table separator row is malformed")
	}
	for _, cell := range separatorCells {
		if !separatorCellPattern.MatchString(cell) {
			return nil, errors.New("navigation table separator row is malformed")
		}
	}
	if column < 1 || column > len(headerCells) {
		return nil, errors.New("navigation table column is outside the table")
	}

	rows := []navigationRow{}
	for index := headerIndex + 2; index < len(lines); index++ {
		trimmed := strings.Trim(lines[index], " \t")
		if !strings.HasPrefix(trimmed, "|") {
			break
		}
		cells, ok := parsePipeRow(lines[index])
		if !ok || len(cells) != len(headerCells) {
			return nil, errors.New("navigation table data row is malformed")
		}
		rows = append(rows, navigationRow{line: index + 1, cells: cells})
	}
	return rows, nil
}

func parsePipeRow(line string) ([]string, bool) {
	trimmed := strings.Trim(line, " \t")
	if len(trimmed) < 2 || trimmed[0] != '|' || trimmed[len(trimmed)-1] != '|' {
		return nil, false
	}
	parts := strings.Split(trimmed[1:len(trimmed)-1], "|")
	for index := range parts {
		parts[index] = strings.Trim(parts[index], " \t")
	}
	return parts, true
}

func extractNavigationTarget(cell string) (string, bool) {
	cell = strings.Trim(cell, " \t")
	if cell == "" {
		return "", false
	}
	var target string
	switch {
	case strings.HasPrefix(cell, "[") && strings.HasSuffix(cell, ")"):
		marker := strings.Index(cell, "](")
		if marker < 0 {
			return "", false
		}
		target = cell[marker+2 : len(cell)-1]
		if target == "" || strings.ContainsAny(target, "[]()") {
			return "", false
		}
	case strings.HasPrefix(cell, "`") || strings.HasSuffix(cell, "`"):
		if len(cell) < 2 || cell[0] != '`' || cell[len(cell)-1] != '`' {
			return "", false
		}
		inner := strings.Trim(cell[1:len(cell)-1], " \t")
		if inner == "" || strings.Contains(inner, "`") {
			return "", false
		}
		target = inner
	default:
		target = cell
	}
	return normalizeLocalTarget(target)
}

func normalizeLocalTarget(target string) (string, bool) {
	if target == "" {
		return "", false
	}
	for index := 0; index < len(target); index++ {
		current := target[index]
		if current <= 0x20 || current == 0x7F {
			return "", false
		}
		switch current {
		case '\\', ':', '#', '?':
			return "", false
		}
	}
	if strings.HasPrefix(target, "/") {
		return "", false
	}
	segments := strings.Split(target, "/")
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

func targetExists(rootDir, normalized string) bool {
	segments := strings.Split(normalized, "/")
	current := rootDir
	for index, segment := range segments {
		current = filepath.Join(current, segment)
		info, err := os.Lstat(current)
		if err != nil {
			return false
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return false
		}
		if index == len(segments)-1 {
			return info.Mode().IsRegular() || info.IsDir()
		}
		if !info.IsDir() {
			return false
		}
	}
	return false
}
