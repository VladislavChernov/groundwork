# Tasks: настраиваемые token boundaries и ASCII folding

- [x] 1. Зафиксировать решения: `groundwork-profile-v1` сохраняется; defaults
  `none` не материализуются; `chars` — до 32 уникальных printable ASCII bytes;
  folding применяется только при detection, exact resolution неизменен.
- [x] 2. Реализовать strict decode/validation `boundary` и `case_folding` в
  `internal/checks/docslinks/syntax.go`.
- [x] 3. Реализовать byte boundary filter и ASCII-aware literal/slug patterns с
  сохранением raw и capture.
- [x] 4. Добавить unit cases на default, before/after, punctuation/end, custom
  chars, rejection sequence, raw/value, ASCII fold и invalid declarations.
- [x] 5. Добавить production manifest fixture с enabled, disabled и
  detection-only families; expected output демонстрирует exact lookup без
  изменения регистра.
- [x] 6. Добавить run-level tests на invalid_profile до scan и stale approval
  после изменения настроек; fixture содержит valid approved bindings.
- [x] 7. Обновить `docs/docs-links.md`, `docs/profile-schema.md` и
  `docs/llm-profile-authoring.md` с выбором параметров, ограничениями и approval.
- [x] 8. Создать OpenSpec proposal/design/spec delta и оставить README portability
  claim без изменений.
- [x] 9. Проверить в CI `gofmt`, `go test ./...`, `go vet ./...`, build и
  кросс-сборки. В этой среде Go-команды запрещены; результаты получены в
  GitHub Actions run `49263793955` для commit
  `12b9924e6854e6acf4a43f40c24be56f93bd7347`: все jobs завершились успешно.
- [x] 10. Провести финальное human acceptance и только после неё архивировать
  bundle/сводить delta в канонический spec. Acceptance подтверждена пользователем
  2026-12-14; delta сведена в `openspec/specs/docs-links/spec.md`, bundle перенесён
  в `openspec/changes/archive/2026-12-14-add-docs-links-token-boundary/`.
