# Задачи: проверка as-built ссылок на диапазоны строк `docs.asbuilt`

Все пункты требуют фактической проверки. ADR-0008 и контракт `docs.asbuilt`
приняты 2026-12-27 ([`contract-acceptance.md`](contract-acceptance.md));
документационное ревью проведено 2026-12-27 до contract acceptance;
реализация добавлена 2026-12-29. Задачи 3–14 закрыты локальной проверкой и
CI verification; implementation review завершён (`APPROVE-WITH-NITS`);
финальная приёмка поставки получена 2026-12-29. Отметка `[x]` ставится только
после проверенного выполнения с указанным evidence.

## Документационное ревью и контракт

- [x] 1. Провести документационное ревью `proposal.md`, `design.md`,
  `specs/docs-asbuilt/spec.md` и `tasks.md`; проверить соответствие ADR-0008,
  `docs/architecture.md` и `PROJECT.md`, согласованность закрытых списков
  findings/errors, полей JSON, сортировки, счётчиков, стадий preflight,
  конфига, грамматики извлечения, нормализации целей, проверки диапазонов,
  защиты `--output` и границ первого среза; устранить противоречия до
  реализации. Evidence: заполнить датой, результатом ревью, списком
  исправленных противоречий и проверкой относительных ссылок.
  Evidence: 2026-12-27 документационное ревью выполнено до contract
  acceptance. Закрытые списки findings (4) и errors (4), статусы
  `clean`/`findings`/`error`, поля JSON, сортировка, счётчики, стадии
  preflight, конфиг, грамматика извлечения, нормализация целей, подсчёт строк и
  диапазоны, защита `--output` и границы первого среза согласованы с ADR-0008,
  `docs/architecture.md` и `PROJECT.md`. Исправлены противоречия:
  в ADR-0008 исправлена опечатка формы `<line>:<line>` на `<line>`, устранено
  противоречие о значении `0` в грамматике (распознаётся синтаксически и
  отвергается как `invalid_asbuilt_range`), зафиксированы чтение чисел без
  переполнения, совпадение `--output` по пути и строгие требования к JSON
  конфига; в `design.md` исправлены неверные относительные ссылки на корень
  (`../../../../docs/` → `../../../docs/`), согласованы `0`, переполнение и
  защита `--output`; в delta spec уточнены `0`/переполнение, применимость
  `stable-json-result` к сформированным результатам и защита `--output` по
  пути; в `proposal.md` согласованы переполнение диапазона и защита
  `--output`. Для согласованности репозитория с ADR-0008 обновлены ожидания
  dogfood-теста `cmd/groundwork/adr_status_test.go` (7 → 8 ADR и записей) и
  `docs/docs-adr-status.md` (диапазон ADR-0001–ADR-0008 и счётчики 8/8).
  Проверено: 301 относительная Markdown-ссылка в изменённых и новых документах
  разрешается, битых нет; изменённые и новые файлы LF/no BOM, машинных
  абсолютных путей нет; `gofmt -l .` — пусто, `go vet ./...`, `go build ./...`
  и `go test ./... -count=1` — успешно; dogfood `docs.freshness`,
  `docs.consistency`, `adr.status` (8 ADR, 8 записей), `agents.static` —
  `status: clean`, exit `0`; `self-check` — `status: passed`, 15 cases, exit
  `0`.
- [x] 2. Получить явное подтверждение пользователем ADR-0008 и архитектурной
  границы `docs.asbuilt`, затем отдельное contract acceptance bundle до
  реализации; создать `contract-acceptance.md` только после этого решения,
  перевести ADR-0008 в статус «принято», перевести `docs.asbuilt` в `accepted`
  в статусных документах и зафиксировать, что реализация ещё не началась.
  Evidence: заполнить датой, формулировкой подтверждения, списком обновлённых
  документов и ссылкой на `contract-acceptance.md`.
  Evidence: 2026-12-27 после представления ADR-0008 и bundle `add-docs-asbuilt`
  (draft PR #51, head `222d6a4b1e40cce633e8ec02a9bad3f11866d348`) пользователь
  подтвердил границу формулировкой «Подтверждаю ADR-0008 и границы» и дал
  contract acceptance формулировкой «Принимаю контракт». До начала реализации
  создан [`contract-acceptance.md`](contract-acceptance.md). ADR-0008 переведён
  в статус «принято»; `docs.asbuilt` переведён в `accepted` в `PROJECT.md`,
  `README.md`, `docs/architecture.md`, `docs/concept.md`, `docs/goals.md`,
  `openspec/project.md`, `proposal.md`, `design.md` и delta spec; в
  `contract-acceptance.md` и статусных документах зафиксировано, что на момент
  принятия реализация не начата. `docs/decisions/README.md` сохраняет 8 ADR.

## Конфиг, корень и CLI

- [x] 3. Реализовать загрузку и строгую валидацию конфига
  `groundwork-docs-asbuilt-config-v1`: один UTF-8 JSON-объект без BOM,
  завершающего мусора и дублирующихся членов на любом уровне; закрытые поля
  верхнего уровня и точная версия; `root` — непустой относительный путь с `/`,
  `.` и `..` допустимы, без `\`, NUL, абсолютного/дискового/UNC-префикса и
  пустых сегментов; `documents` — непустой массив уникальных точных
  root-relative путей с `/`, без ведущего/замыкающего `/`, пустых сегментов,
  `.`, `..`, `\`, NUL, абсолютного/дискового/UNC-префикса и glob-семантики;
  `source_suffixes` — непустой массив уникальных ASCII-суффиксов, начинающихся
  с `.`, за которым следует непустая последовательность `[A-Za-z0-9._-]`;
  точное регистрозависимое сравнение путей и суффиксов; отказ при неизвестных
  полях, неверных типах, пустых массивах, дубликатах и нарушении любого
  правила полей. Evidence: заполнить путями к реализации и тестам
  валидных/невалидных ветвей, результатами `gofmt -l .`, `go vet ./...`,
  `go test ./... -count=1`.
  Evidence: 2026-12-29 реализовано в `internal/checks/docsasbuilt/config.go`
  (`parseConfig`, `validateJSONDocument`, `consumeJSONValue`,
  `rejectUnknownFields`, `requireFields`, `parseJSONString`, `parseJSONArray`,
  `parseDocuments`, `parseSourceSuffixes`, `validateConfigRoot`,
  `validateDeclaredPath`, `validateSourceSuffix`); тесты —
  `internal/checks/docsasbuilt/config_test.go` (`TestParseConfigValidDocuments`,
  `TestParseConfigRawDocumentErrors`, `TestParseConfigRejectsInvalidFields`).
  `gofmt -l .` — пусто; `go vet ./...`, `go build ./...`,
  `go test ./... -count=1` — успешно.
- [x] 4. Реализовать выбор конфига, корня и точных объявленных путей без
  discovery: default-конфиг `.groundwork/docs-asbuilt.json` от текущего
  каталога и приоритет `--config`; `root` конфига от каталога файла конфига;
  `--root` от текущего каталога или абсолютный и приоритетнее конфига;
  валидация синтаксиса перекрытого `root` без проверки его существования;
  проверка эффективного корня как доступного каталога; точные root-relative
  пути документов без ведущего/замыкающего `/`, пустых сегментов, `.`, `..`,
  `\`, NUL, абсолютного/дискового/UNC-префикса и glob-семантики; ядро не
  содержит встроенных путей, суффиксов, маршрутов или предметных значений по
  умолчанию. Evidence: заполнить путями к реализации и тестам приоритета
  конфига/корня, нормализации `root` и отказов объявленных путей.
  Evidence: 2026-12-29 реализовано в `internal/checks/docsasbuilt/run.go`
  (`Run`, `resolvePath`, `validateEffectiveRoot`, `samePath`,
  `canonicalComparePath`) и `cmd/groundwork/main.go`
  (`defaultDocsAsbuiltConfigPath`, `runDocsAsbuilt`): `root` конфига
  разрешается от каталога файла конфига, `--root` — от текущего каталога или
  абсолютный и перекрывает `root` конфига с сохранением проверки его синтаксиса.
  Тесты — `internal/checks/docsasbuilt/run_preflight_test.go`
  (`TestRunConfigUnreadableAndInvalidStopBeforeRoot`,
  `TestRunRootSelectionAndValidation`, `TestRunDeclaredInputsValidation`) и
  `cmd/groundwork/docs_asbuilt_test.go`
  (`TestDocsAsbuiltDefaultConfigAndExplicitOverride`,
  `TestDocsAsbuiltRootResolutionAndFlagPrecedence`); встроенных путей, суффиксов
  и маршрутов по умолчанию в ядре нет (статический тест
  `TestProductionCodeEmbedsNoProjectSpecificValues`).
- [x] 5. Добавить подкоманду `groundwork docs.asbuilt` в существующий единый
  CLI: `--config`, `--root`, `--output`, `--pretty`, `--help`, ошибки
  использования в `stderr` с exit `2`, компактный JSON с завершающим `\n` в
  `stdout` или в файл `--output` с пустым `stdout`, отступ в два пробела при
  `--pretty`, атомарная запись `--output` через временный файл-сосед с удалением
  при ошибке, код `2` и пустой `stdout` при ошибке записи, защита `--output`
  от совпадения по пути или перезаписи через алиас, жёсткую или символическую
  ссылку для конфига, объявленных документов и нормализованных целей. Новый
  бинарник, слой или релизный артефакт MUST NOT вводиться. Evidence:
  заполнить путями к CLI и тестам всех флагов, кодов выхода, ошибок
  использования и защиты входа/цели от перезаписи; подтвердить, что состав
  релизных бинарников не изменён.
  Evidence: 2026-12-29 реализовано в `cmd/groundwork/main.go`
  (`defaultDocsAsbuiltConfigPath` — константа, `case "docs.asbuilt"`,
  `docsAsbuiltUsage`, `runDocsAsbuilt`; флаги `--config`, `--root`,
  `--output`, `--pretty`, `--help` → usage/exit `0`),
  `internal/checks/docsasbuilt/run.go`
  (`Options`, `ErrOutputOverwritesInput`, `samePath`) и атомарная запись через
  `internal/atomicfile.WriteFile`. Тесты —
  `cmd/groundwork/docs_asbuilt_test.go` (`TestDocsAsbuiltRootHelpAndUsage`,
  `TestDocsAsbuiltUsageErrors`, `TestDocsAsbuiltOutputFileAndPretty`,
  `TestDocsAsbuiltOutputWriteFailure`,
  `TestDocsAsbuiltOutputCollisionDoesNotOverwriteInputs`) и
  `internal/checks/docsasbuilt/run_output_test.go`
  (`TestRunOutputCollisionReturnsError`); релизные скрипты и состав двух
  бинарников не менялись.

## Извлечение, цели и диапазоны

- [x] 6. Реализовать чтение объявленных документов как байтов и лексическое
  извлечение as-built ссылок: строки по `\n`, строки и столбцы с `1` по байтам,
  завершающий `\r` не удаляется и не разделяет строки, валидность UTF-8 не
  требуется; Markdown AST, code fences, inline code, HTML, таблицы и
  экранирование не разбираются; кандидат `<path>:<range>` с максимальным
  ASCII-путём `[A-Za-z0-9._/-]`, не начинающимся с `/`, границей перед путём
  вне `[A-Za-z0-9._/\\:-]`, суффиксом из `source_suffixes` при точном
  регистрозависимом сравнении, ровно `:` и диапазоном `<line>` или
  `<line>-<line>` из ASCII-цифр, границей после диапазона вне
  `[A-Za-z0-9._/\\:-]`, без пересечения строки; сканирование слева направо без
  перекрытий с продолжением после `<range>`, невалидные конструкции вроде URL,
  абсолютных/дисковых/UNC-путей, `path:10-20-30` и лишних букв/цифр findings не
  создают, каждое вхождение проверяется независимо; `0` синтаксически
  распознаётся и затем отвергается проверкой диапазона. Evidence: заполнить
  путями к реализации и тестам грамматики, границ, суффиксов, повторных ссылок
  и позиций line/column.
  Evidence: 2026-12-29 реализовано в `internal/checks/docsasbuilt/extract.go`
  (`extractCandidates`, `scanLine`, `parseRange`, `hasDeclaredSuffix`,
  `isPathByte`, `isBoundaryByte`) и чтение документов в `run.go`
  (`readDeclaredInputs`); тесты — `internal/checks/docsasbuilt/extract_test.go`
  (`TestExtractCandidatesGrammarAndPositions`,
  `TestExtractCandidatesAllowedNeighbours`,
  `TestExtractCandidatesRejectInvalidForms`,
  `TestExtractCandidatesSuffixRules`) и
  `internal/checks/docsasbuilt/run_fixtures_test.go`
  (`TestRunByteLineAndCRLFSemantics`).
- [x] 7. Реализовать нормализацию пути цели и проверку существования: сегменты
  по `/`, игнорирование пустых сегментов и `.`, `..` удаляет предыдущий
  сегмент, выход выше корня или пустой результат — finding
  `invalid_asbuilt_reference` с `target: null`; регистр сохраняется, URL-
  декодирование, якоря, query-параметры, номера ревизий и glob-семантика не
  поддерживаются; все промежуточные компоненты цели — обычные каталоги, конечный
  — обычный файл, без обхода символических ссылок; отсутствие, каталог,
  специальный файл или символическая ссылка в любом компоненте — finding
  `missing_asbuilt_target` с нормализованным `target`; нечитаемый обычный файл
  — finding `unreadable_asbuilt_target` с нормализованным `target`; чтение цели
  как байтов без исполнения, семантического анализа и требования UTF-8; не
  более одного finding на ссылку в порядке недопустимый путь → недоступная цель
  → нечитаемая цель → недопустимый диапазон; `line` и `column` — 1-based
  позиция начала кандидата, `range` — исходная строка диапазона. Evidence:
  заполнить путями к реализации и тестам нормализации, выхода за корень,
  символических ссылок, специальных файлов, нечитаемых целей и приоритета
  finding.
  Evidence: 2026-12-29 нормализация реализована в
  `internal/checks/docsasbuilt/extract.go` (`normalizeTarget`), проверка целей —
  в `run.go` (`inspectTarget`, `readRegularFile`: `Lstat` без обхода symlink,
  обычный файл, `targetUnreadable` только после успешного `Lstat` и ошибки
  `os.ReadFile`), порядок finding — в `Run`. Тесты —
  `internal/checks/docsasbuilt/extract_test.go` (`TestNormalizeTarget`),
  `run_targets_test.go` (`TestRunTargetSymlinkIsMissing`,
  `TestRunUnreadableTarget`), `run_special_unix_test.go`
  (`TestRunSpecialFileTargetIsMissing`), `run_fixtures_test.go`
  (`TestRunFixtures`: отсутствующая цель, каталог, выход за корень, диапазон) и
  `run_output_test.go` (`TestRunOutputCollisionReturnsError`).
- [x] 8. Реализовать проверку диапазона строк цели: цель читается как байты,
  пустой файл содержит `0` строк, иначе число строк равно числу байтов `\n`
  плюс `1`, если последний байт не равен `\n`; `\r` строки не разделяет;
  диапазон существует только при `1 <= start`, `start <= end`,
  `end <= line_count`, где для `<line>` `start` и `end` равны строке, а для
  `<line>-<line>` — двум значениям; числа читаются по основанию 10 без
  переполнения, ведущие нули допускаются и не меняют значение; нарушение любого
  условия, включая `0` и значение больше `line_count`, даёт finding
  `invalid_asbuilt_range` с нормализованным `target` и исходным `range`; смысл
  диапазона, содержимое строк, пробелы, отступы, комментарии и соответствие
  текста документу не проверяются. Evidence: заполнить путями к реализации и
  тестам пустого файла, завершающего `\n`, `\r`, `0`, `end < start`, выхода за
  `line_count`, ведущих нулей и переполнения.
  Evidence: 2026-12-29 реализовано в `internal/checks/docsasbuilt/run.go`
  (`countLines`, `rangeValid`, проверка диапазона в `Run`); тесты —
  `run_fixtures_test.go` (`TestRunFixtures` — пустой файл, `0`, `end < start`,
  выход за `line_count`, переполнение; `TestCountLines`,
  `TestRangeValid`, `TestRunByteLineAndCRLFSemantics` — `\r` и завершающий `\n`;
  ведущие нули в fixture `internal/app/./main.go:05-005`).
- [x] 9. Реализовать JSON `groundwork-docs-asbuilt-result-v1`: точные
  верхнеуровневые поля `schema_version`, `status`, `findings`, `errors`,
  `summary`; статусы `clean`/`findings`/`error`; закрытые списки findings (4) и
  errors (4) и точные поля их записей; `target: null` для
  `invalid_asbuilt_reference`; `path: null` для всех errors кроме
  `input_unreadable`; массивы всегда `[]`, а не `null`; точные поля `summary`,
  включая `scan_complete`, `documents_checked`, `references_checked`,
  `finding_count`, `error_count`; инварианты и обнуление счётчиков при ошибке;
  детерминированная сортировка `findings` и `errors` с `null` раньше строк;
  отсутствие временных меток, случайных идентификаторов, значений окружения,
  секретов и абсолютных машинных путей; exit codes `0`/`1`/`2` с приоритетом
  ошибки над findings. Evidence: заполнить путями к реализации и тестам точной
  формы JSON, сортировки, счётчиков, exit codes, повторяемости и отсутствия
  машинных путей.
  Evidence: 2026-12-29 реализовано в `internal/checks/docsasbuilt/types.go`
  (`Result`, `Finding`, `Error`, `Summary`, `Canonical`, `ExitCode`,
  `EncodeJSON`, компараторы сортировки, `MarshalJSON`, `errorResult`); точная
  форма JSON, закрытые списки, `null`, сортировка, счётчики, статусы и exit
  codes покрыты `types_test.go` (`TestResultCanonicalSortsAndDerivesStatus`,
  `TestResultCanonicalSortsNullableFindingFields`,
  `TestResultJSONShapeAndKeys`, `TestResultJSONEmptySlicesEncodeAsArrays`),
  `run_fixtures_test.go` (`TestRunFixtures`,
  `TestRunDeterministicAndNoMachinePaths`) и
  `cmd/groundwork/docs_asbuilt_test.go`
  (`TestDocsAsbuiltExitCodesAndFixtures`); снимок входов до/после —
  `TestRunReadOnlySnapshot`.
- [x] 10. Реализовать строгий приоритет стадий preflight и проверки: разбор CLI
  и защита `--output` от совпадения с конфигом → чтение и валидация конфига
  (`config_unreadable`, `invalid_configuration`) → защита `--output` от
  объявленных документов → проверка эффективного корня (`root_invalid`) →
  чтение всех объявленных документов с накоплением `input_unreadable` по всем
  недоступным уникальным root-relative путям → извлечение кандидатов и
  нормализация путей → защита `--output` от нормализованных целей → проверка
  целей и диапазонов; ошибка более ранней стадии останавливает проверку без
  каскада; при любой ошибке предусловий `status: error`, `findings: []`,
  `scan_complete: false`, нулевые счётчики кроме `error_count`, exit `2`;
  результат ошибки пишется в `stdout` или безопасный `--output`, а совпадение
  `--output` с защищаемым путём даёт диагностику в `stderr`, exit `2`, пустой
  `stdout` и отсутствие перезаписи. Evidence: заполнить путями к реализации и
  тестам приоритета, каскадной остановки каждой стадии и формирования
  результата при ошибках.
  Evidence: 2026-12-29 порядок стадий и каскадная остановка реализованы в
  `internal/checks/docsasbuilt/run.go` (`Run`: защита конфига → чтение и
  валидация конфига → защита объявленных документов → корень → чтение
  документов → извлечение/нормализация → защита целей → проверка целей и
  диапазонов; `errorResult`); тесты —
  `internal/checks/docsasbuilt/run_preflight_test.go`
  (`TestRunConfigUnreadableAndInvalidStopBeforeRoot`,
  `TestRunRootSelectionAndValidation`, `TestRunDeclaredInputsValidation`,
  `TestRunPreflightStagePriority`: invalid config > root > input > findings,
  накопление `input_unreadable` по всем путям без каскада) и
  `run_output_test.go` (`TestRunOutputCollisionReturnsError`: приоритет защиты
  `--output`); CLI-тесты — `cmd/groundwork/docs_asbuilt_test.go`
  (`TestDocsAsbuiltExitCodesAndFixtures`,
  `TestDocsAsbuiltOutputFileAndPretty`,
  `TestDocsAsbuiltOutputCollisionDoesNotOverwriteInputs`).
- [x] 11. Добавить fixtures и тесты на извлечение, границы, суффиксы,
  нормализацию, символические ссылки, нечитаемые цели, диапазоны,
  findings/errors, сортировку, детерминизм, read-only поведение, отсутствие
  обращений к harness-манифесту, сети, LLM, git, mtime и внешним командам,
  переносимость путей и переводов строк, ошибки CLI и защиту `--output`,
  включая предзащиту конфига/документов/целей и ошибку записи. Подтвердить
  отсутствие проектно-зависимых значений в production-коде ядра и LF/no BOM у
  fixtures. Evidence: заполнить списком fixtures/тестов, сравнением снимка
  входов до/после и результатами `gofmt -l .`, `go vet ./...`,
  `go build ./...`, `go test ./... -count=1`.
  Evidence: 2026-12-29 fixtures — `internal/checks/docsasbuilt/testdata/clean/`
  (4 валидные ссылки, exit `0`), `testdata/findings/` (12 findings, exit `1`),
  `testdata/errors/` (3 `input_unreadable`, exit `2`); тесты —
  `config_test.go`, `extract_test.go`, `types_test.go`,
  `run_fixtures_test.go` (`TestRunFixtures`,
  `TestRunDeterministicAndNoMachinePaths`, `TestRunReadOnlySnapshot` со
  снимком входов до/после, `TestRunByteLineAndCRLFSemantics`, `TestCountLines`,
  `TestRangeValid`), `run_preflight_test.go`, `run_output_test.go`,
  `run_targets_test.go`, `run_special_unix_test.go`,
  `isolation_static_test.go`
  (`TestPackageAvoidsNetworkExternalCommandsTimeAndHarnessReferences`,
  `TestProductionCodeEmbedsNoProjectSpecificValues`,
  `TestFixturesUseLFWithoutBOM`), `cmd/groundwork/docs_asbuilt_test.go`.
  `gofmt -l .` — пусто; `go vet ./...`, `go build ./...` и
  `go test ./... -count=1` — все пакеты `ok`; fixtures LF/no BOM подтверждено
  `TestFixturesUseLFWithoutBOM`.

## Интеграция в репозиторий и CI

- [x] 12. Добавить проектный конфиг `.groundwork/docs-asbuilt.json` с явными
  `documents` и `source_suffixes`; dogfood-проверка на текущем репозитории MUST
  возвращать `clean`, exit `0`; намеренно внесённые fixture-дефекты MUST
  давать соответствующие findings/errors и коды выхода. При выборе `documents`
  учесть, что пример `internal/checks/example/run.go:10-20` в ADR-0008 и
  материалах bundle не является существующей целью: исключить такие
  псевдоссылки из dogfood-документов или заменить их на реальную цель до
  включения документа в `documents`. Evidence: заполнить путями к конфигу,
  локальным выводом счётчиков, dogfood exit code и результатами проверок по
  fixtures.
  Evidence: 2026-12-29 создан `.groundwork/docs-asbuilt.json` (`root: ".."`,
  `documents`: `README.md`, `docs/architecture.md`, `docs/docs-asbuilt.md`,
  `docs/decisions/0008-docs-asbuilt-check.md`; `source_suffixes`: `.go`, `.sh`).
  Псевдоссылка `internal/checks/example/run.go:10-20` в ADR-0008 заменена на
  текст без as-built кандидата, в `docs/docs-asbuilt.md` добавлена реальная
  ссылка `internal/checks/docsasbuilt/run.go:68`. Локальный dogfood
  `./bin/groundwork docs.asbuilt --pretty` — `status: clean`, exit `0`,
  `scan_complete: true`, `documents_checked: 4`, `references_checked: 1`,
  `finding_count: 0`, `error_count: 0`; тест
  `TestDocsAsbuiltDogfoodConfig` проверяет счётчики и отсутствие машинных путей.
  Fixture-матрица `clean`/`findings`/`errors` подтверждает exit `0`/`1`/`2`.
- [x] 13. Добавить шаг `Check docs asbuilt` (`./bin/groundwork docs.asbuilt`) в
  существующий CI job `build, vet, test` в `.github/workflows/verify.yml`; не
  добавлять новый job и не изменять список 14 jobs в
  `.groundwork/ci-watch.json`. Подтвердить требуемые CI jobs и
  детерминированный watcher для head PR согласно политике репозитория.
  Evidence: заполнить коммитом, PR/run id, статусами всех 14 jobs и
  состоянием watcher на head SHA.
  Evidence: 2026-12-29 шаг `Check docs asbuilt` добавлен в
  `.github/workflows/verify.yml` в job `build, vet, test` после
  `Check adr status` (коммит `5e07a6d`, PR #51); список 14 jobs в
  `.groundwork/ci-watch.json` не изменён. Run `52509227721` (head `7236384`,
  повторный запуск после отмен `bootstrap macos` без назначения runner в runs
  `52498324610` и `52501171162`): все 14 jobs `success`, включая
  `bootstrap macos` и шаг `Check docs asbuilt`; watcher — `state: success`,
  exit `0`.
- [x] 14. Обновить документацию реализации: создать публичное описание
  `docs/docs-asbuilt.md` (CLI, конфиг, извлечение ссылок, нормализация и
  проверка целей, диапазоны, JSON, findings/errors, exit codes, защита
  `--output`, границы), добавить ссылки в `README.md` и `CHANGELOG.md`,
  отразить реализованный компонент и пути в `docs/architecture.md`, обновить
  статусные документы по lifecycle (`PROJECT.md`, `docs/concept.md`,
  `docs/goals.md`, `openspec/project.md`, ADR-0008), не меняя счётчик
  `docs/decisions/README.md` (8 ADR) и не противореча delta spec. Evidence:
  заполнить списком созданных/обновлённых документов, проверкой относительных
  ссылок, LF/no BOM, отсутствия машинных абсолютных путей, результатами
  `docs.freshness`, `docs.consistency`, `adr.status`, `agents.static`,
  `self-check` и dogfood-результатом.
  Evidence: 2026-12-29 создано публичное описание `docs/docs-asbuilt.md`;
  обновлены `README.md`, `CHANGELOG.md`, `docs/architecture.md`, `PROJECT.md`,
  `docs/concept.md`, `docs/goals.md`, `openspec/project.md` и
  `docs/decisions/0008-docs-asbuilt-check.md`; `docs/decisions/README.md` не
  изменён (8 ADR). Все 361 относительная Markdown-ссылка в изменённых и новых
  документах разрешается; изменённые и новые файлы LF/no BOM, машинных
  абсолютных путей нет. Dogfood: `agents.static`, `docs.consistency`,
  `docs.freshness`, `adr.status` (8 ADR, 8 записей), `docs.asbuilt`
  (`status: clean`, `documents_checked: 4`, `references_checked: 1`) — exit
  `0`; `self-check` — `status: passed`, 15 cases, exit `0`;
  `harness-validate` — ok; POSIX shell-скрипты (`check-harness-sync`,
  `check-no-powershell`, `test-hooks`, `test-build-release`,
  `test-bootstrap`) — ok; `git diff --check` — чисто.

## Финальная приёмка и архивирование

- [x] 15. После зелёного CI провести implementation review и получить
  отдельную явную финальную приёмку поставки пользователем; затем свести delta
  в каноническую `openspec/specs/docs-asbuilt/spec.md`, перенести полный
  bundle в `openspec/changes/archive/YYYY-MM-DD-add-docs-asbuilt/`, перевести
  `docs.asbuilt` в `implemented` в статусных документах и актуализировать
  `PROJECT.md`, `README.md`, `docs/architecture.md`, `docs/concept.md`,
  `docs/goals.md`, ADR-0008, `docs/docs-asbuilt.md` и `openspec/project.md`.
  Evidence: заполнить датой приёмки, формулировкой пользователя, результатами
  implementation review, ссылкой на каноническую спецификацию, путём архива,
  обновлёнными статусами и CI evidence. Выпуск `v0.5.0` и merge в `main`
  выполняются только по отдельному решению пользователя.
  Evidence: implementation review выполнен до финальной приёмки: первый проход
  — `REQUEST-CHANGES` только по bookkeeping задачам 5/6 (evidence и отметки), без
  поведенческих блокеров; после исправления evidence в `bde4ff1` повторный
  review — `APPROVE-WITH-NITS`, блокеров нет; неблокирующие nits: пустые
  значения `--config ""`/`--root ""`/`--output ""` трактуются как «не задано»,
  TOCTOU между `os.Lstat` и `os.ReadFile`, dogfood-тест проверяет `> 0`, а не
  точные 4/1. CI verification: PR #51, push run `52516197047` (head `bde4ff1`,
  attempt 1) и PR run `52516207305` (head `bde4ff1`, attempt 2 после отмены
  `bootstrap macos` без назначения runner) — все 14 jobs `success`; watcher на
  head `bde4ff1` — `state: success`, exit `0`. Финальная приёмка поставки
  получена пользователем 2026-12-29 формулировкой: «1. поставку принимаю.
  выпускай.». Delta сведена в каноническую спецификацию
  [`openspec/specs/docs-asbuilt/spec.md`](../../../specs/docs-asbuilt/spec.md)
  (`# Спецификация: docs-asbuilt`, `## Requirements`); полный bundle перенесён
  в
  [`openspec/changes/archive/2026-12-29-add-docs-asbuilt/`](proposal.md);
  заголовки и относительные ссылки архивных `proposal.md`, `design.md`,
  `contract-acceptance.md` и delta spec актуализированы. Статус `docs.asbuilt`
  переведён в `implemented` (принято 2026-12-29) в `PROJECT.md`, `README.md`,
  `CHANGELOG.md`, `docs/architecture.md`, `docs/concept.md`, `docs/goals.md`,
  `docs/docs-asbuilt.md`, `docs/decisions/0008-docs-asbuilt-check.md` и
  `openspec/project.md`; ссылки на активный bundle заменены ссылками на
  каноническую спецификацию и архив. Локальные проверки после правок:
  `docs.freshness`, `docs.consistency`, `adr.status` (8 ADR, 8 записей),
  `docs.asbuilt` (`status: clean`, 4 документа, 1 ссылка), `agents.static`,
  `self-check` (15 cases) — exit `0`; относительные ссылки разрешаются, LF/no
  BOM и машинных путей нет.
