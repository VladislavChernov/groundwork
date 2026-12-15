---
description: Wait for the deterministic GitHub Actions verify run for a PR
---

Run the repository watcher:

```text
powershell -NoProfile -File scripts/ci-watch.ps1 $ARGUMENTS
```

Required arguments are `-Repository owner/name -PullRequest <number> -Sha <sha>`.
Use the command after a push and before merge. Do not treat timeout, cancelled,
missing or failed jobs as success. When the result is failure, inspect the
reported failed job URLs and downloaded logs before changing code.
