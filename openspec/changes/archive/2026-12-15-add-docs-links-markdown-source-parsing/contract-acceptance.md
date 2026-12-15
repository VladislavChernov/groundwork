# Принятие документационного контракта: Markdown-aware source parsing

**Дата:** 2026-12-15
**Решение:** принято пользователем
**Финальная приёмка реализации:** принята пользователем 2026-12-15
**Технологический стек:** без изменений — Go; portable CLI

## Принятый контракт

Пользователь принял документационный контракт
`add-docs-links-markdown-source-parsing` в текущем виде:

- optional `source_scope.source_types` с записями `{selector, type}`, где
  `type` — `plain` или `markdown`;
- `plain` сохраняет прежний построчный matching; `markdown` дополнительно
  отбрасывает candidates, пересекающие fenced code blocks и same-line inline
  code spans;
- собственный детерминированный subset-парсер без новых зависимостей и без
  AST;
- непустой `source_types` входит в `scope_binding` и требует повторного
  human approval;
- несовпавший selector типа источника даёт `invalid_configuration` с полем
  `selector`; ошибки области имеют приоритет;
- отсутствие или пустое `source_types` сохраняет прежние detection,
  approval bindings и JSON-результат.

## Отложенное расширение

Отдельный kind `source_type_selector_no_match` (вариант B) не входит в
принятый контракт. Он остаётся записанной точкой расширения: добавление
требует `MODIFIED stable-json-result`, проверки совместимости потребителей и
отдельного human acceptance.

Полные плюсы, минусы, условия пересмотра и чеклист перехода на B —
в `docs/error-kinds.md`; bundle-local сводка — в `options.md`, пункт 5.

## Граница решения

Go и portable CLI уже выбраны ранее и не меняются. Реализация проверена только
в GitHub Actions.

## Приёмка поставки

Пользователь явно принял поставку реализации 2026-12-15. Приёмка основана на
выполненных tasks 1–10 и зелёном GitHub Actions CI:

- commit `79d1bc6b80c0e6cbcc4540628121c96abcbcb9d9`;
- verify runs `49567768102` и `49567756298`;
- все jobs `gofmt`, build/vet/test, self-check и cross-compile завершились
  успешно;
- реализация и fixtures доставлены через PR #31, merge commit `b1dbebe`.

Delta разрешено свести с канонической спецификацией, а bundle — перенести в
архив. Отложенный вариант B для error kind не входит в эту поставку.

## Независимость

`groundwork` остаётся самостоятельным проектом. `source_types` — generic
свойство профиля, а не project-specific default. Harness и self-check не
становятся runtime-зависимостью `docs.links`.
