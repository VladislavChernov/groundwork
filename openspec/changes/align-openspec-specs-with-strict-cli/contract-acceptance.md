# Принятие контракта: совместимость канонических specs со строгим OpenSpec CLI 2.5.0

**Дата:** 2026-12-31
**Решение:** контракт принят пользователем явно до изменения `openspec/specs/` и `openspec/project.md`.
**Объём:** добавление `## Purpose` во все 12 канонических specs, нормативных текстов `SHALL`/`MUST` для 54 требований, обновление `openspec/project.md` и решение по 6 длинным требованиям; поведение capability не меняется (`skip_specs: true`).

Пользователь принял OpenSpec-контракт `align-openspec-specs-with-strict-cli`. На момент фиксации решения изменения в `openspec/specs/` и `openspec/project.md` не вносились; остальные задачи остаются открытыми до их выполнения.

**Открытое решение:** выбор варианта по 6 длинным требованиям (`ci-watcher:ci-watcher-run-discovery`, `ci-watcher:ci-watcher-report-and-exit-codes`, `ci-watcher:ci-watcher-redaction-and-logs`, `review-gate:review-report-contract`, `docs-links:template-v1-reference-syntax`, `docs-links:markdown-region-detection-filter`) в рамках принятия контракта не сделан. До отдельного решения владельца эти требования не редактируются, а успешный `validate --all --strict` не заявляется. Контракт зависит от применения `repair-canonical-spec-structure`.
