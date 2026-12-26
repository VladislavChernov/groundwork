# Задачи: проверка жизненного цикла ADR `adr status`

Все пункты требуют фактической проверки. ADR-0007 и контракт `adr status`
приняты 2026-12-25 ([`contract-acceptance.md`](contract-acceptance.md));
реализация добавлена 2026-12-25, проверена в CI и прошла implementation review;
финальная приёмка поставки получена 2026-12-26. Отметка `[x]` ставится только
после проверенного выполнения с указанным evidence.

## Документационное ревью и контракт

- [x] 1. Провести документационное ревью `proposal.md`, `design.md`,
  `specs/adr-status/spec.md` и `tasks.md`; проверить соответствие ADR-0007,
  `docs/architecture.md` и `PROJECT.md`, согласованность закрытых списков
  findings/errors, полей JSON, сортировки, счётчиков, стадий preflight,
  словаря статусов, строк замены, реестров и статусных утверждений, а также
  границ первого среза; устранить противоречия до реализации. Evidence:
  заполнить датой, результатом ревью, списком исправленных противоречий и
  проверкой относительных ссылок.
  Evidence: 2026-12-25 документационное ревью выполнено; закрытые списки
  findings (11) и errors (7), поля JSON, сортировка, счётчики, стадии
  preflight, словарь статусов, строки замены, реестры и статусные утверждения
  согласованы между `proposal.md`, `design.md`, delta spec и ADR-0007;
  противоречий не выявлено, исправления не потребовались. Относительные
  ссылки bundle проверены и разрешаются.
- [x] 2. Получить явное подтверждение пользователем ADR-0007 и архитектурной
  границы `adr status`, затем отдельное contract acceptance bundle до
  реализации; создать `contract-acceptance.md` только после этого решения,
  перевести ADR-0007 в статус «принято», перевести `adr status` в
  `accepted` в статусных документах и зафиксировать, что реализация ещё не
  началась. Evidence: заполнить датой, формулировкой подтверждения, списком
  обновлённых документов и ссылкой на `contract-acceptance.md`.
  Evidence: 2026-12-25 пользователь подтвердил принятие ADR-0007 и границ
  `adr status`: «предложения по адр и границам принимаю. приступай к
  дальнейшим шагам.» До реализации создан
  [`contract-acceptance.md`](contract-acceptance.md); ADR-0007 переведён в
  «Статус: принято»; статус `accepted` и фиксация «реализация ещё не начата»
  внесены в `PROJECT.md`, `README.md`, `docs/architecture.md`,
  `docs/concept.md`, `docs/goals.md`, `openspec/project.md`, а также в intro
  `proposal.md`, `design.md` и delta spec.

## Конфиг, корень и CLI

- [x] 3. Реализовать загрузку и строгую валидацию конфига
  `groundwork-adr-status-config-v1`: UTF-8 JSON-объект без BOM, мусора и
  дублирующихся членов на любом уровне, закрытые поля верхнего уровня и
  вложенных объектов, точная версия, `root`, `status_prefix`,
  `superseded_by_prefix` (непустые, без ведущих/замыкающих пробелов и
  табуляций, без CR/LF/NUL, не равны и взаимно не префиксы),
  `status_vocabulary` (метка → `draft`/`accepted`/`superseded`, каждый класс
  минимум с одной меткой, ключи без ведущих/замыкающих пробелов и табуляций и
  без CR/LF/NUL), `adrs` (`id` по `[A-Za-z0-9][A-Za-z0-9._-]*`, уникальность
  `id` и `path`, `path` по `exact-declared-paths`), `registries` (`path`,
  `section`, `entry_prefix`, уникальность `(path, section)`), `status_claims`
  (`adr_id` существует в `adrs`, `path`, `template` с единственным
  `{status}`, уникальность `(adr_id, path, template)`), запрет неизвестных
  полей, неверных типов и нарушения непустоты массивов по контракту. Evidence:
  заполнить путями к реализации и тестам валидных/невалидных ветвей,
  результатами `go test ./... -count=1`, `go vet ./...`, `gofmt -l .`.
  Evidence: 2026-12-25 реализовано в `internal/checks/adrstatus/config.go`
  (`parseConfig`, `validateJSONDocument`, `parseStatusVocabulary`,
  `parseADRs`, `parseRegistries`, `parseStatusClaims`, `validateConfigRoot`,
  `validateExactPath`, `validatePrefix`, `validateLabel`); валидные и
  невалидные ветви покрыты `internal/checks/adrstatus/config_test.go`
  (`TestParseConfigValidDocuments`, `TestParseConfigRawDocumentErrors`,
  `TestParseConfigRejectsInvalidFields`,
  `TestParseConfigVocabularyErrorIsDeterministic`). Локально 2026-12-25:
  `gofmt -l .` — пусто, `go vet ./...` — без вывода, `go test ./... -count=1`
  — все пакеты `ok`, включая `internal/checks/adrstatus` и
  `cmd/groundwork`.
- [x] 4. Реализовать выбор конфига, корня и точных объявленных путей без
  discovery: default `.groundwork/adr-status.json` от текущего каталога,
  приоритет `--config`; `root` конфига от каталога файла конфига; `--root` от
  текущего каталога или абсолютный и приоритетнее; валидация синтаксиса
  перекрытого `root` без проверки его существования; точные root-relative
  объявленные пути без ведущего/замыкающего `/`, пустых сегментов, `.`, `..`,
  `\`, NUL, абсолютного/дискового/UNC-префикса и glob-семантики. Evidence:
  заполнить путями к реализации и тестам приоритета конфига/корня, нормализации
  `root` и отказов объявленных путей.
  Evidence: 2026-12-25 реализовано в `config.go` (`validateConfigRoot`,
  `validateExactPath`) и `internal/checks/adrstatus/run.go` (`Run`,
  `resolvePath`, `validateEffectiveRoot`); выбор конфига без discovery и
  приоритет `--config`/`--root`, нормализация `root` от каталога конфига и
  отказы объявленных путей покрыты
  `internal/checks/adrstatus/run_preflight_test.go`
  (`TestRunConfigUnreadableAndInvalidStopBeforeRoot`,
  `TestRunRootSelectionAndPreflight`) и тестами CLI
  `cmd/groundwork/adr_status_test.go`
  (`TestADRStatusDefaultConfigAndExplicitOverride`,
  `TestADRStatusRootResolutionAndFlagPrecedence`); `go test ./... -count=1`
  — все пакеты `ok`.
- [x] 5. Добавить подкоманду `groundwork adr.status` в существующий единый
  CLI: `--config`, `--root`, `--output`, `--pretty`, `--help`, ошибки
  использования в `stderr` с exit `2`, компактный JSON с завершающим `\n` в
  `stdout` или в файл `--output`, пустой `stdout` при `--output`, отступ в два
  пробела при `--pretty`, код `2` при ошибке записи `--output`, запрет
  перезаписи `--output` конфига, объявленных входов и нормализованных целей
  ссылок реестра (включая алиасы, символические и жёсткие ссылки) по мере
  известности защищаемых путей. Новый бинарник MUST NOT вводиться. Evidence:
  заполнить путями к CLI и тестам всех флагов, кодов выхода, ошибок
  использования и защиты входа/цели от перезаписи; подтвердить, что состав
  релизных бинарников не изменён.
  Evidence: 2026-12-25 подкоманда добавлена в `cmd/groundwork/main.go`
  (`adr.status`, default `.groundwork/adr-status.json`, usage, help, exit
  codes `0`/`1`/`2`, вывод в `stdout`/`--output`, `--pretty`); защита
  `--output` от перезаписи конфига, объявленных входов и нормализованных
  целей ссылок реестра, включая алиасы путей, жёсткие и символические ссылки,
  реализована в `internal/checks/adrstatus/run.go` (`Run`, `samePath`,
  `ErrOutputOverwritesInput`). Флаги, коды выхода, ошибки использования,
  запись/ошибка записи `--output`, пустой `stdout` и защита входов покрыты
  `cmd/groundwork/adr_status_test.go`
  (`TestADRStatusRootHelpAndUsage`, `TestADRStatusUsageErrors`,
  `TestADRStatusExitCodesAndFixtures`, `TestADRStatusOutputFileAndPretty`,
  `TestADRStatusOutputWriteFailure`,
  `TestADRStatusOutputCollisionDoesNotOverwriteInputs`) и
  `internal/checks/adrstatus/run_output_test.go`
  (`TestRunOutputCollisionReturnsError`). `go build ./...` — без ошибок;
  изменения CLI ограничены существующим `cmd/groundwork`, новые бинарники,
  релизные артефакты и release jobs не добавлялись (состав релизных
  бинарников `groundwork` и `groundwork-ci-watch` не менялся).

## Разбор ADR, статусов и цепочек замены

- [x] 6. Реализовать разбор ADR-документов: валидный UTF-8, строки по `\n` со
  снятием одного завершающего `\r`, 1-based нумерация, обрезка ведущих и
  замыкающих ASCII пробелов и табуляций, поиск ровно одной строки статуса по
  `status_prefix` и не более одной строки замены по `superseded_by_prefix`;
  извлечение сырой метки и класса по `status_vocabulary` (точное
  регистрозависимое сравнение); разбор списка преемников через запятую по
  форме `[A-Za-z0-9][A-Za-z0-9._-]*` без пустых элементов и дублей; ошибки
  `adr_document_invalid` и `unknown_adr_status` с line mapping по design;
  независимая проверка статуса и строки замены и сбор всех ошибок по всем
  ADR-документам. Evidence: заполнить путями к реализации и тестам всех форм
  строк, line mapping, невалидного UTF-8, пустой/неизвестной метки, дублей и
  нескольких строк замены.
  Evidence: 2026-12-25 реализовано в `internal/checks/adrstatus/checks.go`
  (`splitLines`, `parsedADRFromDocument`, `parseSuccessors`) и
  `config.go` (`validatePrefix`, `validateLabel`, `isADRIdentifier`);
  разбор строк, line mapping, невалидный UTF-8, пустая и неизвестная метка,
  дубли и несколько строк замены, независимый сбор ошибок по всем ADR
  покрыты `internal/checks/adrstatus/run_parse_test.go` (`TestADRParsingRules`,
  `TestParsedADRFromDocument`), `checks_test.go` (`TestSplitLines`,
  `TestParseSuccessors`) и fixture `status` (exit `2`, `status: error`,
  6 ошибок `adr_document_invalid` и 1 `unknown_adr_status` для ADR-0004).
  `go test ./... -count=1` — все пакеты `ok`.
- [x] 7. Реализовать проверки цепочек замены: finding
  `superseded_adr_missing_successor` для `superseded` без строки замены;
  классификация каждого преемника по порядку self → dangling → draft → ok
  (`self_adr_successor`, `dangling_adr_successor`,
  `incomplete_superseded_chain`, не более одного из трёх на элемент);
  `unexpected_adr_successor` для `draft`/`accepted` со строкой замены по
  каждому преемнику независимо от классификации; граф только из рёбер
  `superseded` к объявленным преемникам без self; finding
  `superseded_chain_cycle` ровно один раз на ADR для ориентированного цикла
  длины не менее двух; self не считается циклом; отсутствие лишних findings
  для непрерывной цепочки. Evidence: заполнить путями к реализации и тестам
  всех видов, multi-successor, self, циклов длины 2/3 и пересекающихся циклов,
  терминальных accepted/draft/missing, счётчиков `superseded_adrs_checked` и
  `supersession_links_checked`.
  Evidence: 2026-12-25 реализовано в `internal/checks/adrstatus/run.go`
  (цикл по ADR и преемникам, findings всех шести видов, рёбра графа только от
  `superseded`, счётчики `superseded_adrs_checked` и
  `supersession_links_checked`) и `checks.go` (`nodeOnCycle`); все виды,
  multi-successor, self, циклы длины 2/3, пересекающиеся циклы, терминальные
  accepted/draft/missing покрыты
  `internal/checks/adrstatus/run_supersession_test.go`
  (`TestSupersessionRules`), `checks_test.go` (`TestNodeOnCycle`) и fixture
  `supersession` (exit `1`, `findings`, 10 findings, 3 `superseded` ADR,
  6 ссылок замены; цикл ADR-0004/ADR-0005 и отсутствие преемника у ADR-0006).
  `go test ./... -count=1` — все пакеты `ok`.

## Реестры решений

- [x] 8. Реализовать структурный разбор реестров: валидный UTF-8, строки по
  `\n` со снятием одного завершающего `\r`; ATX-заголовок из 1–6 `#` с
  непосредственно следующим ASCII пробелом или табуляцией; текст заголовка —
  остаток после `#` и первого пробельного разделителя с обрезкой ведущих и
  замыкающих ASCII пробелов и табуляций; ровно один заголовок, равный
  `section`; записи после него до следующего ATX-заголовка, начинающиеся после
  обрезки с `entry_prefix`; токен идентификатора
  `[A-Za-z0-9][A-Za-z0-9._-]*`; ровно одна inline-ссылка `[label](target)`
  (ровно одно `](`, `[` до и `)` после, цель между первым `](` и последним `)`
  без пробелов, управляющих символов, NUL и символов `[`, `]`, `(`, `)`);
  ошибки `registry_invalid` с line mapping и сбор всех ошибок по объявлениям и
  записям. Evidence: заполнить путями к реализации и тестам заголовков, границ
  разделов, токена, ссылок, невалидного UTF-8 и сбора ошибок.
  Evidence: 2026-12-25 реализовано в `internal/checks/adrstatus/checks.go`
  (`parseRegistryDocument`, `atxHeadingText`, `extractEntryToken`,
  `extractEntryLink`, `splitLines`); заголовки, границы разделов, токен,
  inline-ссылки, невалидный UTF-8 и сбор ошибок по всем объявлениям и записям
  покрыты `internal/checks/adrstatus/run_registry_test.go`
  (`TestRegistryStructuralErrors`), `checks_test.go` (`TestATXHeadingText`,
  `TestExtractEntryToken`, `TestExtractEntryLink`) и fixtures `errors`
  (exit `2`, 5 ошибок `registry_invalid`: невалидный UTF-8 с `line: null` и
  строки 6–9) и `status` (структурный разбор реестров не начинается после
  ошибок ADR). `go test ./... -count=1` — все пакеты `ok`.
- [x] 9. Реализовать семантические проверки реестров: findings
  `missing_registry_entry`, `duplicate_registry_entry`,
  `unexpected_registry_entry`, `registry_entry_target_mismatch`; нормализация
  локальной цели относительно каталога файла реестра по правилам
  `docs.freshness` и сравнение с объявленным `adrs[].path`; `target: null` для
  недопустимой формы или выхода за корень, нормализованный путь для
  несовпадения; проверка каждого вхождения, включая повторные; необъявленные
  идентификаторы не нормализуются; цель не читается и не исполняется; порядок
  записей не требуется, сравнение регистрозависимо; счётчик
  `registry_entries_checked`. Evidence: заполнить путями к реализации и тестам
  всех findings, нормализации `.`/`..`/пустых сегментов/выхода за корень,
  регистра и повторных записей.
  Evidence: 2026-12-25 реализовано в `internal/checks/adrstatus/run.go`
  (цикл по реестрам, все четыре вида findings, проверка каждого вхождения,
  `missing` по объявленным ADR, счётчик `registry_entries_checked`) и
  `checks.go` (`normalizeRegistryTarget`); нормализация `.`/`..`/пустых
  сегментов/выхода за корень, регистр, повторные и необъявленные записи
  покрыты `internal/checks/adrstatus/run_registry_test.go`
  (`TestRegistryRules`, `TestRegistryStructuralErrors`), `checks_test.go`
  (`TestNormalizeRegistryTarget`) и fixtures `registry` (exit `1`,
  `findings`, 9 findings, 7 записей, первое `missing_registry_entry` для
  ADR-0004 с `line: null`) и `clean` (exit `0`, 4 ADR, 1 реестр, 4 записи).
  `go test ./... -count=1` — все пакеты `ok`.

## Статусные утверждения, результат и preflight

- [x] 10. Реализовать проверку `status_claims`: подстановка единственного
  `{status}` сырой меткой статуса ADR без экранирования, обрезки или
  нормализации; разбиение файла по `\n`, снятие одного завершающего `\r`,
  обрезка ведущих и замыкающих ASCII пробелов и табуляций; точное байтовое
  сравнение; finding `stale_adr_status_claim` с `line: null`; продолжение
  проверки остальных утверждений; отсутствие требования валидного UTF-8 для
  целевого файла и отдельной ошибки для него; отсутствие разбора Markdown.
  Evidence: заполнить путями к реализации и тестам актуальных, устаревших и
  отсутствующих утверждений, CRLF/пробелов, байтовых значений и невалидного
  UTF-8.
  Evidence: 2026-12-25 реализовано в `internal/checks/adrstatus/run.go`
  (`strings.Replace` единственного `{status}` сырой меткой, finding
  `stale_adr_status_claim` с `line: null`, продолжение по остальным
  утверждениям) и `checks.go` (`claimSatisfied`); актуальные, устаревшие и
  отсутствующие утверждения, CRLF/пробелы/табы, байтовые значения и
  невалидный UTF-8 покрыты `internal/checks/adrstatus/run_claims_test.go`
  (`TestStatusClaimsRules`), `checks_test.go` (`TestClaimSatisfied`) и
  fixture `claims` (exit `1`, `findings`, 1 finding, 2 claims, 2 ADR, 1 реестр,
  2 записи); fixture `clean` подтверждает актуальный claim (exit `0`, 1 claim).
  `go test ./... -count=1` — все пакеты `ok`.
- [x] 11. Реализовать JSON `groundwork-adr-status-result-v1`: точные
  верхнеуровневые поля, закрытые списки findings/errors, точные поля записей с
  `null`, детерминированную сортировку `findings`/`errors` (с `null` раньше
  строк и чисел), сводку и все счётчики, статусы `clean`/`findings`/`error` и
  exit codes `0`/`1`/`2` с приоритетом ошибки, отсутствие временных меток,
  секретов, абсолютных машинных путей, значений окружения и случайных
  идентификаторов. Evidence: заполнить путями к реализации и тестам точной формы
  JSON, сортировки, счётчиков, exit codes, повторяемости и отсутствия машинных
  путей.
  Evidence: 2026-12-25 реализовано в `internal/checks/adrstatus/types.go`
  (`Result`, `Finding`, `Error`, `Summary`, `Canonical`, `ExitCode`,
  `EncodeJSON`, компараторы сортировки, `MarshalJSON`); точная форма JSON,
  закрытые списки, `null`, сортировка, счётчики, статусы и exit codes,
  очистка при ошибке покрыты `internal/checks/adrstatus/types_test.go`
  (`TestExitCode`, `TestCanonicalErrorPriorityAndCounters`,
  `TestCanonicalIncompleteScanWithoutErrorsIsError`,
  `TestCanonicalCountersForCleanAndFindings`, `TestCanonicalSortsFindings`,
  `TestCanonicalSortsErrors`, `TestResultJSONShapeAndOrder`,
  `TestEncodeJSONPretty`, `TestCanonicalClonesAndDoesNotMutateInput`),
  `run_fixtures_test.go` (`TestRunFixtures`,
  `TestRunDeterministicAndNoMachinePaths`) и CLI-тестами
  `cmd/groundwork/adr_status_test.go`; fixture-матрица подтверждает exit
  `0`/`1`/`2` и ожидаемые счётчики. `go test ./... -count=1` — все пакеты
  `ok`.
- [x] 12. Реализовать строгий приоритет стадий preflight: CLI → чтение
  конфига (`config_unreadable`) → валидация конфига
  (`invalid_configuration`) → корень (`root_invalid`) → чтение всех уникальных
  объявленных файлов `adrs`/`registries`/`status_claims` (`input_unreadable` по
  всем уникальным путям, включая symlink и необычный файл) → разбор всех ADR
  (`adr_document_invalid`, `unknown_adr_status` по всем ADR) → структурный
  разбор всех реестров (`registry_invalid` по всем объявлениям и записям) →
  findings (claims, graph, registry). При ошибке — `status: error`, пустой
  `findings`, `scan_complete: false`, нулевые счётчики кроме `error_count`,
  exit `2` и каскадная остановка. Evidence: заполнить путями к реализации и
  тестам приоритета и каскадной остановки каждой стадии.
  Evidence: 2026-12-25 порядок стадий и каскадная остановка реализованы в
  `internal/checks/adrstatus/run.go` (`Run`: конфиг → root → уникальные
  объявленные входы → ADR → реестры → findings; `errorResult` в `types.go`);
  приоритет и остановка каждой стадии покрыты
  `internal/checks/adrstatus/run_preflight_test.go`
  (`TestRunConfigUnreadableAndInvalidStopBeforeRoot`,
  `TestRunRootSelectionAndPreflight`, `TestRunPreflightPriority`) и
  `run_output_test.go` (`TestRunOutputCollisionReturnsError`); fixtures
  `missing-input` (exit `2`, 3 `input_unreadable`: `README.md`,
  `docs/decisions/0002-missing.md`, `docs/decisions/README.md`), `status`
  (exit `2`, 7 ошибок ADR, реестры не разбираются) и `errors` (exit `2`,
  5 ошибок `registry_invalid`, findings отсутствуют) подтверждают приоритет.
  `go test ./... -count=1` — все пакеты `ok`.
- [x] 13. Добавить fixtures и тесты на read-only поведение, детерминизм,
  отсутствие обращений к harness-манифесту, сети, LLM, git, mtime и внешним
  командам, переносимость путей и переводов строк, ошибки CLI и `--output`,
  неизменность входов и отсутствие скрытых файлов состояния. Evidence:
  заполнить списком fixtures/тестов (`clean`, `status`, `supersession`,
  `registry`, `claims`, `errors` и др.), сравнением снимка входов до/после и
  результатами `go build ./...`, `go vet ./...`, `go test ./... -count=1`,
  `gofmt -l .`.
  Evidence: 2026-12-25 добавлены fixtures `clean`, `claims`, `supersession`,
  `registry`, `status`, `errors`, `missing-input` в
  `internal/checks/adrstatus/testdata/`; read-only снимок входов до/после
  (`TestRunReadOnlySnapshot`), детерминизм и отсутствие машинных путей
  (`TestRunDeterministicAndNoMachinePaths`), отсутствие сети, внешних команд,
  времени, окружения и harness-ссылок в production-коде
  (`TestPackageAvoidsNetworkExternalCommandsTimeAndHarnessReferences`,
  `TestProductionCodeEmbedsNoProjectSpecificValues`), LF/no BOM fixtures
  (`TestFixturesUseLFWithoutBOM`), ошибки CLI/`--output` и защита входов
  покрыты `cmd/groundwork/adr_status_test.go` и
  `internal/checks/adrstatus/run_output_test.go`; скрытые файлы состояния не
  создаются (`TestRunReadOnlySnapshot`, `TestADRStatusOutputWriteFailure`).
  Локально 2026-12-25: `gofmt -l .` — пусто, `go vet ./...` — без вывода,
  `go build ./...` — без ошибок, `go test ./... -count=1` — все пакеты `ok`.

## Интеграция в репозиторий и CI

- [x] 14. Добавить проектный конфиг `.groundwork/adr-status.json` с явными
  ADR (`ADR-0001`–`ADR-0007`), словарём статусов, реестром
  `docs/decisions/README.md` и объявленными статусными утверждениями;
  dogfood-проверка на текущем репозитории MUST возвращать `clean`, exit `0`;
  намеренно внесённые fixture-дефекты MUST давать соответствующие
  findings/errors и коды выхода. Evidence: заполнить путями к конфигу,
  локальным выводом счётчиков и результатами fixture-проверок.
  Evidence: 2026-12-25 создан `.groundwork/adr-status.json` (`root: ".."`,
  `status_prefix: "**Статус:**"`, `superseded_by_prefix: "**Заменён:**"`,
  словарь `принято`/`предложено`/`заменено` → `accepted`/`draft`/`superseded`,
  ADR-0001–ADR-0007, реестр `docs/decisions/README.md` с разделом
  `Список ADR` и префиксом `- [`, три статусных утверждения
  `**Статус ADR-0007:** {status}` в `docs/docs-adr-status.md`,
  `docs/architecture.md`, `README.md`). Dogfood-прогон
  `go run ./cmd/groundwork adr.status` — `status: clean`, exit `0`, summary:
  `scan_complete=true`, `adrs_checked=7`, `superseded_adrs_checked=0`,
  `supersession_links_checked=0`, `registries_checked=1`,
  `registry_entries_checked=7`, `status_claims_checked=3`, `finding_count=0`,
  `error_count=0` (`TestADRStatusDogfoodConfig` также проходит). Локальная
  fixture-матрица (`bin/groundwork.exe adr.status --config ... --root ...`):
  `clean` — exit `0`/`clean`, 4 ADR, 2 superseded, 3 ссылки, 1 реестр,
  4 записи, 1 claim, 0 findings/0 errors; `claims` — exit `1`/`findings`,
  1 finding, 0 errors; `supersession` — exit `1`/`findings`, 10 findings,
  0 errors; `registry` — exit `1`/`findings`, 9 findings, 0 errors;
  `status` — exit `2`/`error`, 0 findings, 7 errors; `errors` — exit
  `2`/`error`, 0 findings, 5 errors; `missing-input` — exit `2`/`error`,
  0 findings, 3 errors.
- [x] 15. Добавить шаг `groundwork adr.status` в существующий CI job
  `build, vet, test` в `.github/workflows/verify.yml`; не добавлять новый job
  и не изменять список jobs в `.groundwork/ci-watch.json`. Подтвердить
  требуемые CI jobs и детерминированный watcher для head PR согласно политике
  репозитория. Evidence: заполнить коммитом, PR/run id, статусами всех 14 jobs
  и состоянием watcher на head SHA.
  Evidence: 2026-12-25 коммит `b4c8a59f1006c58040ca62609f7ff9f8a95f17a6`
  (`feat: implement adr.status check`) запушен в `origin/feat/add-adr-status`;
  открыт PR #48 (`feat/add-adr-status` -> `feat/add-docs-freshness`,
  https://github.com/VladislavChernov/groundwork/pull/48). В
  `.github/workflows/verify.yml` в существующий job `build, vet, test` после
  `Check docs freshness` добавлен шаг `Check adr status`
  (`./bin/groundwork adr.status`); новый job не добавлялся,
  `.groundwork/ci-watch.json` и список 14 jobs не менялись. Первый запуск PR
  run `51784494666` (attempt 1) завершился `failure`: 13 jobs `success`,
  `bootstrap macos` — `cancelled` после ~901 с в очереди GitHub-hosted
  runner без запуска шагов (инфраструктурная очередь `macos-latest`, не
  ошибка проверки). После `rerun-failed-jobs` attempt 2 — `completed`/
  `success`, все 14 jobs `completed`/`success`: `gofmt`, `build, vet, test`,
  `self-check`, `cross-compile linux/amd64`, `cross-compile linux/arm64`,
  `cross-compile windows/amd64`, `cross-compile windows/arm64`,
  `cross-compile darwin/amd64`, `cross-compile darwin/arm64`,
  `release-package`, `release-verify`, `bootstrap linux`,
  `bootstrap windows`, `bootstrap macos`. Детерминированный watcher
  (`go run ./cmd/groundwork-ci-watch --config .groundwork/ci-watch.json --sha
  b4c8a59f1006c58040ca62609f7ff9f8a95f17a6 --pull-request 48 --event
  pull_request --pretty`, токен из `git credential fill` без вывода)
  вернул `state: success`, `run_id: 51784494666`, exit `0`; все 14 jobs в
  отчёте `completed`/`success`, включая `bootstrap macos`. Review fix
  2026-12-26: коммит `48e722bbc007990e3707ca3e450dd48baa88800f`
  (`fix(adrstatus): guard registry targets before error return`) устранил
  перезапись `--output` нормализованной цели реестра при `registry_invalid`;
  добавлены regression-тесты в `run_output_test.go` и
  `cmd/groundwork/adr_status_test.go`. PR #48 run `51927309094` (attempt 1),
  head `48e722b`: все 14 jobs `completed`/`success`, включая
  `bootstrap macos`; watcher вернул `state: success`, exit `0`.
- [x] 16. Обновить документацию реализации: создать публичное описание
  `docs/docs-adr-status.md` (CLI, конфиг, статусы и цепочки замены, реестры,
  status claims, JSON, findings/errors, exit codes, границы), добавить ссылки в
  `README.md` и `CHANGELOG.md`, отразить реализованный компонент и пути в
  `docs/architecture.md`, обновить статусные документы по lifecycle без
  противоречий с delta spec. Evidence: заполнить списком созданных и
  обновлённых документов, проверкой ссылок, LF/no BOM, отсутствия машинных
  путей и dogfood-результатом.
  Evidence: 2026-12-25 создан `docs/docs-adr-status.md` (зачем нужен, что
  ловит и что не делает, команда и флаги, конфиг, preflight, статусы и
  словарь, цепочки замены, реестры, status claims, JSON, 11 findings,
  7 errors, summary, сортировка, exit codes, dogfood-конфиг и CI-шаг,
  границы, навигация). Обновлены `README.md`, `CHANGELOG.md`,
  `docs/architecture.md`, `PROJECT.md`, `docs/concept.md`, `docs/goals.md`,
  `openspec/project.md`, `docs/decisions/0007-adr-status-check.md`,
  `openspec/changes/archive/2026-12-26-add-adr-status/{proposal.md,design.md,specs/adr-status/spec.md}`;
  статус `adr status` остаётся `accepted`, финальная приёмка и архив не
  заявлены, каноническая спецификация пока не создана. Проверка 2026-12-25:
  относительные Markdown-ссылки в изменённых документах — 274 проверено,
  0 отсутствующих; LF/no BOM — нарушений нет; абсолютных машинных путей в
  изменённых общих документах нет; dogfood `adr.status` — `clean`, exit `0`;
  `docs.freshness` — `clean`, exit `0`; `docs.consistency` — `clean`,
  exit `0`; `agents.static` — `clean`, exit `0`; `self-check --manifest
  internal/testdata/selfcheck/manifest.json` — `passed`, exit `0`;
  валидация harness-манифеста и `.groundwork/ci-watch.json` — `ok`.

## Финальная приёмка и архивирование

- [x] 17. После зелёного CI провести implementation review и получить
  отдельную явную финальную приёмку поставки пользователем; затем свести delta
  в каноническую `openspec/specs/adr-status/spec.md`, перенести полный bundle
  в `openspec/changes/archive/YYYY-MM-DD-add-adr-status/`, перевести
  `adr status` в `implemented` в статусных документах и актуализировать
  `PROJECT.md`, `docs/architecture.md`, `docs/concept.md`, `docs/goals.md` и
  `openspec/project.md`. Evidence: заполнить датой приёмки, результатами
  review, ссылкой на каноническую спецификацию, путём архива и обновлёнными
  статусами.
  Evidence: 2026-12-26 implementation review PR #48 выявил blocker: `--output`
  мог перезаписать нормализованную цель ссылки реестра при ошибке
  `registry_invalid`; blocker закрыт коммитом
  `48e722bbc007990e3707ca3e450dd48baa88800f`
  (`fix(adrstatus): guard registry targets before error return`) с
  regression-тестами; повторный review — `APPROVE-WITH-NITS`, блокеров нет.
  CI: PR #48 run `51927309094` (attempt 1), head `48e722b` — все 14 jobs
  `completed`/`success`, включая `bootstrap macos`; run `51927731559`
  (attempt 1), head `7cf6f6b266ec43a42d5af9ef3d83b60248e071c4`
  (`docs(openspec): record adr.status review fix evidence`) — все 14 jobs
  `completed`/`success`, включая `bootstrap macos`; детерминированный watcher
  на обоих head вернул `state: success`, exit `0`. Финальная приёмка поставки
  получена пользователем 2026-12-26 формулировкой: «принимаю продолжай.».
  Delta сведена в каноническую спецификацию
  [`openspec/specs/adr-status/spec.md`](../../../specs/adr-status/spec.md)
  (`# Спецификация: adr-status`, `## Requirements`); полный bundle перенесён
  в
  [`openspec/changes/archive/2026-12-26-add-adr-status/`](proposal.md);
  заголовки и относительные ссылки архивных `proposal.md`, `design.md`,
  `contract-acceptance.md` и delta spec актуализированы. Статус `adr status`
  переведён в `implemented` (принято 2026-12-26) в `PROJECT.md`, `README.md`,
  `CHANGELOG.md`, `docs/architecture.md`, `docs/concept.md`, `docs/goals.md`,
  `docs/docs-adr-status.md`, `docs/decisions/0007-adr-status-check.md` и
  `openspec/project.md`; ссылки на активный bundle заменены ссылками на
  каноническую спецификацию и архив. PR #48 остаётся открытым и не смержен:
  merge — отдельное нерешённое решение пользователя.
