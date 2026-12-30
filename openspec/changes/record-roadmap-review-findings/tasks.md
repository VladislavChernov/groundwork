# Задачи: отчёт замечаний к roadmap и OpenSpec

**Contract acceptance:** принято пользователем 2026-12-30 до создания отчёта. Поведение capability не меняется; delta spec пропущена через `skip_specs: true`.

- [x] 1. Получить явное принятие пользователем этого контракта до подготовки отчёта; записать решение отдельно в bundle. Evidence: `contract-acceptance.md`.
- [x] 2. Создать `review/ROADMAP-REVIEW-2026-12-30.md` с F-01–F-03, историческим контекстом PR #51, оценкой, проверками и ограничениями согласно proposal/design. Evidence: файл отчёта создан и прочитан целиком.
- [x] 3. Перепроверить точные ссылки и формулировки, относительные ссылки отчёта; убедиться, что изменение не затронуло исходный `docs/roadmap.md`, код, CI или старый checkout `groundwork-review`. Evidence: 64 пути roadmap и 2 относительные ссылки отчёта разрешаются; исходники и старый checkout не изменялись.
- [x] 4. Проверить bundle командой `npx --yes @fission-ai/openspec@latest validate record-roadmap-review-findings --strict`; проверить `git diff --check` и статус ветки. Evidence: OpenSpec CLI 2.5.0 сообщает `Change 'record-roadmap-review-findings' is valid`; `git diff --check` без ошибок.
- [ ] 5. После проверки зафиксировать только bundle, acceptance и отчёт, затем запросить подтверждение GitHub push отдельной платформенной карточкой. Старую ветку не удалять обходным способом.
