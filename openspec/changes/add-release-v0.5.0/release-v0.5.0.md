# Релиз v0.5.0

**Статус:** подготовлен; ожидает CI evidence и публикации
**Версия:** `0.5.0` (из `VERSION`)
**Дата подготовки:** 2026-12-30
**Tag:** будет создан после merge evidence PR
**Коммит сборки (release push run):** уточняется после merge release PR

## Состав

- Единый checks CLI `groundwork` с подкомандами `docs.links`, `agents.static`,
  `docs.consistency`, `docs.freshness`, `adr.status`, `docs.asbuilt`,
  `self-check`, `version` и `help`; принятая поставка `docs.asbuilt` включает
  read-only проверку as-built ссылок на диапазоны строк по явному проектному
  конфигу.
- Переносимый harness: `BOOTSTRAP.md`, каталог частей `harness/` с
  `manifest.json` (`groundwork-harness-manifest-v1`), `core-rules`, адаптеры
  `neutral`/`opencode`, модуль `docs-links` setup skill, `ci-watcher`,
  `review-gate`, `sdd` и `presets`.
- Отдельный самодостаточный бинарник `groundwork-ci-watch` и интегрированные
  исправления review: транзакционная публикация релиза, symlink-границы
  `agents.static`, fenced code blocks в реестрах `adr.status`, линейные byte
  offsets `docs.links`, пагинация run discovery и выборочные step logs в
  watcher, безопасный отказ bootstrap при неподдерживаемом `merge`.
- Релизные архивы для 6 целей (`linux/amd64`, `linux/arm64`,
  `windows/amd64`, `windows/arm64`, `darwin/amd64`, `darwin/arm64`): два
  бинарника на цель, `BOOTSTRAP.md`, `harness/` (`manifest.json`), `README.md`,
  `docs/`, `LICENSE.md`; Windows — `.zip` с `.exe`, Unix — `.tar.gz` с
  исполняемыми битами; `SHA256SUMS`.

## CI evidence

Будет заполнено по результатам release PR, push run в `main`, evidence PR и
финального PR.

## Артефакты

Будут заполнены после скачивания и проверки `release-dist`.

## Публикация, приёмка и архивирование

- Финальная приёмка поставки `docs.asbuilt` получена пользователем 2026-12-29
  формулировкой: «1. поставку принимаю. выпускай.»; этой же формулировкой
  поручён выпуск релиза `v0.5.0`.
- Публикация tag и GitHub Release, архивирование release bundle и финальные
  статусы будут заполнены после выполнения release tasks.
