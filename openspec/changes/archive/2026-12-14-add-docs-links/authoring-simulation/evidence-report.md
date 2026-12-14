# EVIDENCE_REPORT — Nimbus documentation links

## Scope inspected

- `repository_root`: `openspec/changes/add-docs-links/authoring-simulation/target`
- `include_scope`: `README.md`, `docs/**/*.md`
- `exclude_scope`: `docs/archive/**` — historical snapshots are outside the live
  documentation scope.
- Read and considered:
  - `README.md`;
  - `docs/guide.md`;
  - `docs/tasks/catalog.json`;
  - `docs/specs/catalog.json`;
  - `docs/archive/legacy.md` (only to confirm the declared exclusion).
- Files that could not be inspected: none. Every file in the tree was readable.
- No code was executed during authoring, and nothing was written into the target
  tree.

## Family inventory

| Family ID | Mode | Observed syntax | Real examples | Target catalog | Resolution hypothesis |
|---|---|---|---|---|---|
| `task` | `enabled` | `TASK-{digits}` | `README.md:6` `TASK-12`; `docs/guide.md:5` `TASK-12`; `docs/guide.md:6` `TASK-15`; `docs/guide.md:7` `TASK-99` | `docs/tasks/catalog.json`, `records`, identifier `id` | Exact byte comparison of the captured digits against `record.id`; one match resolves, zero unresolved, more than one ambiguous. |
| `spec` | `enabled` | `SPEC-{digits}` | `README.md:7` `SPEC-8`; `docs/guide.md:8` `SPEC-7`; `docs/guide.md:9` `SPEC-8` | `docs/specs/catalog.json`, `records`, identifier `id` | Same exact rule. `SPEC-7` is expected to be ambiguous because the catalog repeats identifier `7`. |
| `policy` | `detection_only` | `POLICY-{digits}` | `docs/guide.md:10` `POLICY-2026` | none found | No registry or mapping was confirmed, so the family stays detection-only with `family_unconfigured`. |

## Evidence per claim

| # | Source | Lines | Observation | State |
|---|---|---|---|---|
| 1 | `README.md` | 6–7 | Task and specification references appear as `TASK-12` and `SPEC-8`. | `observed` |
| 2 | `docs/guide.md` | 5–7 | The `TASK-<digits>` form repeats three times. | `observed` |
| 3 | `docs/guide.md` | 8–9 | The `SPEC-<digits>` form appears twice. | `observed` |
| 4 | `docs/guide.md` | 10 | The `POLICY-<digits>` form appears once. | `observed` |
| 5 | `docs/tasks/catalog.json` | 1–6 | A `records` array contains string identifiers `12` and `15`. | `observed` |
| 6 | `docs/specs/catalog.json` | 1–7 | A `records` array contains identifier `7` twice and identifier `8` once. | `observed` |
| 7 | `docs/specs/catalog.json` | 3–4 | The repeated identifier `7` suggests ambiguity, but the intent of the duplicate is not documented. | `inferred` |
| 8 | `docs/guide.md` | 10 | No catalog or resolution rule for `POLICY-*` exists anywhere in the inspected tree. | `unknown` |
| 9 | `docs/archive/legacy.md` | 1–3 | A retired `TASK-404` reference exists outside the declared live scope. | `observed` |

Lines refer to the files as read from the target tree; the report keeps paths
relative to `repository_root`.

## Unresolved, ambiguous and unknown cases

- **Unresolved:** `docs/guide.md:7` `TASK-99` — the task catalog has no `99`
  record. Whether this is a real defect or a reference to a not-yet-created task
  is unknown.
- **Ambiguous:** `docs/guide.md:8` `SPEC-7` — the catalog contains two records
  with identifier `7`. Whether the duplicate is intentional is unknown.
- **Detection-only / unknown:** `docs/guide.md:10` `POLICY-2026` — only one
  occurrence was observed, and no registry was found. A single occurrence is not
  treated as a confirmed recurring rule; the family is declared detection-only
  rather than enabled.
- **Excluded:** `docs/archive/legacy.md:3` `TASK-404` — outside the live scope by
  an explicit exclusion.

## Possible false positives and false negatives

- False positives: any `TASK-*` or `SPEC-*` token used in a non-reference sense
  would still be detected. The sample contains no such case, but the patterns do
  not distinguish prose meaning.
- False negatives: different prefixes, casing or separators (for example
  `Task-12` or `TASK_12`) are not detected. This is expected for exact
  `template-v1` matching and is outside the observed inventory.
- The scan is structural only: it does not prove that a resolved identifier
  means what the surrounding prose claims.

## Questions for the human reviewer

1. Are `TASK-*` and `SPEC-*` the intended reference prefixes, or are there other
   forms in documents outside this sample?
2. Is the duplicated identifier `7` in `docs/specs/catalog.json` intentional
   (for ambiguity testing) or a catalog defect to fix?
3. Is `TASK-99` a missing record, a planned task, or a stale reference?
4. Should `POLICY-*` become an enabled family, and if so, which registry and
   identifier field apply? Until then it remains detection-only.
5. Is `docs/archive/**` the correct exclusion, and are there other historical
   directories to exclude?

## Profile fields requiring confirmation before approval

- `metadata.profile_version` — currently `0.1.0-draft`; must be finalized.
- `metadata.id` — currently `nimbus-doc-links`.
- `root.configured_path` — currently `target`, relative to the profile file.
- `source_scope.include_selectors` and `exclude_selectors` — confirm coverage and
  exclusion reason.
- `families[].id`, `mode`, `syntax`, `target_catalog`, `resolution` — confirm
  syntax forms and exact resolution rules.
- `policy` — confirm whether it stays detection-only or gains a verified
  catalog.

The profile stays `draft` with `approval: null` until a human reviewer resolves
these questions and writes an approval record.
