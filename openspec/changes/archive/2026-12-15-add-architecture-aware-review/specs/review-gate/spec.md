# Delta: architecture-aware review gate

## MODIFIED Requirements

### Requirement: review-checklist-coverage

Skill MUST предоставлять фиксированный checklist со стабильными kebab-case
rule IDs для обязательных файлов, proposal scope/hypothesis, design, delta/EARS,
tasks, claims/evidence, paths, layer boundary, public docs, documented V2 fields,
explicit open questions и architecture context. При конфликте
`openspec/project.md` является каноническим источником.

#### Scenario: Reviewer оценивает architecture context

**WHEN** reviewer применяет checklist к bundle

**THEN** findings MUST учитывать rule `architecture-context-recorded`, а
architecture SSOT и релевантные ADR MUST входить в staleness inputs, если они
прочитаны.

## ADDED Requirements

### Requirement: architecture-context-recorded

Каждый bundle MUST явно указывать `Architecture context: unchanged` либо ссылаться
на `docs/architecture.md` и релевантные ADR, если он вводит новый компонент,
слой, dependency boundary или вариант независимого использования.

#### Scenario: Архитектура не меняется

**WHEN** bundle не вводит новую архитектурную границу и содержит
`Architecture context: unchanged`

**THEN** reviewer MUST NOT создавать finding только из-за отсутствия ADR

**AND** MUST проверить, что scope действительно не меняет architecture SSOT.

#### Scenario: Архитектура затрагивается

**WHEN** bundle добавляет компонент, слой, dependency boundary или новый вариант
независимого использования

**THEN** proposal/design MUST ссылаться на architecture SSOT и релевантное
решение в `docs/decisions/`, либо reviewer MUST создать finding
`architecture-context-recorded`.

#### Scenario: Proposed design противоречит SSOT

**WHEN** proposal/design предлагает границу, которая противоречит прочитанному
architecture SSOT

**THEN** reviewer MUST создать finding с точными file/line evidence и вопросом к
человеку, не принимая архитектурное решение автоматически.
