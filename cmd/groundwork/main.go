// Command groundwork exposes the machine-checkable groundwork checks.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/VladislavChernov/groundwork/internal/atomicfile"
	"github.com/VladislavChernov/groundwork/internal/checks/adrstatus"
	"github.com/VladislavChernov/groundwork/internal/checks/agentsstatic"
	"github.com/VladislavChernov/groundwork/internal/checks/docsasbuilt"
	"github.com/VladislavChernov/groundwork/internal/checks/docsconsistency"
	"github.com/VladislavChernov/groundwork/internal/checks/docsfreshness"
	"github.com/VladislavChernov/groundwork/internal/checks/docslinks"
	"github.com/VladislavChernov/groundwork/internal/output"
	"github.com/VladislavChernov/groundwork/internal/selfcheck"
)

// version is the reported build version. Release builds may override it with
// -ldflags "-X main.version=<value>".
var version = "0.5.0"

const defaultProfilePath = ".groundwork/profile.json"
const defaultAgentsStaticConfigPath = ".groundwork/agents-static.json"
const defaultDocsConsistencyConfigPath = ".groundwork/docs-consistency.json"
const defaultDocsFreshnessConfigPath = ".groundwork/docs-freshness.json"
const defaultAdrStatusConfigPath = ".groundwork/adr-status.json"
const defaultDocsAsbuiltConfigPath = ".groundwork/docs-asbuilt.json"

const rootUsage = `groundwork - portable machine-checkable practices

Usage:
  groundwork docs.links [--profile <path>] [--root <path>] [--output <path>] [--pretty]
  groundwork agents.static [--config <path>] [--root <path>] [--output <path>] [--pretty]
  groundwork docs.consistency [--config <path>] [--root <path>] [--output <path>] [--pretty]
  groundwork docs.freshness [--config <path>] [--root <path>] [--output <path>] [--pretty]
  groundwork adr.status [--config <path>] [--root <path>] [--output <path>] [--pretty]
  groundwork docs.asbuilt [--config <path>] [--root <path>] [--output <path>] [--pretty]
  groundwork self-check --manifest <path>
  groundwork version
  groundwork help

Commands:
  docs.links        Check profile-defined references in the configured source scope.
  agents.static     Check managed agent-rule blocks and declared references.
  docs.consistency  Check the configured retired-term registry and exceptions.
  docs.freshness    Check declared header claims and navigation targets.
  adr.status        Check declared ADR lifecycle, supersession, registries and status claims.
  docs.asbuilt      Check declared as-built file and line-range references.
  self-check        Check repository-owned profiles and expected results.
  version           Print the groundwork version.
  help              Print this message.
`

const docsLinksUsage = `Usage:
  groundwork docs.links [--profile <path>] [--root <path>] [--output <path>] [--pretty]

Flags:
  --profile <path>   Profile JSON file to run (default: .groundwork/profile.json).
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
	case "agents.static":
		return runAgentsStatic(args[1:], stdout, stderr)
	case "docs.consistency":
		return runDocsConsistency(args[1:], stdout, stderr)
	case "docs.freshness":
		return runDocsFreshness(args[1:], stdout, stderr)
	case "adr.status":
		return runAdrStatus(args[1:], stdout, stderr)
	case "docs.asbuilt":
		return runDocsAsbuilt(args[1:], stdout, stderr)
	case "self-check":
		return runSelfCheck(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "groundwork: unknown command %q\n\n", args[0])
		fmt.Fprint(stderr, rootUsage)
		return 2
	}
}

const agentsStaticUsage = `Usage:
  groundwork agents.static [--config <path>] [--root <path>] [--output <path>] [--pretty]

Flags:
  --config <path>   Config JSON file to run (default: .groundwork/agents-static.json).
  --root <path>     Request root; takes precedence over the configured root.
  --output <path>   Write the JSON result to a file instead of stdout.
  --pretty          Indent the JSON result with two spaces.

Exit codes:
  0  clean
  1  findings
  2  error or usage problem
`

func runAgentsStatic(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("agents.static", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}

	configPath := flags.String("config", "", "config JSON file to run")
	rootPath := flags.String("root", "", "request root")
	outputPath := flags.String("output", "", "write the JSON result to a file")
	pretty := flags.Bool("pretty", false, "indent the JSON result")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, agentsStaticUsage)
			return 0
		}
		fmt.Fprintf(stderr, "groundwork agents.static: %v\n\n", err)
		fmt.Fprint(stderr, agentsStaticUsage)
		return 2
	}
	if *configPath == "" {
		*configPath = defaultAgentsStaticConfigPath
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "groundwork agents.static: unexpected argument %q\n\n", flags.Arg(0))
		fmt.Fprint(stderr, agentsStaticUsage)
		return 2
	}

	result, err := agentsstatic.Run(agentsstatic.Options{
		ConfigPath: *configPath,
		RootPath:   *rootPath,
		OutputPath: *outputPath,
	})
	if err != nil {
		fmt.Fprintf(stderr, "groundwork agents.static: %v\n", err)
		return 2
	}

	encoded, err := agentsstatic.EncodeJSON(result, *pretty)
	if err != nil {
		fmt.Fprintf(stderr, "groundwork agents.static: %v\n", err)
		return 2
	}
	if *outputPath != "" {
		if err := atomicfile.WriteFile(*outputPath, encoded, 0o644); err != nil {
			fmt.Fprintf(stderr, "groundwork agents.static: write output: %v\n", err)
			return 2
		}
	} else {
		if _, err := stdout.Write(encoded); err != nil {
			fmt.Fprintf(stderr, "groundwork agents.static: write result: %v\n", err)
			return 2
		}
	}

	return agentsstatic.ExitCode(result)
}

const docsConsistencyUsage = `Usage:
  groundwork docs.consistency [--config <path>] [--root <path>] [--output <path>] [--pretty]

Flags:
  --config <path>   Config JSON file to run (default: .groundwork/docs-consistency.json).
  --root <path>     Request root; takes precedence over the configured root.
  --output <path>   Write the JSON result to a file instead of stdout.
  --pretty          Indent the JSON result with two spaces.

Exit codes:
  0  clean
  1  findings
  2  error or usage problem
`

func runDocsConsistency(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("docs.consistency", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}

	configPath := flags.String("config", "", "config JSON file to run")
	rootPath := flags.String("root", "", "request root")
	outputPath := flags.String("output", "", "write the JSON result to a file")
	pretty := flags.Bool("pretty", false, "indent the JSON result")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, docsConsistencyUsage)
			return 0
		}
		fmt.Fprintf(stderr, "groundwork docs.consistency: %v\n\n", err)
		fmt.Fprint(stderr, docsConsistencyUsage)
		return 2
	}
	if *configPath == "" {
		*configPath = defaultDocsConsistencyConfigPath
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "groundwork docs.consistency: unexpected argument %q\n\n", flags.Arg(0))
		fmt.Fprint(stderr, docsConsistencyUsage)
		return 2
	}

	result, err := docsconsistency.Run(docsconsistency.Options{
		ConfigPath: *configPath,
		RootPath:   *rootPath,
		OutputPath: *outputPath,
	})
	if err != nil {
		fmt.Fprintf(stderr, "groundwork docs.consistency: %v\n", err)
		return 2
	}

	encoded, err := docsconsistency.EncodeJSON(result, *pretty)
	if err != nil {
		fmt.Fprintf(stderr, "groundwork docs.consistency: %v\n", err)
		return 2
	}
	if *outputPath != "" {
		if err := atomicfile.WriteFile(*outputPath, encoded, 0o644); err != nil {
			fmt.Fprintf(stderr, "groundwork docs.consistency: write output: %v\n", err)
			return 2
		}
	} else {
		if _, err := stdout.Write(encoded); err != nil {
			fmt.Fprintf(stderr, "groundwork docs.consistency: write result: %v\n", err)
			return 2
		}
	}

	return docsconsistency.ExitCode(result)
}

const docsFreshnessUsage = `Usage:
  groundwork docs.freshness [--config <path>] [--root <path>] [--output <path>] [--pretty]

Flags:
  --config <path>   Config JSON file to run (default: .groundwork/docs-freshness.json).
  --root <path>     Request root; takes precedence over the configured root.
  --output <path>   Write the JSON result to a file instead of stdout.
  --pretty          Indent the JSON result with two spaces.

Exit codes:
  0  clean
  1  findings
  2  error or usage problem
`

func runDocsFreshness(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("docs.freshness", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}

	configPath := flags.String("config", "", "config JSON file to run")
	rootPath := flags.String("root", "", "request root")
	outputPath := flags.String("output", "", "write the JSON result to a file")
	pretty := flags.Bool("pretty", false, "indent the JSON result")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, docsFreshnessUsage)
			return 0
		}
		fmt.Fprintf(stderr, "groundwork docs.freshness: %v\n\n", err)
		fmt.Fprint(stderr, docsFreshnessUsage)
		return 2
	}
	if *configPath == "" {
		*configPath = defaultDocsFreshnessConfigPath
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "groundwork docs.freshness: unexpected argument %q\n\n", flags.Arg(0))
		fmt.Fprint(stderr, docsFreshnessUsage)
		return 2
	}

	result, err := docsfreshness.Run(docsfreshness.Options{
		ConfigPath: *configPath,
		RootPath:   *rootPath,
		OutputPath: *outputPath,
	})
	if err != nil {
		fmt.Fprintf(stderr, "groundwork docs.freshness: %v\n", err)
		return 2
	}

	encoded, err := docsfreshness.EncodeJSON(result, *pretty)
	if err != nil {
		fmt.Fprintf(stderr, "groundwork docs.freshness: %v\n", err)
		return 2
	}
	if *outputPath != "" {
		if err := atomicfile.WriteFile(*outputPath, encoded, 0o644); err != nil {
			fmt.Fprintf(stderr, "groundwork docs.freshness: write output: %v\n", err)
			return 2
		}
	} else {
		if _, err := stdout.Write(encoded); err != nil {
			fmt.Fprintf(stderr, "groundwork docs.freshness: write result: %v\n", err)
			return 2
		}
	}

	return docsfreshness.ExitCode(result)
}

const adrStatusUsage = `Usage:
  groundwork adr.status [--config <path>] [--root <path>] [--output <path>] [--pretty]

Flags:
  --config <path>   Config JSON file to run (default: .groundwork/adr-status.json).
  --root <path>     Request root; takes precedence over the configured root.
  --output <path>   Write the JSON result to a file instead of stdout.
  --pretty          Indent the JSON result with two spaces.

Exit codes:
  0  clean
  1  findings
  2  error or usage problem
`

func runAdrStatus(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("adr.status", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}

	configPath := flags.String("config", "", "config JSON file to run")
	rootPath := flags.String("root", "", "request root")
	outputPath := flags.String("output", "", "write the JSON result to a file")
	pretty := flags.Bool("pretty", false, "indent the JSON result")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, adrStatusUsage)
			return 0
		}
		fmt.Fprintf(stderr, "groundwork adr.status: %v\n\n", err)
		fmt.Fprint(stderr, adrStatusUsage)
		return 2
	}
	if *configPath == "" {
		*configPath = defaultAdrStatusConfigPath
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "groundwork adr.status: unexpected argument %q\n\n", flags.Arg(0))
		fmt.Fprint(stderr, adrStatusUsage)
		return 2
	}

	result, err := adrstatus.Run(adrstatus.Options{
		ConfigPath: *configPath,
		RootPath:   *rootPath,
		OutputPath: *outputPath,
	})
	if err != nil {
		fmt.Fprintf(stderr, "groundwork adr.status: %v\n", err)
		return 2
	}

	encoded, err := adrstatus.EncodeJSON(result, *pretty)
	if err != nil {
		fmt.Fprintf(stderr, "groundwork adr.status: %v\n", err)
		return 2
	}
	if *outputPath != "" {
		if err := atomicfile.WriteFile(*outputPath, encoded, 0o644); err != nil {
			fmt.Fprintf(stderr, "groundwork adr.status: write output: %v\n", err)
			return 2
		}
	} else {
		if _, err := stdout.Write(encoded); err != nil {
			fmt.Fprintf(stderr, "groundwork adr.status: write result: %v\n", err)
			return 2
		}
	}

	return adrstatus.ExitCode(result)
}

const docsAsbuiltUsage = `Usage:
  groundwork docs.asbuilt [--config <path>] [--root <path>] [--output <path>] [--pretty]

Flags:
  --config <path>   Config JSON file to run (default: .groundwork/docs-asbuilt.json).
  --root <path>     Request root; takes precedence over the configured root.
  --output <path>   Write the JSON result to a file instead of stdout.
  --pretty          Indent the JSON result with two spaces.

Exit codes:
  0  clean
  1  findings
  2  error or usage problem
`

func runDocsAsbuilt(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("docs.asbuilt", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}

	configPath := flags.String("config", "", "config JSON file to run")
	rootPath := flags.String("root", "", "request root")
	outputPath := flags.String("output", "", "write the JSON result to a file")
	pretty := flags.Bool("pretty", false, "indent the JSON result")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, docsAsbuiltUsage)
			return 0
		}
		fmt.Fprintf(stderr, "groundwork docs.asbuilt: %v\n\n", err)
		fmt.Fprint(stderr, docsAsbuiltUsage)
		return 2
	}
	if *configPath == "" {
		*configPath = defaultDocsAsbuiltConfigPath
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "groundwork docs.asbuilt: unexpected argument %q\n\n", flags.Arg(0))
		fmt.Fprint(stderr, docsAsbuiltUsage)
		return 2
	}

	result, err := docsasbuilt.Run(docsasbuilt.Options{
		ConfigPath: *configPath,
		RootPath:   *rootPath,
		OutputPath: *outputPath,
	})
	if err != nil {
		fmt.Fprintf(stderr, "groundwork docs.asbuilt: %v\n", err)
		return 2
	}

	encoded, err := docsasbuilt.EncodeJSON(result, *pretty)
	if err != nil {
		fmt.Fprintf(stderr, "groundwork docs.asbuilt: %v\n", err)
		return 2
	}
	if *outputPath != "" {
		if err := atomicfile.WriteFile(*outputPath, encoded, 0o644); err != nil {
			fmt.Fprintf(stderr, "groundwork docs.asbuilt: write output: %v\n", err)
			return 2
		}
	} else {
		if _, err := stdout.Write(encoded); err != nil {
			fmt.Fprintf(stderr, "groundwork docs.asbuilt: write result: %v\n", err)
			return 2
		}
	}

	return docsasbuilt.ExitCode(result)
}

const selfCheckUsage = `Usage:
  groundwork self-check --manifest <path>

The result is stable JSON on stdout.
Exit codes:
  0  all cases passed
  2  invalid manifest or one or more cases failed
`

func runSelfCheck(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("self-check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	manifestPath := flags.String("manifest", "", "self-check manifest JSON file")
	if err := flags.Parse(args); err != nil {
		fmt.Fprintf(stderr, "groundwork self-check: %v\n", err)
		fmt.Fprint(stderr, selfCheckUsage)
		return 2
	}
	if *manifestPath == "" {
		fmt.Fprint(stderr, "groundwork self-check: --manifest is required\n")
		fmt.Fprint(stderr, selfCheckUsage)
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "groundwork self-check: unexpected argument %q\n", flags.Arg(0))
		fmt.Fprint(stderr, selfCheckUsage)
		return 2
	}
	report := selfcheck.Run(*manifestPath)
	if err := json.NewEncoder(stdout).Encode(report); err != nil {
		fmt.Fprintf(stderr, "groundwork self-check: encode result: %v\n", err)
		return 2
	}
	if report.Status != "passed" {
		return 2
	}
	return 0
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
		*profilePath = defaultProfilePath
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
		if err := output.WriteFileWithOptions(*outputPath, result, options); err != nil {
			fmt.Fprintf(stderr, "groundwork docs.links: %v\n", err)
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
