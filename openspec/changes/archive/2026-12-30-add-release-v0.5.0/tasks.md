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
- [x] 2. Пройти CI verification release PR и push run в `main` после merge.
  Evidence: PR #52, verify run `52731360045` для commit
  `febf404e3ca116ff6b41e318a2a1bcdbb15b4439` — watcher `success` (exit `0`),
  все 14 jobs успешны; после merge PR #52 (`4280458ee95139666b3f66aab8529e1d2f067d50`)
  push run `52732138519` (attempt 2 после отмены зависшего в очереди
  `bootstrap macos` и `rerun-failed-jobs`) — watcher `success` (exit `0`), все
  14 jobs успешны.
- [x] 3. Скачать `release-dist` из push run в `main` и проверить 6 архивов,
  `SHA256SUMS`, stamping манифеста, `groundwork version` и standalone-проверку.
  Evidence: artifact `18232447705` run `52732138519`; контрольные суммы 6/6
  совпали с `SHA256SUMS`; манифест `harness_version: 0.5.0`, `commit:
  4280458ee95139666b3f66aab8529e1d2f067d50`; `groundwork.exe version` —
  `groundwork 0.5.0` (exit `0`); `verify-standalone.sh` на распакованном
  Windows-архиве — `windows binaries work without installed harness` (exit `0`);
  размеры и SHA-256 всех архивов — в таблице `release-v0.5.0.md`.
- [x] 4. Зафиксировать asset evidence в release record отдельным PR и пройти
  CI. Evidence: PR #53, merge-коммит
  `aae144e49f318aedf794cdc25a0f69eef1d46256`; PR verify run `52733450951`
  для commit `7d64ca9ac3560b5bfc608770d69c3730c359c958` (attempt 2 после
  отмены зависшего в очереди `bootstrap macos` и `rerun-failed-jobs`) —
  watcher `success` (exit `0`), все 14 jobs успешны.
- [x] 5. Создать tag `v0.5.0` на evidence-коммите и GitHub Release с 6 архивами
  и `SHA256SUMS`; проверить скачанные ассеты. Evidence: tag `v0.5.0`
  указывает на `aae144e49f318aedf794cdc25a0f69eef1d46256`; GitHub Release
  `groundwork v0.5.0` опубликован 2026-12-30T10:50:51Z:
  https://github.com/VladislavChernov/groundwork/releases/tag/v0.5.0 — 7
  ассетов (6 архивов и `SHA256SUMS`); все ассеты скачаны по
  `browser_download_url`, контрольные суммы 6/6 совпали с опубликованным
  `SHA256SUMS`; распакованный Windows-архив прошёл `groundwork.exe version`
  (`groundwork 0.5.0`, exit `0`) и `verify-standalone.sh` (`windows binaries
  work without installed harness`, exit `0`).
- [x] 6. Опубликовать release record, обновить статус на опубликованный,
  архивировать release bundle и пройти финальный CI. Evidence: GitHub Release
  опубликован 2026-12-30T10:50:51Z, статус в `CHANGELOG.md`, `README.md`,
  `PROJECT.md`, `openspec/project.md`, `docs/concept.md`, `docs/goals.md` и
  release record обновлён на «опубликован»; release bundle перенесён в
  `openspec/changes/archive/2026-12-30-add-release-v0.5.0/`; tag push run
  `52734506481` для `v0.5.0` (`aae144e`) — completed success; publish PR #54
  verify run `52734995754` для commit
  `c6dbc6bfdce015a9b29bb06ea6ad60bc50a43e95` (attempt 3 после отмены
  зависшего в очереди `bootstrap macos` и `rerun-failed-jobs`) — watcher
  `success` (exit `0`), все 14 jobs успешны.
