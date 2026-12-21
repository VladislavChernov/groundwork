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
failure/cancelled/timeout; `2` error). On failure, inspect the failed job URLs;
logs are downloaded only for non-successful jobs when a non-empty `logs_dir` is
configured or `--logs-dir <dir>` is passed explicitly. Do not merge or publish
as part of the watcher and never print credentials.
