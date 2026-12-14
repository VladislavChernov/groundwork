# Релиз v0.1.0

**Дата:** 2026-12-14
**Тег:** [`v0.1.0`](https://github.com/VladislavChernov/groundwork/releases/tag/v0.1.0)
**Коммит:** `53a6871cb4942f15810a070d8a49bfc9e29d263b`
**Статус:** опубликован; bundle не архивированы.

## Что выпущено

GitHub Release `groundwork v0.1.0` с портативными бинарниками
`docs.links`-среза. Релиз не меняет границу приёмки v0.1 и не архивирует
change bundle: архивирование остаётся отложенным отдельным решением.

- CI run `49234669476` на коммите релиза: `gofmt`, `build, vet, test` и
  кросс-сборка под Linux amd64/arm64, Windows amd64 и macOS arm64 — success.
- Бинарник сообщает `groundwork 0.1.0`.
- Smoke-проверка Windows-бинарника на approved fixture: exit `0`,
  `status: clean`.

## Артефакты

| Файл | Размер | SHA-256 |
|---|---:|---|
| `groundwork-linux-amd64` | 4044641 | `1701a6509e33d629325512610b9bb7c29b1bddc54a6ddca9304a6406e7f1a901` |
| `groundwork-linux-arm64` | 3893980 | `ac797e75cddf6fa93f23d63e1f1ea7263c5073213215e96f8538a215c10c1708` |
| `groundwork-darwin-arm64` | 3908098 | `c31ebaaaed5dc5f2fea995770dc2be6d70efd9a6e2d9815527dc5ef0da39e807` |
| `groundwork-windows-amd64.exe` | 4156928 | `c803944e0766aab9ca422cd19d6f58882f533be3a488ea79ae547f53d4cf5357` |
| `SHA256SUMS` | 363 | — |

## Границы

Релиз включает machine-checkable слой v0.1. Harness-слой, семантическая
проверка прозы, внешние URL и произвольные reference-синтаксисы не входят.
Публичное утверждение о переносимости ограничено проверенными профилями и
описано в [`../2026-12-14-add-docs-links/portability/report.md`](../2026-12-14-add-docs-links/portability/report.md).

## Что осталось

- Архивирование `add-docs-links` и `add-docs-links-cli` (task 15) — только
  после отдельного одобрения пользователя.
- Сведение delta в каноническую `openspec/specs/docs-links/spec.md` — вместе с
  архивированием.
