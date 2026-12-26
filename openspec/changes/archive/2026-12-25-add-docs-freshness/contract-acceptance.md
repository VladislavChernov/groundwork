# Принятие контракта: проверка гигиены документации `docs.freshness`

**Дата:** 2026-12-24
**Решение:** принято пользователем до реализации
**Финальная приёмка поставки:** подтверждена пользователем 2026-12-25

## Подтверждение пользователя

2026-12-24 пользователь подтвердил принятие ADR-0006 и продолжение работы над
контрактом `docs.freshness` формулировкой: «адр принимаю. продолжай» после
предложения ADR-0006 и OpenSpec bundle [`add-docs-freshness`](proposal.md).
До этого решения реализация не начиналась; contract acceptance зафиксирован до
реализации. Финальная приёмка поставки получена 2026-12-25 формулировкой:
«принимаю. продолжи». После этого delta сведена в
[`openspec/specs/docs-freshness/spec.md`](../../../specs/docs-freshness/spec.md),
bundle перенесён в
[`openspec/changes/archive/2026-12-25-add-docs-freshness/`](proposal.md).

## Принятые границы

- Подкоманда `groundwork docs.freshness [--config <path>] [--root <path>]
  [--output <path>] [--pretty]` в существующем едином checks CLI. Новый
  бинарник, слой, релизный артефакт или lifecycle-команда не вводятся;
  состав релизного пакета и набор из 14 CI jobs не меняются.
- Read-only проверка без LLM, сети, git-истории, mtime, времени запуска,
  внешних команд и зависимости от harness, `BOOTSTRAP.md`,
  `harness/manifest.json`, OpenCode или `groundwork-ci-watch`; единственная
  допустимая запись — явно указанный `--output`, не совпадающий с конфигом,
  объявленными входами или разрешёнными целями навигационных таблиц.
- Явный проектный JSON-конфиг `groundwork-docs-freshness-config-v1`, по
  умолчанию `.groundwork/docs-freshness.json` относительно текущего каталога;
  `--config` имеет приоритет. Поля: `schema_version`, `root`, `sources`
  (`id`, `kind`, `path`, условный `match`), `header_claims` (`path`,
  `template`, `source`), `navigation_tables` (`path`, `section`, `column`).
  Строгая валидация UTF-8 JSON без BOM, завершающего мусора, дублирующихся
  членов и неизвестных полей на любом уровне; discovery отсутствует.
- `root` конфига — непустой относительный путь с `/`; сегменты `.` и `..`
  допустимы и разрешаются от каталога файла конфига; `--root` приоритетнее,
  относительный `--root` разрешается от текущего каталога, абсолютный
  допускается. Синтаксис перекрытого `root` валидируется, существование
  перекрытого корня не проверяется.
- Объявленные пути (`sources[].path`, `header_claims[].path`,
  `navigation_tables[].path`) — точные root-relative пути с `/`, без ведущего
  и замыкающего `/`, пустых сегментов, `.`, `..`, `\`, NUL и
  абсолютного/дискового/UNC-префикса; glob-семантика и discovery не
  применяются. Каждый `sources[].id` используется хотя бы одним
  `header_claims[].source`; `header_claims` и `navigation_tables` вместе
  непусты.
- Источники значений: `trimmed_file` (обрезка ведущих/замыкающих ASCII
  пробелов `0x20`, `0x09`, `0x0D`, `0x0A`; непустой однострочный результат без
  `\r`, `\n`, NUL), `first_heading_date` (первая валидная григорианская дата
  `YYYY-MM-DD` в первой строке-ATX-заголовке с датой), `matching_line_count`
  (число строк с точным байтовым литералом `match`, включая `0`). Ошибка
  получения значения — `source_value_unavailable` с `path` и `source`, exit
  `2`.
- Утверждения в шапках: `template` содержит ровно одно `{value}` и
  рендерится байтовым значением источника без экранирования, обрезки и
  нормализации; целевой файл сравнивается построчно после снятия одного
  завершающего `\r` и обрезки ведущих/замыкающих ASCII пробелов и табуляций.
  Несовпадение — finding `stale_header_claim` с `path`, `source`, `line: null`,
  `column: null`, `target: null`; проверка остальных утверждений продолжается.
- Навигационные таблицы: валидный UTF-8, ровно один ATX-заголовок с точным
  текстом `section`, первая pipe-таблица после него; внешние `|`, разделение
  ячеек без escaped pipes, разделитель `:?-{3,}:?`, диапазон `column` и
  одинаковое число ячеек; структурная ошибка — `navigation_table_invalid` с
  `path`, exit `2`.
- Извлечение локальной цели из ячейки объявленной колонки: непустая
  inline-ссылка `[label](target)`, путь в обратных кавычках или голый путь;
  без пробелов/управляющих символов, `\`, NUL, `:`, `#`, `?`, ведущего `/`,
  абсолютного/дискового/UNC-пути и внешнего URL; нормализация `.`, `..`,
  пустых сегментов и запрет выхода за корень; проверка существования обычного
  файла или каталога без обхода символических ссылок. Нарушение формы —
  `invalid_navigation_target`, отсутствие цели — `missing_navigation_target`
  (с нормализованным `target`), `source: null`.
- Результат `groundwork-docs-freshness-result-v1` с верхнеуровневыми полями
  `schema_version`, `status` (`clean`|`findings`|`error`), `findings`,
  `errors`, `summary`; закрытые списки findings (`stale_header_claim`,
  `invalid_navigation_target`, `missing_navigation_target`) и errors
  (`config_unreadable`, `invalid_configuration`, `root_invalid`,
  `input_unreadable`, `source_value_unavailable`,
  `navigation_table_invalid`); точные поля записей с `null` для неприменимых
  значений; детерминированная сортировка; отсутствие временных меток,
  секретов и абсолютных машинных путей.
- Приоритет preflight-стадий: конфиг → корень → чтение всех объявленных
  файлов → значения источников → структура навигационных таблиц → findings;
  при любой ошибке `status: error`, пустой `findings`, `scan_complete: false`,
  все счётчики `summary`, кроме `error_count`, равны нулю, exit `2`. Exit
  codes: `0` clean, `1` findings, `2` error/usage.
- `--output` и `--pretty` следуют правилам других подкоманд; `--output`
  защищён от перезаписи конфига, объявленных входов и разрешённых локальных
  целей навигационных таблиц, включая алиасы путей и жёсткие ссылки.
- В CI шаг `groundwork docs.freshness` добавляется в существующий job
  `build, vet, test`; список 14 jobs и `.groundwork/ci-watch.json` не меняются.
  Проектный конфиг `.groundwork/docs-freshness.json` в репозитории `groundwork`
  должен давать dogfood `clean`, exit `0`.
- Отдельный статус `draft`/`approved` и approval record для конфига
  `docs.freshness` не вводятся; конфиг проверяется обычным ревью изменений.
- Вне scope первого среза: глобальное сканирование, glob-пути в конфиге,
  discovery, Markdown AST, code fences, HTML-таблицы, escaped pipes,
  многострочные ячейки, сноски, произвольный inline-синтаксис, проверка
  якорей/query/внешних URL/содержимого целевых файлов/семантики подписей,
  git-история, mtime, время запуска, автоисправление, LLM, сеть, harness setup
  и публикация релиза.

## Ссылки

- ADR-0006: [`docs/decisions/0006-docs-freshness-check.md`](../../../../docs/decisions/0006-docs-freshness-check.md)
- Delta-контракт: [`specs/docs-freshness/spec.md`](specs/docs-freshness/spec.md)
- Каноническая спецификация: [`openspec/specs/docs-freshness/spec.md`](../../../specs/docs-freshness/spec.md)
- Design: [`design.md`](design.md)
- Задачи: [`tasks.md`](tasks.md)
