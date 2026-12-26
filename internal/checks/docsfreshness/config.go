package docsfreshness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Config is the validated project configuration for one check run.
type Config struct {
	SchemaVersion    string
	Root             string
	Sources          []Source
	HeaderClaims     []HeaderClaim
	NavigationTables []NavigationTable
}

// SourceKind is the closed set of source value kinds.
type SourceKind string

const (
	SourceTrimmedFile       SourceKind = "trimmed_file"
	SourceFirstHeadingDate  SourceKind = "first_heading_date"
	SourceMatchingLineCount SourceKind = "matching_line_count"
)

// Source declares one deterministic value source.
type Source struct {
	ID    string
	Kind  SourceKind
	Path  string
	Match string
}

// HeaderClaim declares one expected normalized line in a target file.
type HeaderClaim struct {
	Path     string
	Template string
	Source   string
}

// NavigationTable declares one pipe table in a target file.
type NavigationTable struct {
	Path    string
	Section string
	Column  int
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

var topLevelFields = []string{"schema_version", "root", "sources", "header_claims", "navigation_tables"}
var sourceFields = []string{"id", "kind", "path"}
var sourceMatchFields = []string{"id", "kind", "path", "match"}
var headerClaimFields = []string{"path", "template", "source"}
var navigationTableFields = []string{"path", "section", "column"}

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

	sources, err := parseSources(object["sources"])
	if err != nil {
		return Config{}, err
	}
	headerClaims, err := parseHeaderClaims(object["header_claims"], sources)
	if err != nil {
		return Config{}, err
	}
	navigationTables, err := parseNavigationTables(object["navigation_tables"])
	if err != nil {
		return Config{}, err
	}

	usedIDs := make(map[string]struct{}, len(headerClaims))
	for _, claim := range headerClaims {
		usedIDs[claim.Source] = struct{}{}
	}
	for _, source := range sources {
		if _, ok := usedIDs[source.ID]; !ok {
			return Config{}, newConfigError("each source id must be used by at least one header_claim")
		}
	}
	if len(headerClaims) == 0 && len(navigationTables) == 0 {
		return Config{}, newConfigError("header_claims and navigation_tables must not both be empty")
	}

	return Config{
		SchemaVersion:    schemaVersion,
		Root:             root,
		Sources:          sources,
		HeaderClaims:     headerClaims,
		NavigationTables: navigationTables,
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

func parseJSONObject(raw json.RawMessage, field string) (map[string]json.RawMessage, *configError) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, newConfigError("%s must be a JSON object", field)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &object); err != nil {
		return nil, newConfigError("%s must be a JSON object", field)
	}
	return object, nil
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

func parseJSONPositiveInt(raw json.RawMessage, field string) (int, *configError) {
	text := string(bytes.TrimSpace(raw))
	if text == "" {
		return 0, newConfigError("%s must be a JSON integer >= 1", field)
	}
	for index := 0; index < len(text); index++ {
		if text[index] < '0' || text[index] > '9' {
			return 0, newConfigError("%s must be a JSON integer >= 1", field)
		}
	}
	value, err := strconv.Atoi(text)
	if err != nil || value < 1 {
		return 0, newConfigError("%s must be a JSON integer >= 1", field)
	}
	return value, nil
}

func parseSources(raw json.RawMessage) ([]Source, *configError) {
	items, err := parseJSONArray(raw, "sources")
	if err != nil {
		return nil, err
	}
	sources := make([]Source, 0, len(items))
	seenIDs := map[string]struct{}{}
	for _, item := range items {
		object, err := parseJSONObject(item, "sources[]")
		if err != nil {
			return nil, err
		}
		kindValue, err := parseJSONString(requireRawField(object, "kind", "sources[]"), "sources[].kind")
		if err != nil {
			return nil, err
		}
		allowed := sourceFields
		switch SourceKind(kindValue) {
		case SourceMatchingLineCount:
			allowed = sourceMatchFields
		case SourceTrimmedFile, SourceFirstHeadingDate:
		default:
			return nil, newConfigError("sources[].kind must be %q, %q or %q", SourceTrimmedFile, SourceFirstHeadingDate, SourceMatchingLineCount)
		}
		if err := rejectUnknownFields(object, allowed, "sources[]"); err != nil {
			return nil, err
		}
		if err := requireFields(object, allowed, "sources[]"); err != nil {
			return nil, err
		}

		id, err := parseJSONString(object["id"], "sources[].id")
		if err != nil {
			return nil, err
		}
		if err := validateSourceID(id); err != nil {
			return nil, newConfigError("sources[].id: %v", err)
		}
		if _, exists := seenIDs[id]; exists {
			return nil, newConfigError("sources contains a duplicate id")
		}
		seenIDs[id] = struct{}{}

		path, err := parseJSONString(object["path"], "sources[].path")
		if err != nil {
			return nil, err
		}
		if err := validateExactPath(path); err != nil {
			return nil, newConfigError("sources[].path: %v", err)
		}

		source := Source{ID: id, Kind: SourceKind(kindValue), Path: path}
		if source.Kind == SourceMatchingLineCount {
			match, err := parseJSONString(object["match"], "sources[].match")
			if err != nil {
				return nil, err
			}
			if match == "" || strings.ContainsAny(match, "\r\n") || strings.ContainsRune(match, 0) {
				return nil, newConfigError("sources[].match must be non-empty without CR, LF or NUL")
			}
			source.Match = match
		}
		sources = append(sources, source)
	}
	return sources, nil
}

func parseHeaderClaims(raw json.RawMessage, sources []Source) ([]HeaderClaim, *configError) {
	items, err := parseJSONArray(raw, "header_claims")
	if err != nil {
		return nil, err
	}
	knownIDs := make(map[string]struct{}, len(sources))
	for _, source := range sources {
		knownIDs[source.ID] = struct{}{}
	}
	claims := make([]HeaderClaim, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		object, err := parseJSONObject(item, "header_claims[]")
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, headerClaimFields, "header_claims[]"); err != nil {
			return nil, err
		}
		if err := requireFields(object, headerClaimFields, "header_claims[]"); err != nil {
			return nil, err
		}

		path, err := parseJSONString(object["path"], "header_claims[].path")
		if err != nil {
			return nil, err
		}
		if err := validateExactPath(path); err != nil {
			return nil, newConfigError("header_claims[].path: %v", err)
		}

		template, err := parseJSONString(object["template"], "header_claims[].template")
		if err != nil {
			return nil, err
		}
		if template == "" || strings.ContainsAny(template, "\r\n") || strings.ContainsRune(template, 0) {
			return nil, newConfigError("header_claims[].template must be non-empty without CR, LF or NUL")
		}
		if strings.Count(template, "{value}") != 1 {
			return nil, newConfigError("header_claims[].template must contain exactly one {value}")
		}

		source, err := parseJSONString(object["source"], "header_claims[].source")
		if err != nil {
			return nil, err
		}
		if _, ok := knownIDs[source]; !ok {
			return nil, newConfigError("header_claims[].source must match a source id")
		}

		key := path + "\x00" + template + "\x00" + source
		if _, exists := seen[key]; exists {
			return nil, newConfigError("header_claims contains a duplicate (path, template, source)")
		}
		seen[key] = struct{}{}
		claims = append(claims, HeaderClaim{Path: path, Template: template, Source: source})
	}
	return claims, nil
}

func parseNavigationTables(raw json.RawMessage) ([]NavigationTable, *configError) {
	items, err := parseJSONArray(raw, "navigation_tables")
	if err != nil {
		return nil, err
	}
	tables := make([]NavigationTable, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		object, err := parseJSONObject(item, "navigation_tables[]")
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, navigationTableFields, "navigation_tables[]"); err != nil {
			return nil, err
		}
		if err := requireFields(object, navigationTableFields, "navigation_tables[]"); err != nil {
			return nil, err
		}

		path, err := parseJSONString(object["path"], "navigation_tables[].path")
		if err != nil {
			return nil, err
		}
		if err := validateExactPath(path); err != nil {
			return nil, newConfigError("navigation_tables[].path: %v", err)
		}

		section, err := parseJSONString(object["section"], "navigation_tables[].section")
		if err != nil {
			return nil, err
		}
		if section == "" || strings.ContainsAny(section, "\r\n") || strings.ContainsRune(section, 0) || strings.TrimSpace(section) == "" {
			return nil, newConfigError("navigation_tables[].section must be non-empty and contain a non-whitespace character")
		}

		column, err := parseJSONPositiveInt(object["column"], "navigation_tables[].column")
		if err != nil {
			return nil, err
		}

		key := path + "\x00" + section + "\x00" + strconv.Itoa(column)
		if _, exists := seen[key]; exists {
			return nil, newConfigError("navigation_tables contains a duplicate (path, section, column)")
		}
		seen[key] = struct{}{}
		tables = append(tables, NavigationTable{Path: path, Section: section, Column: column})
	}
	return tables, nil
}

func requireRawField(object map[string]json.RawMessage, name, context string) json.RawMessage {
	if raw, ok := object[name]; ok {
		return raw
	}
	return json.RawMessage("null")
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

func validateExactPath(value string) error {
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

func validateSourceID(value string) error {
	if value == "" {
		return errors.New("id must not be empty")
	}
	for index := 0; index < len(value); index++ {
		current := value[index]
		if index == 0 {
			if !isLowerASCII(current) && !isDigitASCII(current) {
				return errors.New("id must match [a-z0-9][a-z0-9._-]*")
			}
			continue
		}
		if !isLowerASCII(current) && !isDigitASCII(current) && current != '.' && current != '_' && current != '-' {
			return errors.New("id must match [a-z0-9][a-z0-9._-]*")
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

func isLowerASCII(value byte) bool {
	return value >= 'a' && value <= 'z'
}

func isDigitASCII(value byte) bool {
	return value >= '0' && value <= '9'
}
