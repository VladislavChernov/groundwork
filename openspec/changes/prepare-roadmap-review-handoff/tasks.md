# Задачи: handoff по замечаниям roadmap

**Contract acceptance:** принято пользователем 2026-12-30 до создания handoff. Поведение capability не меняется; delta spec пропущена через `skip_specs: true`.

- [x] 1. Получить явное принятие этого контракта и записать его в bundle. Evidence: `contract-acceptance.md`.
- [x] 2. Создать `review/HANDOFF-ROADMAP-REVIEW-2026-12-30.md` по proposal/design, не добавляя новых findings. Evidence: handoff-файл создан и прочитан.
- [x] 3. Проверить ссылки, refs, согласованность с отчётом и отсутствие изменений исходников/старой рабочей копии. Evidence: refs сверены по локальной Git-копии и remote refs; 1 относительная ссылка handoff разрешается; только handoff и bundle затронуты.
- [x] 4. Проверить строгую OpenSpec-валидацию и `git diff --check`; зафиксировать только bundle, acceptance и handoff. Evidence: OpenSpec CLI 2.5.0 сообщает `Change 'prepare-roadmap-review-handoff' is valid`; `git diff --check` без ошибок.
- [ ] 5. Отправку нового коммита в GitHub выполнить только через отдельную карточку платформы; удалённую ветку `review` не удалять обходом.
