# Строгая инвентаризация OpenSpec CLI 2.5.0

**Дата:** 2026-12-31
**Объект:** 12 канонических спецификаций `openspec/specs/*/spec.md` на `HEAD` `4c10b5e` (ветка `review-roadmap-2026-12-30`, 3 активных change bundle на момент снятия инвентаризации).
**Инструмент:** OpenSpec CLI `2.5.0` через portable Node `v26.15.1`, `OPENSPEC_TELEMETRY=0`.
**Метод:** временный detached worktree вне рабочей ветки; во все 12 specs временно добавлен `## Purpose` длиннее 50 символов (сам по себе он не является частью предлагаемой правки); выполнено `validate --all --strict --json`. Рабочие specs не изменялись. Временный placeholder `Purpose` позже заменяется содержательными черновиками из `design.md`.

**Базовое состояние до временного `Purpose`:** `3 passed, 12 failed (15 items)`: 3 активных bundle проходят (`skip_specs: true`), все 12 канонических specs падают с единственной ошибкой `Spec must have a Purpose section`.

**После временного `Purpose`:** `7 passed, 8 failed (15 items)`; всего **66 ошибок и 7 предупреждений** в 8 спецификациях. Проходят 3 bundle и 4 спецификации: `harness-bootstrap`, `harness-docs-links-setup`, `harness-release`, `self-check`.

Номера строк ниже указаны по `HEAD` `4c10b5e` до структурных исправлений. После удаления двух строк в `docs-links` номера требований начиная с `source-type-boundary` сдвигаются на −2; идентификаторы требований не меняются.

## Сводка по спецификациям (после временного Purpose)

| Спецификация | Ошибки | Предупреждения | Характер |
|---|---:|---:|---|
| `adr-status` | 12 | 1 | MUST в тексте требований; RFC 2119 warning |
| `agents-static` | 9 | 0 | MUST в тексте требований |
| `ci-watcher` | 0 | 3 | слишком длинный текст требований |
| `docs-asbuilt` | 11 | 0 | структурный дефект (нет текста требований) |
| `docs-consistency` | 12 | 0 | MUST в тексте требований |
| `docs-freshness` | 10 | 0 | MUST в тексте требований |
| `docs-links` | 12 | 2 | 3 структурные ошибки + 9 MUST; 1 длинный текст + 1 RFC warning |
| `review-gate` | 0 | 1 | слишком длинный текст требования |
| **Итого** | **66** | **7** | |

## Полный перечень ошибок и предупреждений

### `adr-status` — 12 ошибок, 1 предупреждение

| Требование (строка) | Уровень | Сообщение CLI |
|---|---|---|
| `explicit-project-config` (12) | ERROR | must contain SHALL or MUST |
| `exact-declared-paths` (174) | ERROR | must contain SHALL or MUST |
| `root-selection-and-preflight` (198) | ERROR | must contain SHALL or MUST |
| `adr-status-line-and-vocabulary` (235) | ERROR | must contain SHALL or MUST |
| `superseded-by-line-contract` (301) | ERROR | must contain SHALL or MUST |
| `supersession-graph-and-findings` (357) | WARNING | should contain SHALL or MUST (RFC 2119) |
| `registry-structure-parsing` (439) | ERROR | must contain SHALL or MUST |
| `registry-consistency-checking` (514) | ERROR | must contain SHALL or MUST |
| `status-claim-checking` (586) | ERROR | must contain SHALL or MUST |
| `preflight-error-mapping` (630) | ERROR | must contain SHALL or MUST |
| `stable-json-result` (716) | ERROR | must contain SHALL or MUST |
| `exit-codes` (828) | ERROR | must contain SHALL or MUST |
| `isolation-and-read-only` (916) | ERROR | must contain SHALL or MUST |

### `agents-static` — 9 ошибок

| Требование (строка) | Уровень | Сообщение CLI |
|---|---|---|
| `explicit-project-config` (10) | ERROR | must contain SHALL or MUST |
| `root-selection-and-preflight` (110) | ERROR | must contain SHALL or MUST |
| `managed-block-detection` (169) | ERROR | must contain SHALL or MUST |
| `canonical-block-comparison` (226) | ERROR | must contain SHALL or MUST |
| `declared-references-existence` (269) | ERROR | must contain SHALL or MUST |
| `preflight-error-mapping` (317) | ERROR | must contain SHALL or MUST |
| `stable-json-result` (368) | ERROR | must contain SHALL or MUST |
| `exit-codes` (441) | ERROR | must contain SHALL or MUST |
| `isolation-and-read-only` (519) | ERROR | must contain SHALL or MUST |

### `ci-watcher` — 3 предупреждения

| Требование (строка) | Уровень | Сообщение CLI |
|---|---|---|
| `ci-watcher-run-discovery` (85) | WARNING | Requirement text is very long (>500 characters) |
| `ci-watcher-report-and-exit-codes` (222) | WARNING | Requirement text is very long (>500 characters) |
| `ci-watcher-redaction-and-logs` (256) | WARNING | Requirement text is very long (>500 characters) |

### `docs-asbuilt` — 11 ошибок (структурный контракт `repair-canonical-spec-structure`)

| Требование (строка) | Уровень | Сообщение CLI |
|---|---|---|
| `explicit-project-config` (13) | ERROR | must contain SHALL or MUST |
| `exact-declared-paths` (123) | ERROR | must contain SHALL or MUST |
| `root-selection-and-preflight` (137) | ERROR | must contain SHALL or MUST |
| `asbuilt-reference-extraction` (184) | ERROR | must contain SHALL or MUST |
| `target-normalization-and-existence` (252) | ERROR | must contain SHALL or MUST |
| `line-range-validity` (313) | ERROR | must contain SHALL or MUST |
| `preflight-error-mapping` (344) | ERROR | must contain SHALL or MUST |
| `stable-json-result` (401) | ERROR | must contain SHALL or MUST |
| `exit-codes` (482) | ERROR | must contain SHALL or MUST |
| `output-overwrite-protection` (556) | ERROR | must contain SHALL or MUST |
| `isolation-and-read-only` (601) | ERROR | must contain SHALL or MUST |

### `docs-consistency` — 12 ошибок

| Требование (строка) | Уровень | Сообщение CLI |
|---|---|---|
| `explicit-project-config` (12) | ERROR | must contain SHALL or MUST |
| `source-scope-selector-syntax` (105) | ERROR | must contain SHALL or MUST |
| `exceptions-config-contract` (168) | ERROR | must contain SHALL or MUST |
| `root-selection-and-preflight` (198) | ERROR | must contain SHALL or MUST |
| `source-scope-resolution` (234) | ERROR | must contain SHALL or MUST |
| `retired-term-matching` (317) | ERROR | must contain SHALL or MUST |
| `probe-meta-guard` (385) | ERROR | must contain SHALL or MUST |
| `exceptions-and-unused-detection` (422) | ERROR | must contain SHALL or MUST |
| `preflight-error-mapping` (462) | ERROR | must contain SHALL or MUST |
| `stable-json-result` (533) | ERROR | must contain SHALL or MUST |
| `exit-codes` (632) | ERROR | must contain SHALL or MUST |
| `isolation-and-read-only` (713) | ERROR | must contain SHALL or MUST |

### `docs-freshness` — 10 ошибок

| Требование (строка) | Уровень | Сообщение CLI |
|---|---|---|
| `explicit-project-config` (12) | ERROR | must contain SHALL or MUST |
| `exact-declared-paths` (154) | ERROR | must contain SHALL or MUST |
| `root-selection-and-preflight` (176) | ERROR | must contain SHALL or MUST |
| `source-value-kinds` (213) | ERROR | must contain SHALL or MUST |
| `header-claim-checking` (276) | ERROR | must contain SHALL or MUST |
| `navigation-table-checking` (317) | ERROR | must contain SHALL or MUST |
| `preflight-error-mapping` (455) | ERROR | must contain SHALL or MUST |
| `stable-json-result` (529) | ERROR | must contain SHALL or MUST |
| `exit-codes` (618) | ERROR | must contain SHALL or MUST |
| `isolation-and-read-only` (702) | ERROR | must contain SHALL or MUST |

### `docs-links` — 12 ошибок, 2 предупреждения

| Объект (строка) | Уровень | Сообщение CLI |
|---|---|---|
| delta-заголовок `## ADDED Requirements` (946) | ERROR | Main spec contains delta header; truncated `## Requirements` section |
| `### Requirement: source-type-boundary` (948) | ERROR | Requirement header appears outside the main `## Requirements` section |
| `### Requirement: markdown-region-detection-filter` (1047) | ERROR | Requirement header appears outside the main `## Requirements` section |
| `machine-readable-profile-input` (35) | ERROR | must contain SHALL or MUST |
| `optional-llm-profile-authoring` (332) | ERROR | must contain SHALL or MUST |
| `root-selection` (357) | ERROR | must contain SHALL or MUST |
| `configurable-source-scope` (417) | ERROR | must contain SHALL or MUST |
| `profile-defined-family-model` (487) | ERROR | must contain SHALL or MUST |
| `profile-defined-reference-resolution` (546) | WARNING | should contain SHALL or MUST (RFC 2119) |
| `coverage-accounting` (597) | ERROR | must contain SHALL or MUST |
| `stable-json-result` (615) | ERROR | must contain SHALL or MUST |
| `exit-codes` (735) | ERROR | must contain SHALL or MUST |
| `semantic-limits-and-portability` (859) | ERROR | must contain SHALL or MUST |
| `template-v1-reference-syntax` (136) | WARNING | Requirement text is very long (>500 characters) |

### `review-gate` — 1 предупреждение

| Требование (строка) | Уровень | Сообщение CLI |
|---|---|---|
| `review-report-contract` (76) | WARNING | Requirement text is very long (>500 characters) |

## Состояние после `repair-canonical-spec-structure`

Проверено во временной detached-копии с временным `Purpose` и черновиками из `repair-canonical-spec-structure/design.md`:

- `docs-asbuilt`: **0 ошибок, 0 предупреждений** — проходит `validate --type spec --strict`.
- `docs-links`: 3 структурные ошибки исчезают (delta-заголовок и два требования вне `## Requirements`), остаются **9 ошибок** `must contain SHALL or MUST` и **3 предупреждения**:
  - `template-v1-reference-syntax` (строка 136) — слишком длинный текст;
  - `profile-defined-reference-resolution` (строка 546) — RFC 2119 warning;
  - `markdown-region-detection-filter` (строка 1047 до удаления заголовка) — слишком длинный текст (533 символа), предупреждение появляется только после того, как требование становится видимым парсеру.

Итого после структурного исправления остаётся **52 ошибки и 8 предупреждений** в 7 спецификациях:

| Спецификация | Ошибки MUST | RFC 2119 warning | Длина (>500) | Итого затронутых требований |
|---|---:|---:|---:|---:|
| `adr-status` | 12 | 1 | 0 | 13 |
| `agents-static` | 9 | 0 | 0 | 9 |
| `ci-watcher` | 0 | 0 | 3 | 3 |
| `docs-consistency` | 12 | 0 | 0 | 12 |
| `docs-freshness` | 10 | 0 | 0 | 10 |
| `docs-links` | 9 | 1 | 2 | 12 |
| `review-gate` | 0 | 0 | 1 | 1 |
| **Итого** | **52** | **2** | **6** | **60** |

Из них 54 требования требуют добавления `SHALL`/`MUST` в текст (52 ошибки + 2 RFC 2119 warning: `adr-status:supersession-graph-and-findings` и `docs-links:profile-defined-reference-resolution`). Шесть требований с предупреждением о длине требуют отдельного решения владельца (см. `design.md`). Пять спецификаций проходят strict (`docs-asbuilt`, `harness-bootstrap`, `harness-docs-links-setup`, `harness-release`, `self-check`); вместе с 3 активными bundle на момент инвентаризации это `8 passed, 7 failed (15 items)` — при условии временного `Purpose` и применённого структурного исправления.

## Ограничения инвентаризации

- Инвентаризация измеряет только формат/структуру канонических specs в OpenSpec CLI `2.5.0`; смысловая корректность требований и сценариев ею не проверяется.
- `validate --archived --strict` (`18 passed, 0 failed` по данным handoff) проверяет архивные bundle, а не канонические specs, и не отменяет эти ошибки.
- Инвентаризация не изменяет рабочие specs; `repair-canonical-spec-structure` и данный контракт остаются предложениями до явного принятия.

## Применённое решение и итог (2026-12-31)

Инвентаризация выше сохранена как снимок до исправлений (`HEAD` `4c10b5e`). После принятия владельцем обоих контрактов и применения изменений:

- 6 длинных требований разделены на 13 по варианту 2 (таблица в `contract-acceptance.md`, раздел 3 `design.md`):
  - `ci-watcher:ci-watcher-run-discovery` → `ci-watcher-run-discovery`, `ci-watcher-run-pagination`;
  - `ci-watcher:ci-watcher-report-and-exit-codes` → `ci-watcher-report-schema`, `ci-watcher-report-exit-codes`;
  - `ci-watcher:ci-watcher-redaction-and-logs` → `ci-watcher-redaction`, `ci-watcher-log-download-policy`;
  - `review-gate:review-report-contract` → `review-report-fields`, `review-report-verdict-and-findings`;
  - `docs-links:template-v1-reference-syntax` → `template-v1-syntax-grammar`, `template-v1-boundary`, `template-v1-case-folding`;
  - `docs-links:markdown-region-detection-filter` → `markdown-region-filtering`, `markdown-region-scope-and-preservation`.
- Во все 12 specs добавлен `## Purpose`; нормативные тексты добавлены в 54 требования; в `docs-asbuilt` восстановлены 11 текстов, в `docs-links` удалён delta-заголовок; `openspec/project.md` дополнен абзацем о формате CLI 2.5.0.
- Итоговая проверка: `validate --all --strict --json` — `21 passed, 0 failed`, 0 ошибок и предупреждений (9 change bundles + 12 specs); `validate --archived --strict` — `18 passed, 0 failed`; сценарии сохранены побайтно (486); требования 147 → 154; `git diff --check` чистый; изменённые файлы — UTF-8 без BOM и LF.
- Старые ID из этого снимка остаются только в исторических разделах handoff, архивных bundle и данной инвентаризации; в канонических specs используются новые ID (кроме `ci-watcher-run-discovery`, сохранённого за одним из новых требований).
