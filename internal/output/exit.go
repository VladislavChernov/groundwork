package output

import "github.com/VladislavChernov/groundwork/internal/contract"

// ExitCodeForStatus maps a contract result status to its process exit code.
// Unknown statuses map to the error code so a malformed result is never
// presented as success.
func ExitCodeForStatus(status contract.Status) contract.ExitCode {
	return contract.ExitCodeForStatus(status)
}

// StatusForResult returns the effective status of a result.
//
// Any input/configuration error or incomplete scan maps to StatusError, so an
// incomplete run can never be reported as clean or as an ordinary findings run.
// An unknown status also maps to StatusError. A result with findings is never
// reported as clean even when its stored status is stale. A stale stored
// StatusFindings with zero findings and a complete scan yields StatusClean.
func StatusForResult(result contract.Result) contract.Status {
	if !result.Status.Valid() || result.Status == contract.StatusError {
		return contract.StatusError
	}
	if len(result.Errors) > 0 || !result.Summary.ScanComplete {
		return contract.StatusError
	}
	if len(result.Findings) > 0 {
		return contract.StatusFindings
	}
	return contract.StatusClean
}

// ExitCodeForResult returns the process exit code for result.
//
// Errors and an incomplete scan take precedence over findings: when both are
// present the error exit code wins. Unknown statuses map to the error code.
func ExitCodeForResult(result contract.Result) contract.ExitCode {
	return contract.ExitCodeForStatus(StatusForResult(result))
}
