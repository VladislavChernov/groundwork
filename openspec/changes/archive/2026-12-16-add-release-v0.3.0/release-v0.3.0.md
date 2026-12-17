# Релиз v0.3.0

**Статус:** опубликован
**Версия CLI:** `0.3.0`
**Tag:** [`v0.3.0`](https://github.com/VladislavChernov/groundwork/releases/tag/v0.3.0)
**Коммит tag:** `84953948dda304587bb15781d433126822e151fe`
**Коммит сборки:** `30a05211445bbb4759b7b3ba9c703a2c51921ac2`

Tag указывает на merge коммит evidence-PR; binaries собраны из `30a0521`, а
разница между коммитами — только release record, evidence и документация.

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

GitHub Actions run `49742521934` (push в `main`, коммит `30a0521`) успешно
выполнил `gofmt`, build, vet, test, self-check и cross-compile для Linux
amd64/arm64, Windows amd64 и macOS arm64.

Windows smoke из CI artifact: `groundwork 0.3.0`, exit `0`. Repository
self-check на 15 cases: `status: passed`, exit `0`.

## Артефакты

| Файл | Размер | SHA-256 |
|---|---:|---|
| `groundwork-linux-amd64` | 4155073 | `dbdbc2a7bc4a5508fcced7af033a4d0ae7d91184ccf1bbead3d79a932cb33798` |
| `groundwork-linux-arm64` | 3920420 | `556cc4b720ab5d00ef373ec1464630c3409577a01195564c0fc091f3f7584b90` |
| `groundwork-windows-amd64.exe` | 4273664 | `4b00e005ea73b66e5105fb5ae944e70d5423c236ced60ddec2da91a38835e867` |
| `groundwork-darwin-arm64` | 4027922 | `c91d6c8d35900e614c187618cdc8ce476df263f3a635e066621634f2ac8f2795` |
| `SHA256SUMS` | 367 | содержит четыре строки таблицы выше |

Опубликованный `SHA256SUMS` совпадает с локальным файлом; скачанный
`groundwork-linux-amd64` имеет зафиксированный SHA-256.

## Границы

Релиз не расширяет ограниченный portability claim: evidence остаётся привязанным
к проверенным профилям и репозиториям. Отложенный error kind
`source_type_selector_no_match` не входит в релиз. Harness и self-check не
являются runtime-зависимостью пользовательского `docs.links` scan.

## GitHub Release

Release опубликован 2026-12-16:
https://github.com/VladislavChernov/groundwork/releases/tag/v0.3.0.

Загружены четыре binary asset и `SHA256SUMS`; размеры совпадают с таблицей.
