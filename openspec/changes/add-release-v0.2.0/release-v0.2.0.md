# Релиз v0.2.0

**Статус:** подготовка
**Версия CLI:** `0.2.0`
**Tag:** будет создан после merge release PR
**Коммит:** будет записан после merge

## Состав

- `docs.links` с configurable token boundary;
- ASCII-only detection case folding;
- repository-owned `groundwork self-check`;
- architecture SSOT governance и architecture-aware review gate.

## CI evidence

Будут записаны workflow run, результаты `gofmt`, build, vet, test и cross-compile,
а также smoke-проверка `version`.

## Артефакты

| Файл | Размер | SHA-256 |
|---|---:|---|
| `groundwork-linux-amd64` | после CI | после CI |
| `groundwork-linux-arm64` | после CI | после CI |
| `groundwork-windows-amd64.exe` | после CI | после CI |
| `groundwork-darwin-arm64` | после CI | после CI |
| `SHA256SUMS` | после CI | — |

## Границы

Релиз не расширяет ограниченное portability claim: evidence остаётся привязанным
к проверенным профилям и репозиториям. Harness и self-check не являются
runtime-зависимостью пользовательского `docs.links` scan.
