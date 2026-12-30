# Задачи: release v0.5.0

- [x] 1. Подготовить версию `0.5.0`: синхронно обновить `VERSION`,
  `cmd/groundwork/main.go`, `harness/manifest.json`,
  `docs/docs-freshness.md`, статусные документы, `CHANGELOG.md` и release
  record. Evidence: `VERSION` = `0.5.0`, `groundwork version` печатает
  `groundwork 0.5.0`; `harness-validate --version 0.5.0` подтверждает
  `harness_version=0.5.0` (8 частей) и валидность
  `.groundwork/ci-watch.json`; локально на Go 1.26.0 `gofmt -l .` чисто,
  `go vet ./...`, `go build ./...`, `go test ./... -count=1` — exit `0`;
  dogfood-проверки `docs.freshness`, `docs.consistency`, `adr.status`
  (8/8), `docs.asbuilt` (4 документа, 1 ссылка), `agents.static` и
  `self-check` (15 cases, `passed`) — `clean`/exit `0`; изменённые файлы
  LF/no BOM, машинных путей нет, относительные Markdown-ссылки разрешаются.
- [ ] 2. Пройти CI verification release PR и push run в `main` после merge.
  Evidence: заполнить номерами runs, heads и состоянием watcher.
- [ ] 3. Скачать `release-dist` из push run в `main` и проверить 6 архивов,
  `SHA256SUMS`, stamping манифеста, `groundwork version` и standalone-проверку.
  Evidence: заполнить размерами, SHA-256 и результатами проверок.
- [ ] 4. Зафиксировать asset evidence в release record отдельным PR и пройти
  CI. Evidence: заполнить номером evidence PR, merge-коммитом и runs.
- [ ] 5. Создать tag `v0.5.0` на evidence-коммите и GitHub Release с 6 архивами
  и `SHA256SUMS`; проверить скачанные ассеты. Evidence: заполнить URL tag,
  release и результатами сверки.
- [ ] 6. Опубликовать release record, обновить статус на опубликованный,
  архивировать release bundle и пройти финальный CI. Evidence: заполнить датой
  публикации, путём архива и runs.
