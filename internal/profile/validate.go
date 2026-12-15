package profile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

// Validate checks profile structure, metadata, status and approval bindings.
//
// It deliberately does not require a non-empty source scope or an enabled
// family: those are scan preconditions checked by Preflight and by the scope
// resolver. Errors are returned as contract values so callers can put them
// directly into the stable result's errors array.
func (p *Profile) Validate() []contract.Error {
	var errs []contract.Error

	errs = append(errs, p.validateSchemaAndMetadata()...)
	if p.sourceTypesError != nil {
		errs = append(errs, invalidProfileError(p.sourceTypesError.Error()))
	}
	errs = append(errs, p.validateSourceTypes()...)

	scopeBinding, scopeErrs := p.ScopeBinding()
	errs = append(errs, scopeErrs...)
	errs = append(errs, p.validateSourceScopeReasons()...)

	familyBindings, familyErrs := p.FamilyBindings()
	errs = append(errs, familyErrs...)
	errs = append(errs, p.validateFamilies()...)

	errs = append(errs, p.validateStatusAndApproval(
		scopeBinding, len(scopeErrs) == 0,
		familyBindings, len(familyErrs) == 0,
	)...)

	return errs
}

func (p *Profile) validateSourceTypes() []contract.Error {
	if !p.sourceTypesPresent {
		return nil
	}
	var errs []contract.Error
	for i, item := range p.Contract.SourceScope.SourceTypes {
		if item.Type != "plain" && item.Type != "markdown" {
			errs = append(errs, invalidProfileError(fmt.Sprintf(
				"source_scope.source_types[%d].type %q must be plain or markdown", i, item.Type)))
		}
	}
	return errs
}

// Preflight checks everything Validate checks plus the requirement that at
// least one family is enabled for resolution.
func (p *Profile) Preflight() []contract.Error {
	errs := p.Validate()
	for _, family := range p.Families {
		if family.Mode == contract.FamilyModeEnabled {
			return errs
		}
	}
	return append(errs, contract.NewError(
		contract.ErrorKindNoFamilyEnabled,
		"profile declares no enabled reference family",
	))
}

// validateSchemaAndMetadata checks the required identity fields.
//
// Root presence and an empty source_scope are deliberately not reported here.
// A missing or unusable root is a root_missing/root_invalid scan preflight error
// owned by root selection, and an empty scope is empty_scope owned by scope
// selection. Reporting either as invalid_profile here would change the accepted
// error taxonomy. The JSON decoder also cannot distinguish an omitted object from
// an explicitly empty object without extra presence tracking, so callers must
// rely on the root/scope preflight layers for that distinction.
func (p *Profile) validateSchemaAndMetadata() []contract.Error {
	var errs []contract.Error

	if strings.TrimSpace(p.Contract.SchemaVersion) == "" {
		errs = append(errs, invalidProfileError("schema_version is required"))
	}
	if strings.TrimSpace(p.Contract.Metadata.ID) == "" {
		errs = append(errs, invalidProfileError("metadata.id is required"))
	}
	if strings.TrimSpace(p.Contract.Metadata.Name) == "" {
		errs = append(errs, invalidProfileError("metadata.name is required"))
	}
	if strings.TrimSpace(p.Contract.Metadata.ProfileVersion) == "" {
		errs = append(errs, invalidProfileError("metadata.profile_version is required"))
	}

	return errs
}

func (p *Profile) validateSourceScopeReasons() []contract.Error {
	var errs []contract.Error
	for i, exclude := range p.Contract.SourceScope.ExcludeSelectors {
		if strings.TrimSpace(exclude.Reason) == "" {
			errs = append(errs, invalidProfileError(
				fmt.Sprintf("source_scope.exclude_selectors[%d].reason is required", i),
			))
		}
	}
	return errs
}

func (p *Profile) validateFamilies() []contract.Error {
	// Family payloads are opaque JSON at this layer. Presence is the structural
	// minimum; whether a pattern notation or catalog format is actually usable
	// belongs to the scanner/profile-syntax layer.
	var errs []contract.Error
	seen := make(map[string]struct{}, len(p.Families))
	for i, family := range p.Families {
		if strings.TrimSpace(family.ID) == "" {
			errs = append(errs, invalidProfileError(fmt.Sprintf("families[%d].id is required", i)))
		} else if _, exists := seen[family.ID]; exists {
			errs = append(errs, invalidProfileError(
				fmt.Sprintf("families[%d].id %q is duplicated", i, family.ID),
			))
		} else {
			seen[family.ID] = struct{}{}
		}

		if !family.Mode.Valid() {
			errs = append(errs, invalidProfileError(
				fmt.Sprintf("families[%d].mode %q is not enabled, disabled or detection_only", i, family.Mode),
			))
		}
		if isAbsentJSON(family.Syntax) {
			errs = append(errs, invalidProfileError(
				fmt.Sprintf("families[%d].syntax is required", i),
			))
		}
		if family.Mode == contract.FamilyModeEnabled {
			if isAbsentJSON(family.TargetCatalog) {
				errs = append(errs, invalidProfileError(
					fmt.Sprintf("families[%d].target_catalog is required for an enabled family", i),
				))
			}
			if isAbsentJSON(family.Resolution) {
				errs = append(errs, invalidProfileError(
					fmt.Sprintf("families[%d].resolution is required for an enabled family", i),
				))
			}
		}
	}
	return errs
}

func (p *Profile) validateStatusAndApproval(
	currentScope contract.ScopeBinding, scopeValid bool,
	currentFamilies []contract.FamilyBinding, familiesValid bool,
) []contract.Error {
	status := p.Contract.Status
	if !status.Valid() {
		return []contract.Error{invalidProfileError(
			fmt.Sprintf("status %q must be draft or approved", status),
		)}
	}

	switch status {
	case contract.ProfileStatusDraft:
		var errs []contract.Error
		if p.Contract.Approval != nil {
			errs = append(errs, invalidProfileError("draft profile must have a null approval record"))
		}
		errs = append(errs, contract.NewError(
			contract.ErrorKindProfileNotApproved,
			"profile status is draft; human approval is required before scanning",
		))
		return errs

	case contract.ProfileStatusApproved:
		return p.validateApproval(p.Contract.Approval, currentScope, scopeValid, currentFamilies, familiesValid)

	default:
		return nil
	}
}

func (p *Profile) validateApproval(
	approval *contract.Approval,
	currentScope contract.ScopeBinding, scopeValid bool,
	currentFamilies []contract.FamilyBinding, familiesValid bool,
) []contract.Error {
	if approval == nil {
		return []contract.Error{contract.NewError(
			contract.ErrorKindProfileNotApproved,
			"approved profile is missing a human approval record",
		)}
	}

	var errs []contract.Error

	if strings.TrimSpace(approval.Approver) == "" {
		errs = append(errs, invalidProfileError("approval.approver is required"))
	}
	if strings.TrimSpace(approval.ApprovedAt) == "" {
		errs = append(errs, invalidProfileError("approval.approved_at is required"))
	} else if _, err := time.Parse("2006-01-02", approval.ApprovedAt); err != nil {
		errs = append(errs, invalidProfileError("approval.approved_at must be a YYYY-MM-DD date"))
	}

	if strings.TrimSpace(approval.ProfileID) == "" {
		errs = append(errs, invalidProfileError("approval.profile_id is required"))
	} else if approval.ProfileID != p.Contract.Metadata.ID {
		errs = append(errs, invalidProfileError(
			fmt.Sprintf("approval.profile_id %q does not match metadata.id %q", approval.ProfileID, p.Contract.Metadata.ID),
		))
	}

	if strings.TrimSpace(approval.ProfileVersion) == "" {
		errs = append(errs, invalidProfileError("approval.profile_version is required"))
	} else if approval.ProfileVersion != p.Contract.Metadata.ProfileVersion {
		errs = append(errs, staleApprovalError(
			fmt.Sprintf(
				"approval.profile_version %q does not match metadata.profile_version %q",
				approval.ProfileVersion, p.Contract.Metadata.ProfileVersion,
			),
		))
	}

	approvalScope, scopeErrs := normalizeApprovalScope(approval.ScopeBinding)
	errs = append(errs, scopeErrs...)
	if len(scopeErrs) == 0 && scopeValid && !equalScopeBinding(approvalScope, currentScope) {
		errs = append(errs, staleApprovalError(
			"approval.scope_binding does not match the normalized root and source scope",
		))
	}

	approvalFamilies, familyErrs := normalizeApprovalFamilyBindings(approval.FamilyBinding)
	errs = append(errs, familyErrs...)
	if len(familyErrs) == 0 && familiesValid && !slices.Equal(approvalFamilies, currentFamilies) {
		errs = append(errs, staleApprovalError(
			"approval.family_binding does not match the current scan-affecting family definitions",
		))
	}

	return errs
}

func normalizeApprovalScope(binding contract.ScopeBinding) (contract.ScopeBinding, []contract.Error) {
	scope := contract.SourceScope{
		IncludeSelectors: binding.IncludeSelectors,
		ExcludeSelectors: make([]contract.ExcludeSelector, len(binding.ExcludeSelectors)),
		SourceTypes:      append([]contract.SourceType(nil), binding.SourceTypes...),
	}
	for i, selector := range binding.ExcludeSelectors {
		scope.ExcludeSelectors[i] = contract.ExcludeSelector{Selector: selector}
	}

	normalized, errs := NormalizeScopeBinding(binding.Root, scope)
	if len(errs) == 0 {
		return normalized, nil
	}

	// An invalid approval binding is an invalid approval record, not a scan
	// configuration problem discovered independently of the profile.
	converted := make([]contract.Error, len(errs))
	for i, item := range errs {
		converted[i] = invalidProfileError("approval.scope_binding: " + item.Message)
		converted[i].Selector = item.Selector
	}
	return normalized, converted
}

func normalizeApprovalFamilyBindings(bindings []contract.FamilyBinding) ([]contract.FamilyBinding, []contract.Error) {
	normalized := append([]contract.FamilyBinding(nil), bindings...)
	sort.SliceStable(normalized, func(i, j int) bool {
		return normalized[i].ID < normalized[j].ID
	})

	var errs []contract.Error
	for i, binding := range normalized {
		if strings.TrimSpace(binding.ID) == "" {
			errs = append(errs, invalidProfileError(
				fmt.Sprintf("approval.family_binding[%d].id is required", i),
			))
			continue
		}
		if i > 0 && normalized[i-1].ID == binding.ID {
			errs = append(errs, invalidProfileError(
				fmt.Sprintf("approval.family_binding[%d].id %q is duplicated", i, binding.ID),
			))
		}
		if !binding.Mode.Valid() {
			errs = append(errs, invalidProfileError(
				fmt.Sprintf("approval.family_binding[%d].mode %q is invalid", i, binding.Mode),
			))
		}
	}
	return normalized, errs
}

func equalScopeBinding(a, b contract.ScopeBinding) bool {
	return equalRootSelection(a.Root, b.Root) &&
		slices.Equal(a.IncludeSelectors, b.IncludeSelectors) &&
		slices.Equal(a.ExcludeSelectors, b.ExcludeSelectors) &&
		slices.Equal(a.SourceTypes, b.SourceTypes)
}

func equalRootSelection(a, b contract.RootSelection) bool {
	if a.ConfiguredPath != b.ConfiguredPath {
		return false
	}
	switch {
	case a.Discovery == nil && b.Discovery == nil:
		return true
	case a.Discovery == nil || b.Discovery == nil:
		return false
	default:
		return a.Discovery.SearchBase == b.Discovery.SearchBase &&
			slices.Equal(a.Discovery.Markers, b.Discovery.Markers)
	}
}

func staleApprovalError(message string) contract.Error {
	return contract.NewError(contract.ErrorKindProfileApprovalStale, message)
}

func isAbsentJSON(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}
