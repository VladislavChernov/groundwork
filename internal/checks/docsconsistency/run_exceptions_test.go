package docsconsistency

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestRunUsedExceptionSuppressesAndCounts(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "legacy-name\nlegacy-name\n")
	writeRunFile(t, base, "docs/b.md", "legacy-name\n")
	config := defaultRunConfig()
	config["exceptions"] = []any{runException("legacy-name", "docs/a.md")}

	result := runDefaultProject(t, base, config)
	if result.Status != StatusFindings || ExitCode(result) != 1 {
		t.Fatalf("status=%q exit=%d errors=%+v, want findings/1", result.Status, ExitCode(result), result.Errors)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings=%+v, want only the unexcepted file match", result.Findings)
	}
	assertFinding(t, result.Findings[0], FindingRetiredTermFound, "legacy-name", "docs/b.md", intPtr(1), intPtr(1))
	want := Summary{
		ScanComplete:        true,
		SourceFilesScanned:  2,
		RetiredTermsChecked: 1,
		ProbesChecked:       1,
		MatchesDetected:     3,
		MatchesExcepted:     2,
		ExceptionsTotal:     1,
		ExceptionsUsed:      1,
		FindingCount:        1,
	}
	if result.Summary != want {
		t.Errorf("summary=%+v, want %+v", result.Summary, want)
	}
}

func TestRunUsedExceptionCanMakeResultClean(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "legacy-name\nlegacy-name\n")
	config := defaultRunConfig()
	config["exceptions"] = []any{runException("legacy-name", "docs/a.md")}

	result := runDefaultProject(t, base, config)
	if result.Status != StatusClean || ExitCode(result) != 0 {
		t.Fatalf("status=%q exit=%d errors=%+v, want clean/0", result.Status, ExitCode(result), result.Errors)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings=%+v, want none", result.Findings)
	}
	want := Summary{
		ScanComplete:        true,
		SourceFilesScanned:  1,
		RetiredTermsChecked: 1,
		ProbesChecked:       1,
		MatchesDetected:     2,
		MatchesExcepted:     2,
		ExceptionsTotal:     1,
		ExceptionsUsed:      1,
	}
	if result.Summary != want {
		t.Errorf("summary=%+v, want %+v", result.Summary, want)
	}
}

func TestRunUnusedExceptionsAreFindingsAndScanContinues(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "legacy-name\n")
	writeRunFile(t, base, "docs/b.md", "nothing\n")
	writeRunFile(t, base, "docs/c.md", "x old-term\n")
	config := defaultRunConfig()
	config["retired"] = []any{
		runTerm("legacy-name", "legacy-name", "word", true, "legacy-name"),
		runTerm("old-term", "old-term", "word", true, "old-term"),
	}
	config["exceptions"] = []any{
		runException("legacy-name", "docs/a.md"),
		runException("old-term", "docs/a.md"),
		runException("legacy-name", "docs/b.md"),
		runException("legacy-name", "docs/missing.md"),
	}

	result := runDefaultProject(t, base, config)
	if result.Status != StatusFindings || ExitCode(result) != 1 {
		t.Fatalf("status=%q exit=%d errors=%+v, want findings/1", result.Status, ExitCode(result), result.Errors)
	}
	if len(result.Findings) != 4 {
		t.Fatalf("findings=%+v, want one retired finding and three unused exceptions", result.Findings)
	}
	assertFinding(t, result.Findings[0], FindingUnusedException, "old-term", "docs/a.md", nil, nil)
	assertFinding(t, result.Findings[1], FindingUnusedException, "legacy-name", "docs/b.md", nil, nil)
	assertFinding(t, result.Findings[2], FindingRetiredTermFound, "old-term", "docs/c.md", intPtr(1), intPtr(3))
	assertFinding(t, result.Findings[3], FindingUnusedException, "legacy-name", "docs/missing.md", nil, nil)
	want := Summary{
		ScanComplete:        true,
		SourceFilesScanned:  3,
		RetiredTermsChecked: 2,
		ProbesChecked:       2,
		MatchesDetected:     2,
		MatchesExcepted:     1,
		ExceptionsTotal:     4,
		ExceptionsUsed:      1,
		FindingCount:        4,
	}
	if result.Summary != want {
		t.Errorf("summary=%+v, want %+v", result.Summary, want)
	}
	if got := (result.Summary.MatchesDetected - result.Summary.MatchesExcepted) +
		(result.Summary.ExceptionsTotal - result.Summary.ExceptionsUsed); got != result.Summary.FindingCount {
		t.Errorf("finding_count invariant = %d, got %d", result.Summary.FindingCount, got)
	}
}

func TestRunExceptionScopeIsExactTermAndPath(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "legacy-name old-term\n")
	writeRunFile(t, base, "docs/b.md", "legacy-name\n")
	config := defaultRunConfig()
	config["retired"] = []any{
		runTerm("legacy-name", "legacy-name", "word", true, "legacy-name"),
		runTerm("old-term", "old-term", "word", true, "old-term"),
	}
	config["exceptions"] = []any{runException("legacy-name", "docs/a.md")}

	result := runDefaultProject(t, base, config)
	if result.Status != StatusFindings || ExitCode(result) != 1 {
		t.Fatalf("status=%q exit=%d errors=%+v, want findings/1", result.Status, ExitCode(result), result.Errors)
	}
	if len(result.Findings) != 2 {
		t.Fatalf("findings=%+v, want two findings", result.Findings)
	}
	assertFinding(t, result.Findings[0], FindingRetiredTermFound, "old-term", "docs/a.md", intPtr(1), intPtr(13))
	assertFinding(t, result.Findings[1], FindingRetiredTermFound, "legacy-name", "docs/b.md", intPtr(1), intPtr(1))
	want := Summary{
		ScanComplete:        true,
		SourceFilesScanned:  2,
		RetiredTermsChecked: 2,
		ProbesChecked:       2,
		MatchesDetected:     3,
		MatchesExcepted:     1,
		ExceptionsTotal:     1,
		ExceptionsUsed:      1,
		FindingCount:        2,
	}
	if result.Summary != want {
		t.Errorf("summary=%+v, want %+v", result.Summary, want)
	}
}

func TestRunExceptionOnExcludedFileIsUnused(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/a.md", "clean\n")
	writeRunFile(t, base, "docs/archive/old.md", "legacy-name\n")
	config := defaultRunConfig()
	setScope(config,
		[]string{"docs/**"},
		excludeRule("docs/archive/**", "Archived snapshots are outside the live scope."),
	)
	config["exceptions"] = []any{runException("legacy-name", "docs/archive/old.md")}

	result := runDefaultProject(t, base, config)
	if result.Status != StatusFindings || ExitCode(result) != 1 {
		t.Fatalf("status=%q exit=%d errors=%+v, want findings/1", result.Status, ExitCode(result), result.Errors)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings=%+v, want one unused_exception", result.Findings)
	}
	assertFinding(t, result.Findings[0], FindingUnusedException, "legacy-name", "docs/archive/old.md", nil, nil)
	want := Summary{
		ScanComplete:        true,
		SourceFilesScanned:  1,
		SourceFilesExcluded: 1,
		RetiredTermsChecked: 1,
		ProbesChecked:       1,
		ExceptionsTotal:     1,
		FindingCount:        1,
	}
	if result.Summary != want {
		t.Errorf("summary=%+v, want %+v", result.Summary, want)
	}
	if len(result.ExcludedSources) != 1 || result.ExcludedSources[0].Path != "docs/archive/old.md" {
		t.Errorf("excluded_sources=%+v, want archive file listed", result.ExcludedSources)
	}
}

func TestRunDeterministicOutput(t *testing.T) {
	base := t.TempDir()
	writeRunFile(t, base, "docs/b.md", "legacy-name old-term legacy-name\n")
	writeRunFile(t, base, "docs/a.md", "old-term\n")
	writeRunFile(t, base, "docs/c.md", "clean\n")
	writeRunFile(t, base, "docs/archive/old.md", "legacy-name\n")
	config := defaultRunConfig()
	setScope(config,
		[]string{"docs/**"},
		excludeRule("docs/archive/**", "Archived snapshots are outside the live scope."),
	)
	config["retired"] = []any{
		runTerm("legacy-name", "legacy-name", "word", false, "legacy-name"),
		runTerm("old-term", "old-term", "substring", true, "old-term"),
	}
	config["exceptions"] = []any{
		runException("old-term", "docs/a.md"),
		runException("legacy-name", "docs/c.md"),
	}
	writeRunJSON(t, filepath.Join(base, ".groundwork", "docs-consistency.json"), config)

	first, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("first Run error: %v", err)
	}
	second, err := Run(Options{ConfigPath: ".groundwork/docs-consistency.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("second Run error: %v", err)
	}
	if first.Status != StatusFindings || len(first.Findings) != 4 {
		t.Fatalf("first result=%+v, want findings with four findings", first)
	}
	compactFirst, err := EncodeJSON(first, false)
	if err != nil {
		t.Fatalf("EncodeJSON(first) error: %v", err)
	}
	compactSecond, err := EncodeJSON(second, false)
	if err != nil {
		t.Fatalf("EncodeJSON(second) error: %v", err)
	}
	if !bytes.Equal(compactFirst, compactSecond) {
		t.Errorf("compact JSON differs between identical runs:\n%s\n%s", compactFirst, compactSecond)
	}
	prettyFirst, err := EncodeJSON(first, true)
	if err != nil {
		t.Fatalf("EncodeJSON(pretty) error: %v", err)
	}
	prettySecond, err := EncodeJSON(second, true)
	if err != nil {
		t.Fatalf("EncodeJSON(pretty second) error: %v", err)
	}
	if !bytes.Equal(prettyFirst, prettySecond) {
		t.Errorf("pretty JSON differs between identical runs")
	}
	assertNoMachinePath(t, string(compactFirst), base)
	assertNoMachinePath(t, string(prettyFirst), base)

	assertFinding(t, first.Findings[0], FindingRetiredTermFound, "legacy-name", "docs/b.md", intPtr(1), intPtr(1))
	assertFinding(t, first.Findings[1], FindingRetiredTermFound, "old-term", "docs/b.md", intPtr(1), intPtr(13))
	assertFinding(t, first.Findings[2], FindingRetiredTermFound, "legacy-name", "docs/b.md", intPtr(1), intPtr(22))
	assertFinding(t, first.Findings[3], FindingUnusedException, "legacy-name", "docs/c.md", nil, nil)
	wantSummary := Summary{
		ScanComplete:        true,
		SourceFilesScanned:  3,
		SourceFilesExcluded: 1,
		RetiredTermsChecked: 2,
		ProbesChecked:       2,
		MatchesDetected:     4,
		MatchesExcepted:     1,
		ExceptionsTotal:     2,
		ExceptionsUsed:      1,
		FindingCount:        4,
	}
	if first.Summary != wantSummary {
		t.Errorf("summary=%+v, want %+v", first.Summary, wantSummary)
	}
}
