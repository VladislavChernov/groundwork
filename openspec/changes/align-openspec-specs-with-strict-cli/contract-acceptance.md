# Принятие контракта: совместимость канонических specs со строгим OpenSpec CLI 2.5.0

**Дата:** 2026-12-31
**Решение:** контракт принят пользователем явно до изменения `openspec/specs/` и `openspec/project.md`.
**Объём:** добавление `## Purpose` во все 12 канонических specs, нормативных текстов `SHALL`/`MUST` для 54 требований, обновление `openspec/project.md` и решение по 6 длинным требованиям; поведение capability не меняется (`skip_specs: true`).

Пользователь принял OpenSpec-контракт `align-openspec-specs-with-strict-cli`. На момент фиксации решения изменения в `openspec/specs/` и `openspec/project.md` не вносились; остальные задачи остаются открытыми до их выполнения.

**Решение по 6 длинным требованиям (2026-12-31):** пользователь выбрал вариант 2 — разделить каждое длинное требование на несколько требований с новыми идентификаторами (новые ID назначены ассистентом), сохранив нормативные условия и все сценарии без изменения их текста. Применённые разделения:

| Старый ID | Новые ID | Сценариев |
|---|---|---|
| `ci-watcher:ci-watcher-run-discovery` | `ci-watcher-run-discovery`, `ci-watcher-run-pagination` | 6 → 6 |
| `ci-watcher:ci-watcher-report-and-exit-codes` | `ci-watcher-report-schema`, `ci-watcher-report-exit-codes` | 3 → 3 |
| `ci-watcher:ci-watcher-redaction-and-logs` | `ci-watcher-redaction`, `ci-watcher-log-download-policy` | 3 → 3 |
| `review-gate:review-report-contract` | `review-report-fields`, `review-report-verdict-and-findings` | 3 → 3 |
| `docs-links:template-v1-reference-syntax` | `template-v1-syntax-grammar`, `template-v1-boundary`, `template-v1-case-folding` | 10 → 10 |
| `docs-links:markdown-region-detection-filter` | `markdown-region-filtering`, `markdown-region-scope-and-preservation` | 7 → 7 |

ID `ci-watcher-run-discovery` сохранён у одного из новых требований; остальные старые ID длинных требований больше не используются как заголовки требований в канонических specs и сохраняются только в исторических разделах handoff, архивных bundle и исходной инвентаризации `strict-inventory.md`.

Применение выполнено вместе с `repair-canonical-spec-structure` (сначала структурное исправление, затем эта миграция) и зафиксировано в `validate --all --strict --json` — `21 passed, 0 failed`, 0 замечаний.
