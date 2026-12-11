# Задачи: docs.links CLI и concrete profile format v1

- [x] 1. Создать change bundle: proposal, design, delta spec и tasks.
- [ ] 2. Реализовать `template-v1` compiler в
  `internal/checks/docslinks/syntax.go` и unit-тесты: поддерживаемые tokens,
  extraction, построчный matching, отказ для malformed/ambiguous expression.
- [ ] 3. Реализовать `records` catalog loader и exact resolver в
  `internal/checks/docslinks/catalog.go` и unit-тесты: duplicate ids, empty
  catalog, missing/invalid registry, exact match.
- [ ] 4. Реализовать production pipeline `internal/checks/docslinks/run.go`:
  profile read/preflight, root precedence и discovery, enumeration, scope,
  source reading с частичными findings, engine, `Finalize`.
- [ ] 5. Реализовать `cmd/groundwork`: `docs.links` flags, JSON stdout/output,
  `--pretty`, `version`, `help`, exit codes; unit-тесты `run(args, stdout,
  stderr)`.
- [ ] 6. Перевести `internal/fixtures/docslinks` на production pipeline и
  удалить `pipeline_adapter_test.go`; все manifest cases MUST проходить без
  изменения expected JSON.
- [ ] 7. Обновить `docs/docs-links.md`, `docs/profile-schema.md`, README и
  пример профиля: статус, `template-v1`, `records`, CLI и exit codes.
- [ ] 8. Проверить в GitHub Actions: `gofmt`, `go vet`, `go test ./...`,
  кросс-сборка и наличие артефактов `groundwork-*`.
- [ ] 9. Провести review change и получить решение пользователя о финальной
  приёмке; архивирование выполнять только после отдельного одобрения.
