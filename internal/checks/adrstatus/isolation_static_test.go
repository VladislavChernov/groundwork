package adrstatus

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageAvoidsNetworkExternalCommandsTimeAndHarnessReferences(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package directory: %v", err)
	}
	parsed := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		fullPath := filepath.Join(".", name)
		file, err := parser.ParseFile(token.NewFileSet(), fullPath, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse imports of %s: %v", name, err)
		}
		for _, spec := range file.Imports {
			importPath := strings.Trim(spec.Path.Value, `"`)
			if importPath == "os/exec" || importPath == "net" || strings.HasPrefix(importPath, "net/") ||
				importPath == "C" || importPath == "time" {
				t.Errorf("%s imports forbidden package %q", name, importPath)
			}
		}
		source, err := os.ReadFile(fullPath)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		text := string(source)
		for _, forbidden := range []string{
			"harness/", "BOOTSTRAP", "ci-watch", "exec.Command", "net/http", "opencode",
			"os.Getenv", "os.Environ", "LookupEnv", "time.Now", "time.Since",
		} {
			if strings.Contains(text, forbidden) {
				t.Errorf("%s contains forbidden reference %q", name, forbidden)
			}
		}
		parsed++
	}
	if parsed == 0 {
		t.Fatal("no non-test source files were inspected")
	}

	mainFile, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", "..", "..", "cmd", "groundwork", "main.go"), nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse cmd/groundwork/main.go imports: %v", err)
	}
	for _, spec := range mainFile.Imports {
		importPath := strings.Trim(spec.Path.Value, `"`)
		if importPath == "os/exec" || importPath == "net" || strings.HasPrefix(importPath, "net/") ||
			importPath == "C" || importPath == "time" {
			t.Errorf("cmd/groundwork/main.go imports forbidden package %q", importPath)
		}
	}
}

func TestProductionCodeEmbedsNoProjectSpecificValues(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package directory: %v", err)
	}
	forbidden := []string{
		"ADR-0",
		"docs/decisions",
		"Список ADR",
		"принято",
		"предложено",
		"заменено",
		"Статус:",
		"Заменён",
		"PROJECT.md",
		"CHANGELOG.md",
		"VERSION",
		"README.md",
	}
	inspected := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		source, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		text := string(source)
		for _, token := range forbidden {
			if strings.Contains(text, token) {
				t.Errorf("%s contains embedded project-specific value %q", name, token)
			}
		}
		inspected++
	}
	if inspected == 0 {
		t.Fatal("no production files were inspected")
	}
}

func TestFixturesUseLFWithoutBOM(t *testing.T) {
	files := 0
	err := filepath.WalkDir("testdata", func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.ContainsRune(data, '\r') {
			t.Errorf("fixture %s contains CR bytes; fixtures must use LF", path)
		}
		if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
			t.Errorf("fixture %s starts with a UTF-8 BOM", path)
		}
		files++
		return nil
	})
	if err != nil {
		t.Fatalf("walk fixtures: %v", err)
	}
	if files == 0 {
		t.Fatal("no fixture files were inspected")
	}
}
