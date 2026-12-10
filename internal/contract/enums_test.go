package contract

import "testing"

func TestProfileStatusValid(t *testing.T) {
	valid := []ProfileStatus{ProfileStatusDraft, ProfileStatusApproved}
	for _, status := range valid {
		if !status.Valid() {
			t.Errorf("%q should be valid", status)
		}
	}
	for _, status := range []ProfileStatus{"", "reviewed", "APPROVED"} {
		if status.Valid() {
			t.Errorf("%q should be invalid", status)
		}
	}
}

func TestResultStatusValid(t *testing.T) {
	valid := []Status{StatusClean, StatusFindings, StatusError}
	for _, status := range valid {
		if !status.Valid() {
			t.Errorf("%q should be valid", status)
		}
	}
	for _, status := range []Status{"", "ok", "failure"} {
		if status.Valid() {
			t.Errorf("%q should be invalid", status)
		}
	}
}

func TestFindingKindStatusCoupling(t *testing.T) {
	tests := []struct {
		kind   FindingKind
		status FindingStatus
	}{
		{FindingKindUnresolvedReference, FindingStatusUnresolved},
		{FindingKindAmbiguousReference, FindingStatusAmbiguous},
		{FindingKindUnscannedReference, FindingStatusUnscanned},
	}
	for _, test := range tests {
		got, ok := test.kind.ExpectedStatus()
		if !ok {
			t.Fatalf("%q has no expected status", test.kind)
		}
		if got != test.status {
			t.Fatalf("%q status=%q, want %q", test.kind, got, test.status)
		}
	}
	if _, ok := FindingKind("custom").ExpectedStatus(); ok {
		t.Fatal("unknown finding kind should not have an expected status")
	}
}

func TestFamilyModePolicy(t *testing.T) {
	if !FamilyModeEnabled.IsEnabled() {
		t.Fatal("enabled family should request resolution")
	}
	if FamilyModeDisabled.IsEnabled() || FamilyModeDetectionOnly.IsEnabled() {
		t.Fatal("disabled and detection-only families must not request resolution")
	}

	tests := []struct {
		mode       FamilyMode
		wantReason Reason
		wantOK     bool
	}{
		{FamilyModeEnabled, "", false},
		{FamilyModeDisabled, ReasonFamilyDisabled, true},
		{FamilyModeDetectionOnly, ReasonFamilyUnconfigured, true},
		{FamilyMode("unknown"), "", false},
	}
	for _, test := range tests {
		reason, ok := test.mode.UnscannedReason()
		if ok != test.wantOK {
			t.Fatalf("%q unscanned ok=%v, want %v", test.mode, ok, test.wantOK)
		}
		if reason != test.wantReason {
			t.Fatalf("%q reason=%q, want %q", test.mode, reason, test.wantReason)
		}
	}
}

func TestErrorKindValid(t *testing.T) {
	valid := []ErrorKind{
		ErrorKindRootMissing,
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
		ErrorKindInvalidConfiguration,
	}
	for _, kind := range valid {
		if !kind.Valid() {
			t.Errorf("%q should be valid", kind)
		}
	}
	for _, kind := range []ErrorKind{"", "not_found", "profile_stale"} {
		if kind.Valid() {
			t.Errorf("%q should be invalid", kind)
		}
	}
}
