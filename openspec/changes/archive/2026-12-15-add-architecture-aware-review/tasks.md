# Задачи: architecture-aware review gate

## Контракт и документация

- [x] 1. Провести review proposal, design, delta spec и tasks относительно
  `docs/architecture.md`, `docs/decisions/` и `openspec/project.md`.
- [x] 2. Получить отдельное contract acceptance пользователя 2026-12-15.
- [x] 3. Добавить `architecture-context-recorded` в checklist review-gate.
- [x] 4. Обновить `docs/harness/review-gate.md` и report guidance: architecture
  context, `unchanged`, SSOT и staleness inputs.
- [x] 5. Добавить regression fixtures для broken и clean architecture context.

## Проверка и приёмка

- [x] 6. Провести реальные review-gate прогоны на broken и clean fixtures и
  сохранить reports в локальном ignored `review/`: runs 06 и 07.
- [x] 7. Проверить, что существующие корректные bundles не получают ложный
  blocker только за отсутствие ADR при `architecture unchanged`. Unchanged
  fixture не получил finding по `architecture-context-recorded`.
- [x] 8. Провести implementation review и получить отдельную human acceptance. Acceptance подтверждена пользователем 2026-12-15.
- [x] 9. Свести delta с canonical review-gate spec и архивировать bundle после
  финальной приёмки. Выполнено 2026-12-15: canonical review-gate spec обновлена,
  bundle перенесён в `openspec/changes/archive/2026-12-15-add-architecture-aware-review/`.
