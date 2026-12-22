# Принятие контракта: статическая проверка `agents.static`

**Дата:** 2026-12-22
**Решение:** принято пользователем до реализации
**Финальная приёмка поставки:** подтверждена пользователем 2026-12-22

## Принятые границы

- Подкоманда `groundwork agents.static [--config <path>] [--root <path>]
  [--output <path>] [--pretty]` в существующем едином checks CLI; новый
  бинарник, слой, релизный артефакт или lifecycle-команда не вводятся.
- Явный проектный JSON-конфиг `groundwork-agents-static-config-v1`, по
  умолчанию `.groundwork/agents-static.json` относительно текущего каталога;
  `--config` имеет приоритет. Поля: `schema_version`, `root`,
  `canonical_source`, `markers.start`, `markers.end`, `targets`, опциональный
  `references`. Без discovery и без встроенных в ядро путей, маркеров или
  значений по умолчанию.
- `root` конфига — непустой относительный путь с `/`, разрешается от каталога
  файла конфига; `--root` приоритетнее, относительный `--root` разрешается от
  текущего каталога, абсолютный допускается. Существование перекрытого
  конфигурационного корня не проверяется.
- Read-only статическая семантика: в каждом target ищется ровно один корректно
  ограниченный управляемый блок; отсутствие, дубли, структурно некорректные
  маркеры и расхождение содержимого дают findings `missing_block`,
  `duplicate_block`, `malformed_block`, `block_drift`.
- Сравнение с `canonical_source` после нормализации переводов строк
  (`CRLF`/`CR` → `LF`) и удаления только ведущих/замыкающих пустых строк
  нулевой длины; внутренние пустые строки, пробелы, табы, регистр и прочие
  символы значимы. Сравнение побайтовое.
- Каждый путь из `references` проверяется только на существование обычного
  файла под выбранным корнем; содержимое не читается и не исполняется,
  отсутствие даёт finding `missing_reference` с `line: null` и не останавливает
  сканирование.
- Закрытые списки: findings `missing_block`, `duplicate_block`,
  `malformed_block`, `block_drift`, `missing_reference`; errors
  `config_unreadable`, `invalid_configuration`, `root_invalid`,
  `input_unreadable`.
- Результат `groundwork-agents-static-result-v1` с полями `schema_version`,
  `status` (`clean`/`findings`/`error`), `findings`, `errors`, `summary`;
  детерминированная сортировка, без временных меток, абсолютных машинных путей
  и секретов. Ошибки предусловий дают пустой `findings`, нулевые счётчики
  сканирования и `finding_count`, `error_count` равен длине `errors`,
  `scan_complete: false`.
- Коды завершения `0` — `clean`, `1` — `findings`, `2` — ошибка конфига,
  корня или входных файлов (а также ошибка использования CLI или записи
  `--output`). `--output`, совпадающий с входным файлом, отклоняется без
  перезаписи.
- Проектный конфиг репозитория `groundwork`:
  `.groundwork/agents-static.json` с `root: ".."`,
  `canonical_source: "harness/core-rules/rules.md"`, маркерами
  `<!-- harness:start -->`/`<!-- harness:end -->`, `targets: ["AGENTS.md"]`,
  `references: ["harness/core-rules/rules.md"]`.
- Проверка не вызывает LLM, не обращается к сети, не запускает генераторы и
  скрипты и не зависит от `harness/manifest.json`, `BOOTSTRAP.md`, OpenCode,
  `groundwork-ci-watch` или harness-скриптов. Отдельного approval record или
  статуса `draft`/`approved` для конфига нет.
- В CI добавляется шаг `groundwork agents.static` в существующий job
  `build, vet, test`; список 14 обязательных jobs и
  `.groundwork/ci-watch.json` не меняются.

## Финальная приёмка поставки

**Дата:** 2026-12-22
**Решение:** пользователь подтвердил финальную приёмку поставки и переход к
канонизации спецификации и архивации bundle.

Implementation review выполнен; в частности, устранён приём Unicode-пробела
вокруг JSON-конфига и добавлены тесты. К моменту приёмки зелёными были
pull_request run
[`51015213432`](https://github.com/VladislavChernov/groundwork/actions/runs/51015213432)
(коммит `a7ab24b`) и run
[`51015904401`](https://github.com/VladislavChernov/groundwork/actions/runs/51015904401)
(коммит `1217f4f`), все 14 jobs, watcher подтвердил терминальный `success`.
Delta сведена в `openspec/specs/agents-static/spec.md`, bundle перенесён в
`openspec/changes/archive/2026-12-22-add-agents-static/`.

## Граница решения

Это принятие поведения и архитектурной границы из ADR-0003 до реализации.
Реализация, фикстуры, тесты и CI evidence выполнены отдельными задачами bundle
`add-agents-static`; статус `agents.static` в `docs/goals.md` переведён в
`implemented` после финальной приёмки поставки и архивации bundle.

## Независимость

`groundwork` остаётся самостоятельным проектом. Пути, маркеры, targets и
references принадлежат проектному конфигу, а не значениям по умолчанию ядра.
Harness может быть потребителем проверки, но не её runtime-зависимостью.
