package docsconsistency

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/VladislavChernov/groundwork/internal/scope"
)

// Config is the validated project configuration for one check run.
type Config struct {
	SchemaVersion string
	Root          string
	SourceScope   SourceScope
	Retired       []RetiredEntry
	Exceptions    []Exception
}

// SourceScope is the configured candidate file selection.
type SourceScope struct {
	IncludeSelectors []string
	ExcludeSelectors []ExcludeSelector
}

// ExcludeSelector removes files from the included scope.
type ExcludeSelector struct {
	Selector string
	Reason   string
}

// MatchMode controls how a retired term is matched against file bytes.
type MatchMode string

const (
	// MatchSubstring matches the term bytes anywhere in the file.
	MatchSubstring MatchMode = "substring"
	// MatchWord matches the term only at ASCII word boundaries.
	MatchWord MatchMode = "word"
)

// RetiredEntry is one retired symbol or term in the project registry.
type RetiredEntry struct {
	ID            string
	Term          string
	Reason        string
	Match         MatchMode
	CaseSensitive bool
	Probes        []string
}

// Exception suppresses matches for one retired entry in one exact path.
type Exception struct {
	TermID string
	Path   string
	Reason string
}

// configError is a deterministic validation error. Selector is set only when
// the failure is attributable to a configured source-scope selector.
type configError struct {
	message  string
	selector *string
}

func (e *configError) Error() string {
	return e.message
}

func newConfigError(format string, args ...any) *configError {
	return &configError{message: fmt.Sprintf(format, args...)}
}

func newSelectorConfigError(selector, format string, args ...any) *configError {
	item := newConfigError(format, args...)
	if strings.TrimSpace(selector) != "" {
		value := selector
		item.selector = &value
	}
	return item
}

var topLevelFields = []string{"schema_version", "root", "source_scope", "retired", "exceptions"}
var sourceScopeFields = []string{"include_selectors", "exclude_selectors"}
var excludeSelectorFields = []string{"selector", "reason"}
var retiredFields = []string{"id", "term", "reason", "match", "case_sensitive", "probes"}
var exceptionFields = []string{"term_id", "path", "reason"}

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
	for _, name := range []string{"schema_version", "root", "source_scope", "retired"} {
		if _, ok := object[name]; !ok {
			return Config{}, newConfigError("missing required field %q", name)
		}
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

	sourceScope, err := parseSourceScope(object["source_scope"])
	if err != nil {
		return Config{}, err
	}

	retired, err := parseRetired(object["retired"])
	if err != nil {
		return Config{}, err
	}

	exceptions := []Exception{}
	if raw, ok := object["exceptions"]; ok {
		exceptions, err = parseExceptions(raw, retired)
		if err != nil {
			return Config{}, err
		}
	}

	return Config{
		SchemaVersion: schemaVersion,
		Root:          root,
		SourceScope:   sourceScope,
		Retired:       retired,
		Exceptions:    exceptions,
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

func parseJSONBool(raw json.RawMessage, field string) (bool, *configError) {
	trimmed := string(bytes.TrimSpace(raw))
	switch trimmed {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, newConfigError("%s must be a JSON boolean", field)
	}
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

func parseSourceScope(raw json.RawMessage) (SourceScope, *configError) {
	object, err := parseJSONObject(raw, "source_scope")
	if err != nil {
		return SourceScope{}, err
	}
	if err := rejectUnknownFields(object, sourceScopeFields, "source_scope"); err != nil {
		return SourceScope{}, err
	}
	if err := requireFields(object, sourceScopeFields, "source_scope"); err != nil {
		return SourceScope{}, err
	}

	includeItems, err := parseJSONArray(object["include_selectors"], "source_scope.include_selectors")
	if err != nil {
		return SourceScope{}, err
	}
	if len(includeItems) == 0 {
		return SourceScope{}, newConfigError("source_scope.include_selectors must not be empty")
	}
	includes := make([]string, 0, len(includeItems))
	seenIncludes := map[string]struct{}{}
	for _, item := range includeItems {
		value, err := parseJSONString(item, "source_scope.include_selectors[]")
		if err != nil {
			return SourceScope{}, err
		}
		if _, err := validateSelector(value, "source_scope.include_selectors[]"); err != nil {
			return SourceScope{}, err
		}
		if _, exists := seenIncludes[value]; exists {
			return SourceScope{}, newSelectorConfigError(value, "source_scope.include_selectors contains duplicate selector %q", value)
		}
		seenIncludes[value] = struct{}{}
		includes = append(includes, value)
	}
	sort.Strings(includes)

	excludeItems, err := parseJSONArray(object["exclude_selectors"], "source_scope.exclude_selectors")
	if err != nil {
		return SourceScope{}, err
	}
	excludes := make([]ExcludeSelector, 0, len(excludeItems))
	seenExcludes := map[string]struct{}{}
	for _, item := range excludeItems {
		entryObject, err := parseJSONObject(item, "source_scope.exclude_selectors[]")
		if err != nil {
			return SourceScope{}, err
		}
		if err := rejectUnknownFields(entryObject, excludeSelectorFields, "source_scope.exclude_selectors[]"); err != nil {
			return SourceScope{}, err
		}
		if err := requireFields(entryObject, excludeSelectorFields, "source_scope.exclude_selectors[]"); err != nil {
			return SourceScope{}, err
		}
		selector, err := parseJSONString(entryObject["selector"], "source_scope.exclude_selectors[].selector")
		if err != nil {
			return SourceScope{}, err
		}
		if _, err := validateSelector(selector, "source_scope.exclude_selectors[].selector"); err != nil {
			return SourceScope{}, err
		}
		reason, err := parseJSONString(entryObject["reason"], "source_scope.exclude_selectors[].reason")
		if err != nil {
			return SourceScope{}, err
		}
		if strings.TrimSpace(reason) == "" {
			return SourceScope{}, newConfigError("source_scope.exclude_selectors[].reason must contain a non-whitespace character")
		}
		if _, exists := seenExcludes[selector]; exists {
			return SourceScope{}, newSelectorConfigError(selector, "source_scope.exclude_selectors contains duplicate selector %q", selector)
		}
		seenExcludes[selector] = struct{}{}
		excludes = append(excludes, ExcludeSelector{Selector: selector, Reason: reason})
	}

	return SourceScope{IncludeSelectors: includes, ExcludeSelectors: excludes}, nil
}

func parseRetired(raw json.RawMessage) ([]RetiredEntry, *configError) {
	items, err := parseJSONArray(raw, "retired")
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, newConfigError("retired must not be empty")
	}
	entries := make([]RetiredEntry, 0, len(items))
	seenIDs := map[string]struct{}{}
	seenTerms := map[string]struct{}{}
	for _, item := range items {
		object, err := parseJSONObject(item, "retired[]")
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, retiredFields, "retired[]"); err != nil {
			return nil, err
		}
		if err := requireFields(object, retiredFields, "retired[]"); err != nil {
			return nil, err
		}

		id, err := parseJSONString(object["id"], "retired[].id")
		if err != nil {
			return nil, err
		}
		if err := validateRetiredID(id); err != nil {
			return nil, newConfigError("retired[].id: %v", err)
		}
		if _, exists := seenIDs[id]; exists {
			return nil, newConfigError("retired contains duplicate id %q", id)
		}
		seenIDs[id] = struct{}{}

		term, err := parseJSONString(object["term"], "retired[].term")
		if err != nil {
			return nil, err
		}
		if err := validateTermValue(term, "retired[].term"); err != nil {
			return nil, err
		}
		if _, exists := seenTerms[term]; exists {
			return nil, newConfigError("retired contains duplicate term %q", term)
		}
		seenTerms[term] = struct{}{}

		reason, err := parseJSONString(object["reason"], "retired[].reason")
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(reason) == "" {
			return nil, newConfigError("retired[].reason must contain a non-whitespace character")
		}

		matchValue, err := parseJSONString(object["match"], "retired[].match")
		if err != nil {
			return nil, err
		}
		var mode MatchMode
		switch matchValue {
		case string(MatchSubstring):
			mode = MatchSubstring
		case string(MatchWord):
			mode = MatchWord
		default:
			return nil, newConfigError("retired[].match must be %q or %q", MatchSubstring, MatchWord)
		}

		caseSensitive, err := parseJSONBool(object["case_sensitive"], "retired[].case_sensitive")
		if err != nil {
			return nil, err
		}

		probeItems, err := parseJSONArray(object["probes"], "retired[].probes")
		if err != nil {
			return nil, err
		}
		if len(probeItems) == 0 {
			return nil, newConfigError("retired[].probes must not be empty")
		}
		probes := make([]string, 0, len(probeItems))
		seenProbes := map[string]struct{}{}
		for _, probeItem := range probeItems {
			probe, err := parseJSONString(probeItem, "retired[].probes[]")
			if err != nil {
				return nil, err
			}
			if err := validateTermValue(probe, "retired[].probes[]"); err != nil {
				return nil, err
			}
			if _, exists := seenProbes[probe]; exists {
				return nil, newConfigError("retired[].probes contains duplicate probe %q", probe)
			}
			seenProbes[probe] = struct{}{}
			probes = append(probes, probe)
		}

		entries = append(entries, RetiredEntry{
			ID:            id,
			Term:          term,
			Reason:        reason,
			Match:         mode,
			CaseSensitive: caseSensitive,
			Probes:        probes,
		})
	}
	return entries, nil
}

func parseExceptions(raw json.RawMessage, retired []RetiredEntry) ([]Exception, *configError) {
	items, err := parseJSONArray(raw, "exceptions")
	if err != nil {
		return nil, err
	}
	knownIDs := make(map[string]struct{}, len(retired))
	for _, entry := range retired {
		knownIDs[entry.ID] = struct{}{}
	}
	exceptions := make([]Exception, 0, len(items))
	seenPairs := map[string]struct{}{}
	for _, item := range items {
		object, err := parseJSONObject(item, "exceptions[]")
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, exceptionFields, "exceptions[]"); err != nil {
			return nil, err
		}
		if err := requireFields(object, exceptionFields, "exceptions[]"); err != nil {
			return nil, err
		}

		termID, err := parseJSONString(object["term_id"], "exceptions[].term_id")
		if err != nil {
			return nil, err
		}
		if _, ok := knownIDs[termID]; !ok {
			return nil, newConfigError("exceptions[].term_id %q does not match a retired entry", termID)
		}

		path, err := parseJSONString(object["path"], "exceptions[].path")
		if err != nil {
			return nil, err
		}
		if err := validateExactPath(path); err != nil {
			return nil, newConfigError("exceptions[].path: %v", err)
		}

		reason, err := parseJSONString(object["reason"], "exceptions[].reason")
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(reason) == "" {
			return nil, newConfigError("exceptions[].reason must contain a non-whitespace character")
		}

		pairKey := termID + "\x00" + path
		if _, exists := seenPairs[pairKey]; exists {
			return nil, newConfigError("exceptions contains duplicate term_id/path pair")
		}
		seenPairs[pairKey] = struct{}{}
		exceptions = append(exceptions, Exception{TermID: termID, Path: path, Reason: reason})
	}
	return exceptions, nil
}

func validateSelector(raw, field string) (scope.Selector, *configError) {
	if raw == "" || strings.TrimSpace(raw) == "" {
		return scope.Selector{}, newConfigError("%s must not be empty", field)
	}
	if strings.ContainsRune(raw, 0) {
		return scope.Selector{}, newSelectorConfigError(raw, "%s: selector must not contain NUL", field)
	}
	selector, err := scope.CompileSelector(raw)
	if err != nil {
		return scope.Selector{}, newSelectorConfigError(raw, "%s: %v", field, err)
	}
	return selector, nil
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

func validateRetiredID(value string) error {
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

func validateTermValue(value, field string) *configError {
	if value == "" {
		return newConfigError("%s must not be empty", field)
	}
	if strings.ContainsAny(value, "\r\n") {
		return newConfigError("%s must not contain CR or LF", field)
	}
	if strings.ContainsRune(value, 0) {
		return newConfigError("%s must not contain NUL", field)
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
