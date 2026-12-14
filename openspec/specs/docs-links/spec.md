# Спецификация: docs.links

Канонический контракт `docs.links` v0.1. Спецификация описывает принятое
поведение production pipeline и CLI `groundwork docs.links`: profile-defined
family model, root/scope selection, findings/errors, стабильный JSON и exit
codes. Concrete format v1 фиксирует сериализацию профиля (`template-v1`,
`records`, `exact`).

Примеры family IDs, patterns, catalogs и путей в этой спецификации являются
иллюстрациями профиля. Они не образуют закрытый enum и не являются встроенными
parsers core.

## Термины

- **Root** — единственный выбранный корень репозитория.
- **Source scope** — настроенное множество документов, из которых сканируются
  ссылки.
- **Profile** — отдельный machine-readable JSON-вход по
  `docs/profile-schema.md` в concrete format v1, объявляющий синтаксис ссылок и
  правила их разрешения.
- **Reference family** — profile-defined класс ссылок с уникальным identifier,
  syntax/pattern, target catalog/registry и resolution rules.
- **Target catalog/registry** — настроенный `records`-набор документов или
  идентификаторов, относительно которого профиль разрешает candidates.
- **Unscanned** — распознанный candidate, который не был проверен по однозначно
  заданному правилу или каталогу и получил определённую `reason`.
- **Clean** — отсутствие findings только в полностью обработанном объявленном
  scope и среди явно включённых семейств; это не утверждение о семантической
  корректности документов.

## Requirements

### Requirement: machine-readable-profile-input

#### Scenario: Scan uses a separate profile file

**WHEN** a `docs.links` scan is requested

**THEN** it MUST consume a separate machine-readable profile file conforming to
`docs/profile-schema.md` and `concrete-profile-format-v1`; the profile is part of
the scan input contract, not runtime code or an implicit set of defaults. The
profile MUST provide metadata and status, root/source scope, exclusions, and zero
or more profile-defined family declarations. Family identifiers and syntax MUST
come from this profile; core MUST NOT recognize a hardcoded family enum or
default family grammar.

#### Scenario: Profile validation precedes source scanning

**WHEN** a profile is supplied for scanning

**THEN** the deterministic validator MUST validate the profile structure and
family/root/scope/catalog configuration before reading source documents. Invalid
profile data MUST produce `status: error`, an `invalid_profile` or specific
configuration error, exit code `2`, `scan_complete: false` and an empty
`findings` array; source scanning MUST NOT begin.

#### Scenario: Draft profile is not approved for scanning

**WHEN** the profile has `status: draft`, or `status: approved` without a valid
human approval record

**THEN** the profile MAY be schema-validated, but source scanning MUST NOT begin;
the result MUST report `profile_not_approved`, exit code `2`, `scan_complete:
false` and no findings. A draft profile MUST NOT produce clean or final delivery
acceptance. Only a human-reviewed approved profile may be used for a clean or
portability claim.

#### Scenario: Approved profile records human approval

**WHEN** a profile is accepted for scanning

**THEN** `status` MUST be `approved`, and its approval record MUST identify a
human approver, approval date, profile version and reviewed scope. The authoring
LLM MUST NOT set this status or create that record.

#### Scenario: Approval binding matches the current profile

**WHEN** an approved profile is used for a scan

**THEN** `approval.profile_version` MUST exactly equal
`metadata.profile_version`, `approval.scope_binding` MUST equal the normalized
current root/source scope, and `approval.family_binding` MUST equal the current
scan-affecting family definitions. A scan-affecting edit includes a change to
family identifiers, syntax, mode, catalogs/registries, resolution rules, root
selection, source scope or exclusions.

#### Scenario: Approval binding is stale

**WHEN** an approved profile has a version, scope binding or family binding that
does not match the current profile

**THEN** validation MUST return preflight error `profile_approval_stale` with
exit code `2`; source scanning MUST NOT begin, `findings` MUST be empty, and the
result MUST NOT be `clean`. A new human approval is required before scanning.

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

**AND** grammar MUST определяться этой спецификацией, а не значением
`notation`.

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

### Requirement: optional-llm-profile-authoring

#### Scenario: LLM-assisted profile authoring is requested

**WHEN** a separate LLM inspects a target repository to propose a family profile

**THEN** it MUST return a `draft` profile plus an evidence report, including
inspected source paths/line ranges, family syntax examples, registry/catalog
evidence, resolution hypotheses, `observed`/`inferred`/`unknown` classifications,
and unresolved or ambiguous cases. It MUST NOT invent a registry or claim
semantic correctness, MUST leave syntax that cannot be established as
`unknown`/`ambiguous` rather than invent a pattern, MUST NOT set profile approval,
and MUST NOT write project files without explicit human approval. A
detection-only family is appropriate only when its syntax is observed/described
but its resolver or registry remains unknown.

#### Scenario: Runtime validation is performed

**WHEN** the deterministic `docs.links` core validates or scans a profile

**THEN** it MUST NOT invoke an LLM; LLM-assisted authoring remains a separate,
optional workflow outside runtime behavior.

### Requirement: root-selection

#### Scenario: Явный root запроса имеет высший приоритет

**WHEN** текущий запрос задаёт root, а конфигурация задаёт другой root или
правила discovery

**THEN** проверка MUST использовать root из запроса и MUST игнорировать
нижестоящие источники; если выбранный root недоступен или некорректен, проверка
MUST завершиться ошибкой и MUST NOT переключаться на root из конфигурации или
discovery. Relative root запроса MUST разрешаться от контекста запроса.

#### Scenario: Root из конфигурации имеет приоритет над discovery

**WHEN** root запроса не задан, но конфигурация содержит явный root и также
правила discovery

**THEN** проверка MUST использовать root из конфигурации; discovery MUST
использоваться только при отсутствии явного root в запросе и конфигурации.
Relative root из конфигурации MUST разрешаться от расположения конфигурации.
Если выбранный config root недоступен или некорректен, проверка MUST
завершиться ошибкой и MUST NOT переключаться на discovery.

#### Scenario: Discovery находит ровно один root

**WHEN** явные root не заданы, конфигурация задаёт маркеры и search base, а
discovery находит ровно один каталог, удовлетворяющий всем маркерам

**THEN** проверка MUST использовать этот каталог; search base MUST быть явно
задана и relative search base MUST разрешаться от расположения конфигурации.
Неявный поиск от CWD или по фиксированной глубине родительских каталогов MUST
NOT выполняться.

#### Scenario: Относительные пути используют выбранный root

**WHEN** root выбран по описанному приоритету

**THEN** все относительные source-scope и target-catalog paths MUST
интерпретироваться относительно него; core MUST NOT содержать предположений о
project-specific путях или маркерах.

#### Scenario: root отсутствует или некорректен

**WHEN** root не задан и не может быть найден, заданный root недоступен или не
является каталогом, либо заданная search base отсутствует

**THEN** результат MUST иметь `status: error`, включать диагностическую запись
в `errors` и завершаться с кодом `2`; проверка MUST NOT возвращать clean или
подменять root пустой областью.

#### Scenario: Discovery находит несколько равноправных roots

**WHEN** настроенные маркеры совпадают более чем с одним root

**THEN** результат MUST иметь `status: error`, `errors` MUST содержать
`root_ambiguous` с отсортированным списком кандидатов, exit code MUST быть `2`,
и проверка MUST NOT выбирать первый кандидат.

### Requirement: configurable-source-scope

#### Scenario: Семантика root-relative selectors

**WHEN** конфигурация задаёт selector для исходных документов

**THEN** selector MUST быть точным root-relative path или glob с `/`; matching
MUST быть регистрозависимым по нормализованным путям; `*` MUST соответствовать
нулю или более символам, `?` — ровно одному символу, оба только внутри одного
path-компонента; `**` MUST соответствовать нулю или более path-компонентам.
Все остальные символы MUST трактоваться буквально. Absolute paths, обратный
слеш как разделитель и выход за root через `..` MUST завершаться
`invalid_configuration`.

#### Scenario: Include selectors объединяются, exclusions применяются после них

**WHEN** конфигурация задаёт включения и исключения относительно root, а после
их применения остаётся хотя бы один source file

**THEN** include selectors MUST объединяться как множество, совпавшие дубликаты
путей MUST схлопываться, а union exclude selectors MUST применяться к этому
множеству после включений; любое совпадение exclusion MUST исключать путь.
Проверка MUST обработать каждый оставшийся файл либо сообщить input error;
project-specific filenames и каталоги MUST NOT подразумеваться core.

#### Scenario: Отдельный include selector ничего не выбирает

**WHEN** хотя бы один include selector не совпадает ни с одним допустимым
source file, даже если другие include selectors совпали

**THEN** результат MUST иметь `status: error`, `errors` MUST содержать
`include_selector_no_match` и исходный selector, а exit code MUST быть `2`;
scan MUST NOT начинаться.

#### Scenario: Exclusion selector ничего не исключает

**WHEN** заданный exclude selector не совпадает ни с одним файлом из
объединённого include scope

**THEN** результат MUST иметь `status: error`, `errors` MUST содержать
`exclude_selector_no_match` и исходный selector, а exit code MUST быть `2`.

#### Scenario: Пустой source scope

**WHEN** include selectors не заданы либо после применения совпавших
exclusions не осталось ни одного source file

**THEN** результат MUST иметь `status: error`, `errors` MUST содержать
`empty_scope`, exit code MUST быть `2`, и пустой scope MUST NOT трактоваться как
clean. Если selector сам не совпал, MUST сообщаться selector-specific error,
а не дублирующий `empty_scope`.

#### Scenario: Явно исключённый файл

**WHEN** файл исключён настроенным правилом source scope

**THEN** он MUST NOT сканироваться как source, MUST быть перечислен в
`excluded_sources` с относительным путём и совпавшими exclude selectors, а
`summary` MUST учитывать его в `source_files_excluded`; clean MAY означать
только clean оставшегося объявленного scope.

#### Scenario: Включённый файл нельзя обработать

**WHEN** файл входит в source scope, но его невозможно прочитать или полностью
обработать

**THEN** результат MUST иметь `status: error` и exit code `2`; пропуск файла
MUST NOT считаться явным исключением или позволять clean.

### Requirement: profile-defined-family-model

#### Scenario: Profile declares a reference family

**WHEN** profile объявляет family для сканирования

**THEN** declaration MUST содержать уникальный в профиле identifier,
syntax/pattern для detection и validation mode. Enabled family MUST иметь target
catalog/registry и resolution rules; disabled и detection-only/unconfigured
families MAY не иметь resolver. `reference.family` MUST сохранять точный
identifier профиля. Core MUST NOT добавлять встроенные family IDs, syntax или
domain-specific resolution rules; список identifiers MUST NOT быть закрытым
enum.

#### Scenario: Enabled family lacks required resolution data

**WHEN** family включён для проверки, но его обязательные resolution rules или
target catalog/registry отсутствуют, нечитаемы или непригодны

**THEN** результат MUST иметь `status: error`, сообщить configuration/input
error и завершиться с кодом `2`; неполный enabled family MUST NOT выглядеть как
clean.

#### Scenario: Family находится в detection-only/unconfigured mode

**WHEN** profile явно объявляет identifier и syntax family, но задаёт для него
detection-only/unconfigured mode без resolution rules или target registry

**THEN** syntax detection MUST работать, registry lookup MUST NOT выполняться,
а найденный candidate MUST быть выдан как `unscanned_reference` с
`reason: family_unconfigured`, source location, `reference.family` из профиля,
исходным raw reference и `target: null`. Такое состояние MUST NOT давать clean.

#### Scenario: Проверка family отключена

**WHEN** проходит допустимое сканирование (в профиле есть хотя бы одна enabled
family), source соответствует syntax отключённой profile family

**THEN** syntax detection MUST оставаться активным, registry disabled family
MUST NOT запрашиваться, а candidate MUST быть выдан как
`unscanned_reference` с `reason: family_disabled`, source location,
`reference.family` из профиля, исходным raw reference и `target: null`.
При отсутствии input/configuration errors такой finding MUST давать aggregate
`status: findings` и exit code `1`; `family_disabled` MUST иметь приоритет над
причиной resolution, которая потребовала бы проверки включённого family.

#### Scenario: Ни одна family не включена

**WHEN** profile не содержит ни одной enabled family

**THEN** результат MUST иметь `status: error`, `errors` MUST содержать
`no_family_enabled`, exit code MUST быть `2`, сканирование MUST NOT начинаться,
а `findings` MUST быть пустым. Пустой набор проверок MUST NOT трактоваться как
clean.

### Requirement: profile-defined-reference-resolution

Для каждого candidate core использует identifier и resolution rules именно той
family, чей профильный syntax его распознал. В concrete format v1 конкретная
конфигурация ограничена `exact-reference-resolution-v1`; логическая модель
profile-defined rules сохраняется для будущих resolution modes.

#### Scenario: Candidate распознан настроенным family pattern

**WHEN** source соответствует syntax/pattern, объявленному для family в профиле

**THEN** candidate MUST быть отнесён к точному profile identifier этой family;
исходный `reference.raw` и source location MUST сохраняться. Core MUST NOT
переименовывать family по содержимому reference или подставлять другой resolver.

#### Scenario: Enabled profile rules разрешают ровно один target

**WHEN** family включён, его resolution rules применимы и сопоставляют candidate
ровно с одним target в его настроенном catalog/registry

**THEN** candidate MUST учитываться как resolved согласно этим rules; lookup
MUST быть ограничен target sources, явно заданными для этой family.

#### Scenario: Enabled profile rules не находят target

**WHEN** family включён, но заданные resolution rules не находят target

**THEN** проверка MUST добавить `unresolved_reference` с source, profile-defined
`reference.family`, исходным `reference.raw`, `target: null`, `status:
unresolved`, `reason: null` и диагностическим `message`.

#### Scenario: Profile rules находят несколько targets

**WHEN** enabled family resolution rules сопоставляют candidate с несколькими
targets

**THEN** проверка MUST добавить `ambiguous_reference` с source,
profile-defined `reference.family`, исходным `reference.raw`, `status: ambiguous`
и `message`; выбирать первый target запрещено.

#### Scenario: Syntax не объявлен в профиле

**WHEN** документ содержит текст, который не соответствует syntax ни одной
объявленной profile family

**THEN** core MUST NOT угадывать family или invent resolver; clean MUST
ограничиваться синтаксисами, объявленными в profile inventory.

### Requirement: coverage-accounting

#### Scenario: Распознанный reference не разрешён или не проверен

**WHEN** распознанный candidate отсутствует в registry, неоднозначен или не
проверен

**THEN** он MUST попасть в findings как unresolved, ambiguous или unscanned;
`summary` MUST учитывать его, а `status: clean` MUST быть запрещён.

#### Scenario: Все распознанные references в scope разрешены

**WHEN** root, входы и registries валидны, source scope непуст и полностью
обработан, а все распознанные references разрешены однозначно

**THEN** результат MUST иметь `status: clean` и exit code `0`; clean MUST
относиться только к объявленному scope и включённым семействам.

### Requirement: stable-json-result

#### Scenario: JSON запрошен для любого исхода проверки

**WHEN** результат выдаётся в машинном JSON-режиме, включая findings и
input/configuration errors

**THEN** он MUST содержать `schema_version`, top-level `status`, `families`,
`findings`, `errors`, `excluded_sources` и `summary`; каждый finding MUST
содержать `kind`, `source`, `reference`, `target`, `status`, `reason` и
`message`; `kind` MUST быть одним из `unresolved_reference`,
`ambiguous_reference` или `unscanned_reference`, а finding `status` — одним из
`unresolved`, `ambiguous` или `unscanned`. Для `unresolved_reference` и
`ambiguous_reference` `reason` MUST быть `null`; для `unscanned_reference` он
MUST быть непустым стабильным reason identifier: core reasons включают
`family_disabled` и `family_unconfigured`, профиль MAY объявить дополнительные
reasons. `reference.family` MUST быть точным identifier family из активного
profile; множество таких identifiers открыто и определяется конфигурацией, а не
core enum. Имена вроде `requirement`, `decision` или `invariant` являются только
примерами profile IDs. `families` MUST перечислять только profile families, чьи
проверки включены. `source` MUST иметь поля `path` и `line`, `reference` —
`family` и `raw`; `target` MUST быть `null` либо объектом с `path` и `id`. Все
поля findings MUST присутствовать; отсутствующие значения кодируются `null`, а
не исключением поля. Top-level `status` MUST быть одним из `clean`, `findings`
или `error`: наличие хотя бы одной ошибки требует `error`; без ошибок хотя бы
один finding требует `findings`; `clean` допускается только при полном
сканировании и отсутствии findings/errors.

#### Scenario: Структура JSON errors

**WHEN** проверка возвращает одну или несколько ошибок входа/конфигурации

**THEN** каждый элемент `errors` MUST содержать ровно поля `kind`, `path`,
`selector`, `family`, `candidates` и `message`; неприменимые `path`, `selector`
и `family` MUST быть `null`, `candidates` MUST всегда быть массивом, а
`message` MUST быть детерминированным. `path` MUST быть относительно выбранного
root; для неоднозначного root `path` MUST быть `null`, а `candidates` MUST
содержать пути относительно search base. Допустимые значения `kind`:
`root_missing`, `root_invalid`, `root_ambiguous`, `include_selector_no_match`,
`exclude_selector_no_match`, `empty_scope`, `no_family_enabled`,
`missing_registry`, `invalid_registry`, `invalid_profile`,
`profile_not_approved`, `profile_approval_stale`, `input_unreadable` и
`invalid_configuration`.

#### Scenario: JSON summary и exclusions имеют фиксированную форму

**WHEN** формируется JSON-результат, в том числе с нулевыми счётчиками

**THEN** `summary` MUST содержать `scan_complete`, `source_files_scanned`,
`source_files_excluded`, `references_detected`, `references_resolved`,
`references_unresolved`, `references_ambiguous`, `references_unscanned`,
`finding_count` и `error_count`; все поля MUST присутствовать. Каждый элемент
`excluded_sources` MUST содержать `path` и `selectors`, где `selectors` —
отсортированный массив совпавших exclude selectors.

#### Scenario: Summary counts соответствуют результату

**WHEN** формируется summary полностью или частично выполненного сканирования

**THEN** `finding_count` MUST совпадать с количеством элементов `findings`,
`error_count` — с количеством элементов `errors`, а `references_detected` MUST
равняться сумме `references_resolved`, `references_unresolved`,
`references_ambiguous` и `references_unscanned`. Все счётчики MUST учитывать
только полностью обработанные source files. `scan_complete` MUST быть `true`
ровно тогда, когда каждый source file эффективного scope полностью обработан и
input errors отсутствуют; во всех остальных случаях `scan_complete` MUST быть
`false`.

#### Scenario: Одинаковые входы проверяются повторно

**WHEN** нормализованные inputs и configuration не изменились

**THEN** JSON MUST быть эквивалентным между запусками, а порядок массивов MUST
быть детерминированным: `families` — по identifier; `findings` — по
`source.path`, `source.line`, `reference.family`, `reference.raw`, `kind`;
`excluded_sources` — по `path`, а `selectors` внутри — лексикографически;
`errors` — по `kind`, `path`, `selector`, `family`, `candidates`, `message`.
Для сортировки `null` предшествует строке, строки сравниваются по нормализованной
форме, а элементы `candidates` сортируются лексикографически. Пути MUST быть
root-relative и использовать `/`; timestamps и machine-specific absolute paths
MUST NOT менять результат.

#### Scenario: Ошибка preflight до сканирования

**WHEN** обнаружена ошибка profile/status, root, конфигурации, selector или
target catalog до обработки source files

**THEN** сканирование MUST NOT начинаться, `findings` MUST быть пустым,
`summary.scan_complete` MUST быть `false`, все обнаруженные preflight errors MUST
быть перечислены в `errors`, а top-level `status` MUST быть `error`.

#### Scenario: Input error во время сканирования сохраняет частичные findings

**WHEN** один из source files невозможно прочитать или обработать во время
сканирования

**THEN** этот source file MUST быть пропущен целиком с error `input_unreadable`,
обработка остальных source files MUST продолжиться, а findings от полностью
обработанных файлов MUST остаться в JSON. Счётчики MUST учитывать только
полностью обработанные файлы, `summary.scan_complete` MUST быть `false`,
top-level `status` MUST быть `error`, а exit code MUST быть `2` независимо от
наличия частичных findings.

### Requirement: exit-codes

#### Scenario: Проверка чиста

**WHEN** соблюдены все условия clean и findings/errors отсутствуют

**THEN** процесс MUST завершиться с кодом `0`.

#### Scenario: Найдены проблемы ссылок или unscanned candidates

**WHEN** проверка полностью обработала вход, но есть unresolved, ambiguous или
unscanned findings и input/configuration errors отсутствуют

**THEN** процесс MUST завершиться с кодом `1`.

#### Scenario: Ошибка входа или конфигурации

**WHEN** root, source scope, registry, файл или конфигурация не позволяют
выполнить полную проверку

**THEN** процесс MUST завершиться с кодом `2`; при одновременных findings код
`2` имеет приоритет над кодом `1`.

### Requirement: docs-links-cli-contract

`groundwork` MUST предоставлять команду `docs.links`. Результат MUST
соответствовать `stable-json-result`, а exit code — `exit-codes`.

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

Relative `--root` MUST разрешаться от текущей директории как контекста запроса.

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
panic или необработанной Go-ошибкой CLI. Форма результата MUST соответствовать
`stable-json-result`.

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

### Requirement: semantic-limits-and-portability

#### Scenario: Первый синтетический fixture для v0.1

**WHEN** принимается реализация первого среза `docs.links`

**THEN** synthetic fixture MUST использовать минимум две нейтральные
profile-defined families с разными configured patterns и registries/catalogs;
минимум одна family MUST быть disabled, и минимум одна проверка MUST показать
unresolved или ambiguous resolution. Profile для fixture scan MUST иметь
`status: approved` и human approval record; отдельный draft profile case MUST
подтверждать preflight block. Fixture MUST проверять family IDs из профиля и
MUST NOT требовать project-specific syntax, paths или identifiers как core
defaults.

#### Scenario: Структурная ссылка указывает на существующую цель

**WHEN** target существует и структурно разрешается

**THEN** результат MUST NOT утверждать, что цель семантически соответствует
смыслу prose или авторскому намерению.

#### Scenario: Заявляется переносимость

**WHEN** предлагается заявить переносимость `docs.links`

**THEN** evidence MUST включать синтетическую фикстуру и результаты минимум на
двух несвязанных внешних репозиториях с **различающимися family
configurations** (разные family IDs и/или syntax patterns/registries), clean
controls и искусственно внесёнными дефектами; validation MUST NOT
ограничиваться одинаковой project-specific грамматикой в обоих репозиториях.
Отчёт MUST фиксировать false positives, false negatives, повторяемость,
стоимость настройки и человеческую приёмку/триаж. До такой evidence
переносимость MUST NOT заявляться.

#### Scenario: Запрашивается поведение вне scope

**WHEN** речь идёт о внешних URL, `file.py:line`, consistency/freshness, ADR
status, instrument checks, LLM judging, project-specific доменах или harness
workflow

**THEN** оно MUST оставаться за пределами контракта v0.1 и MUST NOT
представляться как реализуемое требование `docs.links`.
