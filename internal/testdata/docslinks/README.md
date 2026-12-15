# `docs.links` synthetic fixture

This tree is neutral test data for the `docs.links` slice. Every family
identifier, syntax form, selector and catalog path is fixture data. None of it
is a core default or a closed enum.

The expected JSON results follow `internal/contract`. Profile syntax, target
catalogs and resolution rules use the frozen v1 formats described in
`docs/profile-schema.md` and `docs/docs-links.md`.

## Layout

| Path | Purpose |
|---|---|
| `clean/` | Approved profile and a clean control. Only resolvable references inside the declared scope. |
| `findings/` | Approved profile whose complete scan produces unresolved, ambiguous, disabled and detection-only findings. |
| `token-boundary/` | Approved opt-in boundary/case-folding profile covering enabled, disabled and detection-only families. |
| `markdown-source-types/` | Approved profile proving that fenced and same-line inline code regions are skipped for `markdown` sources. |
| `cases/` | Preflight cases: draft, invalid profiles, missing approval, stale bindings and re-approval after edit. |
| `manifest.json` | Index of every case and the expected result file used by fixture tests. |

The `clean/` and `findings/` roots contain a root-relative profile, source
documents, catalogs and an excluded `docs/archive/**` document. The
`token-boundary/` root demonstrates custom detection settings without changing
the result contract. Each expected result is a complete `contract.Result`
document with all fields present.

## Profile-defined families

| Family | Mode | Fixture syntax | Role |
|---|---|---|---|
| `requirement` | `enabled` | `REQ-{digits}` | Resolved and unresolved cases, catalog `docs/requirements/catalog.json`. |
| `decision` | `enabled` | `RFC-{digits}` | Resolved, unresolved and duplicate-target ambiguity, catalog `docs/decisions/catalog.json`. |
| `appendix` | `disabled` | `APP-{digits}` | Detection stays active; result is unscanned with `family_disabled`. |
| `glossary` | `detection_only` | `TERM-{slug}` | Syntax is declared without a resolver; result is unscanned with `family_unconfigured`. |
| `digit-ref`, `slug-ref` | `enabled` | `REF-{digits}`, `SLUG-{slug}` | Boundary and ASCII detection folding; exact catalog comparison is preserved. |
| `off-ref` | `disabled` | `OFF-{digits}` | Boundary-filtered detection; partial candidate is omitted. |
| `note-ref` | `detection_only` | `NOTE-{slug}!` | ASCII-folded and boundary-filtered detection; partial candidate is omitted. |

The two enabled families use different identifiers, patterns and catalogs. This
satisfies the "at least two profile-defined families" fixture requirement
without relying on any project-specific syntax, paths or identifiers.

## Expected outcomes

| Case | Exit | Status | Key expectation |
|---|---|---|---|
| `clean` | 0 | `clean` | Scanned scope fully processed; excluded archive ignored. |
| `findings` | 1 | `findings` | 3 resolved, 2 unresolved, 1 ambiguous, 2 unscanned, 5 findings. |
| `token_boundary_case_folding` | 1 | `findings` | 5 references detected; raw/capture case is preserved, and lowercase `mixed` stays unresolved against catalog `MiXeD`. |
| `draft` | 2 | `error` | `profile_not_approved`, no findings, `scan_complete: false`. |
| `invalid_duplicate_family` | 2 | `error` | `invalid_profile`. |
| `invalid_enabled_without_resolution` | 2 | `error` | `invalid_profile`. |
| `approval_missing` | 2 | `error` | `profile_not_approved`. |
| `approval_stale_version` | 2 | `error` | `profile_approval_stale`. |
| `approval_stale_scope` | 2 | `error` | `profile_approval_stale`. |
| `approval_stale_family` | 2 | `error` | `profile_approval_stale`. |
| `reapproved_after_edit` | 0 | `clean` | New version and bindings are consistent, so scanning is allowed. |
| `markdown_source_types` | 0 | `clean` | Candidates inside fenced and inline code are filtered before family mode processing. |
| `invalid_source_type` | 2 | `error` | Explicit `null` source_types is `invalid_profile`. |
| `source_type_no_match` | 2 | `error` | An unmatched source type selector is `invalid_configuration` with its selector. |
| `source_type_stale_approval` | 2 | `error` | Adding source_types without refreshed approval is `profile_approval_stale`. |

## Fixture-local conventions

These are helpers for keeping the data coherent:

- `family_binding.syntax`, `target_catalog` and `resolution` store the profile
  loader's canonical compact-JSON fingerprint of the corresponding family
  payloads. The fixture profiles must match that representation exactly; it is
  an implementation-side structural fingerprint, not a new profile grammar.
- `expected_references.json` records the fixture's intended per-reference
  detection and resolution outcomes, exercised by the pipeline tests.
- The readable strings such as `REQ-{digits}` and `path#records[id]` are the
  profile payloads and the stable finding target format.

## Fixture pipeline harness

`internal/fixtures/docslinks` runs the production pipeline in
`internal/checks/docslinks` over these fixture cases. The production compiler
implements `template-v1` reference expressions and `records` catalogs generically;
fixture profiles do not add project-specific syntax to production packages. The
manifest and expected result files remain the fixture contract for these cases.
