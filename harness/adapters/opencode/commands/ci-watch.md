---
description: Run the deterministic GitHub Actions watcher for a pull request
---

Run the CI watcher synchronously from the project root:

```sh
groundwork-ci-watch --config .groundwork/ci-watch.json --pull-request <number> --sha <sha> --pretty
```

Resolve the binary from `PATH`, the unpacked release root, or
`.groundwork/bin/` (use `.exe` on Windows). The workflow and required jobs come
from `.groundwork/ci-watch.json`; never replace the watcher with a manual GitHub
API snapshot or a single job check.

Wait for the terminal report and exit code (`0` success; `1`
failure/cancelled/timeout; `2` error). On failure, inspect the failed job URLs
and step metadata. Logs are downloaded only for failed/timed-out steps in
non-successful required jobs when a non-empty `logs_dir` or `--logs-dir <dir>` is
configured. The report lists `job_id` and step numbers; if more context is needed,
rerun the same SHA and add a repeatable `--step-log <job-id>:<step-number>` for
only the requested steps. Never fetch a complete job log. Do not merge or publish
as part of the watcher and never print credentials.
