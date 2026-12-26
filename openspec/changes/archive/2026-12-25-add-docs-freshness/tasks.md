# Задачи: проверка гигиены документации `docs.freshness`

Все пункты требуют фактической проверки. ADR-0006 и контракт `docs.freshness`
приняты пользователем 2026-12-24; реализация добавлена 2026-12-24, проверена
в CI, финальная приёмка поставки получена 2026-12-25. Отметка `[x]` ставится
только после проверенного выполнения с указанным evidence.

## Документационное ревью и контракт

- [x] 1. Провести документационное ревью `proposal.md`, `design.md`,
  `specs/docs-freshness/spec.md` и `tasks.md`; проверить соответствие
  ADR-0006, `docs/architecture.md` и `PROJECT.md`, согласованность закрытых
  списков findings/errors, полей JSON, сортировки, счётчиков, стадий preflight
  и границ первого среза; устранить противоречия до реализации. Evidence:
  заполнить датой, результатом ревью, списком исправленных противоречий и
  проверкой относительных ссылок.
  **Evidence (2026-12-24):** ревью проведено до contract acceptance; закрытые
  списки findings/errors, поля JSON, сортировка, счётчики, exit codes,
  приоритет preflight-стадий, защита `--output` и границы первого среза
  согласованы с ADR-0006, `docs/architecture.md` и `PROJECT.md`.
  Противоречий, требовавших правки контракта, не выявлено; относительные
  ссылки bundle проверены.
- [x] 2. Получить явное подтверждение пользователем ADR-0006 и архитектурной
  границы `docs.freshness`, затем отдельное contract acceptance bundle до
  реализации; создать `contract-acceptance.md` только после этого решения,
  перевести ADR-0006 в статус «принято», перевести `docs.freshness` в
  `accepted` в статусных документах и зафиксировать, что реализация ещё не
  началась. Evidence: заполнить датой, формулировкой подтверждения, списком
  обновлённых документов и ссылкой на `contract-acceptance.md`.
  **Evidence (2026-12-24):** пользователь подтвердил: «адр принимаю.
  продолжай». Создан [`contract-acceptance.md`](contract-acceptance.md);
  ADR-0006 переведён в статус «принято»; статус `docs.freshness` переведён в
  `accepted` в `PROJECT.md`, `README.md`, `docs/architecture.md`,
  `docs/concept.md`, `docs/goals.md`, `openspec/project.md` до начала
  реализации.

## Конфиг, корень и CLI

- [x] 3. Реализовать загрузку и строгую валидацию конфига
  `groundwork-docs-freshness-config-v1`: UTF-8 JSON-объект без BOM, мусора и
  дублирующихся членов на любом уровне, закрытые поля верхнего уровня и
  вложенных объектов, точная версия, `root`, `sources` (`id`, `kind`, `path`,
  условный `match`), `header_claims` (`path`, `template` с единственным
  `{value}`, `source`), `navigation_tables` (`path`, `section`, `column >= 1`),
  уникальность записей, использование каждого `source` хотя бы одним
  утверждением и непустота множества проверок. Evidence: заполнить путями к
  реализации и тестам матрицы валидных/невалидных ветвей, результатом
  `go test ./... -count=1`, `go vet ./...`, `gofmt -l .`.
  **Evidence (2026-12-24):** реализация —
  `internal/checks/docsfreshness/config.go` (`parseConfig`,
  `validateJSONDocument`, `consumeJSONValue`, `parseSources`,
  `parseHeaderClaims`, `parseNavigationTables`, `validateConfigRoot`,
  `validateExactPath`, `validateSourceID`, `parseJSONPositiveInt`).
  Тесты — `internal/checks/docsfreshness/config_test.go`:
  `TestParseConfigValid` (валидная база, варианты `root`, только claims,
  только таблицы); `TestParseConfigRejectsInvalidDocuments` — 14 кейсов
  (пустой документ, пробелы, невалидный UTF-8, BOM, не-объект, битый JSON,
  хвостовые данные, дубли членов на верхнем и вложенном уровне, дубль через
  `\u`-escape, trailing comma); `TestParseConfigRejectsFieldViolations` —
  86 мутаций (пропуски и лишние поля, версия, `root`, `id`/`kind`/`path`/
  `match` источников, уникальность `id`, шаблон `{value}`, неизвестный
  `source`, дубликаты, `column`, пустые множества проверок) плюс отдельные
  проверки дубликата `(path, section, column)` и переполнения `column`;
  `TestValidateConfigPathSyntax`; `TestConfigErrorMessagesAreGeneric`.
  Локально 2026-12-24: `gofmt -l .` — пусто, `go vet ./...` — успешно,
  `go test ./... -count=1` — все пакеты `ok`, включая
  `internal/checks/docsfreshness`.
- [x] 4. Реализовать выбор конфига, корня и точных объявленных путей без
  discovery: default-конфиг `.groundwork/docs-freshness.json` от текущего
  каталога, приоритет `--config`; `root` конфига от каталога файла конфига;
  `--root` от текущего каталога или абсолютный и приоритетнее конфига;
  валидация перекрытого синтаксиса `root` без проверки его существования;
  точные root-relative пути без ведущего/замыкающего `/`, пустых сегментов,
  `.`, `..`, `\`, NUL, абсолютного/дискового/UNC-префикса и glob-семантики.
  Evidence: заполнить путями к реализации и тестам приоритета конфига/корня,
  нормализации `root` и отказов объявленных путей.
  **Evidence (2026-12-24):** выбор и разрешение путей — `run.go` (`Run`:
  default-конфиг подставляется CLI в `cmd/groundwork/main.go`, явный
  `--config` имеет приоритет; `root` конфига разрешается от каталога файла
  конфига, `--root` — от текущего каталога и приоритетнее конфига;
  `declaredInputPaths`, `resolvePath`) и `config.go` (`validateConfigRoot`
  проверяет только синтаксис без `os.Stat`, `validateExactPath` запрещает
  ведущий/замыкающий `/`, пустые сегменты, `.`, `..`, `\`, NUL, дисковые и
  UNC-префиксы, без discovery и glob-семантики). Тесты — `config_test.go`
  (`TestParseConfigValid`, `TestValidateConfigPathSyntax`,
  `TestConfigErrorMessagesAreGeneric`), `run_test.go`
  (`TestRunConfigUnreadableAndInvalidStopBeforeRoot`,
  `TestRunRootSelectionAndPreflight`) и `cmd/groundwork/docs_freshness_test.go`
  (`TestDocsFreshnessDefaultConfigAndExplicitOverride`,
  `TestDocsFreshnessRootResolutionAndFlagPrecedence`,
  `TestDocsFreshnessRootHelpAndUsage`). Локально 2026-12-24:
  `gofmt -l .`, `go vet ./...`, `go test ./... -count=1` — зелёные.
- [x] 5. Добавить подкоманду `groundwork docs.freshness` в существующий единый
  CLI: `--config`, `--root`, `--output`, `--pretty`, `--help`, ошибки
  использования в `stderr` с exit `2`, компактный JSON с завершающим `\n` в
  `stdout` или в файл `--output`, пустой `stdout` при `--output`, отступ в два
  пробела при `--pretty`, код `2` при ошибке записи `--output` и запрет
  перезаписи `--output` конфига, объявленных входов и разрешённых целей
  навигационных таблиц (включая алиасы и жёсткие ссылки). Новый бинарник MUST
  NOT вводиться. Evidence: заполнить путями к CLI и тестам всех флагов, кодов
  выхода, ошибок использования и защиты входа/цели от перезаписи; подтвердить,
  что состав релизных бинарников не изменён.
  **Evidence (2026-12-24):** CLI — `cmd/groundwork/main.go`: диспетчер
  `case "docs.freshness"`, `runDocsFreshness` (флаги `--config`, `--root`,
  `--output`, `--pretty`, `--help`; ошибки разбора и лишние аргументы в
  `stderr` с exit `2`; при `--output` запись через `atomicfile.WriteFile`
  без вывода в `stdout`, ошибка записи — exit `2`; `--pretty` — отступ в два
  пробела; `EncodeJSON` добавляет завершающий `\n`),
  `defaultDocsFreshnessConfigPath`, `docsFreshnessUsage`. Защита `--output`
  от перезаписи конфига, объявленных входов и нормализованных целей
  навигационных таблиц (включая алиасы, hard links и symlinks) —
  `internal/checks/docsfreshness/run.go` (`ErrOutputOverwritesInput`,
  `samePath` с `os.SameFile`). Тесты — `cmd/groundwork/docs_freshness_test.go`
  (`TestDocsFreshnessRootHelpAndUsage`, `TestDocsFreshnessUsageErrors`,
  `TestDocsFreshnessDefaultConfigAndExplicitOverride`,
  `TestDocsFreshnessRootResolutionAndFlagPrecedence`,
  `TestDocsFreshnessPrettyAndOutputFile`,
  `TestDocsFreshnessOutputWriteFailure`,
  `TestDocsFreshnessOutputCollisionDoesNotOverwriteInputs`) и
  `internal/checks/docsfreshness/run_test.go`
  (`TestRunOutputCollisionReturnsError`). Состав релизных бинарников не
  изменён: `scripts/verify-release.sh` и `scripts/verify-standalone.sh` не
  менялись (два бинарника на 6 целей), новый бинарник не добавлен, в
  `git status` изменений `scripts/` нет. Локально 2026-12-24:
  `go test ./... -count=1` — все пакеты `ok`.

## Источники, утверждения и таблицы

- [x] 6. Реализовать вычисление значений источников: `trimmed_file` (trim
  ASCII ` `, `\t`, `\r`, `\n`; непустой однострочный результат без `\r`/`\n`/
  NUL), `first_heading_date` (первая валидная григорианская дата `YYYY-MM-DD`
  в первом ATX-заголовке с датой; строки по `\n` со снятием `\r`),
  `matching_line_count` (число строк с точным литералом `match`, включая `0`);
  ошибки `source_value_unavailable` с `path` и `source`. Evidence: заполнить
  путями к реализации и тестам всех видов, граничных случаев дат/строк,
  непустоты и ошибок источника.
  **Evidence (2026-12-24):** реализация —
  `internal/checks/docsfreshness/checks.go` (`computeSourceValue`,
  `firstHeadingDate`, `splitByteLines`, `atxHeadingBody`, `atxHeadingText`,
  `firstDateInText`, `validGregorianDate`, `decimalDigits`, `daysInMonth`,
  `isLeapYear`); ошибка `source_value_unavailable` с `path` и `source`
  формируется в `run.go`. Тесты — `checks_test.go`
  (`TestComputeSourceValueTrimmedFile`: ASCII ` `, `\t`, `\r`, `\n`, пустой
  результат, многострочность, NUL; `TestComputeSourceValueFirstHeadingDate`:
  ATX-заголовки, первая валидная григорианская дата, високосные годы,
  неверные даты, `\r\n`; `TestComputeSourceValueMatchingLineCount`: точный
  литерал, несколько совпадений, `0`; `TestComputeSourceValueUnknownKind`) и
  `run_test.go` (`TestRunHeaderClaimsAndNavigation`, `TestRunFixtures` —
  fixture `sources`: exit 0, `sources_checked=3`). Локально 2026-12-24:
  `go test ./internal/checks/docsfreshness -count=1` — `ok`.
- [x] 7. Реализовать проверку `header_claims`: рендеринг шаблона с единственным
  `{value}` байтовым значением источника, разбиение целевого файла по `\n`,
  снятие завершающего `\r`, обрезка ведущих/замыкающих ASCII пробелов и
  табуляций, точное сравнение строки, finding `stale_header_claim` с `path`,
  `source`, `line: null`, `column: null`, `target: null`; продолжение проверки
  остальных утверждений. Evidence: заполнить путями к реализации и тестам
  актуальных/устаревших/отсутствующих утверждений, CRLF/пробелов, нескольких
  утверждений на файл и байтовых значений.
  **Evidence (2026-12-24):** реализация — `checks.go`
  (`headerClaimMatches`) и `run.go` (`Run`: рендеринг
  `strings.Replace(claim.Template, "{value}", sourceValues[claim.Source], 1)`,
  обход всех утверждений без остановки на первом finding, finding
  `stale_header_claim` с `path` и `source`, остальные поля `null`). Тесты —
  `checks_test.go` (`TestHeaderClaimMatches`: актуальная, устаревшая и
  отсутствующая строка, CRLF, ведущие/замыкающие пробелы и табуляции,
  байтовые значения) и `run_test.go` (`TestRunHeaderClaimsAndNavigation`,
  `TestRunFixtures` — fixture `stale-claim`: exit 1, 1 finding,
  `header_claims_checked=2`). Локально 2026-12-24:
  `go test ./internal/checks/docsfreshness -count=1` — `ok`.
- [x] 8. Реализовать структурный разбор навигационных таблиц: валидный UTF-8,
  поиск ровно одного ATX-заголовка с точным текстом `section`, первая
  pipe-таблица после него, внешние `|`, разделение ячеек без поддержки
  escaped pipes, разделитель `:?-{3,}:?`, диапазон `column`, строки данных и
  ошибки `navigation_table_invalid` с `path`. Evidence: заполнить путями к
  реализации и тестам валидных таблиц, отсутствующего/дублирующегося раздела,
  отсутствующей таблицы, неверного разделителя/числа ячеек, колонки вне
  таблицы, невалидного UTF-8 и таблицы без строк данных.
  **Evidence (2026-12-24):** реализация — `checks.go`
  (`parseNavigationTable`, `parsePipeRow`) и `run.go` (ошибка
  `navigation_table_invalid` с `path`). Тесты — `checks_test.go`
  (`TestParseNavigationTableValid`: валидная таблица, внешние `|`,
  разделитель `:?-{3,}:?`, несколько разделов/таблиц, первая таблица после
  раздела; `TestParseNavigationTableInvalid`: 22 кейса — невалидный UTF-8,
  отсутствующий/дублирующийся раздел, закрывающие `##`, отсутствующая
  таблица, битая шапка, отсутствующий/неверный разделитель, неверное число
  ячеек, `column <= 0` и вне таблицы, строка данных без замыкающего `|`,
  escaped pipe как разделитель) и `run_test.go` (`TestRunFixtures` — fixture
  `bad-table`: exit 2, 2 ошибки `navigation_table_invalid`,
  `scan_complete=false`). Локально 2026-12-24:
  `go test ./internal/checks/docsfreshness -count=1` — `ok`.
- [x] 9. Реализовать извлечение локальной цели из ячейки и проверку
  существования: пустая ячейка, inline-ссылка `[label](target)`, обратные
  кавычки, голый путь; запрет пробелов/управляющих символов, `\`, NUL, `:`,
  `#`, `?`, ведущего `/`, абсолютных/дисковых/UNC-путей, URL, выхода за корень
  и пустого нормализованного пути; нормализация `.`/`..`/пустых сегментов;
  проверка обычного файла или каталога без обхода символических ссылок;
  findings `invalid_navigation_target` и `missing_navigation_target` с `path`,
  `line`, `column`, `source: null`, `target`; счётчик
  `navigation_targets_checked`. Evidence: заполнить путями к реализации и
  тестам всех форм ячеек, нормализации, выхода за корень, отсутствующих целей,
  символических ссылок и специальных файлов.
  **Evidence (2026-12-24):** реализация — `checks.go`
  (`extractNavigationTarget`, `normalizeLocalTarget`, `targetExists`) и
  `run.go` (findings `invalid_navigation_target`/`missing_navigation_target`
  с `path`, `line`, `column`, `source: null`, `target`; счётчик
  `navigation_targets_checked`). Тесты — `checks_test.go`
  (`TestExtractNavigationTarget` — 55 кейсов: пустая ячейка, inline-ссылка,
  обратные кавычки, голый путь, запреты пробелов/управляющих символов, `\`,
  NUL, `:`, `#`, `?`, ведущего `/`, абсолютных/дисковых/UNC-путей, URL,
  выхода за корень, нормализация `.`/`..`/пустых сегментов и кириллицы;
  `TestTargetExists` — обычный файл и каталог, отсутствие, симлинки и
  специальные файлы; `TestNavigationRowHelpers`) и `run_test.go`
  (`TestRunNavigationSymlinkTargetIsMissing`, `TestRunFixtures` — fixture
  `navigation`: exit 1, 3 findings, `navigation_targets_checked=6`).
  Локально 2026-12-24: `go test ./internal/checks/docsfreshness -count=1` —
  `ok`.

## Результат, тесты и изоляция

- [x] 10. Реализовать JSON `groundwork-docs-freshness-result-v1`: точные
  верхнеуровневые поля, закрытые списки findings/errors, форма записей с
  `null`-полями, детерминированная сортировка `findings`/`errors`, сводка и
  все счётчики, отсутствие временных меток, секретов и абсолютных машинных
  путей, статусы `clean`/`findings`/`error` и exit codes `0`/`1`/`2` с
  приоритетом ошибки. Evidence: заполнить путями к реализации и тестам точной
  формы JSON, сортировки, счётчиков, exit codes, повторяемости и отсутствия
  машинных путей.
  **Evidence (2026-12-24):** реализация — `internal/checks/docsfreshness/types.go`
  (`Result`, `Finding`, `Error`, `Summary`, `MarshalJSON`, `Canonical`,
  `ExitCode`, `EncodeJSON`, `compareFindings`, `compareErrors`) и `run.go`
  (`Run`). Тесты — `types_test.go` (`TestResultCanonicalSorting`,
  `TestResultErrorCanonicalSortingAndShape`,
  `TestEncodeJSONShapeAndPretty`), `run_test.go`
  (`TestRunDeterministicAndNoMachinePaths`, `TestRunFixtures`) и
  `cmd/groundwork/docs_freshness_test.go`
  (`TestDocsFreshnessExitCodesAndFixtures`,
  `TestDocsFreshnessPrettyAndOutputFile`). Подтверждено: `clean` → exit 0,
  `findings` → exit 1, `error` → exit 2; при ошибке `findings=[]`,
  `scan_complete=false` и нулевые счётчики кроме `error_count`; повторные
  запуски дают побайтно одинаковый JSON; временных меток и машинных путей
  нет. Локально 2026-12-24: `go test ./... -count=1` — все пакеты `ok`.
- [x] 11. Реализовать строгий приоритет стадий preflight: конфиг → корень →
  чтение всех объявленных файлов (`input_unreadable` по всем уникальным путям)
  → источники (`source_value_unavailable` по всем источникам) → структура
  таблиц (`navigation_table_invalid` по всем объявлениям) → findings; при
  ошибке `status: error`, пустой `findings`, `scan_complete: false`, нулевые
  счётчики кроме `error_count`. Evidence: заполнить путями к реализации и
  тестам приоритета и каскадной остановки каждой стадии.
  **Evidence (2026-12-24):** порядок стадий реализован в `run.go` `Run`:
  конфиг (чтение → `parseConfig`) → корень (`validateEffectiveRoot`) →
  чтение всех уникальных объявленных путей (`declaredInputPaths`,
  `readDeclaredInputs`, накопление всех `input_unreadable`) → источники
  (накопление всех `source_value_unavailable`) → структура таблиц
  (накопление всех `navigation_table_invalid`) → findings; `errorResult` и
  `Canonical` обнуляют счётчики и `findings`. Тесты — `run_test.go`
  (`TestRunConfigUnreadableAndInvalidStopBeforeRoot`,
  `TestRunRootSelectionAndPreflight`, `TestRunPreflightPriority`,
  `TestRunFixtures` — `missing-input`: exit 2, 3 errors; `source-unavailable`:
  exit 2, 2 errors; `bad-table`: exit 2, 2 errors; у всех
  `scan_complete=false` и нулевые счётчики). Локально 2026-12-24:
  `go test ./internal/checks/docsfreshness -count=1` — `ok`.
- [x] 12. Добавить fixtures и тесты на read-only поведение, детерминизм,
  отсутствие обращений к harness-манифесту, сети, LLM, git, mtime и внешним
  командам, переносимость путей и переводов строк, ошибки CLI и `--output`.
  Evidence: заполнить списком fixtures/тестов (`clean`, `stale-claim`,
  `navigation`, `sources`, `errors` и др.), сравнением снимка входов до/после и
  результатами `go build ./...`, `go vet ./...`, `go test ./... -count=1`,
  `gofmt -l .`.
  **Evidence (2026-12-24):** fixtures —
  `internal/checks/docsfreshness/testdata/{clean,stale-claim,navigation,sources,missing-input,source-unavailable,bad-table}`;
  тесты — `run_test.go` (`TestRunFixtures`, `TestRunReadOnlySnapshot`,
  `TestRunDeterministicAndNoMachinePaths`,
  `TestRunOutputCollisionReturnsError`,
  `TestRunNavigationSymlinkTargetIsMissing`), `isolation_static_test.go`
  (`TestPackageAvoidsNetworkExternalCommandsAndHarnessReferences`,
  `TestProductionCodeEmbedsNoProjectSpecificValues`,
  `TestFixturesUseLFWithoutBOM`) и `cmd/groundwork/docs_freshness_test.go`
  (CLI, `--output`, dogfood, защита от перезаписи). Снимок входов до и после
  запуска (`TestRunReadOnlySnapshot`) совпадает; сеть, git, mtime, LLM,
  внешние команды и harness-манифест не используются. Локально 2026-12-24:
  `gofmt -l .` — пусто, `go vet ./...` — успешно, `go build ./...` —
  успешно, `go test ./... -count=1` — все пакеты `ok`, включая
  `cmd/groundwork` и `internal/checks/docsfreshness`.

## Интеграция в репозиторий и CI

- [x] 13. Добавить проектный конфиг `.groundwork/docs-freshness.json` с явными
  источниками, утверждениями и навигационными таблицами; dogfood-проверка на
  текущем репозитории MUST возвращать `clean`, exit `0`; намеренно внесённые
  fixture-дефекты MUST давать соответствующие findings/errors и коды выхода.
  Evidence: заполнить путями к конфигу, локальным выводом счётчиков и
  результатами fixture-проверок.
  **Evidence (2026-12-24):** проектный конфиг —
  `.groundwork/docs-freshness.json` (3 источника: `trimmed_file` `VERSION`,
  `first_heading_date` `CHANGELOG.md`, `matching_line_count` `- [ADR-` в
  `docs/decisions/README.md`; 3 утверждения в `PROJECT.md`,
  `docs/docs-freshness.md`, `docs/decisions/README.md`; 2 навигационные
  таблицы с `section: "Навигация"`, `column: 2` в `docs/decisions/README.md`
  и `docs/docs-freshness.md`). Dogfood `bin/groundwork.exe docs.freshness
  --pretty`: `status: clean`, exit `0`, summary `scan_complete=true`,
  `sources_checked=3`, `header_claims_checked=3`,
  `navigation_tables_checked=2`, `navigation_targets_checked=4`,
  `finding_count=0`, `error_count=0`. Прогоны собранным бинарником по
  fixtures: `clean` — exit 0/`clean`/0 findings/0 errors;
  `stale-claim` — exit 1/`findings`/1 finding;
  `navigation` — exit 1/`findings`/3 findings (6 targets);
  `sources` — exit 0/`clean`; `missing-input` — exit 2/`error`/3 errors;
  `source-unavailable` — exit 2/`error`/2 errors;
  `bad-table` — exit 2/`error`/2 errors.
- [x] 14. Добавить шаг `groundwork docs.freshness` в существующий CI job
  `build, vet, test` в `.github/workflows/verify.yml`; не добавлять новый job
  и не изменять список jobs в `.groundwork/ci-watch.json`. Подтвердить
  требуемые CI jobs и детерминированный watcher для head PR согласно политике
  репозитория. Evidence: заполнить коммитом, PR/run id, статусами всех 14 jobs
  и состоянием watcher на head SHA.
  **Evidence (2026-12-24, run 51545108612):** коммит
  `70ee62ff7a11a826c1f3475944c9fb4c4a29aaaf` (`feat: implement docs.freshness
  check`) запушен в `origin/feat/add-docs-freshness`; в
  `.github/workflows/verify.yml` в существующий job `build, vet, test`
  добавлен шаг `Check docs freshness` (`./bin/groundwork docs.freshness`);
  новый job не добавлялся, `.groundwork/ci-watch.json` и список 14 jobs не
  менялись. GitHub Actions run `51545108612` (`verify`, event `push`,
  attempt 1, head `70ee62f`) — `completed`/`success`; все 14 jobs
  `completed`/`success`: `gofmt`, `build, vet, test`, `self-check`,
  `cross-compile linux/amd64`, `cross-compile linux/arm64`,
  `cross-compile windows/amd64`, `cross-compile windows/arm64`,
  `cross-compile darwin/amd64`, `cross-compile darwin/arm64`,
  `release-package`, `release-verify`, `bootstrap linux`,
  `bootstrap windows`, `bootstrap macos`. Детерминированный watcher
  (`groundwork-ci-watch` с `.groundwork/ci-watch.json`, `--event push`,
  `--sha 70ee62ff7a11a826c1f3475944c9fb4c4a29aaaf`, явные 13 non-macOS jobs)
  завершился `state: success`, `run_id: 51545108612`, exit `0`;
  `bootstrap macos` отдельно подтверждён через API как
  `completed`/`success` (без перезапуска старых macOS jobs); сырой отчёт
  watcher сохранён вне репозитория. PR для ветки не создавался и не мержился.
- [x] 15. Обновить документацию реализации: создать публичное описание
  `docs/docs-freshness.md` (CLI, конфиг, источники, утверждения,
  навигационные таблицы, JSON, findings/errors, exit codes, границы), добавить
  ссылки в `README.md` и `CHANGELOG.md`, отразить реализованный компонент и
  пути в `docs/architecture.md`, обновить статусные документы по lifecycle без
  противоречий с delta spec. Evidence: заполнить списком созданных/обновлённых
  документов, проверкой ссылок, LF/no BOM, отсутствия машинных путей и
  dogfood-результатом.
  **Evidence (2026-12-24):** создан `docs/docs-freshness.md`; создан
  `docs/decisions/README.md`; обновлены `README.md`, `CHANGELOG.md`,
  `docs/architecture.md` (подкоманда и пути `internal/checks/docsfreshness/`,
  `cmd/groundwork/`, `.groundwork/docs-freshness.json`), статусные документы
  `PROJECT.md`, `docs/concept.md`, `docs/goals.md`, `openspec/project.md`,
  `docs/decisions/0006-docs-freshness-check.md`, а также
  `openspec/changes/archive/2026-12-25-add-docs-freshness/{proposal.md,design.md,contract-acceptance.md,tasks.md}`.
  Проверено 2026-12-24: относительные Markdown-ссылки в изменённых и новых
  документах — 0 битых (исправлена ссылка на ADR-0006 в
  `contract-acceptance.md`); LF/no BOM у 12 изменённых и новых файлов
  (`CR=0`, `BOM=False`); машинно-зависимые абсолютные пути — 0; dogfood
  `bin/groundwork.exe docs.freshness --pretty` — `clean`, exit `0`;
  `docs.consistency` — `clean`, exit `0`; `agents.static` — `clean`,
  exit `0`; `self-check --manifest internal/testdata/selfcheck/manifest.json`
  — `passed`, exit `0`.

## Финальная приёмка и архивирование

- [x] 16. После зелёного CI провести implementation review и получить
  отдельную явную финальную приёмку поставки пользователем; затем свести delta
  в каноническую `openspec/specs/docs-freshness/spec.md`, перенести полный
  bundle в `openspec/changes/archive/YYYY-MM-DD-add-docs-freshness/`,
  перевести `docs.freshness` в `implemented` в статусных документах и
  актуализировать `PROJECT.md`, `docs/concept.md`, `docs/goals.md` и
  `openspec/project.md`. Evidence: заполнить датой приёмки, результатами
  review, ссылкой на каноническую спецификацию, путём архива и обновлёнными
  статусами.
  **Evidence (2026-12-25):** implementation review проведено после зелёного
  CI вручную: сверены код, тесты и fixtures с `contract-acceptance.md` и
  delta `specs/docs-freshness/spec.md`, закрытые списки findings/errors,
  порядок preflight-стадий, форма JSON и сортировка, счётчики и exit codes,
  защита `--output` от перезаписи входов и read-only изоляция; блокирующих
  расхождений не выявлено (автоматический reviewer-субагент был недоступен
  из-за лимита бесплатной модели). Пользователь подтвердил финальную приёмку
  поставки 2026-12-25 формулировкой: «принимаю. продолжи». Delta сведена в
  [`openspec/specs/docs-freshness/spec.md`](../../../specs/docs-freshness/spec.md);
  полный bundle перенесён в
  `openspec/changes/archive/2026-12-25-add-docs-freshness/`; статус
  `docs.freshness` переведён в `implemented` в `PROJECT.md`, `README.md`,
  `CHANGELOG.md`, `docs/architecture.md`, `docs/concept.md`, `docs/goals.md`,
  `docs/docs-freshness.md`,
  `docs/decisions/0006-docs-freshness-check.md` и `openspec/project.md`,
  ссылки на активный bundle заменены ссылками на каноническую спецификацию и
  архив. CI evidence: run `51545108612` на коммите `70ee62f` и run
  `51770214927` на коммите `82e82a4` (`verify`, event `push`, attempt 1) —
  `completed`/`success`, все 14 jobs `completed`/`success`, включая
  `bootstrap macos`; детерминированный watcher по 13 non-macOS jobs на обоих
  head SHA — `state: success`, exit `0`; сырые отчёты сохранены вне
  репозитория. Локально проверены `gofmt -l .`, `go vet ./...`,
  `go test ./... -count=1`, `go build ./...`, dogfood `docs.freshness`
  (`clean`, exit `0`), `docs.consistency`, `agents.static`, `self-check`,
  относительные ссылки, LF/no BOM и отсутствие машинных абсолютных путей.
  PR #47 остаётся открытым и не смержен; PR для `feat/add-docs-freshness` не
  создавался.
