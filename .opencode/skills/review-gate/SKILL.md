---
name: review-gate
description: Review one explicitly selected OpenSpec change bundle and save a read-only advisory report
---

# Review gate workflow

This skill is used only when the user explicitly invokes `/review-change`.
Never start a review for another task or infer that one was requested.

1. Read `references/checklist.md` and `references/report-contract.md`.
2. Resolve only the exact slug or workspace-local bundle path supplied by the
   command. A missing or unknown target gets a concise usage/error response and
   no review; do not guess, browse outside the workspace, or ask a question.
3. Read the bundle's available proposal, design, tasks and delta specs. Read
   `openspec/project.md` as the canonical project convention. List actual files
   read and files not read. Review only documentation contract, not code quality.
4. Apply checklist rules. Treat `[ ]` tasks as planned work, never as defects
   merely because they are unchecked. Classify real findings as `planned`,
   `silent-debt`, or `doc-lie` using the contract.
5. Do not run commands or claim verification that is not present in the input.
   HEAD and working-tree state must be supplied evidence; otherwise write
   `unavailable (shell denied; not supplied)`. Model must be the actual model ID
   if visible, otherwise `unavailable`.
6. Read `review/README.md` to allocate its next unused two-digit number. If it
   does not exist, initialize it from
   `references/review-registry-template.md` with next number `01`. Save the
   report as `review/YYYY-MM-DD_gate-reviewer_review-NN_<scope>.md`, then update
   the registry. Edit no files outside `review/**`.
7. Return the report path and verdict. The verdict is exactly `findings`,
   `no-blockers`, or `incomplete`; it is never approval or acceptance.

If required inputs could not be read, use `incomplete` and disclose the limits.
If review completes with findings, use `findings`; if it completes with none,
use `no-blockers`. Do not suppress findings because review is incomplete.
