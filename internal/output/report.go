package output

import "github.com/VladislavChernov/groundwork/internal/contract"

// PreflightResult builds the machine-readable result for errors found before
// source scanning.
//
// A preflight failure must not start a scan: findings stay empty, scan_complete
// is false, status is error and the exit code is 2. families are the enabled
// profile families already known at that point; nil is allowed when validation
// failed before they could be determined.
func PreflightResult(families []string, errs []contract.Error) *contract.Result {
	result := contract.NewResult()
	if families != nil {
		result.Families = append([]string(nil), families...)
	}
	if errs != nil {
		result.Errors = cloneErrors(errs)
	}
	result.Summary.ScanComplete = false
	result.Finalize()
	return result
}

// PartialInput is the data available when a scan stopped on an input error.
//
// Summary may contain counters from completely processed source files; Finalize
// recalculates derived counts, forces scan_complete to false and derives the
// error status. Findings and excluded sources from fully processed files are
// retained.
type PartialInput struct {
	Families        []string
	Summary         contract.Summary
	Findings        []contract.Finding
	Errors          []contract.Error
	ExcludedSources []contract.ExcludedSource
}

// PartialResult builds the result for a scan that retained findings from fully
// processed files but could not complete.
//
// The result is always an error result: scan_complete is false and the exit code
// is 2 even when partial findings are present.
func PartialResult(input PartialInput) *contract.Result {
	result := contract.NewResult()
	if input.Families != nil {
		result.Families = append([]string(nil), input.Families...)
	}

	result.Summary = input.Summary
	result.Summary.ScanComplete = false

	if input.Findings != nil {
		result.Findings = append([]contract.Finding(nil), input.Findings...)
	}
	if input.Errors != nil {
		result.Errors = cloneErrors(input.Errors)
	}
	if input.ExcludedSources != nil {
		result.ExcludedSources = cloneExcludedSources(input.ExcludedSources)
	}

	result.Finalize()
	return result
}

func cloneErrors(values []contract.Error) []contract.Error {
	out := make([]contract.Error, len(values))
	for i, value := range values {
		out[i] = value
		if value.Candidates != nil {
			out[i].Candidates = append([]string(nil), value.Candidates...)
		}
	}
	return out
}

func cloneExcludedSources(values []contract.ExcludedSource) []contract.ExcludedSource {
	out := make([]contract.ExcludedSource, len(values))
	for i, value := range values {
		out[i] = value
		if value.Selectors != nil {
			out[i].Selectors = append([]string(nil), value.Selectors...)
		}
	}
	return out
}
