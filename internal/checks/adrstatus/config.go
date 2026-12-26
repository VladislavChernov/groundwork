package adrstatus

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

// ADRClass is the canonical lifecycle class of a declared ADR.
type ADRClass string

const (
	ClassDraft      ADRClass = "draft"
	ClassAccepted   ADRClass = "accepted"
	ClassSuperseded ADRClass = "superseded"
)

// Config is the validated project configuration for one check run.
type Config struct {
	SchemaVersion      string
	Root               string
	StatusPrefix       string
	SupersededByPrefix string
	StatusVocabulary   map[string]ADRClass
	ADRs               []ADR
	Registries         []Registry
	StatusClaims       []StatusClaim
}

// ADR declares one ADR document.
type ADR struct {
	ID   string
	Path string
}

// Registry declares one section of an ADR registry document.
type Registry struct {
	Path        string
	Section     string
	EntryPrefix string
}

// StatusClaim declares one expected normalized line containing an ADR status.
type StatusClaim struct {
	ADRID    string
	Path     string
	Template string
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
	"status_prefix",
	"superseded_by_prefix",
	"status_vocabulary",
	"adrs",
	"registries",
	"status_claims",
}
var adrFields = []string{"id", "path"}
var registryFields = []string{"path", "section", "entry_prefix"}
var statusClaimFields = []string{"adr_id", "path", "template"}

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

	statusPrefix, err := parseJSONString(object["status_prefix"], "status_prefix")
	if err != nil {
		return Config{}, err
	}
	if err := validatePrefix(statusPrefix); err != nil {
		return Config{}, newConfigError("status_prefix: %v", err)
	}
	supersededByPrefix, err := parseJSONString(object["superseded_by_prefix"], "superseded_by_prefix")
	if err != nil {
		return Config{}, err
	}
	if err := validatePrefix(supersededByPrefix); err != nil {
		return Config{}, newConfigError("superseded_by_prefix: %v", err)
	}
	if statusPrefix == supersededByPrefix || strings.HasPrefix(statusPrefix, supersededByPrefix) || strings.HasPrefix(supersededByPrefix, statusPrefix) {
		return Config{}, newConfigError("status_prefix and superseded_by_prefix must be distinct and must not be prefixes of each other")
	}

	vocabulary, err := parseStatusVocabulary(object["status_vocabulary"])
	if err != nil {
		return Config{}, err
	}
	adrs, err := parseADRs(object["adrs"])
	if err != nil {
		return Config{}, err
	}
	registries, err := parseRegistries(object["registries"])
	if err != nil {
		return Config{}, err
	}
	statusClaims, err := parseStatusClaims(object["status_claims"], adrs)
	if err != nil {
		return Config{}, err
	}

	return Config{
		SchemaVersion:      schemaVersion,
		Root:               root,
		StatusPrefix:       statusPrefix,
		SupersededByPrefix: supersededByPrefix,
		StatusVocabulary:   vocabulary,
		ADRs:               adrs,
		Registries:         registries,
		StatusClaims:       statusClaims,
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

func parseStatusVocabulary(raw json.RawMessage) (map[string]ADRClass, *configError) {
	object, err := parseJSONObject(raw, "status_vocabulary")
	if err != nil {
		return nil, err
	}
	if len(object) == 0 {
		return nil, newConfigError("status_vocabulary must not be empty")
	}
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	vocabulary := make(map[string]ADRClass, len(object))
	classes := map[ADRClass]bool{}
	for _, label := range keys {
		if err := validateLabel(label); err != nil {
			return nil, newConfigError("status_vocabulary label: %v", err)
		}
		value, err := parseJSONString(object[label], "status_vocabulary value")
		if err != nil {
			return nil, err
		}
		switch ADRClass(value) {
		case ClassDraft, ClassAccepted, ClassSuperseded:
		default:
			return nil, newConfigError("status_vocabulary value must be %q, %q or %q", ClassDraft, ClassAccepted, ClassSuperseded)
		}
		class := ADRClass(value)
		vocabulary[label] = class
		classes[class] = true
	}
	for _, class := range []ADRClass{ClassDraft, ClassAccepted, ClassSuperseded} {
		if !classes[class] {
			return nil, newConfigError("status_vocabulary must map at least one label to %q", class)
		}
	}
	return vocabulary, nil
}

func parseADRs(raw json.RawMessage) ([]ADR, *configError) {
	items, err := parseJSONArray(raw, "adrs")
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, newConfigError("adrs must not be empty")
	}
	adrs := make([]ADR, 0, len(items))
	seenIDs := map[string]struct{}{}
	seenPaths := map[string]struct{}{}
	for _, item := range items {
		object, err := parseJSONObject(item, "adrs[]")
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, adrFields, "adrs[]"); err != nil {
			return nil, err
		}
		if err := requireFields(object, adrFields, "adrs[]"); err != nil {
			return nil, err
		}

		id, err := parseJSONString(object["id"], "adrs[].id")
		if err != nil {
			return nil, err
		}
		if !isADRIdentifier(id) {
			return nil, newConfigError("adrs[].id must match [A-Za-z0-9][A-Za-z0-9._-]*")
		}
		if _, exists := seenIDs[id]; exists {
			return nil, newConfigError("adrs contains a duplicate id")
		}
		seenIDs[id] = struct{}{}

		path, err := parseJSONString(object["path"], "adrs[].path")
		if err != nil {
			return nil, err
		}
		if err := validateExactPath(path); err != nil {
			return nil, newConfigError("adrs[].path: %v", err)
		}
		if _, exists := seenPaths[path]; exists {
			return nil, newConfigError("adrs contains a duplicate path")
		}
		seenPaths[path] = struct{}{}
		adrs = append(adrs, ADR{ID: id, Path: path})
	}
	return adrs, nil
}

func parseRegistries(raw json.RawMessage) ([]Registry, *configError) {
	items, err := parseJSONArray(raw, "registries")
	if err != nil {
		return nil, err
	}
	registries := make([]Registry, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		object, err := parseJSONObject(item, "registries[]")
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, registryFields, "registries[]"); err != nil {
			return nil, err
		}
		if err := requireFields(object, registryFields, "registries[]"); err != nil {
			return nil, err
		}

		path, err := parseJSONString(object["path"], "registries[].path")
		if err != nil {
			return nil, err
		}
		if err := validateExactPath(path); err != nil {
			return nil, newConfigError("registries[].path: %v", err)
		}

		section, err := parseJSONString(object["section"], "registries[].section")
		if err != nil {
			return nil, err
		}
		if section == "" || strings.ContainsAny(section, "\r\n") || strings.ContainsRune(section, 0) || strings.TrimSpace(section) == "" {
			return nil, newConfigError("registries[].section must be non-empty without CR, LF or NUL and contain a non-whitespace character")
		}

		entryPrefix, err := parseJSONString(object["entry_prefix"], "registries[].entry_prefix")
		if err != nil {
			return nil, err
		}
		if err := validatePrefix(entryPrefix); err != nil {
			return nil, newConfigError("registries[].entry_prefix: %v", err)
		}

		key := path + "\x00" + section
		if _, exists := seen[key]; exists {
			return nil, newConfigError("registries contains a duplicate (path, section)")
		}
		seen[key] = struct{}{}
		registries = append(registries, Registry{Path: path, Section: section, EntryPrefix: entryPrefix})
	}
	return registries, nil
}

func parseStatusClaims(raw json.RawMessage, adrs []ADR) ([]StatusClaim, *configError) {
	items, err := parseJSONArray(raw, "status_claims")
	if err != nil {
		return nil, err
	}
	knownIDs := make(map[string]struct{}, len(adrs))
	for _, adr := range adrs {
		knownIDs[adr.ID] = struct{}{}
	}
	claims := make([]StatusClaim, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		object, err := parseJSONObject(item, "status_claims[]")
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, statusClaimFields, "status_claims[]"); err != nil {
			return nil, err
		}
		if err := requireFields(object, statusClaimFields, "status_claims[]"); err != nil {
			return nil, err
		}

		adrID, err := parseJSONString(object["adr_id"], "status_claims[].adr_id")
		if err != nil {
			return nil, err
		}
		if _, ok := knownIDs[adrID]; !ok {
			return nil, newConfigError("status_claims[].adr_id must match an adrs[].id")
		}

		path, err := parseJSONString(object["path"], "status_claims[].path")
		if err != nil {
			return nil, err
		}
		if err := validateExactPath(path); err != nil {
			return nil, newConfigError("status_claims[].path: %v", err)
		}

		template, err := parseJSONString(object["template"], "status_claims[].template")
		if err != nil {
			return nil, err
		}
		if template == "" || strings.ContainsAny(template, "\r\n") || strings.ContainsRune(template, 0) {
			return nil, newConfigError("status_claims[].template must be non-empty without CR, LF or NUL")
		}
		if strings.Count(template, "{status}") != 1 {
			return nil, newConfigError("status_claims[].template must contain exactly one {status}")
		}

		key := adrID + "\x00" + path + "\x00" + template
		if _, exists := seen[key]; exists {
			return nil, newConfigError("status_claims contains a duplicate (adr_id, path, template)")
		}
		seen[key] = struct{}{}
		claims = append(claims, StatusClaim{ADRID: adrID, Path: path, Template: template})
	}
	return claims, nil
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

func validatePrefix(value string) error {
	if value == "" {
		return errors.New("value must not be empty")
	}
	if strings.Trim(value, " \t") != value {
		return errors.New("value must not have leading or trailing spaces or tabs")
	}
	if strings.ContainsAny(value, "\r\n") || strings.ContainsRune(value, 0) {
		return errors.New("value must not contain CR, LF or NUL")
	}
	return nil
}

func validateLabel(value string) error {
	if value == "" {
		return errors.New("label must not be empty")
	}
	if strings.Trim(value, " \t") != value {
		return errors.New("label must not have leading or trailing spaces or tabs")
	}
	if strings.ContainsAny(value, "\r\n") || strings.ContainsRune(value, 0) {
		return errors.New("label must not contain CR, LF or NUL")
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

func isADRIdentifier(value string) bool {
	if value == "" {
		return false
	}
	if !isIDStart(value[0]) {
		return false
	}
	for index := 1; index < len(value); index++ {
		if !isIDByte(value[index]) {
			return false
		}
	}
	return true
}

func isIDStart(value byte) bool {
	return value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z' || value >= '0' && value <= '9'
}

func isIDByte(value byte) bool {
	return isIDStart(value) || value == '.' || value == '_' || value == '-'
}
