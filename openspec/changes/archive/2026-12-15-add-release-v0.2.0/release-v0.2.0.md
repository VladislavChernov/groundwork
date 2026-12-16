# Релиз v0.2.0

**Статус:** опубликован
**Версия CLI:** `0.2.0`
**Tag:** [`v0.2.0`](https://github.com/VladislavChernov/groundwork/releases/tag/v0.2.0)
**Коммит:** `dc47c3a0c82996a4e0e9a96316b6b6195578f152`

## Состав

- `docs.links` с configurable token boundary;
- ASCII-only detection case folding;
- repository-owned `groundwork self-check`;
- architecture SSOT governance и architecture-aware review gate.

## CI evidence

GitHub Actions run `49484367162` успешно выполнил `gofmt`, build, vet, test,
self-check и cross-compile для Linux amd64/arm64, Windows amd64 и macOS arm64.
Windows smoke: `groundwork 0.2.0`, exit `0`.

## Артефакты

| Файл | Размер | SHA-256 |
|---|---:|---|
| `groundwork-linux-amd64` | 4120497 | `49c42526f1f567d6a1595b094d22b7bf984e7962bcebe53c5226cc8c92695b3f` |
| `groundwork-linux-arm64` | 3912060 | `596a3ec8eb617b9610fda04f367705f13dac0d210f52392d2338a91591336f7a` |
| `groundwork-windows-amd64.exe` | 4238336 | `91f3dac9d282a2068667836a9ecb911261f81d357896c9a15b22adbec2cc8e26` |
| `groundwork-darwin-arm64` | 3976962 | `dbc72e0ccebbc652a049521725c835414b1962a9d8ebe7ea8da2be60a7048ad3` |
| `SHA256SUMS` | 367 | создаётся из таблицы перед публикацией |

## Границы

Релиз не расширяет ограниченное portability claim: evidence остаётся привязанным
к проверенным профилям и репозиториям. Harness и self-check не являются
runtime-зависимостью пользовательского `docs.links` scan.

## GitHub Release

Release опубликован: https://github.com/VladislavChernov/groundwork/releases/tag/v0.2.0
