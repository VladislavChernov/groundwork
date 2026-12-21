// Command harness-validate validates and stamps the portable harness catalog
// manifest and checks related bootstrap and CI watcher configuration.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/atomicfile"
	"github.com/VladislavChernov/groundwork/internal/harnesscatalog"
)

const usage = `Usage:
  harness-validate [flags] <manifest-path>
  harness-validate [flags] --ci-watch-config <path> [--bootstrap <path>]

Validates harness/manifest.json paths, parts, dependencies, conflicts and the
actual catalog file closure. Also optionally validates a bootstrap instruction,
the project ci-watch config against its workflow, and stamps release metadata.

Flags:
  --root <dir>               Repository or archive root (default: ".")
  --version <version>        Expected harness version
  --version-file <path>      Read expected harness version from a file
  --commit <sha>             Expected commit (or commit to write with --stamp)
  --ci-watch-config <path>   Validate project ci-watch config and workflow jobs
  --bootstrap <path>         Validate BOOTSTRAP.md harness paths exist
  --stamp                    Write harness_version, commit and part versions
  --help                     Print this usage

Exit codes:
  0  valid
  1  validation failed
  2  usage or I/O failure
`

type options struct {
	root          string
	manifest      string
	version       string
	versionFile   string
	commit        string
	ciWatchConfig string
	bootstrap     string
	stamp         bool
	help          bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "harness-validate: %v\n\n", err)
		fmt.Fprint(stderr, usage)
		return 2
	}
	if opts.help {
		fmt.Fprint(stdout, usage)
		return 0
	}

	expectedVersion, err := resolveVersion(opts)
	if err != nil {
		fmt.Fprintf(stderr, "harness-validate: %v\n", err)
		return 2
	}
	if opts.stamp {
		if expectedVersion == "" {
			fmt.Fprintln(stderr, "harness-validate: --stamp requires --version or --version-file")
			return 2
		}
		if strings.TrimSpace(opts.commit) == "" {
			fmt.Fprintln(stderr, "harness-validate: --stamp requires --commit")
			return 2
		}
	}

	var manifest *harnesscatalog.Manifest
	var manifestPath string
	if opts.manifest != "" {
		manifestPath = harnesscatalog.ResolvePath(opts.root, opts.manifest)
		var err error
		manifest, err = harnesscatalog.Load(manifestPath)
		if err != nil {
			fmt.Fprintf(stderr, "harness-validate: %v\n", err)
			return 1
		}
	}

	var errs []error
	if manifest != nil {
		if opts.stamp {
			if err := harnesscatalog.Stamp(manifest, expectedVersion, opts.commit); err != nil {
				fmt.Fprintf(stderr, "harness-validate: %v\n", err)
				return 2
			}
		}
		errs = append(errs, harnesscatalog.Validate(opts.root, manifest)...)
		if !opts.stamp && expectedVersion != "" && manifest.HarnessVersion != expectedVersion {
			errs = append(errs, fmt.Errorf("harness_version %q does not match expected version %q", manifest.HarnessVersion, expectedVersion))
		}
		if !opts.stamp && opts.commit != "" && manifest.Commit != opts.commit {
			errs = append(errs, fmt.Errorf("commit %q does not match expected commit %q", manifest.Commit, opts.commit))
		}
	}
	if opts.ciWatchConfig != "" {
		errs = append(errs, harnesscatalog.ValidateCIWatchConfig(opts.root, opts.ciWatchConfig)...)
	}
	if opts.bootstrap != "" {
		errs = append(errs, harnesscatalog.ValidateBootstrap(opts.root, opts.bootstrap)...)
	}
	if len(errs) > 0 {
		for _, err := range errs {
			fmt.Fprintf(stderr, "harness-validate: %v\n", err)
		}
		return 1
	}

	if manifest == nil {
		fmt.Fprintln(stdout, "harness validation ok")
		return 0
	}

	if opts.stamp {
		data, err := harnesscatalog.Marshal(manifest)
		if err != nil {
			fmt.Fprintf(stderr, "harness-validate: %v\n", err)
			return 2
		}
		if err := atomicfile.WriteFile(manifestPath, data, 0o644); err != nil {
			fmt.Fprintf(stderr, "harness-validate: write manifest %q: %v\n", manifestPath, err)
			return 2
		}
	}
	fmt.Fprintf(stdout, "harness manifest ok: %d parts, harness_version=%s, commit=%s\n", len(manifest.Parts), manifest.HarnessVersion, manifest.Commit)
	return 0
}

func resolveVersion(opts options) (string, error) {
	version := strings.TrimSpace(opts.version)
	if opts.versionFile != "" {
		path := harnesscatalog.ResolvePath(opts.root, opts.versionFile)
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read version file %q: %w", opts.versionFile, err)
		}
		fileVersion := strings.TrimSpace(string(data))
		if fileVersion == "" {
			return "", fmt.Errorf("version file %q is empty", opts.versionFile)
		}
		if version != "" && version != fileVersion {
			return "", fmt.Errorf("--version %q does not match version file %q", version, fileVersion)
		}
		version = fileVersion
	}
	if opts.version != "" && version == "" {
		return "", errors.New("version must not be empty")
	}
	if opts.commit != "" && strings.TrimSpace(opts.commit) == "" {
		return "", errors.New("commit must not be empty")
	}
	return version, nil
}

func parseArgs(args []string) (options, error) {
	opts := options{root: "."}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if arg == "--help" || arg == "-h" {
			opts.help = true
			continue
		}
		if arg == "--stamp" {
			opts.stamp = true
			continue
		}
		if strings.HasPrefix(arg, "--stamp=") {
			return options{}, errors.New("--stamp does not take a value")
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			name, value, hasValue := strings.Cut(arg, "=")
			needsValue := true
			switch name {
			case "--root":
			case "--version":
			case "--version-file":
			case "--commit":
			case "--ci-watch-config":
			case "--bootstrap":
			default:
				return options{}, fmt.Errorf("unknown flag %q", name)
			}
			if needsValue && !hasValue {
				i++
				if i >= len(args) {
					return options{}, fmt.Errorf("flag %q requires a value", name)
				}
				value = args[i]
			}
			switch name {
			case "--root":
				opts.root = value
			case "--version":
				opts.version = value
			case "--version-file":
				opts.versionFile = value
			case "--commit":
				opts.commit = value
			case "--ci-watch-config":
				opts.ciWatchConfig = value
			case "--bootstrap":
				opts.bootstrap = value
			}
			continue
		}
		positional = append(positional, arg)
	}
	if opts.help {
		return opts, nil
	}
	if len(positional) > 1 {
		return options{}, fmt.Errorf("exactly one manifest path is allowed, got %d", len(positional))
	}
	if len(positional) == 1 {
		if positional[0] == "" {
			return options{}, errors.New("manifest path must not be empty")
		}
		opts.manifest = positional[0]
	}
	if opts.manifest == "" && opts.ciWatchConfig == "" && opts.bootstrap == "" {
		return options{}, errors.New("a manifest path, --ci-watch-config or --bootstrap is required")
	}
	if opts.stamp && opts.manifest == "" {
		return options{}, errors.New("--stamp requires a manifest path")
	}
	if strings.TrimSpace(opts.root) == "" {
		return options{}, errors.New("--root must not be empty")
	}
	return opts, nil
}
