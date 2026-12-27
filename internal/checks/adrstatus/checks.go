package adrstatus

import (
	"strings"
	"unicode/utf8"
)

func splitLines(data []byte) []string {
	lines := strings.Split(string(data), "\n")
	for index := range lines {
		lines[index] = strings.TrimSuffix(lines[index], "\r")
	}
	return lines
}

func atxHeadingText(line string) (string, bool) {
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
	return strings.Trim(line[hashes+1:], " \t"), true
}

func openingFence(line string) (byte, int, bool) {
	index := 0
	for index < len(line) && line[index] == ' ' {
		index++
	}
	if index > 3 || index >= len(line) || (line[index] != '`' && line[index] != '~') {
		return 0, 0, false
	}
	marker := line[index]
	end := index
	for end < len(line) && line[end] == marker {
		end++
	}
	length := end - index
	if length < 3 || (marker == '`' && strings.Contains(line[end:], "`")) {
		return 0, 0, false
	}
	return marker, length, true
}

func closingFence(line string, marker byte, minimumLength int) bool {
	index := 0
	for index < len(line) && line[index] == ' ' {
		index++
	}
	if index > 3 || index >= len(line) || line[index] != marker {
		return false
	}
	end := index
	for end < len(line) && line[end] == marker {
		end++
	}
	return end-index >= minimumLength && strings.Trim(line[end:], " \t") == ""
}

func linesOutsideCodeFences(lines []string) []bool {
	outside := make([]bool, len(lines))
	var marker byte
	fenceLength := 0
	for index, line := range lines {
		if marker != 0 {
			if closingFence(line, marker, fenceLength) {
				marker = 0
				fenceLength = 0
			}
			continue
		}
		if foundMarker, length, ok := openingFence(line); ok {
			marker = foundMarker
			fenceLength = length
			continue
		}
		outside[index] = true
	}
	return outside
}

func parseSuccessors(rest string) ([]string, string) {
	if rest == "" {
		return nil, "supersession list is empty"
	}
	parts := strings.Split(rest, ",")
	successors := make([]string, 0, len(parts))
	seen := map[string]struct{}{}
	for _, part := range parts {
		element := strings.Trim(part, " \t")
		if element == "" {
			return nil, "supersession list contains an empty element"
		}
		if !isADRIdentifier(element) {
			return nil, "supersession list contains a malformed identifier"
		}
		if _, exists := seen[element]; exists {
			return nil, "supersession list contains a duplicate identifier"
		}
		seen[element] = struct{}{}
		successors = append(successors, element)
	}
	return successors, ""
}

func extractEntryToken(rest string) (string, bool) {
	if rest == "" || !isIDStart(rest[0]) {
		return "", false
	}
	end := 1
	for end < len(rest) && isIDByte(rest[end]) {
		end++
	}
	return rest[:end], true
}

func extractEntryLink(trimmed string) (string, bool) {
	if strings.Count(trimmed, "](") != 1 {
		return "", false
	}
	open := strings.Index(trimmed, "](")
	if !strings.Contains(trimmed[:open], "[") {
		return "", false
	}
	close := strings.LastIndex(trimmed, ")")
	if close <= open+1 {
		return "", false
	}
	target := trimmed[open+2 : close]
	if target == "" {
		return "", false
	}
	for index := 0; index < len(target); index++ {
		current := target[index]
		if current <= 0x20 || current == 0x7F || current == '[' || current == ']' || current == '(' || current == ')' {
			return "", false
		}
	}
	return target, true
}

func normalizeRegistryTarget(registryPath, target string) (string, bool) {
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

	stack := []string{}
	if slash := strings.LastIndex(registryPath, "/"); slash >= 0 {
		stack = append(stack, strings.Split(registryPath[:slash], "/")...)
	}
	for _, segment := range strings.Split(target, "/") {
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

func parsedADRFromDocument(doc ADR, data []byte, config Config) (parsedADR, []Error) {
	parsed := parsedADR{ID: doc.ID, Path: doc.Path}
	if !utf8.Valid(data) {
		return parsed, []Error{newError(
			ErrorADRDocumentInvalid,
			stringPtr(doc.Path),
			nil,
			stringPtr(doc.ID),
			"ADR document is not valid UTF-8",
		)}
	}

	lines := splitLines(data)
	statusLines := []int{}
	supersededLines := []int{}
	for index, line := range lines {
		trimmed := strings.Trim(line, " \t")
		if strings.HasPrefix(trimmed, config.StatusPrefix) {
			statusLines = append(statusLines, index)
		}
		if strings.HasPrefix(trimmed, config.SupersededByPrefix) {
			supersededLines = append(supersededLines, index)
		}
	}

	errors := []Error{}
	switch len(statusLines) {
	case 0:
		errors = append(errors, newError(
			ErrorADRDocumentInvalid,
			stringPtr(doc.Path),
			nil,
			stringPtr(doc.ID),
			"ADR document has no status line",
		))
	case 1:
		index := statusLines[0]
		trimmed := strings.Trim(lines[index], " \t")
		label := strings.Trim(strings.TrimPrefix(trimmed, config.StatusPrefix), " \t")
		if label == "" {
			errors = append(errors, newError(
				ErrorADRDocumentInvalid,
				stringPtr(doc.Path),
				intPtr(index+1),
				stringPtr(doc.ID),
				"ADR status label is empty",
			))
			break
		}
		class, ok := config.StatusVocabulary[label]
		if !ok {
			errors = append(errors, newError(
				ErrorUnknownADRStatus,
				stringPtr(doc.Path),
				intPtr(index+1),
				stringPtr(doc.ID),
				"status label is not in status_vocabulary",
			))
			break
		}
		parsed.Class = class
		parsed.RawStatus = label
	default:
		errors = append(errors, newError(
			ErrorADRDocumentInvalid,
			stringPtr(doc.Path),
			nil,
			stringPtr(doc.ID),
			"ADR document has multiple status lines",
		))
	}

	switch len(supersededLines) {
	case 0:
	case 1:
		index := supersededLines[0]
		trimmed := strings.Trim(lines[index], " \t")
		rest := strings.Trim(strings.TrimPrefix(trimmed, config.SupersededByPrefix), " \t")
		successors, message := parseSuccessors(rest)
		if message != "" {
			errors = append(errors, newError(
				ErrorADRDocumentInvalid,
				stringPtr(doc.Path),
				intPtr(index+1),
				stringPtr(doc.ID),
				message,
			))
			break
		}
		parsed.Successors = successors
		parsed.SuccessorLine = index + 1
	default:
		errors = append(errors, newError(
			ErrorADRDocumentInvalid,
			stringPtr(doc.Path),
			intPtr(supersededLines[1]+1),
			stringPtr(doc.ID),
			"ADR document has multiple superseded-by lines",
		))
	}
	return parsed, errors
}

func parseRegistryDocument(reg Registry, data []byte) ([]registryEntry, []Error) {
	if !utf8.Valid(data) {
		return nil, []Error{newError(
			ErrorRegistryInvalid,
			stringPtr(reg.Path),
			nil,
			nil,
			"registry file is not valid UTF-8",
		)}
	}

	lines := splitLines(data)
	outsideFences := linesOutsideCodeFences(lines)
	headingIndex := -1
	for index, line := range lines {
		if !outsideFences[index] {
			continue
		}
		text, ok := atxHeadingText(line)
		if !ok || text != reg.Section {
			continue
		}
		if headingIndex >= 0 {
			return nil, []Error{newError(
				ErrorRegistryInvalid,
				stringPtr(reg.Path),
				nil,
				nil,
				"registry section heading is duplicated",
			)}
		}
		headingIndex = index
	}
	if headingIndex < 0 {
		return nil, []Error{newError(
			ErrorRegistryInvalid,
			stringPtr(reg.Path),
			nil,
			nil,
			"registry section heading is missing",
		)}
	}

	endIndex := len(lines)
	for index := headingIndex + 1; index < len(lines); index++ {
		if !outsideFences[index] {
			continue
		}
		if _, ok := atxHeadingText(lines[index]); ok {
			endIndex = index
			break
		}
	}

	entries := []registryEntry{}
	errors := []Error{}
	for index := headingIndex + 1; index < endIndex; index++ {
		if !outsideFences[index] {
			continue
		}
		trimmed := strings.Trim(lines[index], " \t")
		if !strings.HasPrefix(trimmed, reg.EntryPrefix) {
			continue
		}
		rest := trimmed[len(reg.EntryPrefix):]
		token, tokenOK := extractEntryToken(rest)
		target, linkOK := extractEntryLink(trimmed)
		if !tokenOK || !linkOK {
			errors = append(errors, newError(
				ErrorRegistryInvalid,
				stringPtr(reg.Path),
				intPtr(index+1),
				nil,
				"registry entry is malformed",
			))
			continue
		}
		entries = append(entries, registryEntry{
			Line:   index + 1,
			ADRID:  token,
			Target: target,
		})
	}
	return entries, errors
}

func claimSatisfied(data []byte, rendered string) bool {
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.Trim(line, " \t") == rendered {
			return true
		}
	}
	return false
}

func nodeOnCycle(start string, adjacency map[string][]string) bool {
	visited := map[string]bool{}
	stack := append([]string{}, adjacency[start]...)
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if current == start {
			return true
		}
		if visited[current] {
			continue
		}
		visited[current] = true
		stack = append(stack, adjacency[current]...)
	}
	return false
}
