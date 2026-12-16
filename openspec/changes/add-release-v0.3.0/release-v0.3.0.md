# Релиз v0.3.0

**Статус:** проверено в CI; ожидает создания tag и GitHub Release
**Версия CLI:** `0.3.0`
**Tag:** `v0.3.0` (создаётся после merge release PR)
**Коммит:** `30a05211445bbb4759b7b3ba9c703a2c51921ac2`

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
| `SHA256SUMS` | 367 | создаётся из таблицы перед публикацией |

## Границы

Релиз не расширяет ограниченный portability claim: evidence остаётся привязанным
к проверенным профилям и репозиториям. Отложенный error kind
`source_type_selector_no_match` не входит в релиз. Harness и self-check не
являются runtime-зависимостью пользовательского `docs.links` scan.

## GitHub Release

Release создаётся после merge release PR.
