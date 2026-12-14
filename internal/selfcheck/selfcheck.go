package selfcheck

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/checks/docslinks"
	"github.com/VladislavChernov/groundwork/internal/contract"
)

const ManifestSchemaVersion = "groundwork-self-check-manifest-v1"

type Manifest struct {
	SchemaVersion string          `json:"schema_version"`
	Cases         map[string]Case `json:"cases"`
}

type Case struct {
	Profile       string `json:"profile"`
	Result        string `json:"result"`
	References    string `json:"references,omitempty"`
	ExpectedExit  int    `json:"expected_exit"`
	ExpectedError string `json:"expected_error,omitempty"`
	Description   string `json:"description"`
}

type Report struct {
	SchemaVersion string       `json:"schema_version"`
	Status        string       `json:"status"`
	Cases         []CaseReport `json:"cases"`
	FailingCases  []string     `json:"failing_cases"`
	Diagnostics   []string     `json:"diagnostics"`
}

type CaseReport struct {
	ID             string   `json:"id"`
	Status         string   `json:"status"`
	ExpectedExit   int      `json:"expected_exit"`
	ActualExit     int      `json:"actual_exit"`
	ExpectedStatus string   `json:"expected_status"`
	ActualStatus   string   `json:"actual_status"`
	Diagnostics    []string `json:"diagnostics"`
}

func Run(manifestPath string) Report {
	report := Report{SchemaVersion: "1", Status: "failed", Cases: []CaseReport{}, FailingCases: []string{}, Diagnostics: []string{}}
	if strings.TrimSpace(manifestPath) == "" {
		report.Diagnostics = append(report.Diagnostics, "manifest path is required")
		return report
	}
	absolute, err := filepath.Abs(manifestPath)
	if err != nil {
		report.Diagnostics = append(report.Diagnostics, fmt.Sprintf("resolve manifest: %v", err))
		return report
	}
	data, err := os.ReadFile(absolute)
	if err != nil {
		report.Diagnostics = append(report.Diagnostics, fmt.Sprintf("read manifest %q: %v", manifestPath, err))
		return report
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		report.Diagnostics = append(report.Diagnostics, fmt.Sprintf("decode manifest: %v", err))
		return report
	}
	if manifest.SchemaVersion != ManifestSchemaVersion {
		report.Diagnostics = append(report.Diagnostics, fmt.Sprintf("schema_version %q is not %q", manifest.SchemaVersion, ManifestSchemaVersion))
		return report
	}
	ids := make([]string, 0, len(manifest.Cases))
	for id := range manifest.Cases {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		report.Diagnostics = append(report.Diagnostics, "manifest cases must not be empty")
		return report
	}
	base := filepath.Dir(absolute)
	repositoryRoot := findRepositoryRoot(base)
	for _, id := range ids {
		item := manifest.Cases[id]
		caseReport := CaseReport{ID: id, Status: "failed", ExpectedExit: item.ExpectedExit, Diagnostics: []string{}}
		profilePath, pathErr := resolveInput(base, repositoryRoot, item.Profile)
		resultPath, resultErr := resolveInput(base, repositoryRoot, item.Result)
		if pathErr != nil {
			caseReport.Diagnostics = append(caseReport.Diagnostics, "profile: "+pathErr.Error())
		}
		if resultErr != nil {
			caseReport.Diagnostics = append(caseReport.Diagnostics, "result: "+resultErr.Error())
		}
		if len(caseReport.Diagnostics) == 0 {
			var expected contract.Result
			if err := decodeResult(resultPath, &expected); err != nil {
				caseReport.Diagnostics = append(caseReport.Diagnostics, err.Error())
			} else {
				profileRel, _ := filepath.Rel(base, profilePath)
				actual, runErr := docslinks.Run(docslinks.Options{ProfilePath: filepath.ToSlash(profileRel), WorkingDir: base})
				if runErr != nil {
					caseReport.Diagnostics = append(caseReport.Diagnostics, "run: "+runErr.Error())
				} else {
					caseReport.ActualExit = int(actual.ExitCode())
					caseReport.ExpectedStatus = string(expected.Status)
					caseReport.ActualStatus = string(actual.Status)
					if caseReport.ActualExit != item.ExpectedExit {
						caseReport.Diagnostics = append(caseReport.Diagnostics, fmt.Sprintf("exit code=%d, want %d", caseReport.ActualExit, item.ExpectedExit))
					}
					if caseReport.ActualStatus != caseReport.ExpectedStatus {
						caseReport.Diagnostics = append(caseReport.Diagnostics, fmt.Sprintf("status=%q, want %q", caseReport.ActualStatus, caseReport.ExpectedStatus))
					}
					if !sameResult(actual, expected) {
						caseReport.Diagnostics = append(caseReport.Diagnostics, "result JSON differs from expected")
					}
					if item.ExpectedError != "" && !hasError(actual, item.ExpectedError) {
						caseReport.Diagnostics = append(caseReport.Diagnostics, "expected error "+item.ExpectedError+" not found")
					}
					if item.References != "" {
						if err := checkReferenceCounts(base, repositoryRoot, item.References, actual); err != nil {
							caseReport.Diagnostics = append(caseReport.Diagnostics, err.Error())
						}
					}
				}
			}
		}
		if len(caseReport.Diagnostics) == 0 {
			caseReport.Status = "passed"
		} else {
			report.FailingCases = append(report.FailingCases, id)
		}
		report.Cases = append(report.Cases, caseReport)
	}
	if len(report.FailingCases) == 0 {
		report.Status = "passed"
	}
	return report
}

func resolveInput(base, repositoryRoot, value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("path is required")
	}
	if filepath.IsAbs(value) || isDriveAbsolute(value) || strings.Contains(value, "\\") {
		return "", fmt.Errorf("path must be portable and relative: %q", value)
	}
	joined := filepath.Clean(filepath.Join(base, filepath.FromSlash(value)))
	rel, err := filepath.Rel(repositoryRoot, joined)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes repository root: %q", value)
	}
	if _, err := os.Stat(joined); err != nil {
		return "", fmt.Errorf("path %q: %v", value, err)
	}
	return joined, nil
}

func findRepositoryRoot(start string) string {
	current := filepath.Clean(start)
	for {
		if _, err := os.Stat(filepath.Join(current, ".git")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return start
		}
		current = parent
	}
}

func isDriveAbsolute(value string) bool {
	if len(value) < 2 || value[1] != ':' {
		return false
	}
	return (value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z')
}

func decodeResult(path string, result *contract.Result) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read expected result: %v", err)
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("decode expected result: %v", err)
	}
	return nil
}

func hasError(result contract.Result, kind string) bool {
	for _, item := range result.Errors {
		if string(item.Kind) == kind {
			return true
		}
	}
	return false
}

type referenceFile struct {
	References []referenceExpectation `json:"references"`
}

type referenceExpectation struct {
	Status string `json:"status"`
}

func checkReferenceCounts(base, repositoryRoot, value string, actual contract.Result) error {
	path, err := resolveInput(base, repositoryRoot, value)
	if err != nil {
		return fmt.Errorf("references: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("references: %v", err)
	}
	var refs referenceFile
	if err := json.Unmarshal(data, &refs); err != nil {
		return fmt.Errorf("decode references: %v", err)
	}
	counts := map[string]int{}
	for _, ref := range refs.References {
		counts[ref.Status]++
	}
	if actual.Summary.ReferencesResolved != counts["resolved"] || actual.Summary.ReferencesUnresolved != counts["unresolved"] || actual.Summary.ReferencesAmbiguous != counts["ambiguous"] || actual.Summary.ReferencesUnscanned != counts["unscanned"] {
		return fmt.Errorf("reference status counts differ from expected")
	}
	return nil
}

func blankMessages(result contract.Result) contract.Result {
	result.Findings = append([]contract.Finding(nil), result.Findings...)
	for i := range result.Findings {
		result.Findings[i].Message = ""
	}
	result.Errors = append([]contract.Error(nil), result.Errors...)
	for i := range result.Errors {
		result.Errors[i].Message = ""
	}
	return result
}

func sameResult(actual, expected contract.Result) bool {
	actual = normalizeResult(blankMessages(actual).Canonical())
	expected = normalizeResult(blankMessages(expected).Canonical())
	return reflect.DeepEqual(actual, expected)
}

func normalizeResult(result contract.Result) contract.Result {
	if result.Families == nil {
		result.Families = []string{}
	}
	if result.Findings == nil {
		result.Findings = []contract.Finding{}
	}
	if result.Errors == nil {
		result.Errors = []contract.Error{}
	}
	for i := range result.Errors {
		if result.Errors[i].Candidates == nil {
			result.Errors[i].Candidates = []string{}
		}
	}
	if result.ExcludedSources == nil {
		result.ExcludedSources = []contract.ExcludedSource{}
	}
	for i := range result.ExcludedSources {
		if result.ExcludedSources[i].Selectors == nil {
			result.ExcludedSources[i].Selectors = []string{}
		}
	}
	return result
}
