# Задачи: self-check

Все пункты требуют фактической проверки. Локальные Go-команды не запускаются;
компиляция и тесты выполняются в GitHub Actions.

## Документационное ревью

- [x] 1. Провести review proposal, design, delta spec и tasks; принять решение
  по output self-check, форме assertions и минимальному manifest scope.
  Решения зафиксированы в `proposal.md` и `design.md`.
- [x] 2. Зафиксировать отдельное contract acceptance пользователя до реализации.
  Acceptance подтверждена пользователем 2026-12-14.
- [x] 3. Подтвердить границу: self-check потребляет checks core, но core не
  зависит от self-check; обычный `docs.links` scan не меняется. Граница
  зафиксирована в `design.md` и delta spec.

## Реализация

- [x] 4. Добавить и валидировать self-check manifest contract с root-relative
  paths, unique case IDs и deterministic ordering.
- [x] 5. Реализовать явную команду `groundwork self-check` без автоматического
  запуска из `docs.links`.
- [x] 6. Реализовать сравнение expected exit/status/result fields и optional
  reference expectations без изменения пользовательского result schema.
- [x] 7. Добавить positive cases для существующих repository-owned fixtures.
- [x] 8. Добавить deliberately broken case и проверить детерминированный failure;
  self-check не должен менять files.
- [x] 9. Добавить unit/manifest tests и documentation for profile/fixture authors.
- [x] 10. Добавить self-check job в GitHub Actions и записать успешный run.
  Evidence: GitHub Actions run `49270199651` завершился успешно для всех jobs,
  включая self-check.

## Приёмка и архивирование

- [x] 11. Провести implementation review и получить отдельную human acceptance.
  Implementation review выполнен после зелёного CI; acceptance подтверждена
  пользователем 2026-12-15.
- [x] 12. Свести delta с canonical spec и архивировать bundle только после
  финальной приёмки. Выполнено 2026-12-15: canonical spec создана в
  `openspec/specs/self-check/spec.md`, bundle перенесён в
  `openspec/changes/archive/2026-12-15-add-self-check/`.
