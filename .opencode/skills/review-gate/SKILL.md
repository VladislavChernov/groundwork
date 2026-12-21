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
5. Do not run commands or claim verification that was not supplied as an input.
   Use the exact report shape and write only under `review/`.
6. Save one report and update the local registry using the rules in
   `references/report-contract.md`. Never edit tracked files and never report
   approval, acceptance, or a decision.
