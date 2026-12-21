# Задачи: переносимый harness, агентский bootstrap и настраиваемый CI watcher

Все пункты требуют фактической проверки. Контракт принят пользователем до
реализации (`contract-acceptance.md`). Сборка, тесты, кросс-компиляция и
bootstrap-матрица выполняются в GitHub Actions; локально дополнительно
выполнены `gofmt`, `go build ./...`, `go vet ./...` и `go test ./... -count=1`
на Go 1.26.0. Основной CI evidence реализации: PR #42, verify run
`50763689122` (commit `9aa99bf`), все 14 jobs зелёные; watcher подтвердил
итоговый `success`.

## Документационное ревью и контракт

- [x] 1. Провести документационное ревью proposal, design, delta specs
  (`harness-bootstrap`, `harness-docs-links-setup`, `ci-watcher`,
  `harness-release`) и tasks; проверить соответствие ADR-0002 и
  `docs/architecture.md`. Evidence: принятый контракт и уточнения ревью
  зафиксированы в `contract-acceptance.md`; ADR-0002 и
  `docs/architecture.md` согласованы с bundle.
- [x] 2. Зафиксировать отдельное contract acceptance пользователя до
  реализации: единый `groundwork`, два бинарника на цель (12 артефактов),
  агентский bootstrap без Go-установщика, модуль `docs-links`, настраиваемый
  `groundwork-ci-watch`, единый релиз после работ 1+2. Evidence:
  `contract-acceptance.md` (дата 2026-12-19).

## Harness, каталог частей и bootstrap

- [x] 3. Добавить корневой `BOOTSTRAP.md` и ссылку на него из `README.md`;
  описать в инструкции шаги preflight, одного сообщения с частями, dry-run,
  применения, пост-проверки и итогового отчёта без Go-установщика и lifecycle.
  Evidence: `BOOTSTRAP.md` и ссылка в `README.md`; проверка путей и шагов
  выполняется `harness-validate --bootstrap BOOTSTRAP.md` и
  `scripts/test-bootstrap.sh` в CI run `50763689122`.
- [x] 4. Создать каталог частей `harness/` с `manifest.json`
  (`groundwork-harness-manifest-v1`), общим `README.md` и `README.md` каждой
  части: `core-rules`, `adapters/neutral`, `adapters/opencode`, `docs-links`,
  `ci-watcher`, `review-gate`, `sdd`, `presets`. Evidence:
  `harness/manifest.json` (8 частей) и `harness/**/README.md`;
  `harness-validate` подтверждает `harness manifest ok: 8 parts`.
- [x] 5. Перенести в `core-rules` только обобщённые проверенные правила из
  текущей практики; вынести стеко-/процессо-специфичное в опциональные
  части/presets; исключить машинные пути и учебный контекст. Evidence:
  `harness/core-rules/rules.md`, профильные части и `harness/presets/*`;
  `scripts/verify-release.sh` проверяет отсутствие машинных путей в архивах,
  CI job `release-verify` зелёный в run `50763689122`.
- [x] 6. Реализовать нейтральный baseline/адаптер и OpenCode-адаптер; в
  документации и bootstrap явно указать происхождение из OpenCode и ограничения
  нейтрального режима. Evidence:
  `harness/adapters/neutral/README.md`, `neutral-baseline.md`,
  `harness/adapters/opencode/README.md` и файлы адаптера; синхронность
  OpenCode-копий проверяет `scripts/check-harness-sync.sh`, bootstrap-тесты
  обоих адаптеров зелёные в CI run `50763689122`.
- [x] 7. Реализовать модуль `docs-links`: Markdown-скилл/инструкция и шаблон
  `profile.json`; сценарий discovery по `docs/` и `.md`, показ семейств и
  реестров, черновик `status: draft` без self-approval, запуск
  `groundwork docs.links`, объяснение `unscanned_reference`/findings и
  добавление CI-шага только с согласия человека. Evidence:
  `harness/docs-links/SKILL.md` и `templates/profile.json`;
  `scripts/test-bootstrap.sh` проверяет установку черновика и штатный
  `profile_not_approved` (exit `2`) в CI run `50763689122`.
- [x] 8. Добавить в CI валидатор `harness/manifest.json` (пути, дубликаты id,
  зависимости, циклы, конфликты, существование README/файлов, ровно один
  `required: true` — `core-rules`) и тестовые фикстуры валидного/битого
  манифеста. Evidence: `internal/harnesscatalog`, `tools/harness-validate` и
  их тесты; CI job `build, vet, test` (включая валидацию каталога и конфига)
  зелёный в run `50763689122`.
- [x] 9. Реализовать и проверить сценарии bootstrap на тестовых проектах:
  рекомендованный набор, корректировка выбора, dry-run, конфликты
  (управляемый блок `<!-- harness:start -->`/`<!-- harness:end -->`, слияние,
  отказ), идемпотентность повторного запуска, отсутствие состояния/lifecycle.
  Evidence: `scripts/bootstrap-fixture.sh`, `scripts/test-bootstrap.sh` и
  `scripts/harness-post-check.sh`; сценарии minimal/extended, neutral/opencode,
  managed block, merge/refuse, повторный запуск и пост-проверка выполняются в
  CI job `build, vet, test` и bootstrap-матрице run `50763689122`.
- [x] 10. Проверить preflight/получение бинарников: локально из архива,
  скачивание из GitHub Releases при отсутствии в `PATH` с проверкой
  `SHA256SUMS`, offline-инструкция; отсутствие сети/credentials не блокирует
  установку без `ci-watcher`; `git`/`sh` проверяются всегда. Evidence:
  `BOOTSTRAP.md` §1/§4 фиксирует preflight, локальный архив, GitHub Releases с
  `SHA256SUMS`, offline-инструкцию и независимость установки без `ci-watcher`
  от сети/credentials; CI bootstrap jobs run `50763689122` проверяют
  распаковку локального релизного архива, standalone-бинарники и
  bootstrap/пост-проверку; после публикации скачаны все ассеты
  https://github.com/VladislavChernov/groundwork/releases/tag/v0.4.0,
  `SHA256SUMS` совпал 6/6, Windows-архив прошёл `verify-standalone.sh`
  (`groundwork 0.4.0`, exit `0`).
- [x] 11. Удалить/заменить PowerShell-скрипты и PS-hook harness
  (`scripts/ci-watch.ps1`, `scripts/install-hooks.ps1`,
  `.githooks/pre-push-ci-watch.ps1` и т.п.); hooks перевести на POSIX `sh`
  (включая Git for Windows); обновить `AGENTS.md` и harness-документацию.
  Evidence: PowerShell-файлы удалены; `.githooks/pre-push` и
  `harness/ci-watcher/hooks/pre-push` — POSIX `sh`;
  `scripts/check-no-powershell.sh`, `scripts/test-hooks.sh` и bootstrap-тесты
  hook через `sh` зелёные в CI run `50763689122`.

## `ci-watcher` и бинарник `groundwork-ci-watch`

- [x] 12. Реализовать отдельный Go-бинарник `cmd/groundwork-ci-watch`:
  конфиг `groundwork-ci-watch-config-v1` + CLI-переопределения, провайдер
  только `github-actions` (иначе `provider not supported`), валидация
  конфига/аргументов до сетевых запросов. Evidence:
  `cmd/groundwork-ci-watch/main.go`, `internal/ciwatch/config.go` и тесты
  конфига/CLI; CI job `build, vet, test` run `50763689122`.
- [x] 13. Реализовать discovery run по workflow/head_sha/event с bounded
  polling/таймаутом, детерминированный выбор run, ожидание PR head при
  `wait_for_head_seconds`, различение событий `push`/`pull_request`.
  Evidence: `internal/ciwatch/watch.go`, `github.go` и mock-API тесты; CI
  job `build, vet, test` run `50763689122`.
- [x] 14. Реализовать state machine (`success`, `failure`, `cancelled`,
  `timeout`, `error`), оценку обязательных jobs по точному имени, matrix jobs
  как отдельные jobs, отсутствующий job = не success, bounded jobs timeout.
  Evidence: `internal/ciwatch/watch.go` и тесты state machine/дубликатов/
  отсутствующих jobs; CI job `build, vet, test` run `50763689122`.
- [x] 15. Реализовать стабильный JSON-отчёт
  `groundwork-ci-watch-report-v1`, exit codes `0`/`1`/`2`, redaction токена,
  загрузку логов только failed jobs и только в явный `logs_dir`, отсутствие
  merge/редактирования файлов и идемпотентное повторное чтение run. Evidence:
  `internal/ciwatch/report.go`, `watch.go`, `atomicfile` и тесты отчёта,
  redaction, логов и повторного чтения; CI job `build, vet, test` run
  `50763689122`.
- [x] 16. Реализовать проектный конфиг `groundwork` для `verify.yml` (workflow
  `verify`, jobs `gofmt`, `build, vet, test`, `self-check` и все 6
  cross-compile целей); обновить `verify.yml` до 6 целей cross-compile.
  Evidence: `.groundwork/ci-watch.json` (14 фактических display names) и
  `.github/workflows/verify.yml`; `harness-validate --ci-watch-config` и CI
  run `50763689122` подтверждают соответствие.
- [x] 17. Реализовать модуль `ci-watcher`: Markdown skill/команду (OpenCode
  `/ci-watch` и нейтральную инструкцию), POSIX `sh` hook с
  `GROUNDWORK_CI_WATCH=never`/`auto`/`always`, фоновый запуск без блокировки
  push, отчёт в `report_dir`; hook не использует PowerShell/`jq`/`curl`/`python`.
  Evidence: `harness/ci-watcher/SKILL.md`,
  `harness/adapters/opencode/commands/ci-watch.md`,
  `harness/ci-watcher/hooks/pre-push`; `scripts/test-hooks.sh`,
  `scripts/test-bootstrap.sh` и `scripts/check-no-powershell.sh` зелёные в CI
  run `50763689122`.
- [x] 18. Добавить тесты watcher против замоканного GitHub API: несколько
  workflow/наборов jobs, delayed discovery, два run на один push, matrix jobs,
  failure, cancelled, timeout, отсутствие run/job, повторное чтение,
  redaction токена, загрузка логов, конфиг/CLI precedence, неподдерживаемый
  провайдер и ошибки сети/credentials. Evidence: зелёный CI job
  `build, vet, test` run `50763689122`; локально `go test ./... -count=1`
  (Go 1.26.0) также прошёл.

## Упаковка, CI и релиз

- [x] 19. Добавить релизную сборку для 6 целей: `groundwork` и
  `groundwork-ci-watch`, архивы
  `groundwork-<version>-<os>-<arch>.tar.gz`/`.zip` с `BOOTSTRAP.md`,
  `harness/` (`manifest.json`), `README.md`, `docs/`, `LICENSE.md`; единая
  версия релиза, исполняемые биты Unix, `.exe` на Windows. Evidence:
  `scripts/build-release.sh`, `VERSION` (`0.4.0`); CI job `release-package`
  run `50763689122` собрал 6 архивов и `SHA256SUMS`; локальная сборка и
  проверка режимов 755 в tar-списке также подтверждены.
- [x] 20. Добавить CI-проверку архивов: валидация manifest, соответствие
  файлов, отсутствие `review/`, `.git/ci-watch/`, временных файлов, машинных
  путей и заметок; `SHA256SUMS`; запуск `groundwork` без harness и
  `groundwork-ci-watch` без `BOOTSTRAP.md`. Evidence:
  `scripts/verify-release.sh`, `scripts/verify-standalone.sh`; CI job
  `release-verify` зелёный в run `50763689122`; скачанный `release-dist`
  этого run проверен локально по `SHA256SUMS` (6/6 совпали).
- [x] 21. Добавить CI-матрицу ОС (Linux/Windows/macOS): распаковка релизного
  артефакта, bootstrap/пост-проверка выбранных частей (минимум `core-rules`,
  расширенный набор с адаптером/`docs-links`/`ci-watcher`/SDD), повторный
  запуск, проверка hooks через `sh` и отсутствия PowerShell/`pwsh`. Evidence:
  CI jobs `bootstrap linux`, `bootstrap windows`, `bootstrap macos` зелёные в
  run `50763689122`; каждый распаковывает host-архив и запускает
  `verify-standalone.sh` и `test-bootstrap.sh release-target`.
- [x] 22. Обновить публичную документацию: `README.md`, `CHANGELOG.md`,
  `docs/harness/ci-watcher.md`, `docs/harness/review-gate.md`,
  `docs/docs-links.md`, `docs/self-check.md`, release records; убрать
  расхождения по командам/флагам/составу компонентов и PowerShell-инструкции.
  Evidence: перечисленные документы обновлены в PR #42; `README.md` ссылается
  на `BOOTSTRAP.md`; CI run `50763689122` зелёный; release record
  `release-v0.4.0.md` подготовлен.

## Приёмка и архивирование

- [x] 23. Выпустить единый релиз после работ 1+2 (version/tag — по решению
  release acceptance): релизные ассеты, `SHA256SUMS`, release record с
  evidence CI-матрицы и проверки установки; провести delivery acceptance с
  watcher. Evidence: version `0.4.0`; PR #42 verify runs
  `50763689122`/`50764742446` зелёные; PR #42 merged в `main` (`a4621ab`),
  push run `50765203732` зелёный, watcher подтвердил `success`; tag `v0.4.0`
  указывает на evidence-merge `f4d132b`; GitHub Release опубликован
  2026-12-21: https://github.com/VladislavChernov/groundwork/releases/tag/v0.4.0
  — 6 архивов и `SHA256SUMS`, скачанные ассеты сверены с `SHA256SUMS` (6/6);
  явная финальная приёмка пользователем получена 2026-12-21 (команда «делай»
  после предъявления delivery evidence); подробности в `release-v0.4.0.md`.
- [x] 24. После явной финальной приёмки пользователем: свести delta specs
  `harness-bootstrap`, `harness-docs-links-setup`, `ci-watcher`,
  `harness-release` в `openspec/specs/<capability>/spec.md` и перенести bundle
  в `openspec/changes/archive/YYYY-MM-DD-add-portable-harness/`. Evidence:
  созданы `openspec/specs/harness-bootstrap/spec.md`,
  `openspec/specs/harness-docs-links-setup/spec.md`,
  `openspec/specs/ci-watcher/spec.md`,
  `openspec/specs/harness-release/spec.md`; MODIFIED-требование
  `docs-links-cli-contract` сведено в `openspec/specs/docs-links/spec.md`;
  bundle перенесён в `openspec/changes/archive/2026-12-21-add-portable-harness/`.
