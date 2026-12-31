# Задачи: предварительный порядок этапов 5–6

**Contract acceptance:** контракт принят пользователем 2026-12-31 до изменения `docs/roadmap.md`. Поведение capability не меняется; delta spec пропущена через `skip_specs: true`.

- [x] 1. Получить явное принятие контракта и записать решение в `contract-acceptance.md`. Evidence: `contract-acceptance.md`.
- [ ] 2. Добавить абзац из proposal/design в конец раздела «Этапы и порядок работ» `docs/roadmap.md`, не меняя таблицу и существующие абзацы. Evidence: `git diff -- docs/roadmap.md` содержит только добавление абзаца.
- [ ] 3. Проверить согласованность с `docs/roadmap.md:70-90`, `PROJECT.md` и `openspec/project.md`; выполнить `validate clarify-roadmap-future-stage-order --strict`, `git diff --check` и доступные проектные проверки документации. Evidence: результаты команд и вывод валидатора.
- [ ] 4. Не коммитить и не отправлять изменения в GitHub без отдельного указания пользователя. Evidence: `git status` показывает только ожидаемые локальные изменения.
