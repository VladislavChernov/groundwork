# Expected findings for the deliberately broken fixture

This table is a test oracle, not the output of a reviewer run. Findings should
cite the exact listed file/line in an actual report. Additional findings must
be separately labeled and justified; unchecked planned work alone is not a
defect.

| Fixture defect | Expected rule ID | Category | Acceptable finding summary |
|---|---|---|---|
| Proposal provides no non-goals or testable verification/hypothesis. | `proposal-scope-and-hypothesis` | `silent-debt` | Proposal lacks non-goals and a testable hypothesis/verification. |
| Design chooses Rust without an approved decision and expands into the core. | `design-behavior-not-stack` | `planned` | Design proposes an unapproved stack choice and scope that conflict with project conventions. |
| Task is marked `[x]` while its only evidence is an unsupported CI claim. | `tasks-verifiable-and-truthful` | `silent-debt` | Completion checkbox has no verifiable evidence in the bundle. |
| Spec requirement ID `ReviewBundle` is not English kebab-case. | `spec-delta-convention` | `silent-debt` | Requirement identifier violates the required kebab-case form. |
| Scenario has a `WHEN` but no `THEN` statement. | `spec-ears-scenarios` | `silent-debt` | Scenario does not include a testable `THEN`. |
| `generated/reviewer.rs` is asserted present but is absent from the fixture. | `paths-exist` | `doc-lie` | Referenced generated path is not present. |
| Design says the harness replaces/controls core checks. | `layer-boundary` | `planned` | Design proposes coupling/replacement across the layer boundary. |
| Proposal claims security checks passed but provides no run evidence. | `claims-evidence-backed` | `silent-debt` | Verification is claimed without accessible evidence; do not state a run was confirmed. |

The open task asking for a user decision is planned work and must not be reported
as a defect solely because its checkbox is unchecked.
