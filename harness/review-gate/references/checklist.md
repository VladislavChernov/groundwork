# Review gate checklist

Apply this checklist to the explicitly selected OpenSpec change bundle. The
canonical convention is [`openspec/project.md`](../../../../openspec/project.md);
when this checklist conflicts with it, `openspec/project.md` wins and the
checklist is stale.

## Rule IDs

| Rule ID | Review question |
|---|---|
| `bundle-required-artifacts` | Are proposal, design, tasks and delta spec present and non-empty? |
| `proposal-scope-and-hypothesis` | Does the proposal explain why, scope, non-goals and a testable hypothesis/verification? |
| `design-behavior-not-stack` | Does design specify behavior and boundaries without an unapproved technology choice? |
| `spec-delta-convention` | Does the delta use ADDED/MODIFIED/REMOVED correctly and English kebab-case requirement IDs? |
| `spec-ears-scenarios` | Are requirements testable and scenarios complete `WHEN` / `THEN` statements? |
| `tasks-verifiable-and-truthful` | Are tasks ordered/verifiable, with `[x]` backed by evidence? Unchecked work is planned, not a defect by itself. |
| `claims-evidence-backed` | Are factual claims supported by accessible file/line or supplied command evidence, and hypotheses distinguished from results? |
| `paths-exist` | Do referenced paths exist, or are future paths explicitly identified as planned? |
| `layer-boundary` | Is harness kept out of checks core, with no core dependency on harness? |
| `public-doc-provenance` | Do public documents avoid private process notes and unrelated provenance? |
| `config-fields-documented` | Are OpenCode V2 frontmatter fields and permission actions documented and used with their documented meanings? |
| `open-questions-explicit` | Are unknowns, assumptions, and unresolved decisions stated rather than guessed? |
| `architecture-context-recorded` | Does the bundle state `Architecture context: unchanged` or reference the architecture SSOT and relevant ADRs, and does it agree with them? |

## Classification rules

- An unchecked task explicitly recorded as future work is `planned`; do not
  report it as a defect solely because its checkbox is open.
- `silent-debt` is for an obligation or missing behavior that is neither
  implemented nor disclosed as planned/limited.
- `doc-lie` is for an objectively false factual claim contradicted by accessible
  file evidence or command output supplied to the review. Do not infer it from
  the absence of an unrun check.
- A `planned` category may describe a genuine scope/contract finding only when
  there is a specific mismatch; otherwise record the planned item in coverage.

Severity is `blocker`, `major`, or `minor`. Use the narrowest justified
severity. Every finding must cite one rule ID and precise `file:line` or the
path of supplied command evidence. Recommend a concrete next action.

Do not run commands, inspect the network, review implementation code, or
interpret a report with no findings as approval. Record all inaccessible or
unread inputs and all verification boundaries.

## Architecture context

Read `docs/architecture.md` as the current architecture SSOT. If the bundle
changes a component, layer, dependency boundary or independent usage mode, also
read the relevant `docs/decisions/*.md`. A bundle that does not change
architecture must explicitly say `Architecture context: unchanged`; absence of
an ADR is not a finding in that case. Missing context or contradiction with the
SSOT is a finding under `architecture-context-recorded`.
