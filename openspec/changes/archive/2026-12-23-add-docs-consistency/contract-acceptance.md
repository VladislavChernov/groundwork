# Принятие контракта: проверка снятых символов и лексики `docs.consistency`

**Дата:** 2026-12-23
**Решение:** принято пользователем до реализации
**Финальная приёмка поставки:** подтверждена пользователем 2026-12-23

## Подтверждение пользователя

2026-12-23 пользователь подтвердил принятие ADR-0005 и контракта
`docs.consistency` формулировкой: «все принято. делай». Реализация после этого
решения начата и завершена; финальная приёмка поставки получена 2026-12-23
формулировкой: «делай. потом заполни handoff, что бы следующая сессия знала с
чего надо начинать работу и что мы вообще делаем». После этого delta сведена в
[`openspec/specs/docs-consistency/spec.md`](../../../specs/docs-consistency/spec.md),
bundle перенесён в
[`openspec/changes/archive/2026-12-23-add-docs-consistency/`](proposal.md).

## Принятые границы

- Подкоманда `groundwork docs.consistency [--config <path>] [--root <path>]
  [--output <path>] [--pretty]` в существующем едином checks CLI. Новый
  бинарник, слой, релизный артефакт или lifecycle-команда не вводятся;
  состав релизного пакета и набор из 14 CI jobs не меняются.
- Read-only проверка без LLM, сети, внешних команд и зависимости от harness,
  `BOOTSTRAP.md`, `harness/manifest.json`, OpenCode или
  `groundwork-ci-watch`; единственная допустимая запись — явно указанный
  `--output`, не совпадающий с конфигом или выбранным исходным файлом.
- Явный проектный JSON-конфиг `groundwork-docs-consistency-config-v1`, по
  умолчанию `.groundwork/docs-consistency.json` относительно текущего
  каталога; `--config` имеет приоритет. Поля: `schema_version`, `root`,
  `source_scope.include_selectors`, `source_scope.exclude_selectors`
  (`selector`, `reason`), `retired` (`id`, `term`, `reason`, `match`
  `substring`|`word`, `case_sensitive`, `probes`), опциональный `exceptions`
  (`term_id`, `path`, `reason`). Строгая валидация UTF-8 JSON без BOM,
  дублирующихся членов и неизвестных полей; discovery отсутствует.
- `root` конфига — непустой относительный путь с `/`; разрешается от каталога
  файла конфига; `--root` приоритетнее, относительный `--root` разрешается от
  текущего каталога, абсолютный допускается. Синтаксис перекрытого
  конфигурационного `root` валидируется, существование не проверяется.
- `source_scope` переиспользует семантику селекторов `docs.links`:
  root-relative пути с `/`, регистрозависимость, `*`, `?`, `**`, буквальные
  остальные символы; нормализация избыточных `.` и повторных `/`; запрет
  абсолютных путей, ведущего `/`, `\`, NUL и `..`; объединение включений и
  приоритет исключений. Каждый include и exclude selector обязан совпасть;
  пустая область — `empty_scope`; недоступный каталог обхода и недоступные
  выбранные файлы дают `input_unreadable`.
- Побайтовый поиск без разбора Markdown/кодировок: `word` с ASCII-границей
  `[A-Za-z0-9_]`, `case_sensitive: false` только с ASCII case folding,
  не перекрывающиеся совпадения слева направо для пары «файл, запись», записи
  независимы, 1-based `line` и байтовая `column`, `\r` не образует строку.
- Meta-guard probes: каждая запись `retired` имеет непустой уникальный
  `probes`; до корня и сканирования каждый probe должен быть найден тем же
  правилом; иначе `probe_not_matched` с `term_id`, exit `2`, без сканирования.
  При успехе `summary.probes_checked` равно числу всех probes.
- Исключения подавляют совпадения только для точной пары `(term_id, path)`;
  учитываются `matches_excepted` и `exceptions_used`; неиспользованное
  исключение даёт finding `unused_exception` с `line: null`, `column: null`,
  exit `1`, и не останавливает сканирование.
- Результат `groundwork-docs-consistency-result-v1` с верхнеуровневыми полями
  `schema_version`, `status` (`clean`|`findings`|`error`), `findings`,
  `errors`, `excluded_sources`, `summary`; закрытые списки findings
  (`retired_term_found`, `unused_exception`) и errors (`config_unreadable`,
  `invalid_configuration`, `probe_not_matched`, `root_invalid`,
  `include_selector_no_match`, `exclude_selector_no_match`, `empty_scope`,
  `input_unreadable`); детерминированная сортировка и отсутствие временных
  меток, секретов и абсолютных машинных путей.
- При любой ошибке: `status: error`, пустые `findings`/`excluded_sources`,
  `scan_complete: false`, все счётчики кроме `error_count` равны нулю, exit `2`.
  Без ошибок: `finding_count = (matches_detected - matches_excepted) +
  (exceptions_total - exceptions_used)`, `status: findings` при
  `finding_count > 0`, иначе `clean`; exit codes `0`/`1`/`2`.
- Отдельный статус `draft`/`approved` и approval record для конфига не
  вводятся; конфиг проверяется обычным ревью изменений.
- В CI шаг `groundwork docs.consistency` добавляется в существующий job
  `build, vet, test`; список 14 jobs и `.groundwork/ci-watch.json` не меняются.
- Вне scope первого среза: регулярные выражения, стемминг, морфология,
  синонимы, Unicode case folding и нормализация, разбор Markdown/AST,
  исключения на glob/диапазоны строк/отдельные вхождения, автоисправление,
  LLM, сеть и harness setup.

## Ссылки

- ADR-0005: [`docs/decisions/0005-docs-consistency-check.md`](../../../../docs/decisions/0005-docs-consistency-check.md)
- Delta-контракт: [`specs/docs-consistency/spec.md`](specs/docs-consistency/spec.md)
- Каноническая спецификация: [`openspec/specs/docs-consistency/spec.md`](../../../specs/docs-consistency/spec.md)
- Design: [`design.md`](design.md)
- Задачи: [`tasks.md`](tasks.md)
