package contract

// ProfileStatus is the review state of a docs.links profile.
//
// Only an approved profile with a valid human approval record may be used for
// a scan. A draft profile may be schema-validated but must not produce a scan,
// clean result or final acceptance.
type ProfileStatus string

const (
	ProfileStatusDraft    ProfileStatus = "draft"
	ProfileStatusApproved ProfileStatus = "approved"
)

// Valid reports whether s is a declared profile status.
func (s ProfileStatus) Valid() bool {
	switch s {
	case ProfileStatusDraft, ProfileStatusApproved:
		return true
	default:
		return false
	}
}

// FamilyMode controls how a profile-defined reference family is evaluated.
//
// Syntax detection is independent from resolution: every valid mode keeps the
// declared detector active. Mode only decides whether registry/catalog lookup
// is attempted.
type FamilyMode string

const (
	// FamilyModeEnabled requires a usable syntax, target catalog and resolution
	// rule. A missing requirement is a profile/configuration error.
	FamilyModeEnabled FamilyMode = "enabled"
	// FamilyModeDisabled keeps detection active but never queries a registry. A
	// detected candidate becomes an unscanned_reference with reason
	// family_disabled.
	FamilyModeDisabled FamilyMode = "disabled"
	// FamilyModeDetectionOnly declares syntax without a resolver or catalog. A
	// detected candidate becomes an unscanned_reference with reason
	// family_unconfigured.
	FamilyModeDetectionOnly FamilyMode = "detection_only"
)

// Valid reports whether m is a declared family mode.
func (m FamilyMode) Valid() bool {
	switch m {
	case FamilyModeEnabled, FamilyModeDisabled, FamilyModeDetectionOnly:
		return true
	default:
		return false
	}
}

// IsEnabled reports whether m requests resolution against the family's
// configured catalog/registry.
func (m FamilyMode) IsEnabled() bool {
	return m == FamilyModeEnabled
}

// UnscannedReason returns the core reason used when a detected candidate cannot
// be resolved because of the family's mode. Enabled families return false:
// their candidates are resolved or reported as unresolved/ambiguous instead.
func (m FamilyMode) UnscannedReason() (Reason, bool) {
	switch m {
	case FamilyModeDisabled:
		return ReasonFamilyDisabled, true
	case FamilyModeDetectionOnly:
		return ReasonFamilyUnconfigured, true
	default:
		return "", false
	}
}

// Status is the top-level status of a docs.links result.
type Status string

const (
	// StatusClean means the declared scope was fully processed and no findings
	// or input/configuration errors were produced. It says nothing about
	// references whose syntax is not declared by the profile.
	StatusClean Status = "clean"
	// StatusFindings means the run produced unresolved, ambiguous or unscanned
	// references and no input/configuration error.
	StatusFindings Status = "findings"
	// StatusError means at least one input/configuration error prevented a
	// complete result. If findings are also present, error takes precedence.
	StatusError Status = "error"
)

// Valid reports whether s is a declared result status.
func (s Status) Valid() bool {
	switch s {
	case StatusClean, StatusFindings, StatusError:
		return true
	default:
		return false
	}
}

// ExitCode is the process exit code associated with a docs.links result.
type ExitCode int

const (
	ExitClean    ExitCode = 0
	ExitFindings ExitCode = 1
	ExitError    ExitCode = 2
)

// ExitCodeForStatus maps a result status to its contract exit code. An unknown
// status is mapped to ExitError so that an incomplete or malformed result is
// never presented as success.
func ExitCodeForStatus(s Status) ExitCode {
	switch s {
	case StatusClean:
		return ExitClean
	case StatusFindings:
		return ExitFindings
	default:
		return ExitError
	}
}

// FindingKind identifies the problem represented by a finding.
type FindingKind string

const (
	FindingKindUnresolvedReference FindingKind = "unresolved_reference"
	FindingKindAmbiguousReference  FindingKind = "ambiguous_reference"
	FindingKindUnscannedReference  FindingKind = "unscanned_reference"
)

// Valid reports whether k is a declared finding kind.
func (k FindingKind) Valid() bool {
	switch k {
	case FindingKindUnresolvedReference,
		FindingKindAmbiguousReference,
		FindingKindUnscannedReference:
		return true
	default:
		return false
	}
}

// ExpectedStatus returns the finding status required by k.
func (k FindingKind) ExpectedStatus() (FindingStatus, bool) {
	switch k {
	case FindingKindUnresolvedReference:
		return FindingStatusUnresolved, true
	case FindingKindAmbiguousReference:
		return FindingStatusAmbiguous, true
	case FindingKindUnscannedReference:
		return FindingStatusUnscanned, true
	default:
		return "", false
	}
}

// FindingStatus is the status field of a finding. It is coupled one-to-one to
// FindingKind.
type FindingStatus string

const (
	FindingStatusUnresolved FindingStatus = "unresolved"
	FindingStatusAmbiguous  FindingStatus = "ambiguous"
	FindingStatusUnscanned  FindingStatus = "unscanned"
)

// Valid reports whether s is a declared finding status.
func (s FindingStatus) Valid() bool {
	switch s {
	case FindingStatusUnresolved,
		FindingStatusAmbiguous,
		FindingStatusUnscanned:
		return true
	default:
		return false
	}
}

// Reason is an open identifier explaining why a candidate was not scanned.
//
// The core defines the two constants below. Profiles may declare additional
// stable reason identifiers for their own resolution rules, so this type is
// deliberately not a closed enum.
type Reason string

const (
	ReasonFamilyDisabled     Reason = "family_disabled"
	ReasonFamilyUnconfigured Reason = "family_unconfigured"
)

// ErrorKind identifies an input or configuration error.
type ErrorKind string

const (
	ErrorKindRootMissing            ErrorKind = "root_missing"
	ErrorKindRootInvalid            ErrorKind = "root_invalid"
	ErrorKindRootAmbiguous          ErrorKind = "root_ambiguous"
	ErrorKindIncludeSelectorNoMatch ErrorKind = "include_selector_no_match"
	ErrorKindExcludeSelectorNoMatch ErrorKind = "exclude_selector_no_match"
	ErrorKindEmptyScope             ErrorKind = "empty_scope"
	ErrorKindNoFamilyEnabled        ErrorKind = "no_family_enabled"
	ErrorKindMissingRegistry        ErrorKind = "missing_registry"
	ErrorKindInvalidRegistry        ErrorKind = "invalid_registry"
	ErrorKindInvalidProfile         ErrorKind = "invalid_profile"
	ErrorKindProfileNotApproved     ErrorKind = "profile_not_approved"
	ErrorKindProfileApprovalStale   ErrorKind = "profile_approval_stale"
	ErrorKindInputUnreadable        ErrorKind = "input_unreadable"
	ErrorKindInvalidConfiguration   ErrorKind = "invalid_configuration"
)

// Valid reports whether k is a declared error kind.
func (k ErrorKind) Valid() bool {
	switch k {
	case ErrorKindRootMissing,
		ErrorKindRootInvalid,
		ErrorKindRootAmbiguous,
		ErrorKindIncludeSelectorNoMatch,
		ErrorKindExcludeSelectorNoMatch,
		ErrorKindEmptyScope,
		ErrorKindNoFamilyEnabled,
		ErrorKindMissingRegistry,
		ErrorKindInvalidRegistry,
		ErrorKindInvalidProfile,
		ErrorKindProfileNotApproved,
		ErrorKindProfileApprovalStale,
		ErrorKindInputUnreadable,
		ErrorKindInvalidConfiguration:
		return true
	default:
		return false
	}
}
