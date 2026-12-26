package adrstatus

import (
	"testing"
)

func TestSupersessionRules(t *testing.T) {
	t.Run("continuous chain is clean", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "принято"},
			{ID: "ADR-0002", Status: "заменено", Successors: "ADR-0001"},
			{ID: "ADR-0003", Status: "заменено", Successors: "ADR-0004"},
			{ID: "ADR-0004", Status: "заменено", Successors: "ADR-0001"},
		})
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("findings=%+v errors=%+v, want clean", result.Findings, result.Errors)
		}
		if result.Summary.SupersededADRsChecked != 3 || result.Summary.SupersessionLinksChecked != 3 {
			t.Errorf("summary=%+v, want superseded=3 links=3", result.Summary)
		}
	})

	t.Run("multi-successor superseded ADR is clean", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "принято"},
			{ID: "ADR-0002", Status: "принято"},
			{ID: "ADR-0003", Status: "заменено", Successors: "ADR-0001, ADR-0002"},
		})
		if result.Status != StatusClean || len(result.Findings) != 0 || len(result.Errors) != 0 {
			t.Fatalf("result=%+v, want clean", result)
		}
		if result.Summary.SupersessionLinksChecked != 2 || result.Summary.SupersededADRsChecked != 1 {
			t.Errorf("summary=%+v, want links=2 superseded=1", result.Summary)
		}
	})

	t.Run("superseded without successor line", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "принято"},
			{ID: "ADR-0002", Status: "заменено"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("result=%+v, want one finding", result)
		}
		assertADRFromFinding(t, result.Findings[0], FindingSupersededADRMissingSuccessor, adrPathFor("ADR-0002"), nil, stringPtr("ADR-0002"), nil, nil)
		if result.Summary.SupersededADRsChecked != 1 || result.Summary.SupersessionLinksChecked != 0 {
			t.Errorf("summary=%+v, want superseded=1 links=0", result.Summary)
		}
	})

	t.Run("self successor is reported once and is not a cycle", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "заменено", Successors: "ADR-0001"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("result=%+v, want one finding", result)
		}
		assertADRFromFinding(t, result.Findings[0], FindingSelfSuccessor, adrPathFor("ADR-0001"), intPtr(4), stringPtr("ADR-0001"), stringPtr("ADR-0001"), nil)
		if result.Summary.SupersededADRsChecked != 1 || result.Summary.SupersessionLinksChecked != 1 {
			t.Errorf("summary=%+v, want superseded=1 links=1", result.Summary)
		}
	})

	t.Run("accepted ADR with mixed successors", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "принято", Successors: "ADR-0001, ADR-9999, ADR-0002"},
			{ID: "ADR-0002", Status: "предложено"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 6 {
			t.Fatalf("findings=%+v errors=%+v, want six findings", result.Findings, result.Errors)
		}
		path := adrPathFor("ADR-0001")
		line := intPtr(4)
		adr := stringPtr("ADR-0001")
		assertADRFromFinding(t, result.Findings[0], FindingDanglingSuccessor, path, line, adr, stringPtr("ADR-9999"), nil)
		assertADRFromFinding(t, result.Findings[1], FindingIncompleteSupersededChain, path, line, adr, stringPtr("ADR-0002"), nil)
		assertADRFromFinding(t, result.Findings[2], FindingSelfSuccessor, path, line, adr, stringPtr("ADR-0001"), nil)
		assertADRFromFinding(t, result.Findings[3], FindingUnexpectedSuccessor, path, line, adr, stringPtr("ADR-0001"), nil)
		assertADRFromFinding(t, result.Findings[4], FindingUnexpectedSuccessor, path, line, adr, stringPtr("ADR-0002"), nil)
		assertADRFromFinding(t, result.Findings[5], FindingUnexpectedSuccessor, path, line, adr, stringPtr("ADR-9999"), nil)
		if result.Summary.SupersededADRsChecked != 0 || result.Summary.SupersessionLinksChecked != 3 {
			t.Errorf("summary=%+v, want superseded=0 links=3", result.Summary)
		}
	})

	t.Run("draft ADR with successor gets unexpected and incomplete", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "предложено", Successors: "ADR-0002"},
			{ID: "ADR-0002", Status: "предложено"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 2 {
			t.Fatalf("findings=%+v errors=%+v, want two findings", result.Findings, result.Errors)
		}
		path := adrPathFor("ADR-0001")
		line := intPtr(4)
		adr := stringPtr("ADR-0001")
		assertADRFromFinding(t, result.Findings[0], FindingIncompleteSupersededChain, path, line, adr, stringPtr("ADR-0002"), nil)
		assertADRFromFinding(t, result.Findings[1], FindingUnexpectedSuccessor, path, line, adr, stringPtr("ADR-0002"), nil)
	})

	t.Run("three-node cycle reports each ADR once", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "заменено", Successors: "ADR-0002"},
			{ID: "ADR-0002", Status: "заменено", Successors: "ADR-0003"},
			{ID: "ADR-0003", Status: "заменено", Successors: "ADR-0001"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 3 {
			t.Fatalf("findings=%+v errors=%+v, want three cycle findings", result.Findings, result.Errors)
		}
		for index, id := range []string{"ADR-0001", "ADR-0002", "ADR-0003"} {
			assertADRFromFinding(t, result.Findings[index], FindingSupersededChainCycle, adrPathFor(id), intPtr(4), stringPtr(id), nil, nil)
		}
		if result.Summary.SupersededADRsChecked != 3 || result.Summary.SupersessionLinksChecked != 3 {
			t.Errorf("summary=%+v, want superseded=3 links=3", result.Summary)
		}
	})

	t.Run("overlapping cycles report each member once", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "заменено", Successors: "ADR-0002, ADR-0003"},
			{ID: "ADR-0002", Status: "заменено", Successors: "ADR-0001"},
			{ID: "ADR-0003", Status: "заменено", Successors: "ADR-0004"},
			{ID: "ADR-0004", Status: "заменено", Successors: "ADR-0003"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 4 {
			t.Fatalf("findings=%+v errors=%+v, want four cycle findings", result.Findings, result.Errors)
		}
		for index, id := range []string{"ADR-0001", "ADR-0002", "ADR-0003", "ADR-0004"} {
			assertADRFromFinding(t, result.Findings[index], FindingSupersededChainCycle, adrPathFor(id), intPtr(4), stringPtr(id), nil, nil)
		}
	})

	t.Run("shared node in two cycles is reported once", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "заменено", Successors: "ADR-0002"},
			{ID: "ADR-0002", Status: "заменено", Successors: "ADR-0001, ADR-0003"},
			{ID: "ADR-0003", Status: "заменено", Successors: "ADR-0002"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 3 {
			t.Fatalf("findings=%+v errors=%+v, want three cycle findings", result.Findings, result.Errors)
		}
		for index, id := range []string{"ADR-0001", "ADR-0002", "ADR-0003"} {
			assertADRFromFinding(t, result.Findings[index], FindingSupersededChainCycle, adrPathFor(id), intPtr(4), stringPtr(id), nil, nil)
		}
	})

	t.Run("tail leading into a cycle is not reported as on the cycle", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "заменено", Successors: "ADR-0002"},
			{ID: "ADR-0002", Status: "заменено", Successors: "ADR-0003"},
			{ID: "ADR-0003", Status: "заменено", Successors: "ADR-0002"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 2 {
			t.Fatalf("findings=%+v errors=%+v, want two cycle findings", result.Findings, result.Errors)
		}
		assertADRFromFinding(t, result.Findings[0], FindingSupersededChainCycle, adrPathFor("ADR-0002"), intPtr(4), stringPtr("ADR-0002"), nil, nil)
		assertADRFromFinding(t, result.Findings[1], FindingSupersededChainCycle, adrPathFor("ADR-0003"), intPtr(4), stringPtr("ADR-0003"), nil, nil)
	})

	t.Run("non-superseded edges are not part of the graph", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "принято", Successors: "ADR-0002"},
			{ID: "ADR-0002", Status: "заменено", Successors: "ADR-0001"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 1 {
			t.Fatalf("findings=%+v errors=%+v, want one unexpected_adr_successor", result.Findings, result.Errors)
		}
		assertADRFromFinding(t, result.Findings[0], FindingUnexpectedSuccessor, adrPathFor("ADR-0001"), intPtr(4), stringPtr("ADR-0001"), stringPtr("ADR-0002"), nil)
	})

	t.Run("dangling and draft successors still count as links", func(t *testing.T) {
		result := runSupersessionCase(t, []adrCase{
			{ID: "ADR-0001", Status: "предложено"},
			{ID: "ADR-0002", Status: "заменено", Successors: "ADR-9999, ADR-0001"},
		})
		if result.Status != StatusFindings || len(result.Errors) != 0 || len(result.Findings) != 2 {
			t.Fatalf("findings=%+v errors=%+v, want two findings", result.Findings, result.Errors)
		}
		path := adrPathFor("ADR-0002")
		line := intPtr(4)
		adr := stringPtr("ADR-0002")
		assertADRFromFinding(t, result.Findings[0], FindingDanglingSuccessor, path, line, adr, stringPtr("ADR-9999"), nil)
		assertADRFromFinding(t, result.Findings[1], FindingIncompleteSupersededChain, path, line, adr, stringPtr("ADR-0001"), nil)
		if result.Summary.SupersededADRsChecked != 1 || result.Summary.SupersessionLinksChecked != 2 {
			t.Errorf("summary=%+v, want superseded=1 links=2", result.Summary)
		}
	})
}
