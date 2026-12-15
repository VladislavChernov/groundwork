package contract

// Profile is the logical domain model of a docs.links profile file.
//
// Serialization of pattern notation and resolution rules is deliberately not
// modeled here. The profile loader owns concrete syntax/catalog parsing; this
// package only fixes the stable metadata, status, approval binding, root,
// source scope and family-identity vocabulary shared by the rest of the core.
type Profile struct {
	SchemaVersion string              `json:"schema_version"`
	Metadata      ProfileMetadata     `json:"metadata"`
	Status        ProfileStatus       `json:"status"`
	Approval      *Approval           `json:"approval"`
	Root          RootSelection       `json:"root"`
	SourceScope   SourceScope         `json:"source_scope"`
	Families      []FamilyDeclaration `json:"families"`
}

// ProfileMetadata identifies a profile independently of its schema version.
type ProfileMetadata struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	ProfileVersion string `json:"profile_version"`
	Description    string `json:"description,omitempty"`
}

// Approval is the human review record required for an approved profile.
//
// ApprovedAt is a date string in YYYY-MM-DD form. Bindings are structural
// fingerprints, not cryptographic hashes: the validator compares normalized
// values rather than trusting a digest. FamilyBinding is sorted by family
// identifier. Bindings are populated only by the human approval workflow; an
// authoring LLM must not create this record.
type Approval struct {
	Approver       string          `json:"approver"`
	ApprovedAt     string          `json:"approved_at"`
	ProfileID      string          `json:"profile_id"`
	ProfileVersion string          `json:"profile_version"`
	ScopeBinding   ScopeBinding    `json:"scope_binding"`
	FamilyBinding  []FamilyBinding `json:"family_binding"`
}

// ScopeBinding is the normalized root and source-scope fingerprint recorded at
// approval time.
//
// IncludeSelectors are sorted and deduplicated. ExcludeSelectors contain only
// normalized selectors, sorted lexicographically; exclusion reasons are
// explanatory and do not affect the scan binding.
type ScopeBinding struct {
	Root             RootSelection `json:"root"`
	IncludeSelectors []string      `json:"include_selectors"`
	ExcludeSelectors []string      `json:"exclude_selectors"`
	SourceTypes      []SourceType  `json:"source_types,omitempty"`
}

// FamilyBinding is the scan-affecting fingerprint of one profile-defined
// family.
//
// Syntax, TargetCatalog and Resolution are canonical structural
// representations supplied by the profile loader, not cryptographic hashes.
// They are empty when the corresponding declaration is absent (for example a
// disabled or detection-only family may have no catalog or resolver).
type FamilyBinding struct {
	ID            string     `json:"id"`
	Mode          FamilyMode `json:"mode"`
	Syntax        string     `json:"syntax"`
	TargetCatalog string     `json:"target_catalog"`
	Resolution    string     `json:"resolution"`
}

// RootSelection describes the root configured for a profile. An empty
// ConfiguredPath means no explicit configured root. Discovery is used only when
// no explicit request or configured root exists.
type RootSelection struct {
	ConfiguredPath string         `json:"configured_path"`
	Discovery      *RootDiscovery `json:"discovery"`
}

// RootDiscovery describes configured root discovery. SearchBase must be
// explicit; there is no implicit search from the current working directory or
// parent directories.
type RootDiscovery struct {
	SearchBase string   `json:"search_base"`
	Markers    []string `json:"markers"`
}

// SourceScope is the configured set of root-relative source documents.
type SourceScope struct {
	IncludeSelectors []string          `json:"include_selectors"`
	ExcludeSelectors []ExcludeSelector `json:"exclude_selectors"`
	SourceTypes      []SourceType      `json:"source_types,omitempty"`
}

// SourceType declares the matching and parsing mode for source documents.
// Authored order is semantic: the last matching declaration wins.
type SourceType struct {
	Selector string `json:"selector"`
	Type     string `json:"type"`
}

// ExcludeSelector is a root-relative selector plus the human-readable reason it
// is intentionally outside the scanned source scope.
type ExcludeSelector struct {
	Selector string `json:"selector"`
	Reason   string `json:"reason"`
}

// FamilyDeclaration identifies a profile-defined reference family and its
// validation mode.
//
// The identifier is the exact value used as reference.family in findings; the
// set of identifiers is open and entirely profile-defined. Syntax patterns,
// target catalogs and resolution rules are intentionally not modeled in this
// foundation: their notation and serialization belong to the profile loader,
// while FamilyBinding carries their canonical scan-affecting form for approval
// checks.
type FamilyDeclaration struct {
	ID   string     `json:"id"`
	Mode FamilyMode `json:"mode"`
}
