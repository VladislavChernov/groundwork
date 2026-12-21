// Package harnesscatalog validates the portable harness catalog manifest and
// its relationship to the files in the catalog.
package harnesscatalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// SchemaVersion is the only supported harness manifest schema.
	SchemaVersion = "groundwork-harness-manifest-v1"
	// RequiredPartID is the only part that may be marked required.
	RequiredPartID = "core-rules"
)

// Manifest is a machine-readable description of the harness catalog. It
// describes catalog contents and versions, never files installed on a user
// machine.
type Manifest struct {
	SchemaVersion  string `json:"schema_version"`
	HarnessVersion string `json:"harness_version"`
	Commit         string `json:"commit"`
	Parts          []Part `json:"parts"`
}

// Part is one selectable harness module in the catalog.
type Part struct {
	ID        string   `json:"id"`
	Version   string   `json:"version"`
	Path      string   `json:"path"`
	Readme    string   `json:"readme"`
	Summary   string   `json:"summary"`
	Why       string   `json:"why"`
	Required  bool     `json:"required"`
	Requires  []string `json:"requires"`
	Conflicts []string `json:"conflicts"`
	Files     []string `json:"files"`
	Targets   []string `json:"targets"`
	Params    []string `json:"params"`
}

// Decode parses a manifest strictly: unknown fields and trailing JSON values
// are rejected so a typo cannot silently change catalog semantics.
func Decode(data []byte) (*Manifest, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var manifest Manifest
	if err := decoder.Decode(&manifest); err != nil {
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("decode manifest: unexpected trailing JSON value")
		}
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	return &manifest, nil
}

// Load reads and strictly decodes a manifest file.
func Load(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest %q: %w", path, err)
	}
	manifest, err := Decode(data)
	if err != nil {
		return nil, fmt.Errorf("manifest %q: %w", path, err)
	}
	return manifest, nil
}

// Marshal encodes a manifest deterministically with two-space indentation and
// a trailing newline.
func Marshal(manifest *Manifest) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(manifest); err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}
	return buf.Bytes(), nil
}

// Stamp sets one release version and commit on the manifest and every part.
func Stamp(manifest *Manifest, version, commit string) error {
	if manifest == nil {
		return errors.New("manifest is nil")
	}
	version = strings.TrimSpace(version)
	commit = strings.TrimSpace(commit)
	if version == "" {
		return errors.New("stamped version must not be empty")
	}
	if commit == "" {
		return errors.New("stamped commit must not be empty")
	}
	manifest.HarnessVersion = version
	manifest.Commit = commit
	for i := range manifest.Parts {
		manifest.Parts[i].Version = version
	}
	return nil
}

// Validate checks schema fields, identifiers, dependencies, conflicts, part
// paths, README files, listed files and the actual catalog file closure under
// root.
func Validate(root string, manifest *Manifest) []error {
	var errs []error
	if manifest == nil {
		return []error{errors.New("manifest is nil")}
	}
	if root == "" {
		root = "."
	}
	if manifest.SchemaVersion != SchemaVersion {
		errs = append(errs, fmt.Errorf("schema_version must be %q, got %q", SchemaVersion, manifest.SchemaVersion))
	}
	if strings.TrimSpace(manifest.HarnessVersion) == "" {
		errs = append(errs, errors.New("harness_version must not be empty"))
	}
	if strings.TrimSpace(manifest.Commit) == "" {
		errs = append(errs, errors.New("commit must not be empty"))
	}
	if len(manifest.Parts) == 0 {
		errs = append(errs, errors.New("parts must not be empty"))
		return errs
	}

	byID := make(map[string]*Part, len(manifest.Parts))
	pathOwner := make(map[string]string, len(manifest.Parts))
	listedFiles := make(map[string]string)
	var requiredIDs []string
	hasCoreRules := false

	for i := range manifest.Parts {
		part := &manifest.Parts[i]
		label := part.ID
		if label == "" {
			label = fmt.Sprintf("parts[%d]", i)
		}
		if err := validateID(part.ID); err != nil {
			errs = append(errs, fmt.Errorf("%s: id: %v", label, err))
		} else if _, duplicate := byID[part.ID]; duplicate {
			errs = append(errs, fmt.Errorf("duplicate part id %q", part.ID))
		} else {
			byID[part.ID] = part
		}
		if strings.TrimSpace(part.Version) == "" {
			errs = append(errs, fmt.Errorf("%s: version must not be empty", label))
		}
		if strings.TrimSpace(part.Summary) == "" {
			errs = append(errs, fmt.Errorf("%s: summary must not be empty", label))
		}
		if strings.TrimSpace(part.Why) == "" {
			errs = append(errs, fmt.Errorf("%s: why must not be empty", label))
		}

		partPathValid := false
		if err := validateSafeRelativePath(part.Path); err != nil {
			errs = append(errs, fmt.Errorf("%s: path: %v", label, err))
		} else if !strings.HasPrefix(part.Path, "harness/") {
			errs = append(errs, fmt.Errorf("%s: path %q must be under harness/", label, part.Path))
		} else {
			partPathValid = true
			if _, duplicate := pathOwner[part.Path]; duplicate {
				errs = append(errs, fmt.Errorf("%s: duplicate part path %q", label, part.Path))
			} else {
				pathOwner[part.Path] = part.ID
			}
			info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(part.Path)))
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: path %q does not exist: %v", label, part.Path, err))
				partPathValid = false
			} else if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
				errs = append(errs, fmt.Errorf("%s: path %q must be a directory, not a symlink or file", label, part.Path))
				partPathValid = false
			}
		}

		if part.Readme == "" {
			errs = append(errs, fmt.Errorf("%s: readme must not be empty", label))
		} else if partPathValid && part.Readme != part.Path+"/README.md" {
			errs = append(errs, fmt.Errorf("%s: readme must be %q, got %q", label, part.Path+"/README.md", part.Readme))
		}
		if part.Readme != "" {
			if err := validateSafeRelativePath(part.Readme); err != nil {
				errs = append(errs, fmt.Errorf("%s: readme: %v", label, err))
			} else {
				readmePath := filepath.Join(root, filepath.FromSlash(part.Readme))
				info, err := os.Lstat(readmePath)
				if err != nil {
					errs = append(errs, fmt.Errorf("%s: readme %q does not exist: %v", label, part.Readme, err))
				} else if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
					errs = append(errs, fmt.Errorf("%s: readme %q must be a regular file", label, part.Readme))
				} else if data, readErr := os.ReadFile(readmePath); readErr != nil {
					errs = append(errs, fmt.Errorf("%s: read readme %q: %v", label, part.Readme, readErr))
				} else if strings.TrimSpace(string(data)) == "" {
					errs = append(errs, fmt.Errorf("%s: readme %q must not be empty", label, part.Readme))
				}
			}
		}

		if part.Required {
			requiredIDs = append(requiredIDs, part.ID)
		}
		if part.ID == RequiredPartID {
			hasCoreRules = true
			if !part.Required {
				errs = append(errs, fmt.Errorf("part %q must be required: true", RequiredPartID))
			}
		}

		validateIDList(label, "requires", part.Requires, part.ID, &errs)
		validateIDList(label, "conflicts", part.Conflicts, part.ID, &errs)
		validateTargets(label, part.Targets, &errs)
		validateParams(label, part.Params, &errs)

		if part.Files == nil {
			errs = append(errs, fmt.Errorf("%s: files must be a JSON array", label))
		} else if len(part.Files) == 0 {
			errs = append(errs, fmt.Errorf("%s: files must not be empty", label))
		} else {
			for _, file := range part.Files {
				if err := validateSafeRelativePath(file); err != nil {
					errs = append(errs, fmt.Errorf("%s: file %q: %v", label, file, err))
					continue
				}
				if partPathValid && !strings.HasPrefix(file, part.Path+"/") {
					errs = append(errs, fmt.Errorf("%s: file %q must be under part path %q", label, file, part.Path))
				}
				if owner, duplicate := listedFiles[file]; duplicate {
					errs = append(errs, fmt.Errorf("%s: duplicate file %q (already listed by %q)", label, file, owner))
				} else {
					listedFiles[file] = part.ID
				}
				filePath := filepath.Join(root, filepath.FromSlash(file))
				info, err := os.Lstat(filePath)
				if err != nil {
					errs = append(errs, fmt.Errorf("%s: file %q does not exist: %v", label, file, err))
				} else if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
					errs = append(errs, fmt.Errorf("%s: file %q must be a regular file", label, file))
				}
			}
		}
	}

	if !hasCoreRules {
		errs = append(errs, fmt.Errorf("required part %q is missing", RequiredPartID))
	}
	switch {
	case len(requiredIDs) == 0:
		errs = append(errs, fmt.Errorf("exactly one part must be required: true (%s)", RequiredPartID))
	case len(requiredIDs) > 1:
		errs = append(errs, fmt.Errorf("exactly one part must be required: true, got %s", strings.Join(requiredIDs, ", ")))
	case requiredIDs[0] != RequiredPartID:
		errs = append(errs, fmt.Errorf("only %s may be required: true, got %q", RequiredPartID, requiredIDs[0]))
	}

	partPaths := make([]string, 0, len(pathOwner))
	for partPath := range pathOwner {
		partPaths = append(partPaths, partPath)
	}
	sort.Strings(partPaths)
	for i := 0; i < len(partPaths); i++ {
		for j := i + 1; j < len(partPaths); j++ {
			if strings.HasPrefix(partPaths[j], partPaths[i]+"/") {
				errs = append(errs, fmt.Errorf("part path %q must not be nested inside part path %q", partPaths[j], partPaths[i]))
			}
		}
	}

	for i := range manifest.Parts {
		part := &manifest.Parts[i]
		label := part.ID
		if label == "" {
			label = fmt.Sprintf("parts[%d]", i)
		}
		for _, dep := range part.Requires {
			if dep == part.ID {
				continue
			}
			if _, ok := byID[dep]; !ok {
				errs = append(errs, fmt.Errorf("%s: unknown requires dependency %q", label, dep))
			}
		}
		for _, conflict := range part.Conflicts {
			if conflict == part.ID {
				continue
			}
			other, ok := byID[conflict]
			if !ok {
				errs = append(errs, fmt.Errorf("%s: unknown conflict %q", label, conflict))
				continue
			}
			if !containsString(other.Conflicts, part.ID) {
				errs = append(errs, fmt.Errorf("%s: conflict with %q must be declared symmetrically", label, conflict))
			}
		}
	}

	state := make(map[string]int, len(byID))
	var visit func(id string)
	visit = func(id string) {
		state[id] = 1
		part := byID[id]
		if part != nil {
			for _, dep := range part.Requires {
				if dep == id {
					continue
				}
				if _, ok := byID[dep]; !ok {
					continue
				}
				switch state[dep] {
				case 0:
					visit(dep)
				case 1:
					errs = append(errs, fmt.Errorf("dependency cycle between %q and %q", id, dep))
				}
			}
		}
		state[id] = 2
	}
	for i := range manifest.Parts {
		id := manifest.Parts[i].ID
		if id != "" && state[id] == 0 {
			if _, ok := byID[id]; ok {
				visit(id)
			}
		}
	}

	errs = append(errs, validateCatalogFiles(root, listedFiles)...)
	return errs
}

func validateID(id string) error {
	if id == "" {
		return errors.New("must not be empty")
	}
	if id[0] < 'a' || id[0] > 'z' {
		return errors.New("must start with a lowercase letter")
	}
	previousSlash := false
	for i := 0; i < len(id); i++ {
		c := id[i]
		valid := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '/'
		if !valid {
			return fmt.Errorf("invalid character %q (allowed: lowercase letters, digits, '-', '_', '/')", c)
		}
		if c == '/' {
			if i == len(id)-1 || previousSlash {
				return errors.New("must not have empty path segments")
			}
			previousSlash = true
			continue
		}
		previousSlash = false
	}
	return nil
}

func validateSafeRelativePath(value string) error {
	if value == "" {
		return errors.New("must not be empty")
	}
	if strings.ContainsRune(value, '\\') {
		return errors.New("must use forward slashes, not backslashes")
	}
	if strings.ContainsRune(value, ':') {
		return errors.New("must be root-relative and must not contain ':'")
	}
	if strings.HasPrefix(value, "/") || filepath.IsAbs(value) {
		return errors.New("must be root-relative, not absolute")
	}
	if path.Clean(value) != value {
		return errors.New("must be a clean relative path without '.' or '..' segments")
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return errors.New("must not contain empty, '.' or '..' segments")
		}
	}
	return nil
}

func validateIDList(label, field string, values []string, self string, errs *[]error) {
	if values == nil {
		*errs = append(*errs, fmt.Errorf("%s: %s must be a JSON array", label, field))
		return
	}
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if err := validateID(value); err != nil {
			*errs = append(*errs, fmt.Errorf("%s: %s value %q: %v", label, field, value, err))
			continue
		}
		if value == self {
			*errs = append(*errs, fmt.Errorf("%s: %s must not reference itself", label, field))
			continue
		}
		if _, duplicate := seen[value]; duplicate {
			*errs = append(*errs, fmt.Errorf("%s: duplicate %s value %q", label, field, value))
			continue
		}
		seen[value] = struct{}{}
	}
}

func validateTargets(label string, targets []string, errs *[]error) {
	if targets == nil {
		*errs = append(*errs, fmt.Errorf("%s: targets must be a JSON array", label))
		return
	}
	if len(targets) == 0 {
		*errs = append(*errs, fmt.Errorf("%s: targets must not be empty", label))
		return
	}
	seen := make(map[string]struct{}, len(targets))
	for _, target := range targets {
		if target != "project" && target != "agent" {
			*errs = append(*errs, fmt.Errorf("%s: unsupported target %q (allowed: project, agent)", label, target))
			continue
		}
		if _, duplicate := seen[target]; duplicate {
			*errs = append(*errs, fmt.Errorf("%s: duplicate target %q", label, target))
			continue
		}
		seen[target] = struct{}{}
	}
}

func validateParams(label string, params []string, errs *[]error) {
	if params == nil {
		*errs = append(*errs, fmt.Errorf("%s: params must be a JSON array", label))
		return
	}
	seen := make(map[string]struct{}, len(params))
	for _, param := range params {
		if strings.TrimSpace(param) == "" {
			*errs = append(*errs, fmt.Errorf("%s: params must not contain empty values", label))
			continue
		}
		if param != strings.TrimSpace(param) {
			*errs = append(*errs, fmt.Errorf("%s: param %q must not have surrounding whitespace", label, param))
			continue
		}
		if _, duplicate := seen[param]; duplicate {
			*errs = append(*errs, fmt.Errorf("%s: duplicate param %q", label, param))
			continue
		}
		seen[param] = struct{}{}
	}
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func validateCatalogFiles(root string, listedFiles map[string]string) []error {
	var errs []error
	for _, special := range []string{"harness/manifest.json", "harness/README.md"} {
		full := filepath.Join(root, filepath.FromSlash(special))
		info, err := os.Lstat(full)
		if err != nil {
			errs = append(errs, fmt.Errorf("catalog file %q is missing: %v", special, err))
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			errs = append(errs, fmt.Errorf("catalog file %q must be a regular file", special))
		}
	}

	harnessRoot := filepath.Join(root, "harness")
	info, err := os.Lstat(harnessRoot)
	if err != nil {
		return append(errs, fmt.Errorf("catalog directory %q is missing: %v", "harness", err))
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return append(errs, fmt.Errorf("catalog path %q must be a directory, not a symlink or file", "harness"))
	}

	walkErr := filepath.WalkDir(harnessRoot, func(fullPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			errs = append(errs, fmt.Errorf("walk catalog: %v", walkErr))
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			rel, err := filepath.Rel(root, fullPath)
			if err != nil {
				errs = append(errs, fmt.Errorf("walk catalog %q: %v", fullPath, err))
				return nil
			}
			errs = append(errs, fmt.Errorf("catalog entry %q must not be a symlink", filepath.ToSlash(rel)))
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, fullPath)
		if err != nil {
			errs = append(errs, fmt.Errorf("walk catalog %q: %v", fullPath, err))
			return nil
		}
		rel = filepath.ToSlash(rel)
		if rel == "harness/manifest.json" || rel == "harness/README.md" {
			return nil
		}
		if _, ok := listedFiles[rel]; !ok {
			errs = append(errs, fmt.Errorf("actual catalog file %q is not listed in manifest parts", rel))
		}
		return nil
	})
	if walkErr != nil {
		errs = append(errs, fmt.Errorf("walk catalog: %v", walkErr))
	}
	return errs
}
