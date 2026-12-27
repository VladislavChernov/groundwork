# Задачи: исправление находок senior+ ревью

Bundle подготовлен после существующего патча. Пользователь принял контракт 2026-12-26 после подготовки bundle; это не меняет порядок событий и не является финальной приёмкой поставки. `[x]` означает только выполненную и проверенную задачу.

## Исследование и контракт

- [x] 1. Сверить правила проекта, OpenSpec process и текущие канонические specs; определить, где контракт уже покрывает дефект, а где нужна delta.
  Evidence: прочитаны `AGENTS.md`, `PROJECT.md`, `openspec/project.md`, specs `agents-static`, `adr-status`, `docs-links`, `ci-watcher`, `harness-release`, `harness-bootstrap`; действующая `registry-structure-parsing` уже запрещает учитывать заголовки внутри fences.
- [x] 2. Получить явное contract acceptance для bundle до интеграции/коммита; если требования отклонены или изменены, пересмотреть patch и delta.
  Evidence: пользователь выбрал «Принимаю контракт» 2026-12-26; решение записано в `contract-acceptance.md`. Реализация предшествовала bundle и acceptance; на момент принятия коммита ещё не было.

## Реализация и проверка

- [x] 3. Реализация шести пунктов уже находится в рабочей копии `review`; сопоставить её с требованиями после принятия контракта и устранить расхождения.
  Evidence: release output staging/rollback и cleanup; symlink checks/rooted access в `agents.static`; fenced parsing в `adr.status`; последовательные byte offsets в `docs.links`; пагинация runs; безопасный отказ для неподдерживаемого bootstrap merge. Это существовавшее изменение, внесённое до OpenSpec bundle.
- [x] 4. Добавить регрессионные проверки для граничных сценариев и включить release safety test в workflow.
  Evidence: тесты Go в пакетах `agentsstatic`, `adrstatus`, `docslinks`, `ciwatch`; `scripts/test-build-release.sh` и `scripts/test-bootstrap.sh`; шаг release test в `.github/workflows/verify.yml`.
- [x] 5. Запустить доступные локальные проверки.
  Evidence: `go test ./... -count=1`, `go vet ./...`, `gofmt -l .`, оба вызова `tools/harness-validate`, `groundwork self-check`, проверки `check-harness-sync.sh` и `check-no-powershell.sh`, `test-build-release.sh`, `test-bootstrap.sh`, `test-hooks.sh`, `git diff --check`; кросс-сборка `linux`, `windows`, `darwin` на `amd64` и `arm64` прошли. После последней правки release script повторно пройдены его три регрессионных сценария, bootstrap и hooks. 2026-12-27 при интеграции `scripts/test-build-release.sh` укреплён: отсутствие `mv-count` теперь явная ошибка, а не тихая ошибка shell.
- [x] 6. После contract acceptance повторно прогнать полный набор проверок и проверить diff относительно согласованного bundle.
  Evidence: после выбора «Принимаю контракт» повторно пройдены `go build` обоих бинарников во временный каталог, `go test ./... -count=1`, `go vet ./...`, `gofmt -l .`, оба вызова `tools/harness-validate`, `groundwork agents.static`, `groundwork docs.consistency`, `groundwork docs.freshness`, `groundwork adr.status`, `groundwork self-check`, `check-harness-sync.sh`, `check-no-powershell.sh`, все три сценария `test-build-release.sh`, `test-bootstrap.sh`, `test-hooks.sh`, `git diff --check`; четыре CLI-проверки вернули `status: clean`, self-check — `status: passed`. Шесть кросс-сборок `linux`, `windows`, `darwin` (`amd64`, `arm64`) прошли до contract acceptance и после него не повторялись.

## Приёмка и завершение

- [x] 7. Получить отдельную финальную приёмку поставки; только после неё свести принятые delta в `openspec/specs/` и переместить bundle в архив.
  Evidence: интеграционный PR #50, runs `52095460358` (head `690551097ab1ed57f80d8c5bc886a88f81538130`) и `52101749671` (head `a361ddf08a64607dfe4fd71bcf5289606cfed3d8`): все 14 обязательных jobs `completed`/`success`, синхронный watcher — `state: success`, exit `0`. Implementation review 2026-12-27 — `APPROVE-WITH-NITS`, блокеров нет. Финальная приёмка поставки получена 2026-12-27 формулировкой «Принимаю поставку»; delta сведена в канонические `openspec/specs/agents-static/spec.md`, `ci-watcher/spec.md`, `docs-links/spec.md`, `harness-bootstrap/spec.md` и `harness-release/spec.md`; bundle перенесён в `openspec/changes/archive/2026-12-27-fix-senior-review-findings/`.
- [x] 8. Только после отдельного запроса пользователя создать коммит и отправить ветку `review`.
  Evidence: ветка опубликована в `origin/review`; коммиты `73e9f8a`, `e5a831b`, `947c350`, `a0a6a24`, `b257239`, `43ad770`, `da0d8a3`. Запись актуализирована 2026-12-27 при интеграции; коммиты и push предшествовали этой записи.
