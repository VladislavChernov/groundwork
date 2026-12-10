package docslinks

import "testing"

// The tests in this file are intentionally pending. They describe the
// integration points that a future profile loader/validator plus scope and
// links packages must expose before scan-level assertions are meaningful.
//
// They deliberately do not invent those APIs. Each test skips with the contract
// surface it needs; once that surface is frozen, replace the skip with a call
// into the real packages and keep using the fixture paths below.

func TestPendingDraftProfileStopsBeforeScan(t *testing.T) {
	t.Skip("pending contract: needs a finalized profile validator that reports profile_not_approved, plus a scan entry point to prove scanning never begins")
}

func TestPendingInvalidProfilesStopBeforeScan(t *testing.T) {
	t.Skip("pending contract: needs deterministic profile validation for invalid_profile, duplicate family IDs and enabled families without catalog/resolution")
}

func TestPendingApprovalStaleVersionsAndBindings(t *testing.T) {
	t.Skip("pending contract: needs approval comparison for profile_version, normalized scope_binding and canonical family_binding; canonical syntax/catalog/resolution serialization is not frozen")
}

func TestPendingFullScanProducesExpectedFindings(t *testing.T) {
	t.Skip("pending contract: needs profile loading of fixture-local syntax/catalog/resolution fields plus a scanner that can consume findings/expected.json")
}

func TestPendingCleanControlIsClean(t *testing.T) {
	t.Skip("pending contract: needs a scanner entry point and scope selection to prove clean/expected.json without findings or errors")
}

func TestPendingReapprovedProfileScansAgain(t *testing.T) {
	t.Skip("pending contract: needs the approval refresh path for cases/reapproved-after-edit after a scan-affecting edit")
}

func TestPendingResultDeterminism(t *testing.T) {
	t.Skip("pending contract: needs the production result builder to compare repeated runs against the same fixture inputs")
}

func TestPendingPartialFindingsWithInputError(t *testing.T) {
	t.Skip("pending contract: needs scanner error handling for an unreadable source; this fixture does not yet contain a permission/lock case and must not fake one")
}
