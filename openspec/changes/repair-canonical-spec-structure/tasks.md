# Задачи: восстановление структуры канонических спецификаций

**Contract acceptance:** контракт принят пользователем 2026-12-31 до изменения `openspec/specs/`. Поведение capability не меняется; delta spec пропущена через `skip_specs: true`.

- [x] 1. Получить явное принятие контракта и записать решение в `contract-acceptance.md`. Evidence: `contract-acceptance.md`.
- [ ] 2. Удалить delta-заголовок `## ADDED Requirements` и его пустую строку в `openspec/specs/docs-links/spec.md`, не меняя текст требований и сценариев; проверить, что все 21 требование находятся в `## Requirements`. Evidence: `git diff` и структурная проверка файла.
- [ ] 3. Добавить тексты требований из `design.md` перед первым сценарием 11 требований `openspec/specs/docs-asbuilt/spec.md`, не меняя 45 сценариев и идентификаторы. Evidence: `git diff` и подсчёт требований/сценариев (13/45).
- [ ] 4. Проверить на временной detached-копии с добавленным `Purpose`, что `docs-asbuilt` проходит `validate --type spec --strict` без ошибок и предупреждений, а в `docs-links` отсутствуют ошибки delta-заголовка и требований вне `## Requirements`; выполнить `validate repair-canonical-spec-structure --strict` и `git diff --check`. Evidence: вывод валидатора и результаты проверок.
- [ ] 5. Не коммитить и не отправлять изменения в GitHub без отдельного указания пользователя. Evidence: `git status` показывает только ожидаемые локальные изменения.
