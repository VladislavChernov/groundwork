package profile

import (
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestApprovalVersionMismatchIsStale(t *testing.T) {
	doc := approvedProfileDocument()
	approval := asObject(t, doc["approval"])
	approval["profile_version"] = "9.9.9"

	_, errs := Load(mustJSON(t, doc))
	stale := assertErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
	if stale.Path != nil {
		t.Fatalf("stale error path=%v, want nil", stale.Path)
	}
	assertNoErrorKind(t, errs, contract.ErrorKindInvalidProfile)
}

func TestApprovalScopeMismatchIsStale(t *testing.T) {
	doc := approvedProfileDocument()
	approval := asObject(t, doc["approval"])
	scope := asObject(t, approval["scope_binding"])
	scope["include_selectors"] = []any{"README.md", "docs/**/*.md", "CHANGELOG.md"}

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
	assertNoErrorKind(t, errs, contract.ErrorKindInvalidProfile)
}

func TestApprovalFamilySyntaxMismatchIsStale(t *testing.T) {
	doc := approvedProfileDocument()
	family := familyByID(t, doc, "custom-alpha")
	family["syntax"] = map[string]any{"pattern": "ALPHA-{digits}"}

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
	assertNoErrorKind(t, errs, contract.ErrorKindInvalidProfile)
}

func TestApprovalFamilyCatalogMismatchIsStale(t *testing.T) {
	doc := approvedProfileDocument()
	family := familyByID(t, doc, "custom-alpha")
	family["target_catalog"] = map[string]any{"source": "alpha/other-catalog.json"}

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
	assertNoErrorKind(t, errs, contract.ErrorKindInvalidProfile)
}

func TestApprovalRootMismatchIsStale(t *testing.T) {
	doc := approvedProfileDocument()
	doc["root"] = map[string]any{"configured_path": "docs", "discovery": nil}

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
	assertNoErrorKind(t, errs, contract.ErrorKindInvalidProfile)
}

func TestApprovalFamilyModeMismatchIsStale(t *testing.T) {
	doc := approvedProfileDocument()
	family := familyByID(t, doc, "custom-beta")
	family["mode"] = "detection_only"

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
}

func TestApprovalFamilyAdditionIsStale(t *testing.T) {
	doc := approvedProfileDocument()
	families := asArray(t, doc["families"])
	doc["families"] = append(families, map[string]any{
		"id":     "custom-gamma",
		"mode":   "disabled",
		"syntax": map[string]any{"pattern": "GAMMA-{n}"},
	})

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
}

func TestApprovalFamilyBindingOrderIsNormalized(t *testing.T) {
	doc := approvedProfileDocument()
	approval := asObject(t, doc["approval"])
	bindings := asArray(t, approval["family_binding"])
	bindings[0], bindings[1] = bindings[1], bindings[0]

	_, errs := Load(mustJSON(t, doc))
	assertNoErrors(t, errs)
}

func TestApprovalScopeBindingIsNormalized(t *testing.T) {
	doc := approvedProfileDocument()
	scope := asObject(t, asObject(t, doc["approval"])["scope_binding"])
	scope["root"] = map[string]any{"configured_path": "./.", "discovery": nil}
	scope["include_selectors"] = []any{"docs//**/*.md", "README.md", "README.md"}
	scope["exclude_selectors"] = []any{"docs/archive/**", "./docs//archive/**"}

	_, errs := Load(mustJSON(t, doc))
	assertNoErrors(t, errs)
}

func TestApprovalProfileIDMismatchIsInvalidProfile(t *testing.T) {
	doc := approvedProfileDocument()
	approval := asObject(t, doc["approval"])
	approval["profile_id"] = "other-profile"

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindInvalidProfile)
	assertNoErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
}

func TestApprovalDuplicateFamilyBindingIsInvalidProfile(t *testing.T) {
	doc := approvedProfileDocument()
	approval := asObject(t, doc["approval"])
	bindings := asArray(t, approval["family_binding"])
	approval["family_binding"] = append(bindings, bindings[0])

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindInvalidProfile)
	assertNoErrorKind(t, errs, contract.ErrorKindProfileApprovalStale)
}

func TestApprovalInvalidScopeSelectorIsInvalidProfile(t *testing.T) {
	doc := approvedProfileDocument()
	scope := asObject(t, asObject(t, doc["approval"])["scope_binding"])
	scope["include_selectors"] = []any{"/absolute.md"}

	_, errs := Load(mustJSON(t, doc))
	assertErrorKind(t, errs, contract.ErrorKindInvalidProfile)
}
