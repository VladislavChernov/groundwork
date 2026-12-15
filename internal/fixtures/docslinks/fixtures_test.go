package docslinks

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestManifestCoversRequiredCases(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	if manifest.SchemaVersion == "" {
		t.Fatal("manifest schema_version is empty")
	}
	if len(manifest.Cases) == 0 {
		t.Fatal("manifest has no cases")
	}

	required := []string{
		"clean",
		"findings",
		"draft",
		"invalid_duplicate_family",
		"invalid_enabled_without_resolution",
		"approval_missing",
		"approval_stale_version",
		"approval_stale_scope",
		"approval_stale_family",
		"reapproved_after_edit",
	}
	for _, name := range required {
		if _, ok := manifest.Cases[name]; !ok {
			t.Errorf("manifest is missing required case %q", name)
		}
	}

	for name, testCase := range manifest.Cases {
		testCase := testCase
		t.Run(name, func(t *testing.T) {
			if testCase.Profile == "" {
				t.Error("profile path is empty")
			}
			if testCase.Result == "" {
				t.Error("result path is empty")
			}
			if testCase.Description == "" {
				t.Error("description is empty")
			}
			if testCase.ExpectedExit < 0 || testCase.ExpectedExit > 2 {
				t.Errorf("expected_exit=%d is outside the contract range", testCase.ExpectedExit)
			}
			if _, err := ReadFile(testCase.Profile); err != nil {
				t.Errorf("profile: %v", err)
			}
			result, err := LoadResult(testCase.Result)
			if err != nil {
				t.Fatalf("result: %v", err)
			}
			if got := int(result.ExitCode()); got != testCase.ExpectedExit {
				t.Errorf("exit code=%d, want %d", got, testCase.ExpectedExit)
			}
			if !result.Status.Valid() {
				t.Errorf("unknown result status %q", result.Status)
			}
			if testCase.ExpectedError == "" {
				return
			}
			if len(result.Findings) != 0 {
				t.Errorf("preflight case has %d findings, want none", len(result.Findings))
			}
			if result.Summary.ScanComplete {
				t.Error("preflight case reports scan_complete=true")
			}
			found := false
			for _, item := range result.Errors {
				if string(item.Kind) == testCase.ExpectedError {
					found = true
				}
			}
			if !found {
				t.Errorf("expected error %q was not reported: %v", testCase.ExpectedError, result.Errors)
			}
		})
	}
}

func TestExpectedResultsMatchContract(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}

	for name, testCase := range manifest.Cases {
		testCase := testCase
		t.Run(name, func(t *testing.T) {
			result, err := LoadResult(testCase.Result)
			if err != nil {
				t.Fatalf("load result: %v", err)
			}
			if err := result.ValidateCanonical(); err != nil {
				t.Fatalf("expected result is not contract-valid: %v", err)
			}
			if result.SchemaVersion != contract.ResultSchemaVersion {
				t.Errorf("schema_version=%q, want %q", result.SchemaVersion, contract.ResultSchemaVersion)
			}
			if got := int(result.ExitCode()); got != testCase.ExpectedExit {
				t.Errorf("exit code=%d, want %d", got, testCase.ExpectedExit)
			}
		})
	}
}

func TestProfileFixturesMatchDeclaredShape(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}

	for name, testCase := range manifest.Cases {
		testCase := testCase
		t.Run(name, func(t *testing.T) {
			document, err := LoadProfileDocument(testCase.Profile)
			if err != nil {
				t.Fatalf("load profile: %v", err)
			}

			problem := profileShapeProblem(document)
			wantProblem := testCase.ExpectedError == string(contract.ErrorKindInvalidProfile)
			switch {
			case wantProblem && problem == "":
				t.Error("fixture is expected to be structurally invalid, but passed fixture shape checks")
			case !wantProblem && problem != "":
				t.Errorf("fixture should be structurally valid: %s", problem)
			}
		})
	}
}

func TestApprovedProfilesHaveConsistentBindingSurface(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}

	for name, testCase := range manifest.Cases {
		testCase := testCase
		if testCase.ExpectedError != "" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			document, err := LoadProfileDocument(testCase.Profile)
			if err != nil {
				t.Fatalf("load profile: %v", err)
			}
			if problem := bindingSurfaceProblem(document); problem != "" {
				t.Errorf("approval binding surface is inconsistent: %s", problem)
			}
		})
	}
}

func TestExpectedFindingsReferenceDeclaredFamilies(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}

	for name, testCase := range manifest.Cases {
		testCase := testCase
		if testCase.ExpectedError != "" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			document, err := LoadProfileDocument(testCase.Profile)
			if err != nil {
				t.Fatalf("load profile: %v", err)
			}
			modes, problem := familyModes(document)
			if problem != "" {
				t.Fatalf("family declarations: %s", problem)
			}
			result, err := LoadResult(testCase.Result)
			if err != nil {
				t.Fatalf("load result: %v", err)
			}

			for _, finding := range result.Findings {
				mode, declared := modes[finding.Reference.Family]
				if !declared {
					t.Errorf("finding references undeclared family %q", finding.Reference.Family)
					continue
				}
				switch finding.Kind {
				case contract.FindingKindUnscannedReference:
					if finding.Reason == nil {
						t.Errorf("unscanned finding for %q has null reason", finding.Reference.Family)
						continue
					}
					wantReason, ok := mode.UnscannedReason()
					if !ok {
						t.Errorf("enabled family %q produced an unscanned finding", finding.Reference.Family)
						continue
					}
					if *finding.Reason != string(wantReason) {
						t.Errorf("family %q reason=%q, want %q", finding.Reference.Family, *finding.Reason, wantReason)
					}
				case contract.FindingKindUnresolvedReference, contract.FindingKindAmbiguousReference:
					if !mode.IsEnabled() {
						t.Errorf("family %q is %q but produced %q", finding.Reference.Family, mode, finding.Kind)
					}
				}
			}

			wantFamilies := enabledFamilyIDs(modes)
			if !reflect.DeepEqual(result.Families, wantFamilies) {
				t.Errorf("result families=%v, want enabled profile families %v", result.Families, wantFamilies)
			}
		})
	}
}

func TestReferenceExpectationsMatchExpectedResults(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}

	for name, testCase := range manifest.Cases {
		testCase := testCase
		if testCase.References == "" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			references, err := LoadReferences(testCase.References)
			if err != nil {
				t.Fatalf("load reference expectations: %v", err)
			}
			result, err := LoadResult(testCase.Result)
			if err != nil {
				t.Fatalf("load result: %v", err)
			}
			profile, err := LoadProfileSurface(testCase.Profile)
			if err != nil {
				t.Fatalf("load profile surface: %v", err)
			}
			document, err := LoadProfileDocument(testCase.Profile)
			if err != nil {
				t.Fatalf("load profile document: %v", err)
			}
			modes, problem := familyModes(document)
			if problem != "" {
				t.Fatalf("family declarations: %s", problem)
			}

			counts := map[string]int{}
			for _, reference := range references.References {
				counts[reference.Status]++
			}
			summaryChecks := []struct {
				name string
				got  int
				want int
			}{
				{"references_detected", result.Summary.ReferencesDetected, len(references.References)},
				{"references_resolved", result.Summary.ReferencesResolved, counts["resolved"]},
				{"references_unresolved", result.Summary.ReferencesUnresolved, counts["unresolved"]},
				{"references_ambiguous", result.Summary.ReferencesAmbiguous, counts["ambiguous"]},
				{"references_unscanned", result.Summary.ReferencesUnscanned, counts["unscanned"]},
			}
			for _, check := range summaryChecks {
				if check.got != check.want {
					t.Errorf("summary.%s=%d, want %d", check.name, check.got, check.want)
				}
			}

			if len(result.ExcludedSources) != len(references.Excluded) {
				t.Errorf("excluded_sources=%d, want %d", len(result.ExcludedSources), len(references.Excluded))
			}
			excludedByPath := make(map[string][]string, len(result.ExcludedSources))
			for _, excluded := range result.ExcludedSources {
				excludedByPath[excluded.Path] = excluded.Selectors
			}
			for _, excluded := range references.Excluded {
				selectors, ok := excludedByPath[excluded.Path]
				if !ok {
					t.Errorf("expected excluded source %q is absent from the result", excluded.Path)
					continue
				}
				if !reflect.DeepEqual(selectors, normalizedStrings(excluded.Selectors)) {
					t.Errorf("excluded source %q selectors=%v, want %v",
						excluded.Path, selectors, normalizedStrings(excluded.Selectors))
				}
			}

			rootDir := filepath.Join(filepath.Dir(Path(testCase.Profile)), filepath.FromSlash(profile.Root.ConfiguredPath))
			findingsByKey := make(map[string]contract.Finding, len(result.Findings))
			for _, finding := range result.Findings {
				findingsByKey[referenceKey(finding.Source.Path, finding.Source.Line, finding.Reference.Family, finding.Reference.Raw)] = finding
			}

			for _, reference := range references.References {
				mode, declared := modes[reference.Family]
				if !declared {
					t.Errorf("reference %s:%d uses undeclared family %q", reference.Path, reference.Line, reference.Family)
					continue
				}

				data, err := os.ReadFile(filepath.Join(rootDir, filepath.FromSlash(reference.Path)))
				if err != nil {
					t.Errorf("read referenced source %q: %v", reference.Path, err)
					continue
				}
				lines := strings.Split(string(data), "\n")
				if reference.Line < 1 || reference.Line > len(lines) {
					t.Errorf("reference %s:%d is outside the source file", reference.Path, reference.Line)
					continue
				}
				if !strings.Contains(lines[reference.Line-1], reference.Raw) {
					t.Errorf("source line %s:%d does not contain %q: %q",
						reference.Path, reference.Line, reference.Raw, lines[reference.Line-1])
				}

				key := referenceKey(reference.Path, reference.Line, reference.Family, reference.Raw)
				finding, hasFinding := findingsByKey[key]
				switch reference.Status {
				case "resolved":
					if reference.TargetID == "" {
						t.Errorf("resolved reference %s has no target_id", key)
					}
					if hasFinding {
						t.Errorf("resolved reference %s unexpectedly has finding %q", key, finding.Kind)
					}
				case "unresolved", "ambiguous", "unscanned":
					if reference.TargetID != "" {
						t.Errorf("%s reference %s has target_id %q", reference.Status, key, reference.TargetID)
					}
					if !hasFinding {
						t.Errorf("%s reference %s has no expected finding", reference.Status, key)
						continue
					}
					if string(finding.Status) != reference.Status {
						t.Errorf("finding %s status=%q, want %q", key, finding.Status, reference.Status)
					}
					if reference.Reason == "" {
						if finding.Reason != nil {
							t.Errorf("finding %s reason=%q, want null", key, *finding.Reason)
						}
					} else if finding.Reason == nil || *finding.Reason != reference.Reason {
						t.Errorf("finding %s reason=%v, want %q", key, finding.Reason, reference.Reason)
					}
					if reference.Status == "unscanned" {
						wantReason, ok := mode.UnscannedReason()
						if !ok || string(wantReason) != reference.Reason {
							t.Errorf("unscanned reference %s does not match family mode %q", key, mode)
						}
					}
				default:
					t.Errorf("unknown expected reference status %q", reference.Status)
				}
			}
		})
	}
}

func TestStaleBindingCases(t *testing.T) {
	base, err := LoadProfileSurface("findings/profile.json")
	if err != nil {
		t.Fatalf("load base profile: %v", err)
	}
	if base.Approval == nil {
		t.Fatal("base profile has no approval record")
	}

	staleVersion, err := LoadProfileSurface("cases/stale-version/profile.json")
	if err != nil {
		t.Fatalf("load stale-version profile: %v", err)
	}
	if staleVersion.Approval == nil {
		t.Fatal("stale-version profile has no approval record")
	}
	if staleVersion.Approval.ProfileVersion == staleVersion.Metadata.ProfileVersion {
		t.Error("stale-version approval version unexpectedly matches metadata version")
	}
	if !reflect.DeepEqual(staleVersion.Approval.FamilyBinding, base.Approval.FamilyBinding) {
		t.Error("stale-version case should isolate the version mismatch, not change family bindings")
	}

	staleScope, err := LoadProfileSurface("cases/stale-scope/profile.json")
	if err != nil {
		t.Fatalf("load stale-scope profile: %v", err)
	}
	if staleScope.Approval == nil {
		t.Fatal("stale-scope profile has no approval record")
	}
	if reflect.DeepEqual(
		normalizedStrings(staleScope.Approval.ScopeBinding.IncludeSelectors),
		normalizedStrings(staleScope.SourceScope.IncludeSelectors),
	) {
		t.Error("stale-scope approval include selectors unexpectedly match the current scope")
	}
	if !reflect.DeepEqual(staleScope.Approval.FamilyBinding, base.Approval.FamilyBinding) {
		t.Error("stale-scope case should isolate the scope mismatch, not change family bindings")
	}

	staleFamily, err := LoadProfileSurface("cases/stale-family/profile.json")
	if err != nil {
		t.Fatalf("load stale-family profile: %v", err)
	}
	if staleFamily.Approval == nil {
		t.Fatal("stale-family profile has no approval record")
	}
	if reflect.DeepEqual(staleFamily.Approval.FamilyBinding, base.Approval.FamilyBinding) {
		t.Error("stale-family approval family binding unexpectedly matches the base fixture")
	}
	if staleFamily.Approval.ProfileVersion != staleFamily.Metadata.ProfileVersion {
		t.Error("stale-family case should isolate the family binding mismatch, not the version")
	}

	cleanBase, err := LoadProfileSurface("clean/profile.json")
	if err != nil {
		t.Fatalf("load clean profile: %v", err)
	}
	reapproved, err := LoadProfileSurface("cases/reapproved-after-edit/profile.json")
	if err != nil {
		t.Fatalf("load reapproved profile: %v", err)
	}
	if reapproved.Approval == nil {
		t.Fatal("reapproved profile has no approval record")
	}
	if reapproved.Approval.ProfileVersion != reapproved.Metadata.ProfileVersion {
		t.Error("reapproved profile version does not match its approval version")
	}
	if cleanBase.Approval == nil {
		t.Fatal("clean profile has no approval record")
	}
	if !reflect.DeepEqual(reapproved.Approval.FamilyBinding, cleanBase.Approval.FamilyBinding) {
		t.Error("reapproved family binding does not match the current clean fixture definitions")
	}
}

func TestApprovalRecordsCarryHumanFields(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}

	for name, testCase := range manifest.Cases {
		testCase := testCase
		profile, err := LoadProfileSurface(testCase.Profile)
		if err != nil {
			t.Fatalf("%s: load profile: %v", name, err)
		}
		if profile.Status == contract.ProfileStatusDraft {
			if profile.Approval != nil {
				t.Errorf("%s: draft profile must not carry an approval record", name)
			}
			continue
		}
		if profile.Approval == nil {
			continue
		}
		if strings.TrimSpace(profile.Approval.Approver) == "" {
			t.Errorf("%s: approval approver is empty", name)
		}
		if _, err := time.Parse("2006-01-02", profile.Approval.ApprovedAt); err != nil {
			t.Errorf("%s: approval date %q is not YYYY-MM-DD: %v", name, profile.Approval.ApprovedAt, err)
		}
	}
}

func profileShapeProblem(document map[string]any) string {
	for _, key := range []string{"schema_version", "metadata", "status", "root", "source_scope", "families"} {
		if _, ok := document[key]; !ok {
			return "missing top-level field " + key
		}
	}
	if value := docString(document, "schema_version"); strings.TrimSpace(value) == "" {
		return "schema_version is required"
	}

	statusText := docString(document, "status")
	status := contract.ProfileStatus(statusText)
	if !status.Valid() {
		return fmt.Sprintf("unknown profile status %q", statusText)
	}
	metadata, ok := docObject(document, "metadata")
	if !ok {
		return "metadata must be an object"
	}
	if strings.TrimSpace(docString(metadata, "id")) == "" {
		return "metadata.id is required"
	}
	if strings.TrimSpace(docString(metadata, "profile_version")) == "" {
		return "metadata.profile_version is required"
	}

	approvalValue, hasApproval := document["approval"]
	if status == contract.ProfileStatusDraft {
		if hasApproval && approvalValue != nil {
			return "draft profile must have null approval"
		}
	}
	if status == contract.ProfileStatusApproved {
		// A missing approval record is an approval-state failure
		// (profile_not_approved), not a structural shape failure; the pipeline
		// test asserts that outcome. Only check the fields of a present record.
		if approval, ok := docObject(document, "approval"); ok {
			for _, key := range []string{"approver", "approved_at", "profile_id", "profile_version"} {
				if strings.TrimSpace(docString(approval, key)) == "" {
					return "approval." + key + " is required"
				}
			}
		}
	}
	sourceScope, ok := docObject(document, "source_scope")
	if !ok {
		return "source_scope must be an object"
	}
	if rawTypes, present := sourceScope["source_types"]; present {
		if rawTypes == nil {
			return "source_scope.source_types must be an array"
		}
		types, ok := rawTypes.([]any)
		if !ok {
			return "source_scope.source_types must be an array"
		}
		for index, rawType := range types {
			item, ok := asObject(rawType)
			if !ok {
				return fmt.Sprintf("source_scope.source_types[%d] must be an object", index)
			}
			if strings.TrimSpace(docString(item, "selector")) == "" {
				return fmt.Sprintf("source_scope.source_types[%d].selector is required", index)
			}
			if itemType := docString(item, "type"); itemType != "plain" && itemType != "markdown" {
				return fmt.Sprintf("source_scope.source_types[%d].type must be plain or markdown", index)
			}
		}
	}

	families, ok := docArray(document, "families")
	if !ok || len(families) == 0 {
		return "families must be a non-empty array"
	}
	seen := make(map[string]struct{}, len(families))
	enabled := 0
	for index, raw := range families {
		family, ok := asObject(raw)
		if !ok {
			return fmt.Sprintf("families[%d] must be an object", index)
		}
		familyID := docString(family, "id")
		if strings.TrimSpace(familyID) == "" {
			return fmt.Sprintf("families[%d].id is required", index)
		}
		if _, duplicate := seen[familyID]; duplicate {
			return fmt.Sprintf("duplicate family id %q", familyID)
		}
		seen[familyID] = struct{}{}

		modeText := docString(family, "mode")
		mode := contract.FamilyMode(modeText)
		if !mode.Valid() {
			return fmt.Sprintf("family %q has unknown mode %q", familyID, modeText)
		}
		syntax, ok := docObject(family, "syntax")
		if !ok || len(syntax) == 0 {
			return fmt.Sprintf("family %q requires syntax", familyID)
		}
		if !mode.IsEnabled() {
			continue
		}
		enabled++
		catalog, ok := docObject(family, "target_catalog")
		if !ok || len(catalog) == 0 {
			return fmt.Sprintf("enabled family %q requires target_catalog", familyID)
		}
		resolution, ok := docObject(family, "resolution")
		if !ok || len(resolution) == 0 {
			return fmt.Sprintf("enabled family %q requires resolution rules", familyID)
		}
	}
	if enabled == 0 {
		return "at least one family must be enabled"
	}
	return ""
}

func bindingSurfaceProblem(document map[string]any) string {
	if docString(document, "status") != string(contract.ProfileStatusApproved) {
		return ""
	}
	approval, ok := docObject(document, "approval")
	if !ok {
		return "approval record is required"
	}
	metadata, ok := docObject(document, "metadata")
	if !ok {
		return "metadata must be an object"
	}
	if docString(approval, "profile_id") != docString(metadata, "id") {
		return "approval.profile_id does not match metadata.id"
	}
	if docString(approval, "profile_version") != docString(metadata, "profile_version") {
		return "approval.profile_version does not match metadata.profile_version"
	}

	scope, ok := docObject(approval, "scope_binding")
	if !ok {
		return "approval.scope_binding must be an object"
	}
	approvalRoot, ok := docObject(scope, "root")
	if !ok {
		return "approval.scope_binding.root must be an object"
	}
	actualRoot, ok := docObject(document, "root")
	if !ok {
		return "root must be an object"
	}
	if docString(approvalRoot, "configured_path") != docString(actualRoot, "configured_path") {
		return "approval scope root does not match the current root"
	}
	if !reflect.DeepEqual(approvalRoot["discovery"], actualRoot["discovery"]) {
		return "approval scope discovery does not match the current discovery settings"
	}

	actualScope, ok := docObject(document, "source_scope")
	if !ok {
		return "source_scope must be an object"
	}
	approvalIncludes := docStringSlice(scope, "include_selectors")
	actualIncludes := docStringSlice(actualScope, "include_selectors")
	if !reflect.DeepEqual(normalizedStrings(approvalIncludes), normalizedStrings(actualIncludes)) {
		return "approval include selectors do not match the normalized source scope"
	}

	approvalExcludes := docStringSlice(scope, "exclude_selectors")
	actualExcludes, problem := excludeSelectorStrings(actualScope)
	if problem != "" {
		return problem
	}
	if !reflect.DeepEqual(normalizedStrings(approvalExcludes), normalizedStrings(actualExcludes)) {
		return "approval exclude selectors do not match the normalized source scope"
	}

	families, ok := docArray(document, "families")
	if !ok {
		return "families must be an array"
	}
	bindings, ok := docArray(approval, "family_binding")
	if !ok {
		return "approval.family_binding must be an array"
	}
	bindingByID := make(map[string]map[string]any, len(bindings))
	for _, raw := range bindings {
		binding, ok := asObject(raw)
		if !ok {
			return "approval.family_binding entries must be objects"
		}
		id := docString(binding, "id")
		if _, duplicate := bindingByID[id]; duplicate {
			return fmt.Sprintf("duplicate family binding %q", id)
		}
		bindingByID[id] = binding
	}
	if len(bindingByID) != len(families) {
		return "approval.family_binding does not cover exactly the declared families"
	}

	for _, raw := range families {
		family, ok := asObject(raw)
		if !ok {
			return "families entries must be objects"
		}
		familyID := docString(family, "id")
		mode := contract.FamilyMode(docString(family, "mode"))
		binding, ok := bindingByID[familyID]
		if !ok {
			return fmt.Sprintf("family binding for %q is missing", familyID)
		}
		if contract.FamilyMode(docString(binding, "mode")) != mode {
			return fmt.Sprintf("family binding mode for %q does not match the declaration", familyID)
		}
		if strings.TrimSpace(docString(binding, "syntax")) == "" {
			return fmt.Sprintf("family binding syntax for %q is empty", familyID)
		}
		if !mode.IsEnabled() {
			continue
		}
		if strings.TrimSpace(docString(binding, "target_catalog")) == "" {
			return fmt.Sprintf("family binding target_catalog for %q is empty", familyID)
		}
		if strings.TrimSpace(docString(binding, "resolution")) == "" {
			return fmt.Sprintf("family binding resolution for %q is empty", familyID)
		}
	}
	return ""
}

func familyModes(document map[string]any) (map[string]contract.FamilyMode, string) {
	families, ok := docArray(document, "families")
	if !ok {
		return nil, "families must be an array"
	}
	modes := make(map[string]contract.FamilyMode, len(families))
	for index, raw := range families {
		family, ok := asObject(raw)
		if !ok {
			return nil, fmt.Sprintf("families[%d] must be an object", index)
		}
		id := docString(family, "id")
		mode := contract.FamilyMode(docString(family, "mode"))
		if id == "" {
			return nil, fmt.Sprintf("families[%d].id is required", index)
		}
		if !mode.Valid() {
			return nil, fmt.Sprintf("family %q has unknown mode %q", id, docString(family, "mode"))
		}
		if _, duplicate := modes[id]; duplicate {
			return nil, fmt.Sprintf("duplicate family id %q", id)
		}
		modes[id] = mode
	}
	return modes, ""
}

func enabledFamilyIDs(modes map[string]contract.FamilyMode) []string {
	ids := make([]string, 0, len(modes))
	for id, mode := range modes {
		if mode.IsEnabled() {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

func referenceKey(path string, line int, family, raw string) string {
	return fmt.Sprintf("%s:%d:%s:%s", path, line, family, raw)
}

func excludeSelectorStrings(scope map[string]any) ([]string, string) {
	rawExcludes, ok := docArray(scope, "exclude_selectors")
	if !ok {
		return nil, "source_scope.exclude_selectors must be an array"
	}
	selectors := make([]string, 0, len(rawExcludes))
	for index, raw := range rawExcludes {
		exclude, ok := asObject(raw)
		if !ok {
			return nil, fmt.Sprintf("source_scope.exclude_selectors[%d] must be an object", index)
		}
		selector := docString(exclude, "selector")
		if selector == "" {
			return nil, fmt.Sprintf("source_scope.exclude_selectors[%d].selector is required", index)
		}
		selectors = append(selectors, selector)
	}
	return selectors, ""
}

func normalizedStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimPrefix(value, "./")
		for strings.Contains(value, "//") {
			value = strings.ReplaceAll(value, "//", "/")
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	sort.Strings(normalized)
	return normalized
}

func docObject(document map[string]any, key string) (map[string]any, bool) {
	return asObject(document[key])
}

func docArray(document map[string]any, key string) ([]any, bool) {
	return asArray(document[key])
}

func docString(document map[string]any, key string) string {
	value, _ := asString(document[key])
	return value
}

func docStringSlice(document map[string]any, key string) []string {
	rawValues, ok := docArray(document, key)
	if !ok {
		return nil
	}
	values := make([]string, 0, len(rawValues))
	for _, raw := range rawValues {
		if value, ok := asString(raw); ok {
			values = append(values, value)
		}
	}
	return values
}

func asObject(value any) (map[string]any, bool) {
	object, ok := value.(map[string]any)
	return object, ok
}

func asArray(value any) ([]any, bool) {
	array, ok := value.([]any)
	return array, ok
}

func asString(value any) (string, bool) {
	text, ok := value.(string)
	return text, ok
}
