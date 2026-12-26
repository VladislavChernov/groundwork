# Задачи: проверка снятых символов и лексики `docs.consistency`

Все пункты требуют фактической проверки. ADR-0005 и контракт `docs.consistency`
приняты пользователем 2026-12-23; реализация добавлена по задачам ниже,
финальная приёмка поставки получена 2026-12-23. Отметка `[x]` ставится только
после проверенного выполнения с указанным evidence.

## Документационное ревью и контракт

- [x] 1. Провести документационное ревью `proposal.md`, `design.md`,
  `specs/docs-consistency/spec.md` и `tasks.md`; проверить соответствие
  ADR-0005, `docs/architecture.md` и `PROJECT.md`, согласованность закрытых
  списков findings/errors, формы JSON, сортировки, счётчиков и границ первого
  среза; устранить противоречия до реализации. Evidence: заполнить датой,
  результатом ревью, списком исправленных противоречий и проверкой
  относительных ссылок.
  **Evidence (2026-12-23):** ревью проведено до contract acceptance; закрытые
  списки findings/errors, поля JSON, сортировка, счётчики, exit codes,
  приоритет preflight-стадий и границы первого среза согласованы с ADR-0005,
  `docs/architecture.md` и `PROJECT.md`. Противоречий, требовавших правки
  контракта, не выявлено; относительные ссылки bundle проверены.
- [x] 2. Получить явное подтверждение пользователем ADR-0005 и архитектурной
  границы `docs.consistency`, затем отдельное contract acceptance bundle до
  реализации; создать `contract-acceptance.md` только после этого решения,
  перевести ADR-0005 в статус «принято», перевести `docs.consistency` в
  `accepted` в статусных документах и зафиксировать, что реализация ещё не
  началась. Evidence: заполнить датой, формулировкой подтверждения, списком
  обновлённых документов и ссылкой на `contract-acceptance.md`.
  **Evidence (2026-12-23):** пользователь подтвердил: «все принято. делай».
  Создан [`contract-acceptance.md`](contract-acceptance.md); ADR-0005 переведён
  в статус «принято»; статус `docs.consistency` переведён в `accepted` в
  `PROJECT.md`, `README.md`, `docs/architecture.md`, `docs/concept.md`,
  `docs/goals.md`, `openspec/project.md` до начала реализации.

## Конфиг, корень и CLI

- [x] 3. Реализовать загрузку и строгую валидацию конфига
  `groundwork-docs-consistency-config-v1`: UTF-8 JSON-объект без BOM, мусора и
  дублирующихся членов на любом уровне, закрытые поля верхнего уровня и
  вложенных объектов, точная версия, правила `root`, непустые уникальные
  `include_selectors`, уникальные `exclude_selectors` с `selector`/`reason`,
  уникальные `retired` с `id`, `term`, `reason`, `match`, `case_sensitive`,
  уникальными непустыми `probes`, опциональные уникальные `exceptions` с
  корректными `term_id`, `path`, `reason`.
  **Evidence (2026-12-23):** `internal/checks/docsconsistency/config.go`
  (строгий UTF-8 JSON без BOM и хвостового мусора, рекурсивная проверка
  дублирующихся членов, закрытые поля, точная версия, `root`, селекторы,
  `retired`, `probes`, `exceptions`, уникальность и непустота);
  `internal/checks/docsconsistency/config_test.go` —
  `TestParseConfigValid`, `TestParseConfigInvalid`,
  `TestParseConfigSelectorErrorsCarrySelector`,
  `TestInvalidConfigErrorMessageIsStable` (матрица валидных/невалидных ветвей).
  На Go 1.26.0: `gofmt -l .` пусто, `go vet ./...`,
  `go test ./... -count=1` — зелёные.
- [x] 4. Реализовать выбор конфига, корня и селекторов без discovery:
  default-конфиг `.groundwork/docs-consistency.json` от текущего каталога,
  приоритет `--config`; `root` конфига от каталога файла конфига; `--root` от
  текущего каталога или абсолютный и приоритетнее конфига; валидация
  перекрытого синтаксиса `root` без проверки его существования; селекторы
  root-relative с `/`, регистрозависимые, `*`, `?`, `**`, нормализацией
  избыточных `.` и повторных `/`, с запретом абсолютных путей, ведущего `/`,
  `\`, NUL и `..`/выхода за корень.
  **Evidence (2026-12-23):** выбор путей и корня в
  `internal/checks/docsconsistency/run.go` (без discovery; переиспользован
  `internal/scope/select.go`); `run_scope_test.go` —
  `TestRunConfigRootResolvedFromConfigDirectory`,
  `TestRunConfigRootDotResolvesFromConfigDirectory`,
  `TestRunRootFlagOverridesMissingConfigRoot`,
  `TestRunRootFlagStillValidatesConfigRootSyntax`, `TestRunRootInvalid`,
  `TestRunSelectorsQuestionMarkAndLiteralCharacters`,
  `TestRunDenormalizedSelectorsPreservedAsRaw`; CLI —
  `TestDocsConsistencyDefaultConfigAndExplicitOverride`,
  `TestDocsConsistencyRootResolutionAndFlagPrecedence`.
- [x] 5. Добавить подкоманду `groundwork docs.consistency` в существующий
  единый CLI: `--config`, `--root`, `--output`, `--pretty`, `--help`, ошибки
  использования в `stderr` с exit `2`, компактный JSON с завершающим `\n` в
  `stdout` или в файл `--output`, пустой `stdout` при `--output`, отступ в два
  пробела при `--pretty`, код `2` при ошибке записи `--output` и запрет
  перезаписи `--output` конфига или выбранного исходного файла. Новый бинарник
  MUST NOT вводиться.
  **Evidence (2026-12-23):** `cmd/groundwork/main.go` (usage, dispatch,
  `runDocsConsistency`, запись через `internal/atomicfile`);
  `cmd/groundwork/docs_consistency_test.go` —
  `TestDocsConsistencyRootHelpAndUsage`, `TestDocsConsistencyUsageErrors`,
  `TestDocsConsistencyExitCodesAndFixtures`,
  `TestDocsConsistencyPrettyAndOutputFile`,
  `TestDocsConsistencyOutputWriteFailure`,
  `TestDocsConsistencyOutputCollisionDoesNotOverwriteInputs`; релизные
  скрипты и состав «два бинарника на цель × 6 целей» не изменялись,
  `.github/workflows/verify.yml` по-прежнему собирает только `groundwork` и
  `groundwork-ci-watch`.

## Область, сопоставление и meta-guard

- [x] 6. Реализовать сбор кандидатов и разрешение `source_scope`: обычные файлы
  под эффективным корнем без обхода символических ссылок, нормализация и
  дедупликация путей; объединение include-селекторов, применение исключений
  после включений, приоритет исключений; ошибки `include_selector_no_match`,
  `exclude_selector_no_match`, `empty_scope` без дублирования `empty_scope` при
  ошибке селектора; формирование отсортированного `excluded_sources` с
  совпавшими селекторами.
  **Evidence (2026-12-23):** `walkRegularFiles` и вызов `scope.Select` в
  `internal/checks/docsconsistency/run.go`; `run_scope_test.go` —
  `TestRunScopeUnionExclusionsAndExcludedSources`,
  `TestRunExcludedFileIsNeverScanned`, `TestRunScopeSelectorErrors`,
  `TestRunSelectorsQuestionMarkAndLiteralCharacters`,
  `TestRunDenormalizedSelectorsPreservedAsRaw`; `isolation_test.go` —
  `TestRunSymlinksAreNotCandidates`.
- [x] 7. Реализовать preflight чтения выбранных файлов до поиска: каждый
  выбранный файл читается как обычный файл; отсутствующие/нечитаемые/не-обычные
  файлы перечисляются как `input_unreadable` с root-relative путём, exit `2`,
  `status: error`, пустые `findings`/`excluded_sources`, нулевые счётчики кроме
  `error_count`, поиск не начинается.
  **Evidence (2026-12-23):** `readSelectedInputs` и порядок стадий preflight в
  `internal/checks/docsconsistency/run.go`; `run_scope_test.go` —
  `TestRunUnreadableSelectedInputUnit` (отсутствующий файл, каталог, symlink),
  `TestRunUnreadableSelectedInputPreflight` (два недоступных файла, POSIX
  chmod; на Windows пропущен и исполняется в ubuntu CI);
  `isolation_test.go` — `TestRunUnreadableDirectoryDuringWalk` (POSIX chmod;
  на Windows пропущен и исполняется в ubuntu CI); `run_test.go` —
  `TestRunInvalidConfigurationStopsBeforeProbesAndRoot` и
  `TestRunProbeMetaGuardFailures` подтверждают приоритет стадий preflight.
- [x] 8. Реализовать поиск снятых символов: `match: "substring"` и
  `match: "word"` с ASCII-границей `[A-Za-z0-9_]`, `case_sensitive: true` и
  ASCII-only case folding при `false`, побайтовое сканирование без разбора
  Markdown/кодировок, не перекрывающиеся совпадения слева направо, сдвиг на
  байт при отклонении границей, независимость записей реестра, 1-based
  `line`/`column` с учётом `\r` и `\n`, finding `retired_term_found`.
  **Evidence (2026-12-23):** `internal/checks/docsconsistency/match.go`;
  `match_test.go` — `TestMatchOffsetsSubstring`,
  `TestMatchOffsetsWordBoundaries`, `TestMatchesAnyUsesBoundaries`,
  `TestLineIndexPositions`, `TestLineIndexCRLFAndUTF8ByteColumns` (регистр,
  границы, не-ASCII, перекрытия, сдвиг на байт, строки/байтовые колонки);
  fixtures `testdata/clean`, `testdata/retired` и `run_test.go` —
  `TestRunFixtures`; CLI — `TestDocsConsistencyExitCodesAndFixtures`.
- [x] 9. Реализовать meta-guard probes: до выбора корня и сканирования каждый
  probe каждой записи проверяется тем же правилом; необнаруженный probe даёт
  `probe_not_matched` с `term_id` (по ошибке на запись), exit `2`, без
  сканирования; при успехе `probes_checked` равен суммарному числу probes;
  probes не дают `retired_term_found`.
  **Evidence (2026-12-23):** цикл проверки probes до выбора корня в
  `internal/checks/docsconsistency/run.go`; `run_test.go` —
  `TestRunProbeMetaGuardFailures` (несколько записей, границы и регистр,
  приоритет над корнем), `TestRunProbeWordBoundaryFailure`,
  `TestRunProbeSuccessCountsAndDoesNotScanProbes` (счётчик и отсутствие
  findings от probes), `TestRunInvalidConfigurationStopsBeforeProbesAndRoot`.
- [x] 10. Реализовать исключения: подавление совпадений только для пары
  `(term_id, path)`, учёт `matches_excepted` и `exceptions_used`, finding
  `unused_exception` с `line: null`/`column: null` для неиспользованного
  исключения, продолжение сканирования остальных файлов и терминов, инвариант
  `finding_count = (matches_detected - matches_excepted) +
  (exceptions_total - exceptions_used)`.
  **Evidence (2026-12-23):** `exceptionIndex` и `exceptionsUsedFlags` в
  `internal/checks/docsconsistency/run.go`; `run_exceptions_test.go` —
  `TestRunUsedExceptionSuppressesAndCounts`,
  `TestRunUsedExceptionCanMakeResultClean`,
  `TestRunUnusedExceptionsAreFindingsAndScanContinues`,
  `TestRunExceptionScopeIsExactTermAndPath`,
  `TestRunExceptionOnExcludedFileIsUnused`; fixture
  `testdata/unused-exception` и `TestRunFixtures`; инвариант счётчиков также
  проверяется в `TestRunDeterministicOutput` и `types_test.go`.

## Результат, тесты и изоляция

- [x] 11. Реализовать JSON `groundwork-docs-consistency-result-v1`: точные
  верхнеуровневые поля, закрытые списки findings/errors, форма записей с
  `null`-полями, детерминированная сортировка `findings`/`errors`/
  `excluded_sources`, сводка и все счётчики, отсутствие временных меток,
  секретов и абсолютных машинных путей, статусы `clean`/`findings`/`error` и
  exit codes `0`/`1`/`2` с приоритетом ошибки.
  **Evidence (2026-12-23):** `internal/checks/docsconsistency/types.go`
  (`Canonical`, `EncodeJSON`, `ExitCode`, закрытые `FindingKind`/`ErrorKind`,
  точные JSON-теги и сортировки); `types_test.go` —
  `TestResultCanonicalSorting`, `TestResultErrorCanonicalSortingAndShape`,
  `TestEncodeJSONShapeAndPretty` (точные ключи, `[]` вместо `null`, `null`
  позиции, компактный/pretty, сортировки); `run_exceptions_test.go` —
  `TestRunDeterministicOutput`; `isolation_test.go` —
  `TestRunNoMachinePathsInResultMessages`.
- [x] 12. Добавить fixtures и тесты на read-only поведение, детерминизм,
  отсутствие обращений к harness-манифесту, сети, LLM и внешним командам,
  переносимость путей и переводов строк, ошибки CLI и `--output`.
  **Evidence (2026-12-23):** fixtures
  `internal/checks/docsconsistency/testdata/{clean,retired,unused-exception}`
  и `TestRunFixtures`; `isolation_test.go` —
  `TestRunIsReadOnlyAndCreatesNoStateFiles` (снимок дерева до/после),
  `TestRunOutputCollisionReturnsError` (конфиг, выбранные/исключённые файлы,
  алиасы, жёсткая ссылка, приоритет над ошибками конфига/селектора),
  `TestRunNoMachinePathsInResultMessages`; `isolation_static_test.go` —
  `TestPackageAvoidsNetworkExternalCommandsAndHarnessReferences` (AST-проверка
  импортов и запрет ссылок на harness/сеть/внешние команды),
  `TestFixturesUseLFWithoutBOM`; `cmd/groundwork/docs_consistency_test.go`
  покрывает CLI, `--output`, ошибки записи и dogfood. На Go 1.26.0:
  `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `gofmt -l .`
  (пусто) — зелёные; проверки `chmod` на Windows пропущены и исполняются в
  ubuntu CI.

## Интеграция в репозиторий и CI

- [x] 13. Добавить проектный конфиг `.groundwork/docs-consistency.json` с
  явным реестром снятых символов/лексики, областью и исключениями (если нужны);
  dogfood-проверка на текущем репозитории MUST возвращать `clean`, exit `0`;
  намеренно внесённый fixture с возвратом снятого символа MUST давать
  `retired_term_found`, exit `1`, а неиспользованное исключение —
  `unused_exception`, exit `1`.
  **Evidence (2026-12-23):** `.groundwork/docs-consistency.json` (два снятых
  идентификатора с probes, include-селекторы живой документации/кода/скриптов,
  исключения `.groundwork/**`, `openspec/changes/archive/**`,
  `docs/harness/fixtures/**`); локальный запуск собранного
  `groundwork docs.consistency` вернул `status: clean`, exit `0`
  (`source_files_scanned: 185`, `source_files_excluded: 80`,
  `retired_terms_checked: 2`, `probes_checked: 3`, `finding_count: 0`,
  `error_count: 0`); `TestDocsConsistencyDogfoodConfig` проверяет dogfood;
  fixtures `testdata/retired` (`retired_term_found`, `line: 3`,
  `column: 20`, exit `1`) и `testdata/unused-exception` (`unused_exception`,
  `line: null`, `column: null`, exit `1`) проверены в `TestRunFixtures` и
  `TestDocsConsistencyExitCodesAndFixtures`.
- [x] 14. Добавить шаг `groundwork docs.consistency` в существующий CI job
  `build, vet, test` в `.github/workflows/verify.yml`; не добавлять новый job
  и не изменять список jobs в `.groundwork/ci-watch.json`. Подтвердить
  требуемые CI jobs и детерминированный watcher для head PR согласно политике
  репозитория.
  **Evidence (2026-12-23):** в `.github/workflows/verify.yml` в существующем job
  `build, vet, test` добавлен шаг `Check docs consistency`
  (`run: ./bin/groundwork docs.consistency`); новый job не добавлялся,
  `.groundwork/ci-watch.json` и набор из 14 jobs не изменялись. Коммит
  `c839ce43092fc251e1d933df7499c53f894cb64a`, PR #47, workflow `verify`
  (`pull_request`), run `51341749429`
  (https://github.com/VladislavChernov/groundwork/actions/runs/51341749429):
  `status: completed`, `conclusion: success`, все 14 jobs `success` —
  `gofmt`, `build, vet, test`, `self-check`, `cross-compile linux/amd64`,
  `cross-compile linux/arm64`, `cross-compile windows/amd64`,
  `cross-compile windows/arm64`, `cross-compile darwin/amd64`,
  `cross-compile darwin/arm64`, `release-package`, `release-verify`,
  `bootstrap linux`, `bootstrap windows`, `bootstrap macos`. Детерминированный
  watcher на head SHA `c839ce43092fc251e1d933df7499c53f894cb64a`: `state:
  success`, exit `0`, `run_id: 51341749429`, выбранные 13 non-macOS jobs
  `completed/success`; весь run и job `bootstrap macos` дополнительно
  подтверждены через GitHub API как `completed/success`.
  На evidence-коммите `3dca8a3261e655f898b8b26b46ecb4c8df2d0082` (run
  `51344402617`, attempt 2 после `rerun-failed-jobs`) все 13 non-macOS jobs
  завершились `completed/success`, а `bootstrap macos` дважды получил
  `completed/cancelled` после 15 минут ожидания без назначенного runner
  (macOS runner недоступен). По явному решению пользователя от 2026-12-23
  повторно непрошедший macOS job пропускается; проверка кода и реализации
  опирается на полностью зелёный run `51341749429` на
  `c839ce43092fc251e1d933df7499c53f894cb64a`.
- [x] 15. Обновить документацию реализации: создать публичное описание
  `docs/docs-consistency.md` (CLI, конфиг, область, семантика поиска, probes,
  исключения, JSON, exit codes, границы), добавить ссылки в `README.md` и
  `CHANGELOG.md`, отразить реализованный компонент и пути в
  `docs/architecture.md`, обновить статусные документы по lifecycle без
  противоречий с delta spec.
  **Evidence (2026-12-23):** создан `docs/docs-consistency.md` (команда и
  флаги, конфиг и селекторы, корень/preflight, семантика поиска, probes,
  исключения, JSON/findings/errors/summary, сортировка, exit codes, dogfood и
  границы); обновлены `README.md`, `CHANGELOG.md`, `docs/architecture.md`,
  `docs/goals.md`, `PROJECT.md`, `docs/concept.md`, `openspec/project.md` и
  вводные статусные пометки bundle (`proposal.md`, `design.md`, delta spec,
  `tasks.md`). Статус `docs.consistency` везде остаётся `accepted`,
  финальная приёмка поставки не заявляется, каноническая спецификация и архив
  не созданы. Относительные Markdown-ссылки изменённых документов проверены
  скриптом (0 битых после исправления двух путей), машинные абсолютные пути
  отсутствуют, LF/no BOM проверены; dogfood после изменений — `clean`, exit
  `0`.

## Финальная приёмка и архивирование

- [x] 16. После зелёного CI провести implementation review и получить
  отдельную явную финальную приёмку поставки пользователем; затем свести delta
  в каноническую `openspec/specs/docs-consistency/spec.md`, перенести полный
  bundle в
  `openspec/changes/archive/YYYY-MM-DD-add-docs-consistency/`, перевести
  `docs.consistency` в `implemented` в статусных документах и актуализировать
  `PROJECT.md`, `docs/concept.md`, `docs/goals.md` и `openspec/project.md`.
  Evidence: заполнить датой приёмки, результатами review, ссылкой на
  каноническую спецификацию, путём архива и обновлёнными статусами.
  **Evidence (2026-12-23):** implementation review проведён после зелёного CI:
  проверены строгий разбор конфига, приоритет preflight-стадий, семантика
  селекторов, побайтовый поиск `substring`/`word` и ASCII case folding, probes,
  исключения и `unused_exception`, форма результата и инварианты счётчиков,
  `--output`/`--pretty`, защита от перезаписи входов, exit codes и изоляция;
  блокирующих дефектов не выявлено. Пользователь подтвердил финальную приёмку
  поставки 2026-12-23 формулировкой «делай. потом заполни handoff, что бы
  следующая сессия знала с чего надо начинать работу и что мы вообще делаем».
  Delta сведена в `openspec/specs/docs-consistency/spec.md`; полный bundle
  перенесён в `openspec/changes/archive/2026-12-23-add-docs-consistency/`;
  статус `docs.consistency` переведён в `implemented` в `PROJECT.md`,
  `README.md`, `CHANGELOG.md`, `docs/architecture.md`, `docs/concept.md`,
  `docs/goals.md`, `docs/docs-consistency.md`,
  `docs/decisions/0005-docs-consistency-check.md` и `openspec/project.md`,
  ссылки на delta заменены ссылками на каноническую спецификацию и архив.
  CI evidence: run `51341749429` на коммите `c839ce4` — все 14 jobs `success`,
  включая `bootstrap macos`; на head-коммитах `3dca8a3` и `524129a` все 13
  non-macOS jobs `success`, `bootstrap macos` отменён после 15 минут без
  runner и пропущен по явному решению пользователя от 2026-12-23. Локально
  проверены `gofmt -l .`, `go vet ./...`, `go test ./... -count=1`,
  `go build ./...`, dogfood `docs.consistency` (`clean`), `agents.static`,
  `self-check`, `harness-validate`, относительные Markdown-ссылки, LF/no BOM и
  отсутствие машинных абсолютных путей. PR #47 остаётся открытым и не смержен.
