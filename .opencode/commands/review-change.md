---
description: Run an explicit advisory review of one OpenSpec change bundle
agent: gate-reviewer
---

Review exactly this change slug or bundle path: `$ARGUMENTS`.

Load the `review-gate` skill and follow its checklist and report contract. If
the argument is empty, missing, outside this workspace, or does not resolve to
one bundle, report the usage or resolution error and stop without guessing or
asking an interactive question. Never review a different bundle. Save a valid
report and update the local registry only under `review/`.
