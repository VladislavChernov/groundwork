# Релиз v0.3.0

**Статус:** подготовлен; CI evidence и assets фиксируются перед публикацией
**Версия CLI:** `0.3.0`
**Tag:** `v0.3.0` (создаётся после merge release PR)
**Коммит:** будет зафиксирован по release commit

## Состав

- Markdown-aware `source_scope.source_types` для `docs.links` (`plain` и
  `markdown`, фильтрация fenced code blocks и same-line inline code spans);
- `invalid_configuration` с полем `selector` при несовпавшем selector типа
  источника; непустой `source_types` входит в `scope_binding` и требует
  повторного approval;
- политика расширения error kinds в `docs/error-kinds.md`;
- harness-часть: детерминированный CI watcher, команда `/ci-watch`, skill и
  `pre-push` hook. Harness не является runtime-зависимостью CLI.

## CI evidence

Заполняется по результатам verify run для release PR.

## Артефакты

Таблица размеров и SHA-256 заполняется после скачивания CI artifacts.

## Границы

Релиз не расширяет ограниченный portability claim: evidence остаётся привязанным
к проверенным профилям и репозиториям. Отложенный error kind
`source_type_selector_no_match` не входит в релиз. Harness и self-check не
являются runtime-зависимостью пользовательского `docs.links` scan.

## GitHub Release

Release создаётся после merge release PR.
