package output

import (
	"encoding/json"
	"slices"
	"sort"
	"testing"
)

func decodeJSONObject(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var object map[string]any
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatalf("unmarshal JSON: %v\n%s", err, data)
	}
	return object
}

func requireObject(t *testing.T, value any, field string) map[string]any {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%s is not an object: %T", field, value)
	}
	return object
}

func requireArray(t *testing.T, value any, field string) []any {
	t.Helper()
	array, ok := value.([]any)
	if !ok {
		t.Fatalf("%s is not an array: %T", field, value)
	}
	return array
}

func requireStringArray(t *testing.T, value any, field string) []string {
	t.Helper()
	array := requireArray(t, value, field)
	out := make([]string, 0, len(array))
	for i, item := range array {
		text, ok := item.(string)
		if !ok {
			t.Fatalf("%s[%d] is not a string: %T", field, i, item)
		}
		out = append(out, text)
	}
	return out
}

func requireKeys(t *testing.T, object map[string]any, want ...string) {
	t.Helper()
	got := make([]string, 0, len(object))
	for key := range object {
		got = append(got, key)
	}
	sort.Strings(got)
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Fatalf("keys=%v, want %v", got, want)
	}
}
