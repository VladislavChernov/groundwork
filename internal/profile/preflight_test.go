package profile

import (
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestPreflightResult(t *testing.T) {
	result := PreflightResult([]contract.Error{
		contract.NewError(contract.ErrorKindProfileNotApproved, "profile is draft"),
		contract.NewError(contract.ErrorKindRootMissing, "no root"),
	})

	if result.SchemaVersion != contract.ResultSchemaVersion {
		t.Fatalf("schema version=%q", result.SchemaVersion)
	}
	if result.Status != contract.StatusError {
		t.Fatalf("status=%q, want error", result.Status)
	}
	if result.ExitCode() != contract.ExitError {
		t.Fatalf("exit code=%d, want %d", result.ExitCode(), contract.ExitError)
	}
	if result.Summary.ScanComplete {
		t.Fatal("preflight result must not claim a complete scan")
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings=%+v, want none", result.Findings)
	}
	if len(result.Errors) != 2 {
		t.Fatalf("errors=%d, want 2", len(result.Errors))
	}
	if err := result.Validate(); err != nil {
		t.Fatalf("result does not satisfy the contract: %v", err)
	}
}

func TestLoadPreflightErrorsFeedPreflightResult(t *testing.T) {
	doc := approvedProfileDocument()
	doc["status"] = "draft"
	doc["approval"] = nil

	_, errs := Load(mustJSON(t, doc))
	result := PreflightResult(errs)

	if result.Status != contract.StatusError {
		t.Fatalf("status=%q, want error", result.Status)
	}
	if result.Summary.ScanComplete {
		t.Fatal("draft profile result must not claim a complete scan")
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings=%+v, want none", result.Findings)
	}
	assertErrorKind(t, result.Errors, contract.ErrorKindProfileNotApproved)
}
