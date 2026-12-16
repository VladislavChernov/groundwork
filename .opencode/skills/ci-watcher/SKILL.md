---
name: ci-watcher
description: Deterministically monitor the verify workflow for the current PR commit
---

# CI watcher

Whenever a task, decision, merge or delivery depends on CI, this skill is
mandatory. After pushing a branch with an open PR, obtain the pushed SHA and
run `/ci-watch --Repository owner/name --PullRequest <number> --Sha <sha>`
before claiming CI success or attempting merge.

The command selects the `pull_request` run for the exact SHA and waits for all
jobs declared by `scripts/ci-watch.ps1`. A missing run, missing job, timeout,
cancellation or non-success conclusion is a failure state. Failed job logs may
be downloaded only to the explicitly supplied log directory.

The optional pre-push hook starts the same watcher in the background and writes
reports to `.git/ci-watch/`. It cannot gate `git push`, so always run `/ci-watch`
synchronously before claiming success or merging.

Never print or commit the GitHub credential. Never merge as part of the watcher.
