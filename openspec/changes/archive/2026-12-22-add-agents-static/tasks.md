# Задачи: статическая проверка управляемого блока правил `agents.static`

Все пункты требуют фактической проверки. ADR-0003 и контракт `agents.static`
приняты пользователем 2026-12-22; реализация выполняется после contract
acceptance. Отметка `[x]` ставится только после проверенного выполнения с
указанным evidence.

## Документационное ревью и контракт

- [x] 1. Провести документационное ревью `proposal.md`, `design.md`,
  `specs/agents-static/spec.md` и `tasks.md`; проверить соответствие ADR-0003
  и `docs/architecture.md`, устранить противоречия в bundle/ADR/архитектуре
  до реализации. Evidence: ревью выполнено 2026-12-22; уточнены
  формулировки о статусах `planned`/`proposed`, нормализации canonical и
  read-only проверке references; относительные ссылки проверены. Окончательное
  подтверждение контракта остаётся в задаче 2.
- [x] 2. Зафиксировать явное подтверждение пользователем ADR-0003 и
  архитектурной границы `agents.static`, затем отдельное contract acceptance
  bundle до реализации. Evidence: подтверждение пользователя получено
  2026-12-22 («подтверждаю делай»); создан
  `contract-acceptance.md`; ADR-0003 переведён в статус «принято»; статусы в
  `docs/architecture.md`, `docs/concept.md`, `docs/goals.md`, `README.md` и
  `openspec/project.md` обновлены на «контракт принят, реализация не начата»;
  реализация не начиналась до этой задачи.

## Конфиг, корень и CLI

- [x] 3. Реализовать загрузку и строгую валидацию конфига
  `groundwork-agents-static-config-v1`: один UTF-8 JSON-объект без мусора и
  дублирующихся членов, закрытые поля верхнего уровня и `markers`, точная
  версия, правила `root`, root-relative путей, уникальность и непустота
  `targets`, опциональные уникальные `references`, различающиеся корректные
  маркеры. Ошибки чтения и валидации MUST отображаться в структурированные
  `config_unreadable`/`invalid_configuration` без паники. Evidence:
  `internal/checks/agentsstatic/config.go` (строгий UTF-8 JSON, рекурсивная
  проверка дублирующихся членов, закрытые поля верхнего уровня и `markers`,
  проверка версии, путей, маркеров, уникальности и непустоты массивов) и
  `config_test.go` (матрица валидных и невалидных ветвей); стабильные
  сообщения без машинных путей проверены тестами; `go test ./... -count=1`
  от 2026-12-22 зелёный.
- [x] 4. Реализовать выбор конфига и корня без discovery: default-конфиг
  `.groundwork/agents-static.json` от текущего каталога, приоритет
  `--config`; `root` конфига от каталога конфига; `--root` от текущего
  каталога или абсолютный и приоритетнее конфига; перекрытый `root` конфига
  не проверяется на существование; невалидный эффективный корень даёт
  `root_invalid`. Evidence: выбор путей и корня в
  `internal/checks/agentsstatic/run.go`; тесты `TestRunRootSelection`
  (относительный `root` от каталога конфига, приоритет относительного и
  абсолютного `--root`, невалидный синтаксис перекрытого `root`, отсутствие
  поиска вверх) и CLI-тесты
  `TestAgentsStaticDefaultConfigFromWorkingDirectory`,
  `TestAgentsStaticExplicitConfigAndRootPrecedence`.
- [x] 5. Добавить подкоманду `groundwork agents.static` в существующий единый
  CLI: `--config`, `--root`, `--output`, `--pretty`, `--help`, ошибки
  использования, компактный JSON с завершающим `\n` в `stdout` или в файл
  `--output`, пустой `stdout` при `--output`, отступ в два пробела при
  `--pretty`, код `2` при ошибке записи `--output`. Новый бинарник MUST NOT
  вводиться. Evidence: `cmd/groundwork/main.go` (usage, dispatch,
  `runAgentsStatic`, атомарная запись через `internal/atomicfile`) и
  `cmd/groundwork/main_test.go` (`--help`, ошибки использования, default и
  явный конфиг, exit `0`/`1`/`2`, `--output`, `--pretty`, ошибка записи и
  отказ перезаписывать вход); состав релизных бинарников не изменён.

## Семантика проверки

- [x] 6. Реализовать preflight `canonical_source` и всех `targets`: чтение
  содержимого до разбора, проверка существования обычного читаемого файла,
  перечисление всех недоступных входов как `input_unreadable`, пустой
  `findings`, нулевые счётчики сканирования и `finding_count` (`error_count`
  равен длине `errors`) и `scan_complete: false` без запуска разбора и
  проверки references. Evidence: `inputCache.readRegular` и preflight в
  `internal/checks/agentsstatic/run.go`; `TestRunPreflightErrors` покрывает
  отсутствующий/нечитаемый конфиг, невалидный конфиг до корня, отсутствующий
  и не-каталоговый корень, несколько недоступных входов одновременно (с
  сортировкой) и отсутствие `input_unreadable` для отсутствующей reference;
  контрактные формулировки о `error_count` согласованы в
  proposal/design/spec/contract-acceptance.
- [x] 7. Реализовать нормализацию переводов строк, распознавание полных строк
  маркеров после удаления ASCII-пробелов/табов, разбор структуры блока и
  приоритет `malformed_block` над `duplicate_block`; исходы
  `missing_block`, `duplicate_block`, `malformed_block` и единственная
  корректная пара с корректными `line`; без разбора Markdown fences и
  экранирования. Evidence: `parseBlockLines`, `scanTarget`,
  `normalizeLineEndings` и `markerMatch` в
  `internal/checks/agentsstatic/run.go`; `TestRunStructuralFindings` и
  `TestRunComparisonNormalization` покрывают `LF`/`CRLF`/`CR`, пробелы и
  табы вокруг маркеров, fence без спецобработки, вложенный/лишний/непарный
  маркер, отсутствие блока, дубль со строкой второго `start`, приоритет
  структурной ошибки над дублем и лимит одного finding о блоке на target.
- [x] 8. Реализовать сравнение единственного блока с `canonical_source`:
  удаление только ведущих/замыкающих пустых строк нулевой длины, побайтовое
  сравнение после нормализации переводов строк, значимость внутренних пустых
  строк, пробелов, табов, регистра и пробельных строк на краю; finding
  `block_drift` со строкой `start`; увеличение `blocks_checked` для
  проверенного блока независимо от drift. Evidence: `normalizeCanonical`,
  `joinTrimmedEmptyLines` и сравнение в `scanTarget`; fixtures
  `testdata/clean` и `testdata/drift`; `TestRunComparisonNormalization`
  покрывает совпадение после `LF`/`CRLF`/`CR` и пустых строк по краям,
  значимость внутренней пустой строки, пробелов, табов, регистра и
  пробельной строки на краю, а также `blocks_checked == 1` при drift.
- [x] 9. Реализовать проверку `references`: успешное существование обычного
  файла без чтения и исполнения; `missing_reference` с `line: null` и
  продолжение проверки остальных targets/references; корректный
  `references_checked` при завершённом сканировании. Evidence: проверка
  только через `os.Stat` и `Mode().IsRegular()` в
  `internal/checks/agentsstatic/run.go`; `TestRunReferences` покрывает
  существующий файл, отсутствующий путь и каталог, продолжение проверки
  targets/references и `references_checked == len(references)`;
  реализация использует только `os.Stat` (без чтения);
  `TestRunReadOnlyAndDeterministic` подтверждает, что reference-скрипт не
  исполняется и входы не изменяются.

## Результат и тестовое покрытие

- [x] 10. Реализовать JSON `groundwork-agents-static-result-v1`: точные поля,
  закрытые списки `kind`, статусы `clean`/`findings`/`error`, сводку и
  счётчики, детерминированную сортировку, сообщения без абсолютных путей,
  секретов и временных меток, коды завершения `0`/`1`/`2`. Evidence:
  `internal/checks/agentsstatic/types.go` (типы, `Canonical`, `MarshalJSON`,
  `EncodeJSON`, `ExitCode`); `TestResultJSONShapeAndDeterminism`,
  `TestRunMultipleTargetsSortingAndCounts`,
  `TestResultDoesNotContainMachinePaths`,
  `TestConfigErrorMessagesAreStableWithoutMachinePaths` и CLI-тесты
  проверяют точные ключи, пустые массивы, сортировку, статусы, exit codes и
  повторяемость.
- [x] 11. Добавить fixtures и тесты на read-only поведение (входы не
  изменяются), отсутствие обращений к harness-манифесту, сети и LLM,
  portability путей и переводов строк, все варианты невалидного конфига,
  ошибки использования CLI, `--help`, `--output` и ошибки записи. Evidence:
  `config_test.go`, `run_test.go`, CLI-тесты и fixtures `testdata/clean` /
  `testdata/drift`; `TestRunReadOnlyAndDeterministic` сравнивает снимок
  файлов до/после и повторный JSON, проверяет отсутствие исполнения
  reference-скрипта и создания harness-манифеста; `go build ./...`,
  `go vet ./...`, `go test ./... -count=1`, `gofmt -l .` (пусто) прошли
  2026-12-22 на Go 1.26.0.

## Интеграция в репозиторий и CI

- [x] 12. Добавить проектный конфиг `.groundwork/agents-static.json`:
  `root: ".."`, `canonical_source: "harness/core-rules/rules.md"`, маркеры
  `<!-- harness:start -->`/`<!-- harness:end -->`, `targets: ["AGENTS.md"]`,
  `references: ["harness/core-rules/rules.md"]`. Dogfood-проверка на текущем
  репозитории MUST возвращать `clean`, exit `0`; намеренно изменённый fixture
  блока MUST обнаруживаться тестом с `block_drift`, exit `1`. Evidence:
  файл `.groundwork/agents-static.json`; локальный запуск собранного
  `groundwork agents.static` вернул `clean`, exit `0`
  (`targets_checked=1`, `blocks_checked=1`, `references_checked=1`);
  `TestAgentsStaticDogfoodRepository` проверяет dogfood и drift fixture
  `testdata/drift` с `block_drift`, `line: 3`, exit `1`.
- [x] 13. Добавить шаг `groundwork agents.static` в существующий CI job
  `build, vet, test` в `.github/workflows/verify.yml`; не добавлять новый job
  и не менять список jobs в `.groundwork/ci-watch.json`. Запустить
  `groundwork-ci-watch` для verify run и дождаться терминального `success`
  всех 14 jobs. Evidence: шаг `Check managed agent rules`
  (`./bin/groundwork agents.static`) добавлен в job `build, vet, test`,
  список 14 jobs и `.groundwork/ci-watch.json` не изменены; PR #45, финальный
  коммит `a7ab24bd39b3e247c49b9c93416c620eac4ff419`, pull_request run
  [`51015213432`](https://github.com/VladislavChernov/groundwork/actions/runs/51015213432);
  все 14 jobs `success`, `groundwork-ci-watch` вернул `state: success`,
  exit `0`.
- [x] 14. Обновить документацию реализации: публичное описание
  `docs/agents-static.md`, ссылки в `README.md` и `CHANGELOG.md`, отразить
  реализованный компонент в `docs/architecture.md`; закрытые списки
  findings/errors и границы описать в документации без противоречий с delta
  spec. Evidence: создан `docs/agents-static.md` (CLI, конфиг, preflight,
  разбор, нормализация, references, JSON, exit codes, границы); обновлены
  `README.md`, `CHANGELOG.md`, `docs/architecture.md`, статусные описания
  `docs/concept.md`, `docs/goals.md`, `openspec/project.md` (статусы
  `accepted`/`planned` сохраняются до финальной приёмки); закрытые списки и
  `error_count` согласованы с delta spec; относительные ссылки изменённых
  документов проверены (0 битых), машинные абсолютные пути отсутствуют.

## Финальная приёмка и архивирование

- [x] 15. После зелёного CI провести implementation review и получить
  отдельную явную финальную приёмку поставки пользователем; затем свести
  delta в каноническую `openspec/specs/agents-static/spec.md`, перенести
  полный bundle в
  `openspec/changes/archive/YYYY-MM-DD-add-agents-static/`, обновить статус
  `agents static` в `docs/goals.md` на `implemented` и актуализировать
  `openspec/project.md`. Evidence: implementation review выполнен 2026-12-22,
  устранён приём Unicode-пробела вокруг JSON-конфига (строгий JSON whitespace,
  добавлены тесты); CI run [`51015213432`](https://github.com/VladislavChernov/groundwork/actions/runs/51015213432)
  (`a7ab24b`) и run [`51015904401`](https://github.com/VladislavChernov/groundwork/actions/runs/51015904401)
  (`1217f4f`) зелёные, все 14 jobs, watcher `success`; пользователь подтвердил
  финальную приёмку поставки 2026-12-22; создана каноническая
  `openspec/specs/agents-static/spec.md`; bundle перенесён в
  `openspec/changes/archive/2026-12-22-add-agents-static/`; статус в
  `docs/goals.md` обновлён на `implemented`, `openspec/project.md` и статусные
  документы актуализированы.
