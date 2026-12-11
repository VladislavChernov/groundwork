# Delta: docs.links CLI и concrete profile format v1

## ADDED Requirements

### Requirement: concrete-profile-format-v1

Профиль `docs.links` MUST оставаться одним JSON-объектом с полями
`schema_version`, `metadata`, `status`, `approval`, `root`, `source_scope` и
`families`.

#### Scenario: Новый профиль использует v1

**WHEN** профиль объявляет `schema_version: "groundwork-profile-v1"`

**THEN** загрузчик MUST принимать его как профиль concrete format v1

**AND** применять правила `template-v1`, `records` и `exact`, определённые
ниже.

#### Scenario: Существующий логический профиль остаётся читаемым

**WHEN** профиль объявляет `schema_version: "groundwork-profile-logical-v1"`

**THEN** загрузчик MUST принимать его без изменения approval bindings

**AND** исполнять syntax expressions по правилам `template-v1`.

#### Scenario: Notation не выбирает grammar

**WHEN** `syntax.pattern.notation` содержит любое непустое значение

**THEN** оно MUST трактоваться как информационное поле

**AND** grammar MUST определяться этим change, а не значением `notation`.

### Requirement: template-v1-reference-syntax

`syntax.pattern.expression` MUST задавать reference syntax в нотации
`template-v1`: литералы и placeholders `{token}`.

#### Scenario: Поддерживаемые tokens

**WHEN** expression использует token `digits`, `slug`, `word`, `alnum` или
`hex`

**THEN** token MUST соответствовать регулярному выражению:

- `digits` — `[0-9]+`;
- `slug` — `[a-z0-9]+(?:-[a-z0-9]+)*`;
- `word` — `[A-Za-z0-9_]+`;
- `alnum` — `[A-Za-z0-9]+`;
- `hex` — `[0-9A-Fa-f]+`.

#### Scenario: Extraction reference value

**WHEN** `syntax.pattern.captures.reference_value` называет token, который
встречается в expression ровно один раз

**THEN** detector MUST выдавать полный match как `reference.raw`

**AND** extractor MUST выдавать capture этого token'а как reference value.

#### Scenario: Некорректный template

**WHEN** expression пуст, не содержит placeholders, содержит неизвестный
token, незакрытый `{`, пустой `{}`, literal `}` без пары, два placeholder
подряд или `captures.reference_value` называет отсутствующий либо
повторяющийся token

**THEN** компиляция профиля MUST завершиться `invalid_profile`

**AND** scan MUST NOT начинаться.

#### Scenario: Построчное обнаружение

**WHEN** source содержит несколько matches expression

**THEN** detector MUST находить все непересекающиеся matches построчно

**AND** match MUST NOT пересекать границу строки

**AND** завершающий `\r` MUST игнорироваться при matching.

### Requirement: records-target-catalog-v1

`target_catalog` enabled family MUST описывать JSON-каталог записей.

#### Scenario: Валидный каталог

**WHEN** `target_catalog` содержит `source`, `format: "records"` и
`identifier_field: "id"`

**THEN** `source` MUST быть root-relative путём без `..`, `\` и абсолютного
префикса

**AND** файл MUST содержать объект с массивом `records`

**AND** каждый record MUST содержать непустой строковый `id`.

#### Scenario: Дубликаты и пустой каталог

**WHEN** каталог содержит повторяющийся `id` или пустой массив `records`

**THEN** повторяющийся `id` MUST сохраняться как отдельная запись

**AND** пустой каталог MUST быть допустим и давать только unresolved
references.

#### Scenario: Ошибки каталога

**WHEN** файл каталога отсутствует или не читается

**THEN** результат MUST содержать `missing_registry`, exit code `2`

**AND** scan MUST NOT начинаться.

**WHEN** JSON каталога некорректен, `records` отсутствует или имеет неверную
форму, либо `id` пуст

**THEN** результат MUST содержать `invalid_registry`, exit code `2`

**AND** scan MUST NOT начинаться.

### Requirement: exact-reference-resolution-v1

`resolution` enabled family MUST использовать точное сравнение извлечённого
reference value с `record.id`.

#### Scenario: Поддерживаемая конфигурация

**WHEN** `resolution` содержит `reference_value:
"syntax.pattern.captures.reference_value"`, `target_value:
"target_catalog.identifier_field"`, `match: "exact"` и `cardinality:
"exactly_one"`

**THEN** сравнение MUST быть побайтовым, без case folding и Unicode
normalization.

#### Scenario: Cardinality

**WHEN** reference value совпадает с нулём записей

**THEN** finding MUST иметь `kind: unresolved_reference` и `status:
unresolved`.

**WHEN** reference value совпадает ровно с одной записью

**THEN** reference MUST считаться resolved

**AND** finding MUST NOT создаваться.

**WHEN** reference value совпадает с несколькими записями

**THEN** finding MUST иметь `kind: ambiguous_reference` и `status:
ambiguous`.

#### Scenario: Неподдерживаемая конфигурация

**WHEN** любое поле `resolution` имеет значение, отличное от указанного выше

**THEN** компиляция MUST завершиться `invalid_profile`

**AND** scan MUST NOT начинаться.

### Requirement: docs-links-cli-contract

`groundwork` MUST предоставлять команду `docs.links`.

#### Scenario: Успешный запуск

**WHEN** пользователь выполняет
`groundwork docs.links --profile <path> [--root <path>] [--output <path>]
[--pretty]`

**THEN** результат MUST записываться как contract JSON

**AND** exit code MUST быть `0` для clean, `1` для findings и `2` для error.

#### Scenario: Вывод

**WHEN** `--output` не задан

**THEN** компактный JSON с завершающим `\n` MUST писаться в stdout.

**WHEN** задан `--output`

**THEN** тот же JSON MUST писаться в файл

**AND** stdout MUST оставаться пустым.

**WHEN** задан `--pretty`

**THEN** JSON MUST быть отформатирован с отступом в два пробела.

#### Scenario: Root precedence

**WHEN** задан `--root`

**THEN** он MUST использоваться как request root и иметь приоритет над
configured root и discovery.

#### Scenario: Обязательный профиль

**WHEN** `--profile` отсутствует

**THEN** команда MUST напечатать usage в stderr

**AND** завершиться exit code `2` без JSON.

#### Scenario: Служебные команды

**WHEN** пользователь выполняет `groundwork version`

**THEN** версия MUST печататься в stdout и exit code MUST быть `0`.

**WHEN** пользователь выполняет `groundwork help` или
`groundwork docs.links --help`

**THEN** usage MUST печататься и exit code MUST быть `0`.

### Requirement: docs-links-io-error-mapping

Ожидаемые ошибки ввода/конфигурации MUST становиться contract errors, а не
panic или необработанной Go-ошибкой CLI.

#### Scenario: Ошибка профиля

**WHEN** profile file не читается

**THEN** результат MUST содержать `input_unreadable`, exit code `2`

**AND** scan MUST NOT начинаться.

#### Scenario: Ошибка источника

**WHEN** выбранный source file не читается

**THEN** результат MUST содержать `input_unreadable` с path этого файла

**AND** остальные source files MUST сканироваться

**AND** `summary.scan_complete` MUST быть `false`.

#### Scenario: Незавершённый прогон

**WHEN** результат содержит input/configuration error или engine error

**THEN** `status` MUST быть `error`

**AND** exit code MUST быть `2`

**AND** результат MUST NOT трактоваться как clean.
