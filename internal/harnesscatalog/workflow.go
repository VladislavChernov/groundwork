package harnesscatalog

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type workflowJob struct {
	key   string
	name  string
	block []string
}

var matrixExpressionRE = regexp.MustCompile(`\$\{\{\s*matrix\.([A-Za-z0-9_-]+)\s*\}\}`)

// WorkflowJobNames returns the display names of the jobs declared in a GitHub
// Actions workflow. Matrix expressions of the form ${{ matrix.<key> }} in a job
// name are expanded from strategy.matrix.include entries.
func WorkflowJobNames(data []byte) ([]string, error) {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	jobsStart := -1
	for i, line := range lines {
		indent, content, err := splitYAMLIndent(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		if indent == 0 && strings.TrimSpace(stripYAMLComment(content)) == "jobs:" {
			jobsStart = i
			break
		}
	}
	if jobsStart < 0 {
		return nil, errors.New("workflow does not contain a top-level jobs: mapping")
	}

	var raw []workflowJob
	var current *workflowJob
	flush := func() {
		if current != nil {
			raw = append(raw, *current)
			current = nil
		}
	}
	for i := jobsStart + 1; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t\r")
		if strings.TrimSpace(line) == "" {
			if current != nil {
				current.block = append(current.block, line)
			}
			continue
		}
		indent, content, err := splitYAMLIndent(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		trimmed := strings.TrimSpace(stripYAMLComment(content))
		if trimmed == "" {
			if current != nil {
				current.block = append(current.block, line)
			}
			continue
		}
		if indent == 0 {
			break
		}
		if indent == 2 {
			key, value, ok := parseYAMLMapping(content)
			if !ok || strings.TrimSpace(value) != "" {
				flush()
				continue
			}
			flush()
			current = &workflowJob{key: unquoteYAML(key)}
			current.block = append(current.block, line)
			continue
		}
		if current == nil {
			continue
		}
		current.block = append(current.block, line)
	}
	flush()
	if len(raw) == 0 {
		return nil, errors.New("workflow jobs mapping is empty")
	}

	var names []string
	for _, job := range raw {
		name := job.key
		for _, line := range job.block {
			indent, content, err := splitYAMLIndent(line)
			if err != nil {
				return nil, err
			}
			if indent != 4 {
				continue
			}
			key, value, ok := parseYAMLMapping(content)
			if ok && strings.TrimSpace(key) == "name" {
				name = unquoteYAML(value)
				break
			}
		}
		expanded, err := expandMatrixJobName(name, job.block)
		if err != nil {
			return nil, fmt.Errorf("job %q: %w", job.key, err)
		}
		names = append(names, expanded...)
	}
	return names, nil
}

func expandMatrixJobName(name string, block []string) ([]string, error) {
	matches := matrixExpressionRE.FindAllStringSubmatch(name, -1)
	if len(matches) == 0 {
		return []string{name}, nil
	}
	var keys []string
	seen := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		if _, ok := seen[match[1]]; ok {
			continue
		}
		seen[match[1]] = struct{}{}
		keys = append(keys, match[1])
	}
	entries, err := parseMatrixInclude(block)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		complete := true
		for _, key := range keys {
			if _, ok := entry[key]; !ok {
				complete = false
				break
			}
		}
		if !complete {
			continue
		}
		expanded := matrixExpressionRE.ReplaceAllStringFunc(name, func(expression string) string {
			submatch := matrixExpressionRE.FindStringSubmatch(expression)
			return entry[submatch[1]]
		})
		names = append(names, expanded)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("matrix expression in job name %q has no matching strategy.matrix.include entry", name)
	}
	return names, nil
}

func parseMatrixInclude(block []string) ([]map[string]string, error) {
	includeIndex := -1
	includeIndent := 0
	for i, line := range block {
		indent, content, err := splitYAMLIndent(line)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(stripYAMLComment(content)) == "include:" {
			includeIndex = i
			includeIndent = indent
			break
		}
	}
	if includeIndex < 0 {
		return nil, errors.New("matrix job name has no strategy.matrix.include entries")
	}
	var entries []map[string]string
	var current map[string]string
	dashIndent := -1
	for i := includeIndex + 1; i < len(block); i++ {
		line := block[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent, content, err := splitYAMLIndent(line)
		if err != nil {
			return nil, err
		}
		trimmed := strings.TrimSpace(stripYAMLComment(content))
		if trimmed == "" {
			continue
		}
		if indent <= includeIndent {
			break
		}
		if strings.HasPrefix(trimmed, "- ") || trimmed == "-" {
			dashIndent = indent
			current = map[string]string{}
			entries = append(entries, current)
			rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
			if rest != "" {
				key, value, ok := parseYAMLMapping(rest)
				if !ok {
					return nil, fmt.Errorf("invalid matrix include entry %q", rest)
				}
				current[unquoteYAML(strings.TrimSpace(key))] = unquoteYAML(value)
			}
			continue
		}
		if current == nil || (dashIndent >= 0 && indent <= dashIndent) {
			continue
		}
		key, value, ok := parseYAMLMapping(content)
		if !ok {
			continue
		}
		current[unquoteYAML(strings.TrimSpace(key))] = unquoteYAML(value)
	}
	if len(entries) == 0 {
		return nil, errors.New("strategy.matrix.include is empty")
	}
	return entries, nil
}

func splitYAMLIndent(line string) (int, string, error) {
	indent := 0
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case ' ':
			indent++
		case '\t':
			return 0, "", errors.New("tabs are not allowed for YAML indentation")
		default:
			return indent, line[i:], nil
		}
	}
	return indent, "", nil
}

func parseYAMLMapping(content string) (string, string, bool) {
	trimmed := strings.TrimSpace(stripYAMLComment(content))
	if trimmed == "" {
		return "", "", false
	}
	inSingle := false
	inDouble := false
	colon := -1
	for i := 0; i < len(trimmed); i++ {
		switch trimmed[i] {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case ':':
			if !inSingle && !inDouble {
				colon = i
			}
		}
		if colon >= 0 {
			break
		}
	}
	if colon <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(trimmed[:colon])
	value := strings.TrimSpace(trimmed[colon+1:])
	if key == "" {
		return "", "", false
	}
	return key, value, true
}

func stripYAMLComment(value string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble && (i == 0 || value[i-1] == ' ' || value[i-1] == '\t') {
				return strings.TrimRight(value[:i], " \t")
			}
		}
	}
	return strings.TrimRight(value, " \t")
}

func unquoteYAML(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		first := value[0]
		last := value[len(value)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}
