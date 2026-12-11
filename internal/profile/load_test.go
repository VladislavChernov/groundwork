package profile

import (
	"slices"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestLoadValidApprovedProfile(t *testing.T) {
	loaded, errs := Load(mustJSON(t, approvedProfileDocument()))
	assertNoErrors(t, errs)
	if loaded == nil {
		t.Fatal("Load returned a nil profile")
	}

	if loaded.Contract.Status != contract.ProfileStatusApproved {
		t.Fatalf("status=%q, want approved", loaded.Contract.Status)
	}
	if loaded.Contract.Metadata.ID != "profile-a" {
		t.Fatalf("metadata.id=%q", loaded.Contract.Metadata.ID)
	}
	if len(loaded.Families) != 2 {
		t.Fatalf("families=%d, want 2", len(loaded.Families))
	}
	if loaded.Contract.Families[0].ID != "custom-alpha" ||
		loaded.Contract.Families[1].ID != "custom-beta" {
		t.Fatalf("family declarations not preserved: %+v", loaded.Contract.Families)
	}

	scope, scopeErrs := loaded.ScopeBinding()
	assertNoErrors(t, scopeErrs)
	if scope.Root.ConfiguredPath != "." {
		t.Fatalf("scope root=%q, want %q", scope.Root.ConfiguredPath, ".")
	}
	if want := []string{"README.md", "docs/**/*.md"}; !slices.Equal(scope.IncludeSelectors, want) {
		t.Fatalf("include selectors=%v, want %v", scope.IncludeSelectors, want)
	}
	if want := []string{"docs/archive/**"}; !slices.Equal(scope.ExcludeSelectors, want) {
		t.Fatalf("exclude selectors=%v, want %v", scope.ExcludeSelectors, want)
	}

	bindings, bindingErrs := loaded.FamilyBindings()
	assertNoErrors(t, bindingErrs)
	if len(bindings) != 2 {
		t.Fatalf("family bindings=%d, want 2", len(bindings))
	}
	if bindings[0].ID != "custom-alpha" || bindings[1].ID != "custom-beta" {
		t.Fatalf("family bindings not sorted: %+v", bindings)
	}
	if bindings[0].Syntax != alphaSyntaxBinding {
		t.Fatalf("alpha syntax binding=%q, want %q", bindings[0].Syntax, alphaSyntaxBinding)
	}
}

func TestDraftProfileIsRejected(t *testing.T) {
	doc := approvedProfileDocument()
	doc["status"] = "draft"
	doc["approval"] = nil

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindProfileNotApproved)
	assertNoErrorKind(t, errs, contract.ErrorKindInvalidProfile)
	assertNoErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
}

func TestDraftProfileWithApprovalIsInvalid(t *testing.T) {
	doc := approvedProfileDocument()
	doc["status"] = "draft"

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindInvalidProfile)
	assertErrorKind(t, errs, contract.ErrorKindProfileNotApproved)
}

func TestApprovedProfileWithoutApprovalIsNotApproved(t *testing.T) {
	doc := approvedProfileDocument()
	doc["approval"] = nil

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindProfileNotApproved)
	assertNoErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
}

func TestInvalidProfiles(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(t *testing.T, doc map[string]any)
	}{
		{
			name: "missing schema version",
			mutate: func(t *testing.T, doc map[string]any) {
				delete(doc, "schema_version")
			},
		},
		{
			name: "missing metadata id",
			mutate: func(t *testing.T, doc map[string]any) {
				delete(asObject(t, doc["metadata"]), "id")
			},
		},
		{
			name: "missing metadata name",
			mutate: func(t *testing.T, doc map[string]any) {
				delete(asObject(t, doc["metadata"]), "name")
			},
		},
		{
			name: "missing metadata profile version",
			mutate: func(t *testing.T, doc map[string]any) {
				delete(asObject(t, doc["metadata"]), "profile_version")
			},
		},
		{
			name: "invalid status",
			mutate: func(t *testing.T, doc map[string]any) {
				doc["status"] = "reviewed"
			},
		},
		{
			name: "missing approver",
			mutate: func(t *testing.T, doc map[string]any) {
				delete(asObject(t, doc["approval"]), "approver")
			},
		},
		{
			name: "invalid approval date",
			mutate: func(t *testing.T, doc map[string]any) {
				approval := asObject(t, doc["approval"])
				approval["approved_at"] = "10.12.2026"
			},
		},
		{
			name: "missing family id",
			mutate: func(t *testing.T, doc map[string]any) {
				family := familyByID(t, doc, "custom-alpha")
				delete(family, "id")
			},
		},
		{
			name: "duplicate family id",
			mutate: func(t *testing.T, doc map[string]any) {
				families := asArray(t, doc["families"])
				doc["families"] = append(families, families[1])
			},
		},
		{
			name: "invalid family mode",
			mutate: func(t *testing.T, doc map[string]any) {
				family := familyByID(t, doc, "custom-alpha")
				family["mode"] = "reviewed"
			},
		},
		{
			name: "missing family syntax",
			mutate: func(t *testing.T, doc map[string]any) {
				family := familyByID(t, doc, "custom-alpha")
				delete(family, "syntax")
			},
		},
		{
			name: "enabled family missing target catalog",
			mutate: func(t *testing.T, doc map[string]any) {
				family := familyByID(t, doc, "custom-alpha")
				delete(family, "target_catalog")
			},
		},
		{
			name: "enabled family missing resolution",
			mutate: func(t *testing.T, doc map[string]any) {
				family := familyByID(t, doc, "custom-alpha")
				delete(family, "resolution")
			},
		},
		{
			name: "exclude selector missing reason",
			mutate: func(t *testing.T, doc map[string]any) {
				scope := asObject(t, doc["source_scope"])
				excludes := asArray(t, scope["exclude_selectors"])
				exclude := asObject(t, excludes[0])
				exclude["reason"] = ""
			},
		},
		{
			name: "discovery without search base",
			mutate: func(t *testing.T, doc map[string]any) {
				doc["root"] = map[string]any{
					"configured_path": "",
					"discovery": map[string]any{
						"search_base": "",
						"markers":     []any{"marker"},
					},
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			doc := approvedProfileDocument()
			test.mutate(t, doc)
			_, errs := Load(mustJSON(t, doc))
			assertErrorKind(t, errs, contract.ErrorKindInvalidProfile)
		})
	}
}

func TestMalformedJSONIsInvalidProfile(t *testing.T) {
	loaded, errs := Load([]byte("{"))
	if loaded != nil {
		t.Fatalf("malformed profile produced %+v", loaded)
	}
	assertErrorKind(t, errs, contract.ErrorKindInvalidProfile)
}

func TestParseRejectsTrailingJSON(t *testing.T) {
	if _, err := Parse([]byte(`{"schema_version":"a"} {"schema_version":"b"}`)); err == nil {
		t.Fatal("Parse accepted multiple top-level JSON values")
	}
}

func TestDetectionOnlyFamilyWithoutResolverIsValid(t *testing.T) {
	doc := approvedProfileDocument()
	family := familyByID(t, doc, "custom-beta")
	family["mode"] = "detection_only"

	approval := asObject(t, doc["approval"])
	bindings := asArray(t, approval["family_binding"])
	betaBinding := asObject(t, bindings[1])
	betaBinding["mode"] = "detection_only"

	_, errs := Load(mustJSON(t, doc))
	assertNoErrors(t, errs)
}

func TestInvalidSelectorIsInvalidConfiguration(t *testing.T) {
	doc := approvedProfileDocument()
	scope := asObject(t, doc["source_scope"])
	scope["include_selectors"] = []any{"/absolute.md"}

	_, errs := Load(mustJSON(t, doc))
	item := assertErrorKind(t, errs, contract.ErrorKindInvalidConfiguration)
	if item.Selector == nil || *item.Selector != "/absolute.md" {
		t.Fatalf("selector=%v, want %q", item.Selector, "/absolute.md")
	}
}

func TestPreflightRequiresEnabledFamily(t *testing.T) {
	doc := approvedProfileDocument()
	doc["status"] = "draft"
	doc["approval"] = nil
	for _, item := range asArray(t, doc["families"]) {
		family := asObject(t, item)
		family["mode"] = "disabled"
	}

	_, errs := Preflight(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindNoFamilyEnabled)
	assertErrorKind(t, errs, contract.ErrorKindProfileNotApproved)
}

func TestPreflightAcceptsEnabledFamily(t *testing.T) {
	_, errs := Preflight(mustJSON(t, approvedProfileDocument()))
	assertNoErrors(t, errs)
}
