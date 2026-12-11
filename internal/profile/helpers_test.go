package profile

import (
	"encoding/json"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

const (
	alphaSyntaxBinding        = `{"pattern":"ALPHA-{n}"}`
	alphaTargetCatalogBinding = `{"source":"alpha/catalog.json"}`
	alphaResolutionBinding    = `{"match":"exact"}`
	betaSyntaxBinding         = `{"pattern":"BETA-{n}"}`
)

// approvedProfileDocument returns a self-consistent approved profile using
// neutral, profile-defined family identifiers. The source scope intentionally
// contains unsorted selectors and a duplicate so normalization is exercised.
func approvedProfileDocument() map[string]any {
	return map[string]any{
		"schema_version": "groundwork-profile-logical-v1",
		"metadata": map[string]any{
			"id":              "profile-a",
			"name":            "Profile A",
			"profile_version": "1.2.3",
		},
		"status": "approved",
		"approval": map[string]any{
			"approver":        "Human Reviewer",
			"approved_at":     "2026-12-10",
			"profile_id":      "profile-a",
			"profile_version": "1.2.3",
			"scope_binding": map[string]any{
				"root": map[string]any{
					"configured_path": ".",
					"discovery":       nil,
				},
				"include_selectors": []any{"README.md", "docs/**/*.md"},
				"exclude_selectors": []any{"docs/archive/**"},
			},
			"family_binding": []any{
				map[string]any{
					"id":             "custom-alpha",
					"mode":           "enabled",
					"syntax":         alphaSyntaxBinding,
					"target_catalog": alphaTargetCatalogBinding,
					"resolution":     alphaResolutionBinding,
				},
				map[string]any{
					"id":             "custom-beta",
					"mode":           "disabled",
					"syntax":         betaSyntaxBinding,
					"target_catalog": "",
					"resolution":     "",
				},
			},
		},
		"root": map[string]any{
			"configured_path": ".",
			"discovery":       nil,
		},
		"source_scope": map[string]any{
			"include_selectors": []any{"docs/**/*.md", "README.md", "README.md"},
			"exclude_selectors": []any{
				map[string]any{
					"selector": "docs/archive/**",
					"reason":   "Historical snapshots are outside the live documentation scope.",
				},
			},
		},
		"families": []any{
			map[string]any{
				"id":             "custom-alpha",
				"mode":           "enabled",
				"syntax":         map[string]any{"pattern": "ALPHA-{n}"},
				"target_catalog": map[string]any{"source": "alpha/catalog.json"},
				"resolution":     map[string]any{"match": "exact"},
			},
			map[string]any{
				"id":     "custom-beta",
				"mode":   "disabled",
				"syntax": map[string]any{"pattern": "BETA-{n}"},
			},
		},
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal profile document: %v", err)
	}
	return data
}

func asObject(t *testing.T, value any) map[string]any {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("value %T is not a JSON object", value)
	}
	return object
}

func asArray(t *testing.T, value any) []any {
	t.Helper()
	array, ok := value.([]any)
	if !ok {
		t.Fatalf("value %T is not a JSON array", value)
	}
	return array
}

func familyByID(t *testing.T, doc map[string]any, id string) map[string]any {
	t.Helper()
	for _, item := range asArray(t, doc["families"]) {
		family := asObject(t, item)
		if family["id"] == id {
			return family
		}
	}
	t.Fatalf("family %q not found", id)
	return nil
}

func assertNoErrors(t *testing.T, errs []contract.Error) {
	t.Helper()
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
}

func assertErrorKind(t *testing.T, errs []contract.Error, kind contract.ErrorKind) contract.Error {
	t.Helper()
	for _, item := range errs {
		if item.Kind == kind {
			return item
		}
	}
	t.Fatalf("errors do not contain kind %q: %+v", kind, errs)
	return contract.Error{}
}

func assertNoErrorKind(t *testing.T, errs []contract.Error, kind contract.ErrorKind) {
	t.Helper()
	for _, item := range errs {
		if item.Kind == kind {
			t.Fatalf("errors unexpectedly contain kind %q: %+v", kind, errs)
		}
	}
}
