# Delta: Markdown-aware source parsing

Delta к каноническому контракту `openspec/specs/docs-links/spec.md`.
Существующие требования не изменяются: при отсутствии
`source_scope.source_types` поведение, результат и approval bindings остаются
прежними, поэтому секции `MODIFIED` и `REMOVED` отсутствуют.

## ADDED Requirements

### Requirement: source-type-boundary

Профиль MAY объявить, как разбирается каждый источник области исходных
документов: `source_scope.source_types` — optional массив записей
`{selector, type}`, где `type` принимает `plain` или `markdown`. Selector
подчиняется общим правилам `source_scope`; классификация применяется к
effective scope после исключений. Ядро MUST NOT выводить тип источника из
расширения, имени файла или содержимого: тип MUST задаваться только явным
объявлением профиля.

#### Scenario: Профиль объявляет типы источников

**WHEN** профиль содержит `source_scope.source_types`, каждая запись
объявляет root-relative `selector` и `type` из `plain|markdown`

**THEN** тип каждого файла effective scope MUST определяться последней
записью, чей `selector` совпал с этим файлом, а authored порядок записей MUST
сохраняться при обработке

**AND** файл, не совпавший ни с одной записью, MUST иметь тип `plain`.

#### Scenario: Поле отсутствует или пусто

**WHEN** `source_scope.source_types` отсутствует либо равен пустому массиву

**THEN** все источники MUST иметь тип `plain`

**AND** detection MUST выполняться без пропущенных регионов, а результат,
счётчики, exit codes и нормализованный `scope_binding` MUST оставаться
побайтово эквивалентными сканированию без этого поля

**AND** loader MUST NOT добавлять default-записи в authored profile JSON или
в approval record.

#### Scenario: Некорректное объявление типа источника

**WHEN** `source_types` не является массивом объектов, запись не является
объектом, не содержит `selector` либо `type`, содержит неизвестный member,
`selector`/`type` равен `null` или имеет неверный JSON-тип, либо `type`
отличается от `plain` и `markdown`

**THEN** preflight MUST вернуть `invalid_profile` с кодом завершения `2`

**AND** source scanning MUST NOT начинаться.

#### Scenario: Некорректная форма selector типа

**WHEN** `selector` записи пуст, абсолютен, содержит `..`, обратную косую
черту или некорректный glob

**THEN** preflight MUST вернуть `invalid_configuration` с кодом завершения `2`

**AND** source scanning MUST NOT начинаться.

#### Scenario: Selector типа не выбирает ни одного файла

**WHEN** selector из `source_types` не совпал ни с одним файлом effective
scope после применения исключений

**THEN** результат MUST содержать `invalid_configuration` с этим selector в
поле `selector` ошибки, код завершения MUST быть `2`, `findings` MUST быть
пустым, а source scanning MUST NOT начинаться

**AND** если effective scope пуста либо уже содержит `empty_scope`,
`include_selector_no_match` или `exclude_selector_no_match`, MUST сообщаться
эта ошибка области, а не ошибка типа источника.

#### Scenario: source_types входит в привязку области одобрения

**WHEN** профиль объявляет непустой `source_scope.source_types`

**THEN** нормализованный `approval.scope_binding` MUST включать эти записи —
нормализованные selectors, сохранённый authored порядок, без полных
дубликатов — в дополнение к корню, include- и exclude-селекторам

**AND** записи MUST NOT сортироваться, поскольку порядок определяет результат
последнего совпадения.

#### Scenario: Тип источника изменён без повторного одобрения

**WHEN** `source_types` добавлен, изменён или удалён, а запись одобрения не
обновлена либо `metadata.profile_version` не увеличен

**THEN** preflight MUST вернуть `profile_approval_stale` с кодом завершения
`2`

**AND** source scanning MUST NOT начинаться, `findings` MUST быть пустым, а
результат MUST NOT иметь статус `clean`.

#### Scenario: Существующий одобренный профиль без поля остаётся валидным

**WHEN** approved профиль не содержит `source_scope.source_types`, а его
approval record создан по прежней структуре

**THEN** текущий нормализованный `scope_binding` MUST совпадать с записанным

**AND** профиль MUST допускаться к сканированию без повторного human
approval.

### Requirement: markdown-region-detection-filter

Для источника типа `markdown` поток matches MUST фильтроваться: match,
пересекающий регион fenced code block или inline code span, определённый
детерминированным subset-разбором `markdown`-документа, MUST NOT становиться
candidate. Regex-matching остаётся построчным: разбор регионов не меняет
множество matches и запрет пересечения границ строк, а только исключает часть
candidates. Разбор MUST применяться только к источникам этого типа, MUST
всегда завершаться успешно и MUST NOT добавлять error kinds для нераспознанных
структур.

#### Scenario: Пропускается fenced code block

**WHEN** в `markdown`-источнике строка после 0–3 ведущих пробелов начинается
с run минимум из трёх одинаковых символов `` ` `` или `~` (opener), и позже
идёт закрывающая строка с тем же символом, run не короче opener, после
которого остаются только пробелы и табы

**THEN** строки от opener до closing-строки включительно MUST быть
пропущены, а в отсутствие closing-строки пропуск MUST продолжаться до конца
файла

**AND** завершающий `\r` строки MUST игнорироваться при проверке opener и
closer так же, как в текущем построчном matching

**AND** matches в этих строках MUST NOT становиться candidates.

#### Scenario: Пропускается inline code span

**WHEN** на строке вне fence-региона maximal run из `N ≥ 1` backticks имеет
на той же строке следующий run ровно такой же длины

**THEN** интервал от opener до closer включительно MUST быть пропущен

**AND** run без пары на той же строке MUST трактоваться как обычный текст, а
run другой длины MUST NOT закрывать span.

#### Scenario: Кандидат, пересекающий пропущенный регион, не создаётся

**WHEN** match любого семейства пересекает пропущенный регион хотя одним
байтом

**THEN** candidate MUST NOT быть создан: он MUST NOT попадать в `findings`,
counters, `summary` или exit code

**AND** для disabled и detection-only семейств он MUST NOT создавать
`unscanned_reference` finding.

#### Scenario: Фильтрация выполняется до обработки family mode

**WHEN** источник типа `markdown` содержит кандидатов в пропущенных регионах
и вне них, а семейства имеют режимы `enabled`, `disabled` и `detection_only`

**THEN** пропуск MUST применяться на этапе detection для каждого mode
одинаково

**AND** resolution, `reference.family`, `reference.raw` и `source.line`
оставшихся кандидатов MUST определяться теми же правилами, что и для
источника без пропущенных регионов.

#### Scenario: Raw, line и порядок находок сохраняются

**WHEN** кандидат остаётся вне пропущенных регионов

**THEN** `reference.raw` MUST сохранять исходные байты match, `source.line`
MUST оставаться настоящим номером строки файла

**AND** boundary, case_folding и точное разрешение MUST работать по исходным
байтам строки без маскирования и перенумерации.

#### Scenario: Нераспознанные структуры не считаются ошибкой

**WHEN** структура документа не соответствует subset (indented code block,
HTML comment, front matter, многострочный code span, link destination)

**THEN** она MUST обрабатываться как обычный текст: matches в ней
детектируются по общим правилам

**AND** результат MUST NOT получать дополнительных ошибок или изменённый
статус из-за формы разбора.

#### Scenario: Источник типа plain сохраняет прежнее поведение

**WHEN** у источника тип `plain` либо `source_types` не объявлен

**THEN** subset-разбор MUST NOT выполняться

**AND** matches, counters, порядок findings, статус и код завершения MUST быть
побайтово эквивалентны сканированию до появления `source_types`.
