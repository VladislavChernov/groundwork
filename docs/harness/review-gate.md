# Review gate

Review gate is an optional, explicitly requested advisory review of one OpenSpec
change bundle. Start it with:

```text
/review-change <slug-or-path>
```

Use a change slug such as `add-docs-links`, or a path to exactly one bundle
inside the workspace. An empty, missing, or out-of-workspace target is reported
and not guessed. Review is never started automatically for other prompts or
tasks.

## Reviewer and permissions

The OpenCode V2 `gate-reviewer` subagent follows the `review-gate` skill and its
fixed checklist. Its permissions deny actions by default, then allow reading,
`glob`, `grep`, loading only `review-gate`, and editing only `review/**`.
All other edits, shell, web fetch/search, subagent launch, interactive question,
and external-directory access are denied. The reviewer does not run project
checks or inspect implementation code.

The short root `AGENTS.md` reminder only points users to the explicit command;
it does not automatically invoke a review.

## Reports and local registry

Reports and their number registry are local process files in `review/`, which is
ignored by Git. The registry format is copied from
`.opencode/skills/review-gate/references/review-registry-template.md`.
Report names use:

```text
review/YYYY-MM-DD_gate-reviewer_review-NN_<scope>.md
```

Each report records its run number, date, reviewer/model, change, HEAD and
working-tree state (or explicitly says when those values were not supplied),
inputs read/not read, verdict, findings, questions, verification boundaries,
staleness inputs, and a boundary statement. Findings have stable IDs, checklist
rule IDs, severity, category (`planned`, `silent-debt`, or `doc-lie`), precise
file/line or supplied command evidence, and a recommendation.

Unfinished `[ ]` tasks are not defects by themselves. Declared future work is
distinguished from undisclosed debt and factual claims contradicted by evidence.
The reviewer does not run commands, so it cannot claim a test or Git status was
checked unless that evidence was provided as an input. Tracked-tree immutability
is enforced by its edit permission boundary; a separate Git status check is
needed to independently verify working-tree state.

Verdicts are `findings`, `no-blockers`, or `incomplete`. None is approval,
acceptance, or a decision. A report becomes stale if any listed input changes,
is added, or is removed; rerun the complete review rather than relying on a
partial update.

## Fixture and verification status

The deliberately broken fixture and expected finding map live under
`docs/harness/fixtures/review-gate/`, not among active OpenSpec changes. They
define an experiment, not evidence that the reviewer has passed it. Real
slash-command runs on the fixture and existing bundles, including permission
denial probes, must be recorded before claiming the gate meets its thresholds.
