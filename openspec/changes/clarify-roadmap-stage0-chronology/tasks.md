# Задачи: уточнение хронологии этапа 0

**Contract acceptance:** контракт принят пользователем 2026-12-31 до изменения `docs/roadmap.md`. Поведение capability не меняется; delta spec пропущена через `skip_specs: true`.

- [x] 1. Получить явное принятие контракта и записать решение в `contract-acceptance.md`. Evidence: `contract-acceptance.md`.
- [ ] 2. Заменить только строку 77 `docs/roadmap.md` на формулировку из proposal/design; проверить, что остальные строки файла не изменились. Evidence: `git diff -- docs/roadmap.md` содержит одну изменённую строку.
- [ ] 3. Проверить Markdown-формат таблицы, доступные проектные проверки документации, `validate clarify-roadmap-stage0-chronology --strict` и `git diff --check`. Evidence: результаты команд и вывод валидатора.
- [ ] 4. Не коммитить и не отправлять изменения в GitHub без отдельного указания пользователя. Evidence: `git status` показывает только ожидаемые локальные изменения.
