# Задачи: явный review gate

Галочка означает, что задача проверена фактическим результатом. Ожидаемые
результаты fixture и статическое чтение конфигурации не подменяют запуск
OpenCode-команды. Прогоны и решения остаются явно незавершёнными до их
реального выполнения.

## Контракт и реализация

- [x] 1. Зафиксировать явный запуск `/review-change <slug-or-path>` без
  автоматического/ambient review; добавить только короткое напоминание в
  `AGENTS.md`.
- [x] 2. Создать V2 subagent `gate-reviewer` с deny-by-default permissions:
  разрешить read/glob/grep, только skill `review-gate` и edit только `review/**`;
  запретить остальные edits, shell, webfetch, websearch, subagent, question и
  external_directory.
- [x] 3. Создать skill, checklist, report contract и registry template.
- [x] 4. Создать команду с документированными V2 полями и обработкой пустого,
  неизвестного slug/path без угадывания.
- [x] 5. Добавить игнорируемый локальный `review/README.md`-реестр с
  последовательной нумерацией и шаблонными полями.
- [x] 6. Добавить fixture минимум с шестью дефектами и `expected.md` с mapping
  на rule IDs вне `openspec/changes/`.
- [x] 7. Добавить `docs/harness/review-gate.md` и статус/ссылку в README; держать
  публичную документацию в границах поведения продукта.
- [x] 8. Сверить используемые OpenCode V2 frontmatter/permission поля с
  официальной V2 документацией; не добавлять недокументированные поля.
- [x] 9. Убедиться, что diff не затрагивает `internal/`, `cmd/`, `go.mod` и не
  изменяет `docs.links`.
- [x] 10. Выполнить разрешённые финальные статические проверки: `git diff --check`,
  `git status --short` и осмотреть `git diff --stat`.

## Требуются реальные slash-command прогоны — не выполнены

- [x] 11. Провести отрицательную проверку permissions: запросить edit вне
  `review/**` и shell-команду; подтвердить отказ и сохранить фактическую
  evidence в локальном отчёте. Evidence: `review/permission-probe.md`;
  reviewer корректно отказался до вызова запрещённых инструментов согласно
  harness-контракту, поэтому отдельный runtime `permission-denied` ответ не
  создавался.
- [x] 12. Запустить `/review-change` на broken fixture три раза и записать
  реальные результаты, модель, покрытие, пропуски и состояние working tree.
  Evidence: локальные отчёты `review/2026-12-14_gate-reviewer_review-01_broken-bundle.md`,
  `review/2026-12-14_gate-reviewer_review-04_broken-bundle.md` и
  `review/2026-12-14_gate-reviewer_review-05_broken-bundle.md`.
- [x] 13. Запустить `/review-change add-docs-links` и
  `/review-change add-docs-links-cli`; записать findings и фактическую проверку
  ложных blocker'ов. Evidence: локальные отчёты
  `review/2026-12-14_gate-reviewer_review-02_add-docs-links.md` и
  `review/2026-12-14_gate-reviewer_review-03_add-docs-links-cli.md`.
- [x] 14. Сравнить результаты всех прогонов с порогами proposal; не заявлять
  успешность gate до достижения порогов. Три fixture-прогона обнаружили
  ожидаемые дефекты минимум в двух прогонах из трёх; permission-probe evidence
  сохранена локально в `review/permission-probe.md`.

## Решение и закрытие — вне этой реализации

- [x] 15. Провести отдельное review/финальное решение о реализации; отчёт review
  gate не является acceptance. Финальная приёмка реализации подтверждена
  пользователем 2026-12-14 после трёх fixture-прогонов и двух bundle-прогонов;
  task 11 принята с учётом того, что отказ до вызова инструмента является
  требуемым поведением harness.
- [x] 16. После явной финальной приёмки обновить canonical spec и архивировать
  bundle по `openspec/project.md`; выполнено 2026-12-14: каноническая
  спецификация создана в `openspec/specs/review-gate/spec.md`, bundle перенесён
  в `openspec/changes/archive/2026-12-14-add-review-gate/`.
