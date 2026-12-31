# Задачи: уточнение хронологии этапа 0

**Contract acceptance:** контракт принят пользователем 2026-12-31 до изменения `docs/roadmap.md`. Поведение capability не меняется; delta spec пропущена через `skip_specs: true`.

- [x] 1. Получить явное принятие контракта и записать решение в `contract-acceptance.md`. Evidence: `contract-acceptance.md`.
- [x] 2. Заменить только строку 77 `docs/roadmap.md` на формулировку из proposal/design; проверить, что остальные строки файла не изменились. Evidence: в `docs/roadmap.md` заменена только строка 77; вторая правка файла в общем diff — добавленный абзац из `clarify-roadmap-future-stage-order` (F-02).
- [x] 3. Проверить Markdown-формат таблицы, доступные проектные проверки документации, `validate clarify-roadmap-stage0-chronology --strict` и `git diff --check`. Evidence: ячейки таблицы и Markdown-формат сохранены; `validate --all --strict --json` — `21 passed, 0 failed`, 0 замечаний; `git diff --check` чистый.
- [x] 4. Не коммитить и не отправлять изменения в GitHub без отдельного указания пользователя. Evidence: пользователь явно поручил коммит и push; изменения закоммичены и отправлены в `origin/review-roadmap-2026-12-30` в этой сессии (см. итоговый раздел handoff).
