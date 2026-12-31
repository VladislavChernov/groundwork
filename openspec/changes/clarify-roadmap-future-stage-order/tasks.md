# Задачи: предварительный порядок этапов 5–6

**Contract acceptance:** контракт принят пользователем 2026-12-31 до изменения `docs/roadmap.md`. Поведение capability не меняется; delta spec пропущена через `skip_specs: true`.

- [x] 1. Получить явное принятие контракта и записать решение в `contract-acceptance.md`. Evidence: `contract-acceptance.md`.
- [x] 2. Добавить абзац из proposal/design в конец раздела «Этапы и порядок работ» `docs/roadmap.md`, не меняя таблицу и существующие абзацы. Evidence: абзац добавлен перед разделом «Кандидаты и открытые продуктовые вопросы»; других изменений раздела нет (замена строки 77 относится к `clarify-roadmap-stage0-chronology`).
- [x] 3. Проверить согласованность с `docs/roadmap.md:70-90`, `PROJECT.md` и `openspec/project.md`; выполнить `validate clarify-roadmap-future-stage-order --strict`, `git diff --check` и доступные проектные проверки документации. Evidence: абзац согласован со статусами `planned` и правилами раздела; `validate --all --strict --json` — `21 passed, 0 failed`, 0 замечаний; `git diff --check` чистый.
- [x] 4. Не коммитить и не отправлять изменения в GitHub без отдельного указания пользователя. Evidence: пользователь явно поручил коммит и push; изменения закоммичены и отправлены в `origin/review-roadmap-2026-12-30` в этой сессии (см. итоговый раздел handoff).
