# Review report contract

Save one Markdown report per run in ignored `review/`, then update the local
registry. Do not write reports under `openspec/changes/` or anywhere tracked.

## File naming

`review/YYYY-MM-DD_gate-reviewer_review-NN_<scope>.md`

Use the local registry's next unused two-digit number. `scope` is a short
lowercase kebab-case identifier for the reviewed change. Do not overwrite an
earlier report; allocate the next number for reruns.

## Required report shape

```md
# Review gate report: <change>

- Run: <NN>
- Date: <YYYY-MM-DD>
- Reviewer: gate-reviewer
- Model: <actual provider/model or unavailable>
- Change: <slug or exact path>
- HEAD: <supplied commit or unavailable (shell denied; not supplied)>
- Working-tree state: <supplied state or unavailable (shell denied; not supplied)>
- Verdict: findings | no-blockers | incomplete

## Inputs

### Read
- `<path>`

### Not read
- `<path and reason>` or `None`

## Findings

| Finding ID | Rule ID | Severity | Category | Evidence | Recommendation |
|---|---|---|---|---|---|

## Questions

## Verification boundaries

## Staleness inputs

## Boundary

This advisory report is not approval, acceptance, or a decision. The reviewer
did not change tracked files. Tracked tree unchanged by this reviewer: yes.
Report and registry writes are limited to ignored `review/**`. Git working-tree
state was not independently checked unless explicitly supplied above.
```

`Verdict` must be exactly `findings`, `no-blockers`, or `incomplete`. Use
`incomplete` when required inputs were unavailable or skipped, even if findings
were also discovered; include those findings. Use `findings` for a completed
review with one or more findings. Use `no-blockers` only for a completed review
with no findings. None of these verdicts is an approval.

Every finding has:

- a stable ID `RG-<rule-id>-<path-slug>-NN`; reuse the same ID for the same
  issue/path/rule on later runs when practical, and use the suffix only to
  distinguish multiple findings with that same key;
- a checklist rule ID;
- severity `blocker`, `major`, or `minor`;
- category `planned`, `silent-debt`, or `doc-lie`;
- a precise `file:line` or path to command evidence supplied as an input (never
  evidence from a command the reviewer did not run);
- a specific recommendation.

Do not treat an unchecked task as a defect by itself. `planned` denotes declared
future work; `silent-debt` denotes an obligation hidden as though complete;
`doc-lie` denotes a factual claim contradicted by evidence. Do not classify
hypotheses or unverified statements as false solely because no command was run.

## Staleness

List every file read under `Staleness inputs`, including the bundle documents
and applicable project convention files. A change, addition, or removal to any
listed input makes this report stale and requires a complete new run. Do not
use hashes or imply that an input's content was rechecked after the report.

## Registry update

Before writing, read `review/README.md`. If absent, create it from
`review-registry-template.md`. Add one row with No, file, date, reviewer and
object; update the next-number note. Keep both report and registry edits under
`review/**` only.
