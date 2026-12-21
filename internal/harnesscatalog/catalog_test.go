package harnesscatalog

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validFixtureRoot() string {
	return filepath.Join("testdata", "valid")
}

func loadFixture(t *testing.T, root string) *Manifest {
	t.Helper()
	manifest, err := Load(filepath.Join(root, "harness", "manifest.json"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	return manifest
}

func cloneValidFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	copyTree(t, validFixtureRoot(), root)
	return root
}

func copyTree(t *testing.T, source, target string) {
	t.Helper()
	err := filepath.WalkDir(source, func(fullPath string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, fullPath)
		if err != nil {
			return err
		}
		destination := filepath.Join(target, rel)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o755)
		}
		input, err := os.Open(fullPath)
		if err != nil {
			return err
		}
		defer input.Close()
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			return err
		}
		output, err := os.Create(destination)
		if err != nil {
			return err
		}
		if _, err := io.Copy(output, input); err != nil {
			output.Close()
			return err
		}
		return output.Close()
	})
	if err != nil {
		t.Fatalf("copy fixture: %v", err)
	}
}

func requireErrorContains(t *testing.T, errs []error, wanted string) {
	t.Helper()
	for _, err := range errs {
		if strings.Contains(err.Error(), wanted) {
			return
		}
	}
	t.Fatalf("errors %v do not contain %q", errs, wanted)
}

func TestValidateValidFixture(t *testing.T) {
	root := validFixtureRoot()
	manifest := loadFixture(t, root)
	if errs := Validate(root, manifest); len(errs) > 0 {
		t.Fatalf("Validate() errors = %v, want none", errs)
	}
	if errs := ValidateBootstrap(root, "BOOTSTRAP.md"); len(errs) > 0 {
		t.Fatalf("ValidateBootstrap() errors = %v, want none", errs)
	}
	if errs := ValidateCIWatchConfig(root, ".groundwork/ci-watch.json"); len(errs) > 0 {
		t.Fatalf("ValidateCIWatchConfig() errors = %v, want none", errs)
	}
}

func TestValidateBrokenFixture(t *testing.T) {
	root := filepath.Join("testdata", "broken")
	manifest := loadFixture(t, root)
	errs := Validate(root, manifest)
	if len(errs) == 0 {
		t.Fatal("Validate() errors = none, want broken fixture errors")
	}
	for _, wanted := range []string{
		"schema_version",
		"duplicate part id",
		"path",
		"unknown requires dependency",
		"required",
	} {
		requireErrorContains(t, errs, wanted)
	}
}

func TestValidateManifestErrors(t *testing.T) {
	root := validFixtureRoot()
	cases := []struct {
		name   string
		mutate func(*Manifest)
		want   string
	}{
		{
			name: "duplicate id",
			mutate: func(m *Manifest) {
				m.Parts = append(m.Parts, m.Parts[0])
			},
			want: "duplicate part id",
		},
		{
			name: "backslash path",
			mutate: func(m *Manifest) {
				m.Parts[0].Path = `harness\core-rules`
			},
			want: "backslashes",
		},
		{
			name: "parent path",
			mutate: func(m *Manifest) {
				m.Parts[0].Path = "../escape"
			},
			want: "..",
		},
		{
			name: "absolute file",
			mutate: func(m *Manifest) {
				m.Parts[0].Files[0] = "/etc/passwd"
			},
			want: "root-relative",
		},
		{
			name: "unknown requires",
			mutate: func(m *Manifest) {
				m.Parts[3].Requires = append(m.Parts[3].Requires, "missing")
			},
			want: "unknown requires",
		},
		{
			name: "unknown conflict",
			mutate: func(m *Manifest) {
				m.Parts[3].Conflicts = append(m.Parts[3].Conflicts, "missing")
			},
			want: "unknown conflict",
		},
		{
			name: "asymmetric conflict",
			mutate: func(m *Manifest) {
				m.Parts[2].Conflicts = nil
				m.Parts[2].Conflicts = []string{}
			},
			want: "symmetrically",
		},
		{
			name: "self requires",
			mutate: func(m *Manifest) {
				m.Parts[3].Requires = []string{"optional"}
			},
			want: "must not reference itself",
		},
		{
			name: "dependency cycle",
			mutate: func(m *Manifest) {
				m.Parts[1].Requires = []string{"optional"}
				m.Parts[3].Requires = []string{"adapters/neutral"}
			},
			want: "dependency cycle",
		},
		{
			name: "no required part",
			mutate: func(m *Manifest) {
				m.Parts[0].Required = false
			},
			want: "exactly one part must be required",
		},
		{
			name: "two required parts",
			mutate: func(m *Manifest) {
				m.Parts[3].Required = true
			},
			want: "exactly one part must be required",
		},
		{
			name: "wrong required part",
			mutate: func(m *Manifest) {
				m.Parts[0].Required = false
				m.Parts[3].Required = true
			},
			want: "core-rules",
		},
		{
			name: "empty fields and params",
			mutate: func(m *Manifest) {
				m.Parts[0].Version = ""
				m.Parts[0].Summary = ""
				m.Parts[0].Why = ""
				m.Parts[1].Targets = []string{"bogus"}
				m.Parts[3].Params = []string{" "}
			},
			want: "must not be empty",
		},
		{
			name: "duplicate file",
			mutate: func(m *Manifest) {
				m.Parts[3].Files = append(m.Parts[3].Files, "harness/optional/README.md")
			},
			want: "duplicate file",
		},
		{
			name: "file outside part",
			mutate: func(m *Manifest) {
				m.Parts[3].Files = append(m.Parts[3].Files, "harness/core-rules/rules.md")
			},
			want: "must be under part path",
		},
		{
			name: "nil slices",
			mutate: func(m *Manifest) {
				m.Parts[0].Requires = nil
				m.Parts[0].Targets = nil
				m.Parts[0].Params = nil
			},
			want: "must be a JSON array",
		},
		{
			name: "readme mismatch",
			mutate: func(m *Manifest) {
				m.Parts[0].Readme = "harness/core-rules/OTHER.md"
			},
			want: "readme must be",
		},
		{
			name: "unknown target",
			mutate: func(m *Manifest) {
				m.Parts[0].Targets = []string{"global"}
			},
			want: "unsupported target",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			manifest := loadFixture(t, root)
			tc.mutate(manifest)
			errs := Validate(root, manifest)
			if len(errs) == 0 {
				t.Fatal("Validate() errors = none, want error")
			}
			requireErrorContains(t, errs, tc.want)
		})
	}
}

func TestValidateCatalogFilesystemErrors(t *testing.T) {
	t.Run("missing readme", func(t *testing.T) {
		root := cloneValidFixture(t)
		if err := os.Remove(filepath.Join(root, "harness", "core-rules", "README.md")); err != nil {
			t.Fatal(err)
		}
		errs := Validate(root, loadFixture(t, root))
		requireErrorContains(t, errs, "readme")
	})
	t.Run("missing listed file", func(t *testing.T) {
		root := cloneValidFixture(t)
		if err := os.Remove(filepath.Join(root, "harness", "optional", "extra.md")); err != nil {
			t.Fatal(err)
		}
		errs := Validate(root, loadFixture(t, root))
		requireErrorContains(t, errs, "does not exist")
	})
	t.Run("unlisted actual file", func(t *testing.T) {
		root := cloneValidFixture(t)
		if err := os.WriteFile(filepath.Join(root, "harness", "optional", "stray.md"), []byte("stray\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		errs := Validate(root, loadFixture(t, root))
		requireErrorContains(t, errs, "is not listed")
	})
	t.Run("unlisted root file", func(t *testing.T) {
		root := cloneValidFixture(t)
		if err := os.WriteFile(filepath.Join(root, "harness", "stray.md"), []byte("stray\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		errs := Validate(root, loadFixture(t, root))
		requireErrorContains(t, errs, "harness/stray.md")
	})
	t.Run("missing bootstrap", func(t *testing.T) {
		root := cloneValidFixture(t)
		if err := os.Remove(filepath.Join(root, "BOOTSTRAP.md")); err != nil {
			t.Fatal(err)
		}
		errs := ValidateBootstrap(root, "BOOTSTRAP.md")
		requireErrorContains(t, errs, "BOOTSTRAP.md")
	})
	t.Run("bootstrap missing harness path", func(t *testing.T) {
		root := cloneValidFixture(t)
		if err := os.WriteFile(filepath.Join(root, "BOOTSTRAP.md"), []byte("Read `harness/missing.md`.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		errs := ValidateBootstrap(root, "BOOTSTRAP.md")
		requireErrorContains(t, errs, "missing harness path")
	})
	t.Run("bootstrap machine path", func(t *testing.T) {
		root := cloneValidFixture(t)
		if err := os.WriteFile(filepath.Join(root, "BOOTSTRAP.md"), []byte("Path D:\\work\\tool.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		errs := ValidateBootstrap(root, "BOOTSTRAP.md")
		requireErrorContains(t, errs, "absolute Windows machine path")
	})
}

func TestDecodeStrict(t *testing.T) {
	if _, err := Decode([]byte(`{"schema_version":"x","unknown":true}`)); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("Decode(unknown field) error = %v, want unknown field", err)
	}
	if _, err := Decode([]byte(`{"schema_version":"x"} {}`)); err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("Decode(trailing) error = %v, want trailing JSON error", err)
	}
	if _, err := Decode([]byte(`{`)); err == nil {
		t.Fatal("Decode(malformed) error = nil, want error")
	}
}

func TestStampAndMarshal(t *testing.T) {
	root := validFixtureRoot()
	manifest := loadFixture(t, root)
	if err := Stamp(manifest, "2.0.0", "abc123"); err != nil {
		t.Fatalf("Stamp() error = %v", err)
	}
	if manifest.HarnessVersion != "2.0.0" || manifest.Commit != "abc123" {
		t.Fatalf("stamped manifest = %+v", manifest)
	}
	for _, part := range manifest.Parts {
		if part.Version != "2.0.0" {
			t.Fatalf("part %q version = %q, want 2.0.0", part.ID, part.Version)
		}
	}
	data, err := Marshal(manifest)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if !strings.HasSuffix(string(data), "\n") {
		t.Errorf("Marshal() output does not end with newline")
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode(Marshal()) error = %v", err)
	}
	if decoded.HarnessVersion != "2.0.0" || decoded.Commit != "abc123" || len(decoded.Parts) != len(manifest.Parts) {
		t.Errorf("decoded stamped manifest = %+v", decoded)
	}
	if err := Stamp(manifest, " ", "abc"); err == nil {
		t.Error("Stamp(empty version) error = nil, want error")
	}
	if err := Stamp(manifest, "1.0.0", " "); err == nil {
		t.Error("Stamp(empty commit) error = nil, want error")
	}
}
