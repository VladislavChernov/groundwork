package scope

import (
	"fmt"
	"strings"
)

// NormalizePath validates a root-relative logical path and returns its
// canonical form.
//
// Logical paths always use '/' as the separator, preserve case, drop empty and
// "." components, and must not be absolute or escape the root through "..".
func NormalizePath(value string) (string, error) {
	if value == "" {
		return "", fmt.Errorf("path is empty")
	}
	if strings.ContainsRune(value, '\\') {
		return "", fmt.Errorf("path %q contains a backslash; use '/'", value)
	}
	if isAbsoluteLogicalPath(value) {
		return "", fmt.Errorf("path %q must be root-relative", value)
	}

	parts := strings.Split(value, "/")
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			return "", fmt.Errorf("path %q escapes the root", value)
		default:
			cleaned = append(cleaned, part)
		}
	}
	if len(cleaned) == 0 {
		return "", fmt.Errorf("path %q does not name a document", value)
	}
	normalized := strings.Join(cleaned, "/")
	if isAbsoluteLogicalPath(normalized) {
		return "", fmt.Errorf("path %q must be root-relative", value)
	}
	return normalized, nil
}

// NormalizeSelector validates a root-relative selector and returns its
// canonical form. Glob metacharacters are preserved; only path structure is
// normalized.
func NormalizeSelector(value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("selector is empty")
	}
	if strings.ContainsRune(value, '\\') {
		return "", fmt.Errorf("selector %q contains a backslash; use '/'", value)
	}
	if isAbsoluteLogicalPath(value) {
		return "", fmt.Errorf("selector %q must be root-relative", value)
	}

	parts := strings.Split(value, "/")
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			return "", fmt.Errorf("selector %q escapes the root", value)
		default:
			cleaned = append(cleaned, part)
		}
	}
	if len(cleaned) == 0 {
		return "", fmt.Errorf("selector %q does not select a document", value)
	}
	normalized := strings.Join(cleaned, "/")
	if isAbsoluteLogicalPath(normalized) {
		return "", fmt.Errorf("selector %q must be root-relative", value)
	}
	return normalized, nil
}

func isAbsoluteLogicalPath(value string) bool {
	if strings.HasPrefix(value, "/") {
		return true
	}
	// A drive-letter prefix is absolute on Windows and must never be accepted
	// as a logical root-relative path, even when running on another platform.
	if len(value) >= 2 && value[1] == ':' && isASCIILetter(value[0]) {
		return true
	}
	return false
}

func isASCIILetter(value byte) bool {
	return (value >= 'a' && value <= 'z') || (value >= 'A' && value <= 'Z')
}
