// Command groundwork-ci-watch waits deterministically for GitHub Actions jobs
// configured by a project config or by the hook mode described in the harness.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/VladislavChernov/groundwork/internal/ciwatch"
)

const usage = `Usage:
  groundwork-ci-watch --config <path> --sha <sha> [options]
  groundwork-ci-watch --config <path> --remote <name> --refs-file <path> --report-dir <dir>

Synchronous flags:
  --config <path>                    Project config (default: .groundwork/ci-watch.json)
  --sha <sha>                        Exact commit SHA to watch (required)
  --pull-request <number>            Pull request number, optional
  --repository <owner/name>          Override config repository
  --workflow <name>                  Override config workflow name
  --job <name>                       Required job name (repeatable; overrides config)
  --event <event>                    Override run event (default from config)
  --report <path>                    Write the JSON report to a file
  --logs-dir <dir>                   Download failed step logs into this directory
  --step-log <job-id>:<step-number>  Additionally download one selected step log (repeatable)
  --poll-seconds <number>            Override polling interval
  --discovery-timeout-minutes <n>    Override run discovery timeout
  --jobs-timeout-minutes <n>         Override required jobs timeout
  --wait-for-head-seconds <n>        Wait for PR head to match --sha
  --pretty                           Indent JSON output
  --help                             Print this usage

Hook flags:
  --remote <name>                    Git remote name
  --refs-file <path>                 File with pre-push refs lines
  --report-dir <dir>                 Override config report_dir

Exit codes:
  0  success
  1  failure, cancelled or timeout
  2  error or usage problem
`

var (
	runWatch = ciwatch.Run
	runRefs  = ciwatch.RunRefs
)

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }

func (s *stringList) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New("job name must not be empty")
	}
	*s = append(*s, value)
	return nil
}

type stepLogList []string

func (s *stepLogList) String() string { return strings.Join(*s, ",") }

func (s *stepLogList) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New("step log selector must not be empty")
	}
	*s = append(*s, value)
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("groundwork-ci-watch", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}

	configPath := flags.String("config", "", "project config path")
	sha := flags.String("sha", "", "commit SHA")
	pullRequest := flags.Int("pull-request", 0, "pull request number")
	repository := flags.String("repository", "", "repository override")
	workflow := flags.String("workflow", "", "workflow override")
	event := flags.String("event", "", "event override")
	reportPath := flags.String("report", "", "report output path")
	logsDir := flags.String("logs-dir", "", "logs directory")
	var stepLogs stepLogList
	flags.Var(&stepLogs, "step-log", "add one step log by job ID and step number (repeatable)")
	pollSeconds := flags.Int("poll-seconds", 0, "poll seconds override")
	discoveryTimeout := flags.Int("discovery-timeout-minutes", 0, "discovery timeout override")
	jobsTimeout := flags.Int("jobs-timeout-minutes", 0, "jobs timeout override")
	waitForHead := flags.Int("wait-for-head-seconds", 0, "wait for PR head override")
	pretty := flags.Bool("pretty", false, "pretty JSON")
	remote := flags.String("remote", "", "git remote name")
	refsFile := flags.String("refs-file", "", "pre-push refs file")
	reportDir := flags.String("report-dir", "", "report directory override")

	var jobs stringList
	flags.Var(&jobs, "job", "required job name (repeatable)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usage)
			return 0
		}
		fmt.Fprintf(stderr, "groundwork-ci-watch: %v\n\n", err)
		fmt.Fprint(stderr, usage)
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "groundwork-ci-watch: unexpected argument %q\n\n", flags.Arg(0))
		fmt.Fprint(stderr, usage)
		return 2
	}

	if *remote != "" || *refsFile != "" {
		if len(stepLogs) > 0 {
			fmt.Fprint(stderr, "groundwork-ci-watch: --step-log is only supported in synchronous mode\n\n")
			fmt.Fprint(stderr, usage)
			return 2
		}
		if *remote == "" || *refsFile == "" {
			fmt.Fprint(stderr, "groundwork-ci-watch: --remote and --refs-file must be used together\n\n")
			fmt.Fprint(stderr, usage)
			return 2
		}
		result := runRefs(context.Background(), ciwatch.RefsOptions{
			ConfigPath: *configPath,
			Remote:     *remote,
			RefsFile:   *refsFile,
			ReportDir:  *reportDir,
		})
		exitCode := 0
		for _, report := range result.Reports {
			switch report.State {
			case ciwatch.StateError:
				if exitCode < 2 {
					exitCode = 2
				}
			case ciwatch.StateSuccess:
			default:
				if exitCode < 1 {
					exitCode = 1
				}
			}
		}
		if len(result.PersistenceErrors) > 0 {
			exitCode = 2
		}
		for _, note := range result.Notes {
			fmt.Fprintf(stderr, "groundwork-ci-watch: %s\n", note)
		}
		return exitCode
	}

	report := runWatch(context.Background(), ciwatch.Options{
		ConfigPath:          *configPath,
		Repository:          *repository,
		Workflow:            *workflow,
		Jobs:                []string(jobs),
		Event:               *event,
		PullRequest:         *pullRequest,
		SHA:                 *sha,
		ReportPath:          *reportPath,
		LogsDir:             *logsDir,
		StepLogs:            []string(stepLogs),
		Pretty:              *pretty,
		PollSeconds:         *pollSeconds,
		DiscoveryTimeoutMin: *discoveryTimeout,
		JobsTimeoutMin:      *jobsTimeout,
		WaitForHeadSeconds:  *waitForHead,
	})

	if *reportPath != "" {
		if err := ciwatch.WriteReport(*reportPath, report, *pretty); err != nil {
			fmt.Fprintf(stderr, "groundwork-ci-watch: %v\n", err)
			return 2
		}
	} else {
		data, err := ciwatch.EncodeReport(report, *pretty)
		if err != nil {
			fmt.Fprintf(stderr, "groundwork-ci-watch: %v\n", err)
			return 2
		}
		if _, err := stdout.Write(data); err != nil {
			fmt.Fprintf(stderr, "groundwork-ci-watch: write report: %v\n", err)
			return 2
		}
	}
	return report.ExitCode()
}
