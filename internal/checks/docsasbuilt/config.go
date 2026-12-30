package docsasbuilt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// Config is the validated project configuration for one check run.
type Config struct {
	SchemaVersion  string
	Root           string
	Documents      []string
	SourceSuffixes []string
}

// configError is a deterministic validation error.
type configError struct {
	message string
}

func (e *configError) Error() string {
	return e.message
}

func newConfigError(format string, args ...any) *configError {
	return &configError{message: fmt.Sprintf(format, args...)}
}

var topLevelFields = []string{
	"schema_version",
	"root",
	"documents",
	"source_suffixes",
}

// parseConfig parses and strictly validates one config document.
func parseConfig(data []byte) (Config, *configError) {
	if !utf8.Valid(data) {
		return Config{}, newConfigError("config is not valid UTF-8")
	}
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return Config{}, newConfigError("config must not contain a UTF-8 BOM")
	}
	trimmed := bytes.Trim(data, " \t\r\n")
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return Config{}, newConfigError("config must be a single JSON object")
	}
	if err := validateJSONDocument(trimmed); err != nil {
		return Config{}, err
	}

	var object map[string]json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.UseNumber()
	if err := decoder.Decode(&object); err != nil {
		return Config{}, newConfigError("config is not valid JSON")
	}

	if err := rejectUnknownFields(object, topLevelFields, "config"); err != nil {
		return Config{}, err
	}
	if err := requireFields(object, topLevelFields, "config"); err != nil {
		return Config{}, err
	}

	schemaVersion, err := parseJSONString(object["schema_version"], "schema_version")
	if err != nil {
		return Config{}, err
	}
	if schemaVersion != ConfigSchemaVersion {
		return Config{}, newConfigError("schema_version must be %q", ConfigSchemaVersion)
	}

	root, err := parseJSONString(object["root"], "root")
	if err != nil {
		return Config{}, err
	}
	if err := validateConfigRoot(root); err != nil {
		return Config{}, newConfigError("root: %v", err)
	}

	documents, err := parseDocuments(object["documents"])
	if err != nil {
		return Config{}, err
	}
	sourceSuffixes, err := parseSourceSuffixes(object["source_suffixes"])
	if err != nil {
		return Config{}, err
	}

	return Config{
		SchemaVersion:  schemaVersion,
		Root:           root,
		Documents:      documents,
		SourceSuffixes: sourceSuffixes,
	}, nil
}

// validateJSONDocument verifies that data is exactly one JSON value with no
// duplicate object members anywhere in the document.
func validateJSONDocument(data []byte) *configError {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := consumeJSONValue(decoder); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return newConfigError("config has trailing data after the JSON object")
	}
	return nil
}

func consumeJSONValue(decoder *json.Decoder) *configError {
	token, err := decoder.Token()
	if err != nil {
		return newConfigError("config is not valid JSON")
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]struct{}{}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return newConfigError("config is not valid JSON")
			}
			key, ok := keyToken.(string)
			if !ok {
				return newConfigError("config is not valid JSON")
			}
			if _, exists := seen[key]; exists {
				return newConfigError("config contains a duplicate object member")
			}
			seen[key] = struct{}{}
			if err := consumeJSONValue(decoder); err != nil {
				return err
			}
		}
		end, err := decoder.Token()
		if err != nil || end != json.Delim('}') {
			return newConfigError("config is not valid JSON")
		}
		return nil
	case '[':
		for decoder.More() {
			if err := consumeJSONValue(decoder); err != nil {
				return err
			}
		}
		end, err := decoder.Token()
		if err != nil || end != json.Delim(']') {
			return newConfigError("config is not valid JSON")
		}
		return nil
	default:
		return newConfigError("config is not valid JSON")
	}
}

func rejectUnknownFields(object map[string]json.RawMessage, allowed []string, context string) *configError {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, name := range allowed {
		allowedSet[name] = struct{}{}
	}
	for name := range object {
		if _, ok := allowedSet[name]; !ok {
			return newConfigError("%s contains an unknown field", context)
		}
	}
	return nil
}

func requireFields(object map[string]json.RawMessage, names []string, context string) *configError {
	for _, name := range names {
		if _, ok := object[name]; !ok {
			return newConfigError("%s: missing required field %q", context, name)
		}
	}
	return nil
}

func parseJSONString(raw json.RawMessage, field string) (string, *configError) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return "", newConfigError("%s must be a string", field)
	}
	var value string
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return "", newConfigError("%s must be a string", field)
	}
	return value, nil
}

func parseJSONArray(raw json.RawMessage, field string) ([]json.RawMessage, *configError) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, newConfigError("%s must be an array", field)
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, newConfigError("%s must be an array", field)
	}
	return items, nil
}

func parseDocuments(raw json.RawMessage) ([]string, *configError) {
	items, err := parseJSONArray(raw, "documents")
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, newConfigError("documents must not be empty")
	}
	documents := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		path, err := parseJSONString(item, "documents[]")
		if err != nil {
			return nil, err
		}
		if err := validateDeclaredPath(path); err != nil {
			return nil, newConfigError("documents[]: %v", err)
		}
		if _, exists := seen[path]; exists {
			return nil, newConfigError("documents contains a duplicate path")
		}
		seen[path] = struct{}{}
		documents = append(documents, path)
	}
	return documents, nil
}

func parseSourceSuffixes(raw json.RawMessage) ([]string, *configError) {
	items, err := parseJSONArray(raw, "source_suffixes")
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, newConfigError("source_suffixes must not be empty")
	}
	suffixes := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		suffix, err := parseJSONString(item, "source_suffixes[]")
		if err != nil {
			return nil, err
		}
		if err := validateSourceSuffix(suffix); err != nil {
			return nil, newConfigError("source_suffixes[]: %v", err)
		}
		if _, exists := seen[suffix]; exists {
			return nil, newConfigError("source_suffixes contains a duplicate suffix")
		}
		seen[suffix] = struct{}{}
		suffixes = append(suffixes, suffix)
	}
	return suffixes, nil
}

func validateConfigRoot(value string) error {
	if value == "" {
		return errors.New("path must not be empty")
	}
	if strings.ContainsRune(value, 0) {
		return errors.New("path must not contain NUL")
	}
	if strings.Contains(value, "\\") {
		return errors.New("path must use '/' separators only")
	}
	if strings.HasPrefix(value, "/") || hasDrivePrefix(value) {
		return errors.New("path must be relative without an absolute, disk or UNC prefix")
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == "" {
			return errors.New("path must not contain empty segments")
		}
	}
	return nil
}

func validateDeclaredPath(value string) error {
	if value == "" {
		return errors.New("path must not be empty")
	}
	if strings.ContainsRune(value, 0) {
		return errors.New("path must not contain NUL")
	}
	if strings.Contains(value, "\\") {
		return errors.New("path must use '/' separators only")
	}
	if strings.HasPrefix(value, "/") || hasDrivePrefix(value) {
		return errors.New("path must be relative without an absolute, disk or UNC prefix")
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == "" {
			return errors.New("path must not contain empty segments")
		}
		if segment == "." || segment == ".." {
			return errors.New("path must not contain '.' or '..' segments")
		}
	}
	return nil
}

func validateSourceSuffix(value string) error {
	if len(value) < 2 {
		return errors.New("suffix must start with '.' followed by one or more [A-Za-z0-9._-] characters")
	}
	if value[0] != '.' {
		return errors.New("suffix must start with '.' followed by one or more [A-Za-z0-9._-] characters")
	}
	for index := 1; index < len(value); index++ {
		if !isSuffixByte(value[index]) {
			return errors.New("suffix must contain only ASCII [A-Za-z0-9._-] characters after '.'")
		}
	}
	return nil
}

func isSuffixByte(value byte) bool {
	return value >= 'A' && value <= 'Z' ||
		value >= 'a' && value <= 'z' ||
		value >= '0' && value <= '9' ||
		value == '.' || value == '_' || value == '-'
}

func hasDrivePrefix(value string) bool {
	if len(value) < 2 || value[1] != ':' {
		return false
	}
	first := value[0]
	return first >= 'A' && first <= 'Z' || first >= 'a' && first <= 'z'
}
