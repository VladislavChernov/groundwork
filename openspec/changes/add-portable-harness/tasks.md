# Задачи: переносимый harness, агентский bootstrap и настраиваемый CI watcher

Все пункты требуют фактической проверки. Локальные Go-команды
(`gofmt`/`go test`/`go vet`/`go build`) не запускаются; сборка, тесты и
кросс-компиляция выполняются в GitHub Actions. До contract acceptance
реализация не начинается.

## Документационное ревью и контракт

- [ ] 1. Провести документационное ревью proposal, design, delta specs
  (`harness-bootstrap`, `harness-docs-links-setup`, `ci-watcher`,
  `harness-release`) и tasks; проверить соответствие ADR-0002 и
  `docs/architecture.md`. Evidence: review findings/исправления в bundle.
- [ ] 2. Зафиксировать отдельное contract acceptance пользователя до
  реализации: единый `groundwork`, два бинарника на цель (12 артефактов),
  агентский bootstrap без Go-установщика, модуль `docs-links`, настраиваемый
  `groundwork-ci-watch`, единый релиз после работ 1+2.

## Harness, каталог частей и bootstrap

- [ ] 3. Добавить корневой `BOOTSTRAP.md` и ссылку на него из `README.md`;
  описать в инструкции шаги preflight, одного сообщения с частями, dry-run,
  применения, пост-проверки и итогового отчёта без Go-установщика и lifecycle.
- [ ] 4. Создать каталог частей `harness/` с `manifest.json`
  (`groundwork-harness-manifest-v1`), общим `README.md` и `README.md` каждой
  части: `core-rules`, `adapters/neutral`, `adapters/opencode`, `docs-links`,
  `ci-watcher`, `review-gate`, `sdd`, `presets`.
- [ ] 5. Перенести в `core-rules` только обобщённые проверенные правила из
  текущей практики; вынести стеко-/процессо-специфичное в опциональные
  части/presets; исключить машинные пути и учебный контекст.
- [ ] 6. Реализовать нейтральный baseline/адаптер и OpenCode-адаптер; в
  документации и bootstrap явно указать происхождение из OpenCode и ограничения
  нейтрального режима.
- [ ] 7. Реализовать модуль `docs-links`: Markdown-скилл/инструкция и шаблон
  `profile.json`; сценарий discovery по `docs/` и `.md`, показ семейств и
  реестров, черновик `status: draft` без self-approval, запуск
  `groundwork docs.links`, объяснение `unscanned_reference`/findings и
  добавление CI-шага только с согласия человека.
- [ ] 8. Добавить в CI валидатор `harness/manifest.json` (пути, дубликаты id,
  зависимости, циклы, конфликты, существование README/файлов, ровно один
  `required: true` — `core-rules`) и тестовые фикстуры валидного/битого
  манифеста.
- [ ] 9. Реализовать и проверить сценарии bootstrap на тестовых проектах:
  рекомендованный набор, корректировка выбора, dry-run, конфликты
  (управляемый блок `<!-- harness:start -->`/`<!-- harness:end -->`, слияние,
  отказ), идемпотентность повторного запуска, отсутствие состояния/lifecycle.
- [ ] 10. Проверить preflight/получение бинарников: локально из архива,
  скачивание из GitHub Releases при отсутствии в `PATH` с проверкой
  `SHA256SUMS`, offline-инструкция; отсутствие сети/credentials не блокирует
  установку без `ci-watcher`; `git`/`sh` проверяются всегда.
- [ ] 11. Удалить/заменить PowerShell-скрипты и PS-hook harness
  (`scripts/ci-watch.ps1`, `scripts/install-hooks.ps1`,
  `.githooks/pre-push-ci-watch.ps1` и т.п.); hooks перевести на POSIX `sh`
  (включая Git for Windows); обновить `AGENTS.md` и harness-документацию.

## `ci-watcher` и бинарник `groundwork-ci-watch`

- [ ] 12. Реализовать отдельный Go-бинарник `cmd/groundwork-ci-watch`:
  конфиг `groundwork-ci-watch-config-v1` + CLI-переопределения, провайдер
  только `github-actions` (иначе `provider not supported`), валидация
  конфига/аргументов до сетевых запросов.
- [ ] 13. Реализовать discovery run по workflow/head_sha/event с bounded
  polling/таймаутом, детерминированный выбор run, ожидание PR head при
  `wait_for_head_seconds`, различение событий `push`/`pull_request`.
- [ ] 14. Реализовать state machine (`success`, `failure`, `cancelled`,
  `timeout`, `error`), оценку обязательных jobs по точному имени, matrix jobs
  как отдельные jobs, отсутствующий job = не success, bounded jobs timeout.
- [ ] 15. Реализовать стабильный JSON-отчёт
  `groundwork-ci-watch-report-v1`, exit codes `0`/`1`/`2`, redaction токена,
  загрузку логов только failed jobs и только в явный `logs_dir`, отсутствие
  merge/редактирования файлов и идемпотентное повторное чтение run.
- [ ] 16. Реализовать проектный конфиг `groundwork` для `verify.yml` (workflow
  `verify`, jobs `gofmt`, `build, vet, test`, `self-check` и все 6
  cross-compile целей); обновить `verify.yml` до 6 целей cross-compile.
- [ ] 17. Реализовать модуль `ci-watcher`: Markdown skill/команду (OpenCode
  `/ci-watch` и нейтральную инструкцию), POSIX `sh` hook с
  `GROUNDWORK_CI_WATCH=never`/`auto`/`always`, фоновый запуск без блокировки
  push, отчёт в `report_dir`; hook не использует PowerShell/`jq`/`curl`/`python`.
- [ ] 18. Добавить тесты watcher против замоканного GitHub API: несколько
  workflow/наборов jobs, delayed discovery, два run на один push, matrix jobs,
  failure, cancelled, timeout, отсутствие run/job, повторное чтение,
  redaction токена, загрузка логов, конфиг/CLI precedence, неподдерживаемый
  провайдер и ошибки сети/credentials. Evidence: зелёный CI job.

## Упаковка, CI и релиз

- [ ] 19. Добавить релизную сборку для 6 целей: `groundwork` и
  `groundwork-ci-watch`, архивы
  `groundwork-<version>-<os>-<arch>.tar.gz`/`.zip` с `BOOTSTRAP.md`,
  `harness/` (`manifest.json`), `README.md`, `docs/`, `LICENSE.md`; единая
  версия релиза, исполняемые биты Unix, `.exe` на Windows.
- [ ] 20. Добавить CI-проверку архивов: валидация manifest, соответствие
  файлов, отсутствие `review/`, `.git/ci-watch/`, временных файлов, машинных
  путей и заметок; `SHA256SUMS`; запуск `groundwork` без harness и
  `groundwork-ci-watch` без `BOOTSTRAP.md`.
- [ ] 21. Добавить CI-матрицу ОС (Linux/Windows/macOS): распаковка релизного
  артефакта, bootstrap/пост-проверка выбранных частей (минимум `core-rules`,
  расширенный набор с адаптером/`docs-links`/`ci-watcher`/SDD), повторный
  запуск, проверка hooks через `sh` и отсутствия PowerShell/`pwsh`.
- [ ] 22. Обновить публичную документацию: `README.md`, `CHANGELOG.md`,
  `docs/harness/ci-watcher.md`, `docs/harness/review-gate.md`,
  `docs/docs-links.md`, `docs/self-check.md`, release records; убрать
  расхождения по командам/флагам/составу компонентов и PowerShell-инструкции.

## Приёмка и архивирование

- [ ] 23. Выпустить единый релиз после работ 1+2 (version/tag — по решению
  release acceptance): релизные ассеты, `SHA256SUMS`, release record с
  evidence CI-матрицы и проверки установки; провести delivery acceptance с
  watcher.
- [ ] 24. После явной финальной приёмки пользователем: свести delta specs
  `harness-bootstrap`, `harness-docs-links-setup`, `ci-watcher`,
  `harness-release` в `openspec/specs/<capability>/spec.md` и перенести bundle
  в `openspec/changes/archive/YYYY-MM-DD-add-portable-harness/`.
