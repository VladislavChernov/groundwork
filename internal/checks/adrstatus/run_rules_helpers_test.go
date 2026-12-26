package adrstatus

import (
	"strings"
	"testing"
)

type adrCase struct {
	ID         string
	Status     string
	Successors string
}

type registryADRFix struct {
	ID   string
	Path string
}

func adrPathFor(id string) string {
	return "docs/decisions/" + adrFileNameFor(id)
}

func adrFileNameFor(id string) string {
	return strings.ToLower(id) + ".md"
}

func adrDocument(id, status, successors string) string {
	content := "# " + id + "\n\n**Статус:** " + status + "\n"
	if successors != "" {
		content += "**Заменён:** " + successors + "\n"
	}
	return content
}

func registryDocument(entries ...string) string {
	return "# Registry\n\n## Список ADR\n\n" + strings.Join(entries, "\n") + "\n"
}

func entryFor(id string) string {
	return "- [" + id + "](" + adrFileNameFor(id) + ")"
}

func runSupersessionCase(t *testing.T, adrs []adrCase) Result {
	t.Helper()
	base := t.TempDir()
	config := baseRunConfig()
	adrDefs := make([]any, 0, len(adrs))
	entries := make([]string, 0, len(adrs))
	files := map[string]string{}
	for _, adr := range adrs {
		path := adrPathFor(adr.ID)
		adrDefs = append(adrDefs, adrDef(adr.ID, path))
		files[path] = adrDocument(adr.ID, adr.Status, adr.Successors)
		entries = append(entries, entryFor(adr.ID))
	}
	config["adrs"] = adrDefs
	files["docs/decisions/README.md"] = registryDocument(entries...)
	writeADRRunProject(t, base, config, files)
	result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	return result
}

func runRegistryCase(t *testing.T, adrs []registryADRFix, registryContent string, configure func(config map[string]any)) Result {
	t.Helper()
	base := t.TempDir()
	config := baseRunConfig()
	defs := make([]any, 0, len(adrs))
	files := map[string]string{"docs/decisions/README.md": registryContent}
	for _, adr := range adrs {
		defs = append(defs, adrDef(adr.ID, adr.Path))
		files[adr.Path] = adrDocument(adr.ID, "принято", "")
	}
	config["adrs"] = defs
	config["registries"] = []any{registryDef("docs/decisions/README.md", "Список ADR", "- [")}
	if configure != nil {
		configure(config)
	}
	writeADRRunProject(t, base, config, files)
	result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	return result
}

func runClaimsCase(t *testing.T, adrs []adrCase, claims []any, extraFiles map[string]string) Result {
	t.Helper()
	base := t.TempDir()
	config := baseRunConfig()
	defs := make([]any, 0, len(adrs))
	entries := make([]string, 0, len(adrs))
	files := map[string]string{}
	for _, adr := range adrs {
		path := adrPathFor(adr.ID)
		defs = append(defs, adrDef(adr.ID, path))
		files[path] = adrDocument(adr.ID, adr.Status, adr.Successors)
		entries = append(entries, entryFor(adr.ID))
	}
	files["docs/decisions/README.md"] = registryDocument(entries...)
	for relativePath, content := range extraFiles {
		files[relativePath] = content
	}
	config["adrs"] = defs
	config["status_claims"] = claims
	writeADRRunProject(t, base, config, files)
	result, err := Run(Options{ConfigPath: ".groundwork/adr-status.json", WorkingDir: base})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	return result
}
