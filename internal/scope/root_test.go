package scope

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

func TestRootResolverRequestWinsOverConfigAndDiscovery(t *testing.T) {
	requestRoot := testPath(t, "request-root")
	configRoot := testPath(t, "config-root")
	discoveredRoot := testPath(t, "workspace", "discovered")

	fs := newFakeFS()
	fs.addDir(requestRoot)
	fs.addDir(configRoot)
	fs.addDir(discoveredRoot)
	fs.addFile(testPath(t, "workspace", "discovered", "marker.txt"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		RequestPath: requestRoot,
		RequestBase: testPath(t),
		Config: contract.RootSelection{
			ConfiguredPath: configRoot,
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 0 {
		t.Fatalf("Resolve errors = %#v, want none", errors)
	}
	if resolution.Path != requestRoot {
		t.Fatalf("Path = %q, want %q", resolution.Path, requestRoot)
	}
	if resolution.Source != RootSourceRequest {
		t.Fatalf("Source = %q, want %q", resolution.Source, RootSourceRequest)
	}
}

func TestRootResolverRelativeRequestRoot(t *testing.T) {
	fs := newFakeFS()
	fs.addDir(testPath(t, "request-root"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		RequestPath: "request-root",
		RequestBase: testPath(t),
	})
	if len(errors) != 0 {
		t.Fatalf("Resolve errors = %#v, want none", errors)
	}
	if want := testPath(t, "request-root"); resolution.Path != want {
		t.Fatalf("Path = %q, want %q", resolution.Path, want)
	}
}

func TestRootResolverRequestFailureDoesNotFallBack(t *testing.T) {
	configRoot := testPath(t, "config-root")
	fs := newFakeFS()
	fs.addDir(configRoot)

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		RequestPath: testPath(t, "missing-request-root"),
		RequestBase: testPath(t),
		Config:      contract.RootSelection{ConfiguredPath: configRoot},
		ConfigDir:   testPath(t),
	})
	if resolution.Path != "" {
		t.Fatalf("Path = %q, want no fallback root", resolution.Path)
	}
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootInvalid {
		t.Fatalf("errors = %#v, want one root_invalid", errors)
	}
}

func TestRootResolverConfigWinsOverDiscovery(t *testing.T) {
	configRoot := testPath(t, "config-root")
	fs := newFakeFS()
	fs.addDir(configRoot)
	fs.addDir(testPath(t, "workspace", "discovered"))
	fs.addFile(testPath(t, "workspace", "discovered", "marker.txt"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			ConfiguredPath: "config-root",
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 0 {
		t.Fatalf("Resolve errors = %#v, want none", errors)
	}
	if resolution.Path != configRoot {
		t.Fatalf("Path = %q, want %q", resolution.Path, configRoot)
	}
	if resolution.Source != RootSourceConfig {
		t.Fatalf("Source = %q, want %q", resolution.Source, RootSourceConfig)
	}
}

func TestRootResolverConfigFailureDoesNotFallBackToDiscovery(t *testing.T) {
	fs := newFakeFS()
	fs.addDir(testPath(t, "workspace", "discovered"))
	fs.addFile(testPath(t, "workspace", "discovered", "marker.txt"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			ConfiguredPath: testPath(t, "missing-config-root"),
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if resolution.Path != "" {
		t.Fatalf("Path = %q, want no fallback root", resolution.Path)
	}
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootInvalid {
		t.Fatalf("errors = %#v, want one root_invalid", errors)
	}
}

func TestRootResolverDiscoverySingleCandidate(t *testing.T) {
	root := testPath(t, "workspace", "root")
	fs := newFakeFS()
	fs.addDir(root)
	fs.addFile(filepath.Join(root, "marker.txt"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 0 {
		t.Fatalf("Resolve errors = %#v, want none", errors)
	}
	if resolution.Path != root {
		t.Fatalf("Path = %q, want %q", resolution.Path, root)
	}
	if resolution.Source != RootSourceDiscovery {
		t.Fatalf("Source = %q, want %q", resolution.Source, RootSourceDiscovery)
	}
}

func TestRootResolverDiscoveryRequiresEveryMarker(t *testing.T) {
	wanted := testPath(t, "workspace", "wanted")
	partial := testPath(t, "workspace", "partial")
	fs := newFakeFS()
	fs.addDir(wanted)
	fs.addFile(filepath.Join(wanted, "a.txt"))
	fs.addFile(filepath.Join(wanted, "b.txt"))
	fs.addDir(partial)
	fs.addFile(filepath.Join(partial, "a.txt"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"a.txt", "b.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 0 {
		t.Fatalf("Resolve errors = %#v, want none", errors)
	}
	if resolution.Path != wanted {
		t.Fatalf("Path = %q, want %q", resolution.Path, wanted)
	}
}

func TestRootResolverDiscoveryMultipleCandidatesAreAmbiguous(t *testing.T) {
	fs := newFakeFS()
	fs.addDir(testPath(t, "workspace", "alpha"))
	fs.addFile(testPath(t, "workspace", "alpha", "marker.txt"))
	fs.addDir(testPath(t, "workspace", "beta"))
	fs.addFile(testPath(t, "workspace", "beta", "marker.txt"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if resolution.Path != "" {
		t.Fatalf("Path = %q, want no root", resolution.Path)
	}
	if len(errors) != 1 {
		t.Fatalf("errors = %#v, want one root_ambiguous", errors)
	}
	got := errors[0]
	if got.Kind != contract.ErrorKindRootAmbiguous {
		t.Fatalf("Kind = %q, want %q", got.Kind, contract.ErrorKindRootAmbiguous)
	}
	if got.Path != nil {
		t.Fatalf("Path = %#v, want nil", got.Path)
	}
	if want := []string{"alpha", "beta"}; !slices.Equal(got.Candidates, want) {
		t.Fatalf("Candidates = %#v, want %#v", got.Candidates, want)
	}
}

func TestRootResolverDiscoveryBaseItselfIsACandidate(t *testing.T) {
	fs := newFakeFS()
	fs.addDir(testPath(t, "workspace"))
	fs.addFile(testPath(t, "workspace", "marker.txt"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 0 {
		t.Fatalf("Resolve errors = %#v, want none", errors)
	}
	if want := testPath(t, "workspace"); resolution.Path != want {
		t.Fatalf("Path = %q, want %q", resolution.Path, want)
	}
}

func TestRootResolverDiscoveryBaseAndChildAreAmbiguous(t *testing.T) {
	fs := newFakeFS()
	fs.addDir(testPath(t, "workspace"))
	fs.addFile(testPath(t, "workspace", "marker.txt"))
	fs.addDir(testPath(t, "workspace", "child"))
	fs.addFile(testPath(t, "workspace", "child", "marker.txt"))

	_, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootAmbiguous {
		t.Fatalf("errors = %#v, want one root_ambiguous", errors)
	}
	if want := []string{".", "child"}; !slices.Equal(errors[0].Candidates, want) {
		t.Fatalf("Candidates = %#v, want %#v", errors[0].Candidates, want)
	}
}

func TestRootResolverDiscoveryNoCandidateIsMissing(t *testing.T) {
	fs := newFakeFS()
	fs.addDir(testPath(t, "workspace"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if resolution.Path != "" {
		t.Fatalf("Path = %q, want no root", resolution.Path)
	}
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootMissing {
		t.Fatalf("errors = %#v, want one root_missing", errors)
	}
}

func TestRootResolverNoInputIsMissing(t *testing.T) {
	resolution, errors := NewRootResolver(newFakeFS()).Resolve(RootInput{})
	if resolution.Path != "" {
		t.Fatalf("Path = %q, want no root", resolution.Path)
	}
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootMissing {
		t.Fatalf("errors = %#v, want one root_missing", errors)
	}
}

func TestRootResolverSearchBaseMissing(t *testing.T) {
	_, errors := NewRootResolver(newFakeFS()).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "missing",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootInvalid {
		t.Fatalf("errors = %#v, want one root_invalid", errors)
	}
}

func TestRootResolverSearchBaseIsFile(t *testing.T) {
	fs := newFakeFS()
	fs.addFile(testPath(t, "workspace", "file.txt"))

	_, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace/file.txt",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootInvalid {
		t.Fatalf("errors = %#v, want one root_invalid", errors)
	}
}

func TestRootResolverExplicitRootIsFile(t *testing.T) {
	file := testPath(t, "root.txt")
	fs := newFakeFS()
	fs.addFile(file)

	_, errors := NewRootResolver(fs).Resolve(RootInput{
		RequestPath: file,
		RequestBase: testPath(t),
	})
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootInvalid {
		t.Fatalf("errors = %#v, want one root_invalid", errors)
	}
}

func TestRootResolverRelativePathsRequireBases(t *testing.T) {
	tests := []struct {
		name  string
		input RootInput
	}{
		{
			name:  "relative request",
			input: RootInput{RequestPath: "root"},
		},
		{
			name:  "relative config",
			input: RootInput{Config: contract.RootSelection{ConfiguredPath: "root"}},
		},
		{
			name: "relative search base",
			input: RootInput{Config: contract.RootSelection{
				Discovery: &contract.RootDiscovery{
					SearchBase: "workspace",
					Markers:    []string{"marker.txt"},
				},
			}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, errors := NewRootResolver(newFakeFS()).Resolve(test.input)
			if len(errors) != 1 || errors[0].Kind != contract.ErrorKindInvalidConfiguration {
				t.Fatalf("errors = %#v, want one invalid_configuration", errors)
			}
		})
	}
}

func TestRootResolverDiscoveryMarkerValidation(t *testing.T) {
	tests := []struct {
		name    string
		markers []string
	}{
		{name: "none", markers: nil},
		{name: "empty", markers: []string{""}},
		{name: "parent", markers: []string{"../marker.txt"}},
		{name: "absolute", markers: []string{"/marker.txt"}},
		{name: "backslash", markers: []string{`sub\marker.txt`}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fs := newFakeFS()
			fs.addDir(testPath(t, "workspace"))
			_, errors := NewRootResolver(fs).Resolve(RootInput{
				Config: contract.RootSelection{
					Discovery: &contract.RootDiscovery{
						SearchBase: "workspace",
						Markers:    test.markers,
					},
				},
				ConfigDir: testPath(t),
			})
			if len(errors) != 1 || errors[0].Kind != contract.ErrorKindInvalidConfiguration {
				t.Fatalf("errors = %#v, want one invalid_configuration", errors)
			}
		})
	}
}

func TestRootResolverDiscoveryMultiComponentMarker(t *testing.T) {
	root := testPath(t, "workspace", "root")
	fs := newFakeFS()
	fs.addDir(root)
	fs.addFile(filepath.Join(root, "markers", "one.txt"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"markers/one.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 0 {
		t.Fatalf("Resolve errors = %#v, want none", errors)
	}
	if resolution.Path != root {
		t.Fatalf("Path = %q, want %q", resolution.Path, root)
	}
}

func TestRootResolverDiscoveryDoesNotSearchParentDirectories(t *testing.T) {
	parent := testPath(t, "parent")
	fs := newFakeFS()
	fs.addDir(parent)
	fs.addFile(filepath.Join(parent, "marker.txt"))
	fs.addDir(filepath.Join(parent, "child"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "parent/child",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if resolution.Path != "" {
		t.Fatalf("Path = %q, want no root", resolution.Path)
	}
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootMissing {
		t.Fatalf("errors = %#v, want one root_missing", errors)
	}
}

func TestRootResolverDiscoveryReadError(t *testing.T) {
	workspace := testPath(t, "workspace")
	fs := newFakeFS()
	fs.addDir(workspace)
	fs.readErrs[workspace] = os.ErrPermission

	_, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 1 || errors[0].Kind != contract.ErrorKindRootInvalid {
		t.Fatalf("errors = %#v, want one root_invalid", errors)
	}
}

func TestRootResolverScopesDiscoveryToSearchBase(t *testing.T) {
	outside := testPath(t, "outside", "candidate")
	inside := testPath(t, "workspace", "candidate")
	fs := newFakeFS()
	fs.addDir(outside)
	fs.addFile(filepath.Join(outside, "marker.txt"))
	fs.addDir(inside)
	fs.addFile(filepath.Join(inside, "marker.txt"))

	resolution, errors := NewRootResolver(fs).Resolve(RootInput{
		Config: contract.RootSelection{
			Discovery: &contract.RootDiscovery{
				SearchBase: "workspace",
				Markers:    []string{"marker.txt"},
			},
		},
		ConfigDir: testPath(t),
	})
	if len(errors) != 0 {
		t.Fatalf("Resolve errors = %#v, want none", errors)
	}
	if resolution.Path != inside {
		t.Fatalf("Path = %q, want %q", resolution.Path, inside)
	}
}
