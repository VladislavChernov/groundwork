// Command groundwork exposes the machine-checkable groundwork checks.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/VladislavChernov/groundwork/internal/checks/docslinks"
	"github.com/VladislavChernov/groundwork/internal/output"
)

// version is the reported build version. Release builds may override it with
// -ldflags "-X main.version=<value>".
var version = "0.1.0"

const rootUsage = `groundwork - portable machine-checkable practices

Usage:
  groundwork docs.links --profile <path> [--root <path>] [--output <path>] [--pretty]
  groundwork version
  groundwork help

Commands:
  docs.links   Check profile-defined references in the configured source scope.
  version      Print the groundwork version.
  help         Print this message.
`

const docsLinksUsage = `Usage:
  groundwork docs.links --profile <path> [--root <path>] [--output <path>] [--pretty]

Flags:
  --profile <path>   Profile JSON file to run (required).
  --root <path>      Request root; takes precedence over the configured root.
  --output <path>    Write the JSON result to a file instead of stdout.
  --pretty           Indent the JSON result with two spaces.

Exit codes:
  0  clean
  1  findings
  2  error or usage problem
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, rootUsage)
		return 2
	}

	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, rootUsage)
		return 0
	case "version":
		fmt.Fprintf(stdout, "groundwork %s\n", version)
		return 0
	case "docs.links":
		return runDocsLinks(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "groundwork: unknown command %q\n\n", args[0])
		fmt.Fprint(stderr, rootUsage)
		return 2
	}
}

func runDocsLinks(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("docs.links", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}

	profilePath := flags.String("profile", "", "profile JSON file to run")
	rootPath := flags.String("root", "", "request root")
	outputPath := flags.String("output", "", "write the JSON result to a file")
	pretty := flags.Bool("pretty", false, "indent the JSON result")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, docsLinksUsage)
			return 0
		}
		fmt.Fprintf(stderr, "groundwork docs.links: %v\n\n", err)
		fmt.Fprint(stderr, docsLinksUsage)
		return 2
	}

	if *profilePath == "" {
		fmt.Fprint(stderr, "groundwork docs.links: --profile is required\n\n")
		fmt.Fprint(stderr, docsLinksUsage)
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "groundwork docs.links: unexpected argument %q\n\n", flags.Arg(0))
		fmt.Fprint(stderr, docsLinksUsage)
		return 2
	}

	result, err := docslinks.Run(docslinks.Options{
		ProfilePath: *profilePath,
		RootPath:    *rootPath,
	})
	if err != nil {
		fmt.Fprintf(stderr, "groundwork docs.links: %v\n", err)
		return 2
	}

	options := output.DefaultJSONOptions
	if *pretty {
		options.Indent = "  "
	}
	encoded, err := output.EncodeJSON(result, options)
	if err != nil {
		fmt.Fprintf(stderr, "groundwork docs.links: encode result: %v\n", err)
		return 2
	}

	if *outputPath != "" {
		if err := os.WriteFile(*outputPath, encoded, 0o644); err != nil {
			fmt.Fprintf(stderr, "groundwork docs.links: write %q: %v\n", *outputPath, err)
			return 2
		}
	} else {
		if _, err := stdout.Write(encoded); err != nil {
			fmt.Fprintf(stderr, "groundwork docs.links: write result: %v\n", err)
			return 2
		}
	}

	return int(output.ExitCodeForStatus(output.StatusForResult(result)))
}
