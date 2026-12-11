package contract

import (
	"encoding/json"
	"testing"
)

func TestDraftProfileMarshalsNullApproval(t *testing.T) {
	profile := Profile{
		SchemaVersion: "groundwork-profile-logical-v1",
		Metadata: ProfileMetadata{
			ID:             "neutral-example",
			Name:           "Neutral example",
			ProfileVersion: "0.1.0",
		},
		Status:   ProfileStatusDraft,
		Approval: nil,
		Root:     RootSelection{ConfiguredPath: "."},
		SourceScope: SourceScope{
			IncludeSelectors: []string{"docs/**/*.md"},
			ExcludeSelectors: []ExcludeSelector{{
				Selector: "docs/archive/**",
				Reason:   "Historical snapshots are outside the live scope.",
			}},
		},
		Families: []FamilyDeclaration{{
			ID:   "custom-family",
			Mode: FamilyModeDetectionOnly,
		}},
	}

	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal profile: %v", err)
	}

	if doc["status"] != string(ProfileStatusDraft) {
		t.Fatalf("status=%v, want %q", doc["status"], ProfileStatusDraft)
	}
	if doc["approval"] != nil {
		t.Fatalf("approval=%v, want null for draft", doc["approval"])
	}
	families := decodeArray(t, doc["families"], "families")
	if len(families) != 1 {
		t.Fatalf("families length=%d, want 1", len(families))
	}
	family := decodeObject(t, families[0], "families[0]")
	if family["id"] != "custom-family" {
		t.Fatalf("family.id=%v", family["id"])
	}
	if family["mode"] != string(FamilyModeDetectionOnly) {
		t.Fatalf("family.mode=%v", family["mode"])
	}
}

func TestApprovedProfileCarriesStructuralBindings(t *testing.T) {
	profile := Profile{
		SchemaVersion: "groundwork-profile-logical-v1",
		Metadata: ProfileMetadata{
			ID:             "neutral-example",
			Name:           "Neutral example",
			ProfileVersion: "0.1.0",
		},
		Status: ProfileStatusApproved,
		Approval: &Approval{
			Approver:       "Human Reviewer",
			ApprovedAt:     "2026-12-10",
			ProfileID:      "neutral-example",
			ProfileVersion: "0.1.0",
			ScopeBinding: ScopeBinding{
				Root:             RootSelection{ConfiguredPath: "."},
				IncludeSelectors: []string{"docs/**/*.md"},
				ExcludeSelectors: []string{"docs/archive/**"},
			},
			FamilyBinding: []FamilyBinding{{
				ID:            "custom-family",
				Mode:          FamilyModeEnabled,
				Syntax:        "custom-pattern",
				TargetCatalog: "docs/catalog.json",
				Resolution:    "exact",
			}},
		},
		Root: RootSelection{ConfiguredPath: "."},
		SourceScope: SourceScope{
			IncludeSelectors: []string{"docs/**/*.md"},
			ExcludeSelectors: []ExcludeSelector{{
				Selector: "docs/archive/**",
				Reason:   "Historical snapshots are outside the live scope.",
			}},
		},
		Families: []FamilyDeclaration{{
			ID:   "custom-family",
			Mode: FamilyModeEnabled,
		}},
	}

	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal profile: %v", err)
	}

	approval := decodeObject(t, doc["approval"], "approval")
	scope := decodeObject(t, approval["scope_binding"], "approval.scope_binding")
	if includes := decodeStringArray(t, scope["include_selectors"], "include_selectors"); len(includes) != 1 {
		t.Fatalf("include_selectors=%v", includes)
	}
	bindings := decodeArray(t, approval["family_binding"], "approval.family_binding")
	if len(bindings) != 1 {
		t.Fatalf("family_binding length=%d, want 1", len(bindings))
	}
	binding := decodeObject(t, bindings[0], "family_binding[0]")
	if binding["id"] != "custom-family" {
		t.Fatalf("binding.id=%v", binding["id"])
	}
	if binding["mode"] != string(FamilyModeEnabled) {
		t.Fatalf("binding.mode=%v", binding["mode"])
	}
}
