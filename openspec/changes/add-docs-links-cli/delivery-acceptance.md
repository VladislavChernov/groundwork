# Приёмка поставки: `docs.links` v0.1

**Дата:** 2026-12-12
**Решение:** поставка принята пользователем
**Архивирование:** отложено отдельным решением пользователя

## Что принято

Пользователь принял поставку v0.1 в объёме:

- production pipeline `internal/checks/docslinks` (preflight, root precedence и
  discovery, scope, чтение sources, engine, contract result);
- `template-v1` syntax, `records` catalogs и exact resolution;
- CLI `groundwork docs.links` с `--profile`, `--root`, `--output`, `--pretty`,
  а также `version` и `help`;
- синтетическая фикстура с approved/draft/approval-stale случаями;
- optional LLM authoring simulation в
  [`../add-docs-links/authoring-simulation/verification.md`](../add-docs-links/authoring-simulation/verification.md).

Проверка выполнения — CI на `main` (`ebc6102`): `gofmt`, `build, vet, test` и
кросс-сборка под Linux, Windows и macOS.

## Что не входит в приёмку

- Переносимость не заявляется: внешняя валидация на двух несвязанных
  репозиториях не выполнялась.
- Семантическая проверка прозы, внешние URL, as-built ссылки, freshness,
  LLM judging и harness workflow остаются вне scope v0.1.
- Публикация GitHub Release не выполнялась.

## Архивирование отложено

Change bundle `add-docs-links` и `add-docs-links-cli` остаются активными.
Delta-спецификации не сведены в `openspec/specs/docs-links/spec.md`.

Следующее действие выполняется только после отдельного одобрения пользователя:

1. свести delta обоих bundle в каноническую спецификацию;
2. перенести bundle в `openspec/changes/archive/2026-12-12-<change-slug>/`
   согласно `openspec/project.md`;
3. закрыть задачу 15 в `add-docs-links/tasks.md`.
