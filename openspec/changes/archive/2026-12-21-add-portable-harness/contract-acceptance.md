# Принятие контракта: переносимый harness, bootstrap и CI watcher

**Дата:** 2026-12-19
**Решение:** принято пользователем до реализации
**Финальная приёмка поставки:** отдельным явным решением после CI и release
evidence

## Принятые границы

- Единый checks CLI `groundwork` с подкомандами `docs.links`, `self-check`,
  `version`, `help`; default-профиль `.groundwork/profile.json`.
- Релиз для 6 целей (`linux/amd64`, `linux/arm64`, `windows/amd64`,
  `windows/arm64`, `darwin/amd64`, `darwin/arm64`): ровно два бинарника на цель
  (`groundwork` и `groundwork-ci-watch`, 12 артефактов до `SHA256SUMS`), архивы
  `groundwork-<version>-<os>-<arch>.tar.gz`/`.zip` с `BOOTSTRAP.md`, каталогом
  частей и `manifest.json`.
- Агентский bootstrap по `BOOTSTRAP.md` без Go-установщика, CLI-движка
  установки и lifecycle; каталог частей `harness/` с обязательным
  `core-rules` и опциональными адаптерами, `docs-links` setup skill,
  `ci-watcher`, `review-gate`, `sdd`, `presets`.
- Модуль `docs-links` — только Markdown skill и шаблон чернового профиля;
  агент не одобряет профиль сам, отдельного Go-конфигуратора нет.
- Watcher поддерживает только GitHub Actions; для остальных провайдеров
  возвращает `provider not supported` с exit `2`; workflow, jobs, таймауты,
  remote и пути отчётов задаются проектным конфигом/CLI.
- Harness-скрипты и hooks — POSIX `sh` (включая Git for Windows), без
  PowerShell; бинарники самодостаточны и не требуют `curl`/`jq`/`python`.

## Ревью и зафиксированные уточнения

- Уточнены границы и имена задач 9 и 21: вместо сложного LLM-эмулятора
  bootstrap проверяется детерминированными fixture-сценариями и тестами
  (`BOOTSTRAP.md`, manifest, управляемый блок, конфликты, идемпотентность,
  post-check, hook через `sh`).
- Зафиксировано, что `.groundwork/ci-watch.json` проекта отражает фактические
  display names всех 14 jobs `verify.yml`.
- Зафиксировано, что черновой шаблон профиля должен быть валидным draft
  (`status: draft`, `approval: null`) и давать штатный `profile_not_approved`
  (exit `2`) до человеческого одобрения.
- Зафиксирован релизный контракт: версия из `VERSION`, stamping
  `harness_version`/`commit` в `harness/manifest.json` при сборке архива,
  проверка состава/исключений/`SHA256SUMS`/standalone бинарников.
- Внешние замечания, противоречащие принятому контракту, не меняют границы
  реализации; отдельный `/review-change` для bundle не требовался.
