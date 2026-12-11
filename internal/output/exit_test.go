package output

import (
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestExitCodeForStatusMapping(t *testing.T) {
	tests := []struct {
		name   string
		status contract.Status
		want   contract.ExitCode
	}{
		{"clean", contract.StatusClean, contract.ExitClean},
		{"findings", contract.StatusFindings, contract.ExitFindings},
		{"error", contract.StatusError, contract.ExitError},
		{"unknown status", contract.Status("unexpected"), contract.ExitError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ExitCodeForStatus(test.status); got != test.want {
				t.Fatalf("exit=%d, want %d", got, test.want)
			}
		})
	}
}

func TestStatusForResultAppliesErrorPrecedence(t *testing.T) {
	finding := contract.NewUnresolvedFinding(
		contract.SourceLocation{Path: "docs/a.md", Line: 1},
		contract.Reference{Family: "requirement", Raw: "REQ-1"},
		"missing target",
	)
	scanError := contract.Error{
		Kind:       contract.ErrorKindInputUnreadable,
		Path:       contract.StringPtr("docs/broken.md"),
		Candidates: []string{},
		Message:    "Source file could not be read.",
	}

	tests := []struct {
		name   string
		result contract.Result
		want   contract.Status
	}{
		{
			name: "clean",
			result: contract.Result{
				Status:  contract.StatusClean,
				Summary: contract.Summary{ScanComplete: true},
			},
			want: contract.StatusClean,
		},
		{
			name: "findings",
			result: contract.Result{
				Status:   contract.StatusFindings,
				Findings: []contract.Finding{finding},
				Summary:  contract.Summary{ScanComplete: true},
			},
			want: contract.StatusFindings,
		},
		{
			name: "error",
			result: contract.Result{
				Status:  contract.StatusError,
				Errors:  []contract.Error{scanError},
				Summary: contract.Summary{ScanComplete: false},
			},
			want: contract.StatusError,
		},
		{
			name: "stale findings status with error",
			result: contract.Result{
				Status:   contract.StatusFindings,
				Findings: []contract.Finding{finding},
				Errors:   []contract.Error{scanError},
				Summary:  contract.Summary{ScanComplete: true},
			},
			want: contract.StatusError,
		},
		{
			name: "clean status with findings",
			result: contract.Result{
				Status:   contract.StatusClean,
				Findings: []contract.Finding{finding},
				Summary:  contract.Summary{ScanComplete: true},
			},
			want: contract.StatusFindings,
		},
		{
			name: "stale findings status without findings yields clean",
			result: contract.Result{
				Status:  contract.StatusFindings,
				Summary: contract.Summary{ScanComplete: true},
			},
			want: contract.StatusClean,
		},
		{
			name: "complete scan with stored findings status but no findings and no errors yields clean",
			result: contract.Result{
				Status:   contract.StatusFindings,
				Findings: []contract.Finding{},
				Errors:   []contract.Error{},
				Summary:  contract.Summary{ScanComplete: true},
			},
			want: contract.StatusClean,
		},
		{
			name: "findings with incomplete scan",
			result: contract.Result{
				Status:   contract.StatusFindings,
				Findings: []contract.Finding{finding},
				Summary:  contract.Summary{ScanComplete: false},
			},
			want: contract.StatusError,
		},
		{
			name: "unknown status",
			result: contract.Result{
				Status:  contract.Status("unexpected"),
				Summary: contract.Summary{ScanComplete: true},
			},
			want: contract.StatusError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := StatusForResult(test.result); got != test.want {
				t.Fatalf("status=%q, want %q", got, test.want)
			}
		})
	}
}

func TestExitCodeForResultMapping(t *testing.T) {
	finding := contract.NewUnresolvedFinding(
		contract.SourceLocation{Path: "docs/a.md", Line: 1},
		contract.Reference{Family: "requirement", Raw: "REQ-1"},
		"missing target",
	)
	scanError := contract.Error{
		Kind:       contract.ErrorKindInputUnreadable,
		Path:       contract.StringPtr("docs/broken.md"),
		Candidates: []string{},
		Message:    "Source file could not be read.",
	}

	tests := []struct {
		name   string
		result contract.Result
		want   contract.ExitCode
	}{
		{
			name: "clean",
			result: contract.Result{
				Status:  contract.StatusClean,
				Summary: contract.Summary{ScanComplete: true},
			},
			want: contract.ExitClean,
		},
		{
			name: "findings",
			result: contract.Result{
				Status:   contract.StatusFindings,
				Findings: []contract.Finding{finding},
				Summary:  contract.Summary{ScanComplete: true},
			},
			want: contract.ExitFindings,
		},
		{
			name: "error",
			result: contract.Result{
				Status:  contract.StatusError,
				Errors:  []contract.Error{scanError},
				Summary: contract.Summary{ScanComplete: false},
			},
			want: contract.ExitError,
		},
		{
			name: "findings with error",
			result: contract.Result{
				Status:   contract.StatusFindings,
				Findings: []contract.Finding{finding},
				Errors:   []contract.Error{scanError},
				Summary:  contract.Summary{ScanComplete: false},
			},
			want: contract.ExitError,
		},
		{
			name: "clean status with findings",
			result: contract.Result{
				Status:   contract.StatusClean,
				Findings: []contract.Finding{finding},
				Summary:  contract.Summary{ScanComplete: true},
			},
			want: contract.ExitFindings,
		},
		{
			name: "stale findings status without findings yields clean",
			result: contract.Result{
				Status:  contract.StatusFindings,
				Summary: contract.Summary{ScanComplete: true},
			},
			want: contract.ExitClean,
		},
		{
			name: "complete scan with stored findings status but no findings and no errors yields clean",
			result: contract.Result{
				Status:   contract.StatusFindings,
				Findings: []contract.Finding{},
				Errors:   []contract.Error{},
				Summary:  contract.Summary{ScanComplete: true},
			},
			want: contract.ExitClean,
		},
		{
			name: "findings with incomplete scan",
			result: contract.Result{
				Status:   contract.StatusFindings,
				Findings: []contract.Finding{finding},
				Summary:  contract.Summary{ScanComplete: false},
			},
			want: contract.ExitError,
		},
		{
			name: "error status without error details",
			result: contract.Result{
				Status:  contract.StatusError,
				Summary: contract.Summary{ScanComplete: true},
			},
			want: contract.ExitError,
		},
		{
			name: "unknown status",
			result: contract.Result{
				Status:  contract.Status("unexpected"),
				Summary: contract.Summary{ScanComplete: true},
			},
			want: contract.ExitError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ExitCodeForResult(test.result); got != test.want {
				t.Fatalf("exit=%d, want %d", got, test.want)
			}
		})
	}
}
