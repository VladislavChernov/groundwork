# Предложение: восстановить структуру канонических docs-links и docs-asbuilt

**Статус:** контракт принят пользователем 2026-12-31; структурные исправления внесены в `openspec/specs/`.
**Дата:** 2026-12-31
**Основание:** структурные дефекты канонических specs воспроизводятся строгой валидацией; проверяемые факты и исправления описаны в этом bundle и в `../align-openspec-specs-with-strict-cli/strict-inventory.md`.

## Проблема

Независимая проверка выявила два подтверждённых структурных дефекта канонических спецификаций, не являющихся следствием выбора версии CLI:

1. **`openspec/specs/docs-links/spec.md`.** На строке 946 внутри канонической спецификации находится delta-заголовок `## ADDED Requirements`. Из-за него требования `source-type-boundary` (строка 948) и `markdown-region-detection-filter` (строка 1047) формально находятся вне раздела `## Requirements` и не видны парсеру OpenSpec. Это подтверждено выводом CLI после снятия блокирующей ошибки `Purpose`. (Примечание от 2026-12-31: после применения этого контракта и разделения длинного требования в `align-openspec-specs-with-strict-cli` бывший `markdown-region-detection-filter` представлен требованиями `markdown-region-filtering` и `markdown-region-scope-and-preservation`.)
2. **`openspec/specs/docs-asbuilt/spec.md`.** В канонической спецификации 13 требований и 45 сценариев, но у 11 требований после `### Requirement:` сразу идёт `#### Scenario:` без текста требования: `explicit-project-config`, `exact-declared-paths`, `root-selection-and-preflight`, `asbuilt-reference-extraction`, `target-normalization-and-existence`, `line-range-validity`, `preflight-error-mapping`, `stable-json-result`, `exit-codes`, `output-overwrite-protection`, `isolation-and-read-only`. Тот же дефект воспроизводится в исходном активном bundle PR #51 на `bde4ff1` и в архивированной delta.

## Область

Исправить только структуру двух файлов, не меняя принятое поведение и существующие сценарии:

1. В `openspec/specs/docs-links/spec.md` удалить строку `## ADDED Requirements` (и разделяющую пустую строку) перед `### Requirement: source-type-boundary`, чтобы оба ранее скрытых требования вошли в существующий раздел `## Requirements`. Текст требований и сценариев не менять.
2. В `openspec/specs/docs-asbuilt/spec.md` добавить перед первым сценарием каждого из 11 требований нормативный текст требования с `MUST`, сохраняющий уже принятые сценарии. Точные черновики приведены в `design.md`; сценарии, идентификаторы и порядок требований не менять.

## Не входит

- Добавление `## Purpose` и других изменений для соответствия OpenSpec CLI `2.5.0 --all --strict` — это отдельный контракт `align-openspec-specs-with-strict-cli`.
- Изменение поведения, сценариев, идентификаторов или состава требований.
- Правка кода, roadmap, исходного отчёта или архива PR #51.

## Проверка гипотезы

После принятия контракта проверить diff: в `docs-links` изменён только удалённый delta-заголовок и пустая строка, все 21 требование находятся под `## Requirements`; в `docs-asbuilt` добавлены только 11 текстов требований, 45 сценариев не изменены. Проверить на временной копии с добавленным `Purpose`, что `docs-asbuilt` проходит строгую валидацию, а в `docs-links` исчезают ошибки delta-заголовка и требований вне `## Requirements`. Выполнить `validate repair-canonical-spec-structure --strict` и `git diff --check`.
