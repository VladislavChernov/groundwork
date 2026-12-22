package agentsstatic

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"
)

// Config is the validated project configuration for one check run.
type Config struct {
	SchemaVersion   string
	Root            string
	CanonicalSource string
	Markers         Markers
	Targets         []string
	References      []string
}

// Markers are the start and end marker lines of the managed block.
type Markers struct {
	Start string
	End   string
}

// parseConfig parses and strictly validates one config document.
func parseConfig(data []byte) (Config, error) {
	if !utf8.Valid(data) {
		return Config{}, errors.New("config is not valid UTF-8")
	}
	trimmed := bytes.Trim(data, " \t\r\n")
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return Config{}, errors.New("config must be a single JSON object")
	}
	if err := validateJSONDocument(trimmed); err != nil {
		return Config{}, err
	}

	var object map[string]json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.UseNumber()
	if err := decoder.Decode(&object); err != nil {
		return Config{}, errors.New("config is not valid JSON")
	}

	if err := rejectUnknownFields(object, []string{
		"schema_version", "root", "canonical_source", "markers", "targets", "references",
	}); err != nil {
		return Config{}, err
	}

	for _, name := range []string{"schema_version", "root", "canonical_source", "markers", "targets"} {
		if _, ok := object[name]; !ok {
			return Config{}, fmt.Errorf("missing required field %q", name)
		}
	}

	schemaVersion, err := parseJSONString(object["schema_version"], "schema_version")
	if err != nil {
		return Config{}, err
	}
	if schemaVersion != ConfigSchemaVersion {
		return Config{}, fmt.Errorf("schema_version must be %q", ConfigSchemaVersion)
	}

	root, err := parseJSONString(object["root"], "root")
	if err != nil {
		return Config{}, err
	}
	if err := validateRootPath(root); err != nil {
		return Config{}, fmt.Errorf("root: %w", err)
	}

	canonicalSource, err := parseJSONString(object["canonical_source"], "canonical_source")
	if err != nil {
		return Config{}, err
	}
	if err := validateRootRelativePath(canonicalSource); err != nil {
		return Config{}, fmt.Errorf("canonical_source: %w", err)
	}

	markers, err := parseMarkers(object["markers"])
	if err != nil {
		return Config{}, err
	}

	targets, err := parseStringArray(object["targets"], "targets", true)
	if err != nil {
		return Config{}, err
	}
	if err := validateUniqueRootRelativePaths(targets, "targets", true); err != nil {
		return Config{}, err
	}

	references := []string{}
	if raw, ok := object["references"]; ok {
		references, err = parseStringArray(raw, "references", false)
		if err != nil {
			return Config{}, err
		}
		if err := validateUniqueRootRelativePaths(references, "references", false); err != nil {
			return Config{}, err
		}
	}

	return Config{
		SchemaVersion:   schemaVersion,
		Root:            root,
		CanonicalSource: canonicalSource,
		Markers:         markers,
		Targets:         targets,
		References:      references,
	}, nil
}

// validateJSONDocument verifies that data is exactly one JSON value with no
// duplicate object members anywhere in the document.
func validateJSONDocument(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := consumeJSONValue(decoder); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return errors.New("config has trailing data after the JSON object")
		}
		return errors.New("config has trailing data after the JSON object")
	}
	return nil
}

func consumeJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return errors.New("config is not valid JSON")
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
				return errors.New("config is not valid JSON")
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("config is not valid JSON")
			}
			if _, exists := seen[key]; exists {
				return errors.New("config contains a duplicate object member")
			}
			seen[key] = struct{}{}
			if err := consumeJSONValue(decoder); err != nil {
				return err
			}
		}
		end, err := decoder.Token()
		if err != nil || end != json.Delim('}') {
			return errors.New("config is not valid JSON")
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
			return errors.New("config is not valid JSON")
		}
		return nil
	default:
		return errors.New("config is not valid JSON")
	}
}

func rejectUnknownFields(object map[string]json.RawMessage, allowed []string) error {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, name := range allowed {
		allowedSet[name] = struct{}{}
	}
	unknown := []string{}
	for name := range object {
		if _, ok := allowedSet[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	if len(unknown) > 0 {
		return errors.New("config contains an unknown field")
	}
	return nil
}

func parseJSONString(raw json.RawMessage, field string) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return "", fmt.Errorf("%s must be a string", field)
	}
	var value string
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return "", fmt.Errorf("%s must be a string", field)
	}
	return value, nil
}

func parseMarkers(raw json.RawMessage) (Markers, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return Markers{}, errors.New("markers must be a JSON object")
	}
	// Unknown and duplicate members are validated by the document walk;
	// reject unknown fields inside markers as well.
	var object map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &object); err != nil {
		return Markers{}, errors.New("markers must be a JSON object")
	}
	if err := rejectUnknownFields(object, []string{"start", "end"}); err != nil {
		return Markers{}, fmt.Errorf("markers: %w", err)
	}
	for _, name := range []string{"start", "end"} {
		if _, ok := object[name]; !ok {
			return Markers{}, fmt.Errorf("markers: missing required field %q", name)
		}
	}
	start, err := parseJSONString(object["start"], "markers.start")
	if err != nil {
		return Markers{}, err
	}
	end, err := parseJSONString(object["end"], "markers.end")
	if err != nil {
		return Markers{}, err
	}
	if err := validateMarker(start, "markers.start"); err != nil {
		return Markers{}, err
	}
	if err := validateMarker(end, "markers.end"); err != nil {
		return Markers{}, err
	}
	if start == end {
		return Markers{}, errors.New("markers.start and markers.end must differ")
	}
	return Markers{Start: start, End: end}, nil
}

func parseStringArray(raw json.RawMessage, field string, requireNonEmpty bool) ([]string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, fmt.Errorf("%s must be an array of strings", field)
	}
	var values []string
	if err := json.Unmarshal(trimmed, &values); err != nil {
		return nil, fmt.Errorf("%s must be an array of strings", field)
	}
	if values == nil {
		return nil, fmt.Errorf("%s must be an array of strings", field)
	}
	if requireNonEmpty && len(values) == 0 {
		return nil, fmt.Errorf("%s must not be empty", field)
	}
	return values, nil
}

func validateRootPath(value string) error {
	if value == "" {
		return errors.New("path must not be empty")
	}
	if strings.ContainsRune(value, '\x00') {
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

func validateRootRelativePath(value string) error {
	if value == "" {
		return errors.New("path must not be empty")
	}
	if strings.ContainsRune(value, '\x00') {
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

func hasDrivePrefix(value string) bool {
	if len(value) < 2 || value[1] != ':' {
		return false
	}
	first := value[0]
	return first >= 'A' && first <= 'Z' || first >= 'a' && first <= 'z'
}

func validateMarker(value, field string) error {
	if value == "" {
		return fmt.Errorf("%s must not be empty", field)
	}
	if strings.ContainsAny(value, "\r\n") {
		return fmt.Errorf("%s must not contain CR or LF", field)
	}
	if value[0] == ' ' || value[0] == '\t' || value[len(value)-1] == ' ' || value[len(value)-1] == '\t' {
		return fmt.Errorf("%s must not start or end with ASCII space or tab", field)
	}
	return nil
}

func validateUniqueRootRelativePaths(paths []string, field string, requireNonEmpty bool) error {
	if requireNonEmpty && len(paths) == 0 {
		return fmt.Errorf("%s must not be empty", field)
	}
	seen := make(map[string]struct{}, len(paths))
	for _, item := range paths {
		if err := validateRootRelativePath(item); err != nil {
			return fmt.Errorf("%s: %w", field, err)
		}
		if _, exists := seen[item]; exists {
			return fmt.Errorf("%s contains duplicate path %q", field, item)
		}
		seen[item] = struct{}{}
	}
	return nil
}
