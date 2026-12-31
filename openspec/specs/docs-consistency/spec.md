# Спецификация: docs-consistency

## Purpose

Канонический контракт проверки снятых символов и лексики `docs.consistency`:
явный проектный реестр `retired` и исключения, meta-guard probes, область
исходных файлов, побайтовый поиск, детерминированный JSON, коды завершения,
CLI и границы изоляции. Финальная приёмка поставки подтверждена 2026-12-23;
bundle архивирован в
[`openspec/changes/archive/2026-12-23-add-docs-consistency/`](../../changes/archive/2026-12-23-add-docs-consistency/proposal.md).

## Requirements

### Requirement: explicit-project-config

`groundwork docs.consistency` MUST использовать `.groundwork/docs-consistency.json` относительно текущего каталога или `--config` с приоритетом флага, MUST NOT искать конфиг вверх или сканировать каталоги, а `root`, область, реестр снятых символов и исключения MUST браться только из конфига без встроенных значений по умолчанию.

#### Scenario: Конфиг по умолчанию и явный `--config`

**WHEN** пользователь запускает `groundwork docs.consistency` без `--config`

**THEN** команда MUST использовать файл `.groundwork/docs-consistency.json`
относительно текущего каталога

**AND** явно заданный `--config` MUST иметь приоритет над этим значением

**AND** поиск конфига вверх по дереву, сканирование каталогов и иное
обнаружение конфига MUST NOT выполняться.

#### Scenario: Отсутствующий или нечитаемый конфиг

**WHEN** выбранный файл конфига отсутствует или не читается

**THEN** результат MUST содержать ошибку `config_unreadable`, код завершения
`2`, `status: error`, пустой `findings` и `scan_complete: false`

**AND** проверка probes, корня, области и исходных файлов MUST NOT начинаться.

#### Scenario: Конфиг — единственный источник проектных значений

**WHEN** проект выполняет проверку `docs.consistency`

**THEN** `root`, область исходных файлов, реестр снятых символов и исключения
MUST браться только из проектного конфига

**AND** ядро MUST NOT содержать встроенных значений по умолчанию для реестра,
терминов, путей, селекторов, исключений или предметных соглашений

**AND** значения конфига репозитория `groundwork` MUST считаться конфигом этого
проекта, а не значениями по умолчанию ядра.

### Requirement: config-json-and-field-contract

Конфиг MUST быть одним UTF-8 JSON-объектом без BOM, завершающего мусора и
дублирующихся членов объекта на любом уровне. Неизвестные поля на верхнем
уровне и внутри вложенных объектов MUST быть запрещены. Он MUST содержать
`schema_version`, `root`, `source_scope` и `retired` и MAY содержать
`exceptions`.

#### Scenario: Версия и обязательные поля верхнего уровня

**WHEN** конфиг валиден

**THEN** `schema_version` MUST быть строкой, точно равной
`groundwork-docs-consistency-config-v1`

**AND** `source_scope` MUST быть объектом ровно с полями `include_selectors` и
`exclude_selectors`

**AND** `retired` MUST быть непустым массивом записей реестра

**AND** `exceptions`, если присутствует, MUST быть массивом записей исключений.

#### Scenario: Поле `root`

**WHEN** конфиг объявляет `root`

**THEN** `root` MUST быть непустой относительной строкой с разделителем `/`

**AND** абсолютный, дисковый, UNC-путь, `\`, NUL и пустые сегменты (`//`)
MUST быть запрещены

**AND** сегменты `.` и `..` MUST быть допустимы и разрешаться от каталога
файла конфига.

#### Scenario: Невалидная форма конфига

**WHEN** конфиг читаем, но не является корректным UTF-8 JSON-объектом, имеет
дублирующийся член, неизвестное поле, неверный тип, неверную версию или
нарушает любое правило полей, селекторов, реестра или исключений

**THEN** preflight MUST вернуть `invalid_configuration` с exit code `2`,
`status: error`, пустым `findings`, `scan_complete: false` и нулевыми
счётчиками

**AND** проверка probes, корня, области и исходных файлов MUST NOT начинаться.

#### Scenario: Причина исключения и записи реестра непуста

**WHEN** конфиг объявляет `retired[].reason`, `exceptions[].reason` или
`source_scope.exclude_selectors[].reason`

**THEN** значение MUST быть строкой, содержащей хотя бы один непробельный
символ

**AND** пустая или состоящая только из пробельных символов строка MUST давать
`invalid_configuration`.

### Requirement: source-scope-selector-syntax

Селекторы `source_scope` MUST быть непустыми root-relative строками с `/` и регистрозависимым сравнением, где `*` — ноль или более символов, `?` — один символ, `**` — ноль или более компонентов пути, прочие символы буквальны; `include_selectors` MUST быть непустым уникальным массивом, `exclude_selectors` — уникальных объектов `{selector, reason}`, нарушения MUST давать `invalid_configuration`.

#### Scenario: Синтаксис селекторов области

**WHEN** конфиг объявляет `source_scope.include_selectors` или
`source_scope.exclude_selectors`

**THEN** `include_selectors` MUST быть непустым массивом непустых уникальных по
исходной строке строк, а `exclude_selectors` — массивом объектов ровно с полями
`selector` и `reason` с уникальными по исходной строке `selector`; пустой массив
исключений допустим

**AND** каждый селектор MUST быть root-relative селектором с разделителем `/`,
чувствительным к регистру

**AND** `*` MUST соответствовать нулю или более символам, `?` — ровно одному
символу, оба — только внутри одного компонента пути, а компонент `**` — нулю
или более компонентам пути

**AND** остальные символы, включая `[`, `]` и `+`, MUST трактоваться буквально

**AND** абсолютный путь, ведущий `/`, `\`, NUL и сегмент `..`, выводящий за
корень, MUST быть запрещены и давать `invalid_configuration` с исходным
`selector`

**AND** избыточные компоненты `.` и повторные `/` MUST нормализоваться по тем
же правилам, что и селекторы `docs.links`.

### Requirement: retired-registry-contract

Реестр снятых символов/лексики MUST находиться в одном месте — массиве
`retired` проектного конфига. Каждая запись MUST содержать ровно поля `id`,
`term`, `reason`, `match`, `case_sensitive` и `probes`.

#### Scenario: Идентификаторы и термины реестра

**WHEN** конфиг объявляет записи `retired`

**THEN** `id` каждой записи MUST быть непустым ASCII identifier по форме
`[a-z0-9][a-z0-9._-]*`, уникальным в массиве

**AND** `term` MUST быть непустой строкой без `\r`, `\n` и NUL и MUST быть
уникальным в массиве

**AND** `reason` MUST быть непустой строкой, содержащей хотя бы один
непробельный символ

**AND** `match` MUST быть строкой `substring` или `word`

**AND** `case_sensitive` MUST быть JSON boolean

**AND** нарушение любого правила MUST давать `invalid_configuration`.

#### Scenario: Probes записи реестра

**WHEN** запись `retired` объявляет `probes`

**THEN** `probes` MUST быть непустым массивом уникальных непустых строк без
`\r`, `\n` и NUL

**AND** пустой массив, неверный тип или нарушение правил строк MUST давать
`invalid_configuration`.

### Requirement: exceptions-config-contract

Запись `exceptions` MUST быть объектом ровно с полями `term_id`, `path`, `reason`: `term_id` точно совпадает с `id` записи `retired`, `path` — точный root-relative путь без ведущего/замыкающего `/`, пустых сегментов, `.`, `..`, `\`, NUL и абсолютных префиксов, `reason` непуст с непробельным символом, пары `(term_id, path)` уникальны; нарушение MUST давать `invalid_configuration`.

#### Scenario: Форма исключений

**WHEN** конфиг объявляет `exceptions`

**THEN** каждая запись MUST быть объектом ровно с полями `term_id`, `path` и
`reason`

**AND** `term_id` MUST точно совпадать с `id` одной из записей `retired`

**AND** `path` MUST быть точным root-relative путём: непустой строкой только с
`/`, без ведущего и замыкающего `/`, пустых сегментов, `.`, `..`, `\`, NUL и
абсолютного/дискового/UNC-префикса

**AND** `reason` MUST быть непустой строкой, содержащей хотя бы один
непробельный символ

**AND** пары `(term_id, path)` MUST быть уникальными

**AND** нарушение любого правила MUST давать `invalid_configuration`.

#### Scenario: Отсутствие и пустой список исключений

**WHEN** поле `exceptions` отсутствует или равно пустому массиву

**THEN** проверка MUST трактовать это как отсутствие исключений

**AND** `summary.exceptions_total` MUST быть нулём.

### Requirement: root-selection-and-preflight

Проверка MUST выбирать эффективный корень с приоритетом `--root` над `root` из конфига, MUST валидировать синтаксис перекрытого `root` и MUST выполнять предусловия до применения селекторов и чтения файлов; недоступный корень MUST давать `root_invalid` с exit code `2`, пустым `findings` и `scan_complete: false` без сканирования.

#### Scenario: Приоритет корня

**WHEN** задан `--root`

**THEN** он MUST использоваться как эффективный корень и иметь приоритет над
`root` из конфига

**AND** относительный `--root` MUST разрешаться от текущего каталога, а
абсолютный `--root` MUST допускаться как аргумент CLI

**AND** синтаксис перекрытого поля `root` в конфиге всё равно MUST
валидироваться, но существование перекрытого конфигурационного корня MUST NOT
проверяться.

#### Scenario: Корень из конфига без `--root`

**WHEN** `--root` не задан

**THEN** эффективный корень MUST разрешаться из `root` конфига относительно
каталога файла конфига

**AND** автоматическое обнаружение корня, поиск `.git` и обход родителей MUST
NOT выполняться.

#### Scenario: Невалидный эффективный корень

**WHEN** эффективный корень отсутствует, не является каталогом или недоступен

**THEN** preflight MUST вернуть `root_invalid` с `path: null`, exit code `2`,
`status: error`, пустым `findings`, `scan_complete: false` и нулевыми
счётчиками

**AND** применение селекторов и чтение исходных файлов MUST NOT начинаться.

### Requirement: source-scope-resolution

Область MUST выбираться из обычных файлов под корнем без обхода символических ссылок объединением `include_selectors` и последующим применением `exclude_selectors` с приоритетом исключений; несовпавший селектор, пустая область или недоступный файл MUST давать ошибку с exit code `2` без сканирования, а исключённые файлы MUST не читаться и попадать в `excluded_sources`.

#### Scenario: Сбор кандидатов и применение селекторов

**WHEN** эффективный корень валиден

**THEN** кандидаты MUST быть обычными файлами под корнем, достижимыми без
обхода символических ссылок, с нормализованными root-relative путями с `/` и
без дубликатов

**AND** недоступный при обходе каталог MUST давать `input_unreadable` с
нормализованным root-relative путём каталога, exit code `2` и MUST NOT
запускать сканирование

**AND** селекторы включения MUST объединяться в множество, дубликаты совпавших
путей MUST схлопываться

**AND** исключения MUST применяться к этому множеству после включений и иметь
приоритет

**AND** совпадение с любым селектором исключения MUST исключать файл из
сканирования.

#### Scenario: Несовпавший селектор включения

**WHEN** хотя бы один селектор включения не совпадает ни с одним допустимым
исходным файлом, даже если другие селекторы включения совпали

**THEN** проверка MUST вернуть `status: error`, `errors` MUST содержать
`include_selector_no_match` с исходным значением `selector`, exit code MUST
быть `2`

**AND** сканирование MUST NOT начинаться.

#### Scenario: Несовпавший селектор исключения

**WHEN** заданный селектор исключения не совпадает ни с одним файлом из
объединённой области включения

**THEN** проверка MUST вернуть `status: error`, `errors` MUST содержать
`exclude_selector_no_match` с исходным значением `selector`, exit code MUST
быть `2`

**AND** сканирование MUST NOT начинаться.

#### Scenario: Пустая область исходных файлов

**WHEN** после применения совпавших исключений не осталось ни одного исходного
файла

**THEN** проверка MUST вернуть `status: error` с ошибкой `empty_scope` и exit
code `2`

**AND** пустая область MUST NOT трактоваться как clean

**AND** если не совпал селектор, MUST сообщаться специфичная для селектора
ошибка, а не дублирующая `empty_scope`.

#### Scenario: Исключённый файл области

**WHEN** файл исключён селектором `exclude_selectors`

**THEN** он MUST NOT читаться и сканироваться как исходный файл

**AND** он MUST быть перечислен в `excluded_sources` с нормализованным `path`
и отсортированным массивом `selectors` всех совпавших селекторов исключения

**AND** `summary.source_files_excluded` MUST равняться числу элементов
`excluded_sources`.

#### Scenario: Нечитаемый выбранный файл

**WHEN** один или несколько выбранных исходных файлов отсутствуют, не являются
обычными файлами или не читаются

**THEN** все такие файлы MUST быть перечислены в `errors` как
`input_unreadable` с нормализованным root-relative `path`

**AND** результат MUST иметь `status: error`, пустой `findings`,
`scan_complete: false`, нулевые счётчики кроме `error_count` и exit code `2`

**AND** поиск совпадений MUST NOT начинаться.

### Requirement: retired-term-matching

Поиск MUST читать файлы как байты без разбора Markdown, находить не перекрывающиеся вхождения слева направо для каждой пары «файл, запись `retired`» независимо, поддерживать `substring` и `word` с границами `[A-Za-z0-9_]` и точное побайтовое либо ASCII-регистронезависимое сравнение; совпадение без исключения MUST давать `retired_term_found` с 1-based `line` и байтовой `column`.

#### Scenario: Режим `substring`

**WHEN** запись `retired` имеет `match: "substring"` и выбранный файл содержит
байтовую последовательность `term` с учётом `case_sensitive`

**THEN** каждое не перекрывающееся вхождение MUST обнаруживаться независимо от
соседних байтов

**AND** если оно не подавлено исключением, результат MUST содержать finding
`retired_term_found` с `term_id`, `path`, 1-based `line` и 1-based байтовой
`column`.

#### Scenario: Режим `word`

**WHEN** запись `retired` имеет `match: "word"`

**THEN** вхождение MUST обнаруживаться, только если байт непосредственно до
его начала (если он есть) и байт непосредственно после его конца (если он
есть) не входят в ASCII-класс `[A-Za-z0-9_]`

**AND** начало и конец файла MUST считаться границей

**AND** пробелы, переводы строк, дефисы и не-ASCII байты MUST считаться
границей.

#### Scenario: Регистр и байтовое сравнение

**WHEN** запись имеет `case_sensitive: true`

**THEN** сравнение MUST быть точным побайтовым

**WHEN** запись имеет `case_sensitive: false`

**THEN** ASCII-байты `A`–`Z` и `a`–`z` MUST сравниваться без учёта регистра

**AND** остальные байты MUST сравниваться точно, без Unicode case folding и
нормализации.

#### Scenario: Неперекрывающиеся совпадения и независимость записей

**WHEN** один термин встречается несколько раз или несколько записей
`retired` перекрываются в тексте

**THEN** для каждой пары «файл, запись `retired`» совпадения MUST искаться
слева направо без перекрытия, а поиск после совпадения MUST продолжаться со
следующего байта

**AND** кандидат, отклонённый границей `word`, MUST сдвигать поиск на один байт
вперёд

**AND** каждая запись реестра MUST обрабатываться независимо, не скрывая
совпадения других записей.

#### Scenario: Разбор файлов как байтов

**WHEN** выбранный исходный файл сканируется

**THEN** файл MUST читаться как последовательность байтов без разбора
Markdown, кодировок, fences, комментариев или AST

**AND** `line` MUST считаться 1-based по байтам `\n`, а `column` — 1-based
байтовым смещением начала совпадения от начала строки

**AND** `\r` MUST NOT образовывать отдельную строку и MUST учитываться в
`column`.

### Requirement: probe-meta-guard

До проверки корня и чтения файлов каждый probe записи `retired` MUST проверяться тем же правилом `match` и `case_sensitive` с границами `word`; probe MUST считаться прошедшим только при наличии совпадения, иначе MUST возвращаться `probe_not_matched` для каждой такой записи с exit code `2` без сканирования, а `probes_checked` при завершённом сканировании MUST равняться числу всех probes.

#### Scenario: Проверка «правило ещё ловит»

**WHEN** конфиг валиден

**THEN** до проверки корня и сканирования исходных файлов каждый probe каждой
записи `retired` MUST проверяться тем же скомпилированным правилом `match` и
`case_sensitive`

**AND** probe MUST считаться прошедшим, только если правило находит в нём хотя
бы одно совпадение с учётом границ `word`.

#### Scenario: Probe не обнаруживается

**WHEN** хотя бы один probe записи `retired` не обнаруживается её правилом

**THEN** результат MUST содержать ошибку `probe_not_matched` с `term_id` этой
записи, `status: error`, exit code `2`, пустой `findings` и
`scan_complete: false`

**AND** проверка корня, области и сканирование исходных файлов MUST NOT
начинаться

**AND** для нескольких записей с необнаруженными probes MUST быть перечислены
ошибки для каждой такой записи.

#### Scenario: Учёт успешных probes

**WHEN** все probes прошли проверку и сканирование завершено без ошибок

**THEN** `summary.probes_checked` MUST равняться суммарному числу probes всех
записей `retired`

**AND** probes MUST NOT считаться исходными файлами и MUST NOT создавать
findings `retired_term_found`.

### Requirement: exceptions-and-unused-detection

Исключение MUST подавлять только совпадения своего `term_id` в точно совпадающем `path`, увеличивать `matches_excepted` и помечаться использованным; неиспользованное исключение MUST давать `unused_exception` с `line: null` и `column: null` без остановки сканирования, а `exceptions_used` MUST равняться числу исключений, подавивших хотя бы одно совпадение.

#### Scenario: Использованное исключение

**WHEN** для совпадения записи `retired` в файле существует исключение с тем
же `term_id` и точно тем же `path`

**THEN** совпадение MUST быть подавлено и MUST NOT создавать finding
`retired_term_found`

**AND** совпадение MUST увеличивать `summary.matches_excepted`, а исключение
MUST помечаться использованным

**AND** `summary.exceptions_used` MUST равняться числу исключений, подавивших
хотя бы одно совпадение.

#### Scenario: Неиспользованное исключение

**WHEN** исключение не подавило ни одного совпадения, включая случай, когда
файл не выбран, отсутствует или не содержит вхождений термина

**THEN** результат MUST содержать finding `unused_exception` с `term_id` и
`path` исключения, `line: null` и `column: null`

**AND** при отсутствии ошибок результат MUST иметь `status: findings` и exit
code `1`

**AND** исключение MUST NOT считаться ошибкой предусловий и MUST NOT
останавливать сканирование остальных файлов и терминов.

#### Scenario: Границы исключения

**WHEN** исключение объявлено для `term_id` и `path`

**THEN** оно MUST подавлять только совпадения этого `term_id` в этом точном
`path`

**AND** оно MUST NOT действовать на другие термины, другие файлы, glob-пути,
диапазоны строк или отдельные вхождения.

### Requirement: preflight-error-mapping

Ошибки предусловий MUST принадлежать закрытому списку `config_unreadable`, `invalid_configuration`, `probe_not_matched`, `root_invalid`, `include_selector_no_match`, `exclude_selector_no_match`, `empty_scope`, `input_unreadable`, MUST иметь ровно поля `kind`, `path`, `selector`, `term_id`, `message` и приоритет стадий; при непустом `errors` MUST быть `status: error`, пустой `findings` и `excluded_sources`, `scan_complete: false`, нулевые счётчики кроме `error_count` и exit code `2`.

#### Scenario: Закрытый список ошибок

**WHEN** проверка не может выполнить полное сканирование из-за предусловий

**THEN** `errors` MUST содержать только ошибки с `kind` из закрытого списка:
`config_unreadable`, `invalid_configuration`, `probe_not_matched`,
`root_invalid`, `include_selector_no_match`, `exclude_selector_no_match`,
`empty_scope`, `input_unreadable`

**AND** каждый элемент `errors` MUST содержать ровно поля `kind`, `path`,
`selector`, `term_id` и `message`.

#### Scenario: Поля ошибок

**WHEN** формируется ошибка предусловий

**THEN** `path` MUST быть нормализованным root-relative путём только для
`input_unreadable`, а в остальных случаях `null`

**AND** `selector` MUST быть исходным селектором только для ошибок селектора
(`include_selector_no_match`, `exclude_selector_no_match` и
`invalid_configuration` селектора), а в остальных случаях `null`

**AND** `term_id` MUST быть id записи только для `probe_not_matched`, а в
остальных случаях `null`

**AND** `message` MUST быть непустой детерминированной диагностикой без
абсолютных машинных путей и секретов.

#### Scenario: Приоритет стадий preflight

**WHEN** конфиг нечитаем или невалиден

**THEN** проверка MUST остановиться на конфиге и MUST NOT добавлять ошибки
probes, корня, области или исходных файлов

**WHEN** конфиг валиден, но probe не обнаруживается

**THEN** проверка MUST остановиться на `probe_not_matched` и MUST NOT
добавлять ошибки корня, области или исходных файлов

**WHEN** конфиг и probes валидны, но эффективный корень невалиден

**THEN** проверка MUST остановиться на `root_invalid` и MUST NOT добавлять
ошибки области или исходных файлов

**WHEN** конфиг, probes и корень валидны, но область не позволяет выбрать файлы

**THEN** проверка MUST вернуть ошибки селекторов или `empty_scope` и MUST NOT
добавлять ошибки чтения исходных файлов

**WHEN** конфиг, probes, корень и область валидны, но выбранные файлы
недоступны

**THEN** `errors` MUST перечислить все обнаруженные недоступные файлы как
`input_unreadable`.

#### Scenario: Результат при любой ошибке предусловий

**WHEN** `errors` непуст

**THEN** верхнеуровневый `status` MUST быть `error`, `findings` MUST быть
пустым, `excluded_sources` MUST быть пустым, `scan_complete` MUST быть `false`

**AND** все счётчики `summary`, кроме `error_count`, MUST быть нулевыми, а
`error_count` MUST равняться длине `errors`

**AND** exit code MUST быть `2`.

### Requirement: stable-json-result

JSON-результат MUST содержать ровно поля `schema_version`, `status`, `findings`, `errors`, `excluded_sources`, `summary` с версией `groundwork-docs-consistency-result-v1`, допустимым `status`, массивами `[]` не `null` и детерминированной сортировкой; форма findings/excluded_sources/summary, статус и счётчики MUST быть согласованы, включая `finding_count` как сумму неподавленных совпадений и неиспользованных исключений.

#### Scenario: Форма результата

**WHEN** результат выдаётся в JSON-режиме для любого исхода проверки

**THEN** он MUST содержать ровно верхнеуровневые поля `schema_version`,
`status`, `findings`, `errors`, `excluded_sources` и `summary`

**AND** `schema_version` MUST быть строкой
`groundwork-docs-consistency-result-v1`

**AND** `status` MUST быть одним из `clean`, `findings`, `error`

**AND** массивы `findings`, `errors` и `excluded_sources` MUST всегда
присутствовать и в JSON кодироваться как `[]`, а не `null`.

#### Scenario: Форма findings

**WHEN** формируется список `findings`

**THEN** каждый элемент MUST содержать ровно поля `kind`, `term_id`, `path`,
`line`, `column` и `message`

**AND** `kind` MUST быть одним из `retired_term_found`, `unused_exception`

**AND** `term_id` MUST быть id записи `retired` или исключения

**AND** `path` MUST быть root-relative путём с `/`

**AND** `line` и `column` MUST быть целыми числами `1..N` для
`retired_term_found` и `null` для `unused_exception`

**AND** `message` MUST быть непустой детерминированной диагностикой без
абсолютных машинных путей и секретов.

#### Scenario: Форма excluded_sources

**WHEN** формируется `excluded_sources`

**THEN** каждый элемент MUST содержать ровно поля `path` и `selectors`

**AND** `path` MUST быть нормализованным root-relative путём исключённого файла

**AND** `selectors` MUST быть отсортированным массивом строк исходных
селекторов исключения, совпавших с этим файлом.

#### Scenario: Форма summary

**WHEN** формируется `summary`

**THEN** он MUST содержать ровно поля `scan_complete`, `source_files_scanned`,
`source_files_excluded`, `retired_terms_checked`, `probes_checked`,
`matches_detected`, `matches_excepted`, `exceptions_total`, `exceptions_used`,
`finding_count` и `error_count`

**AND** `finding_count` MUST совпадать с длиной `findings`, а `error_count` — с
длиной `errors`.

#### Scenario: Согласованность статуса и счётчиков

**WHEN** ошибок нет и проверка завершена

**THEN** `scan_complete` MUST быть `true`

**AND** `source_files_scanned` MUST равняться числу выбранных прочитанных
файлов, `source_files_excluded` — числу элементов `excluded_sources`,
`retired_terms_checked` — числу записей `retired`, `probes_checked` — числу
всех probes, `exceptions_total` — числу записей `exceptions`

**AND** `matches_detected` MUST равняться числу всех найденных совпадений,
включая подавленные, `matches_excepted` — числу подавленных совпадений

**AND** `finding_count` MUST равняться
`(matches_detected - matches_excepted) + (exceptions_total - exceptions_used)`

**AND** `status` MUST быть `findings` при `finding_count > 0` и `clean` при
`finding_count = 0`.

#### Scenario: Детерминированная сортировка и повторяемость

**WHEN** одинаковые входы проверяются повторно

**THEN** JSON MUST быть эквивалентным между запусками

**AND** `findings` MUST быть отсортирован по `path`, затем `line` (`null`
раньше чисел), затем `column` (`null` раньше чисел), затем `term_id`, затем
`kind`, затем `message`

**AND** `excluded_sources` MUST быть отсортирован по `path`, а `selectors`
внутри — лексикографически

**AND** `errors` MUST быть отсортирован по `kind`, затем `path` (`null` раньше
строк), затем `selector` (`null` раньше строк), затем `term_id` (`null` раньше
строк), затем `message`

**AND** временные метки, случайные идентификаторы, значения окружения и
абсолютные машинные пути MUST NOT входить в результат.

### Requirement: exit-codes

Процесс MUST завершаться с кодом `0` при `clean`, `1` при findings без ошибок и `2` при ошибках конфига, probes, корня, области или файлов, не позволяющих выполнить полную проверку; ошибка MUST иметь приоритет над findings.

#### Scenario: Clean

**WHEN** проверка завершена, ошибок и findings нет, а `status: clean`

**THEN** процесс MUST завершиться с кодом `0`.

#### Scenario: Findings

**WHEN** проверка завершена, ошибок нет, но есть хотя бы один
`retired_term_found` или `unused_exception`

**THEN** процесс MUST завершиться с кодом `1`.

#### Scenario: Ошибка

**WHEN** конфиг, probes, корень, область или входные файлы не позволяют
выполнить полную проверку

**THEN** процесс MUST завершиться с кодом `2` независимо от наличия частичных
данных

**AND** ошибка MUST иметь приоритет над findings.

### Requirement: docs-consistency-cli-contract

`groundwork` MUST предоставлять подкоманду `docs.consistency` в существующем
едином checks CLI. Новый бинарник, слой или отдельный релизный артефакт MUST NOT
вводиться.

#### Scenario: Вызов и вывод результата

**WHEN** пользователь выполняет
`groundwork docs.consistency [--config <path>] [--root <path>]
[--output <path>] [--pretty]`

**THEN** результат MUST соответствовать `stable-json-result`, а код завершения
— `exit-codes`

**WHEN** `--output` не задан

**THEN** компактный JSON с завершающим `\n` MUST записываться в `stdout`

**WHEN** задан `--output`

**THEN** тот же JSON MUST записываться в файл, а `stdout` MUST оставаться
пустым

**WHEN** задан `--pretty`

**THEN** JSON MUST форматироваться с отступом в два пробела.

#### Scenario: Справка и ошибки использования

**WHEN** пользователь выполняет `groundwork docs.consistency --help`

**THEN** справка MUST печататься, а код завершения MUST быть `0`

**WHEN** указан неизвестный флаг, отсутствует значение флага или передан
лишний позиционный аргумент

**THEN** диагностика MUST печататься в `stderr`, код завершения MUST быть `2`,
а проверка MUST NOT начинаться.

#### Scenario: Ошибка записи `--output`

**WHEN** результат не удаётся записать в файл `--output`

**THEN** успешный результат MUST NOT заявляться, диагностика MUST печататься в
`stderr`, а код завершения MUST быть `2`.

#### Scenario: `--output` не перезаписывает вход

**WHEN** `--output` указывает на тот же файл, что конфиг или любой выбранный
исходный файл

**THEN** до записи любого результата, включая результат ошибки предусловий,
команда MUST завершиться с кодом `2` и диагностикой в `stderr`, `stdout` MUST
оставаться пустым, а входной файл MUST NOT перезаписываться.

### Requirement: isolation-and-read-only

Проверка MUST обращаться только к конфигу, каталогам и обычным файлам под корнем и выбранным исходным файлам, MUST NOT изменять конфиг или файлы, создавать скрытые файлы состояния, вызывать LLM, обращаться к сети, запускать внешние команды или зависеть от harness; единственная допустимая запись — `--output`, не совпадающий с конфигом или выбранным файлом.

#### Scenario: Только заявленные входы и отсутствие изменений

**WHEN** выполняется проверка `docs.consistency`

**THEN** команда MUST обращаться только к файлу конфига, каталогам и обычным
файлам под эффективным корнем для разрешения области и к выбранным исходным
файлам для чтения

**AND** команда MUST NOT изменять конфиг, выбранные или исключённые файлы и
MUST NOT создавать скрытые файлы состояния

**AND** единственная допустимая запись — явно указанный `--output`, не
совпадающий с конфигом или выбранным исходным файлом.

#### Scenario: Без сети, LLM, внешних команд и harness

**WHEN** проверка `docs.consistency` выполняется

**THEN** команда MUST NOT вызывать LLM, обращаться к сети, запускать внешние
команды или исполнять содержимое выбранных файлов

**AND** команда MUST NOT зависеть от `harness/manifest.json`, `BOOTSTRAP.md`,
OpenCode, `groundwork-ci-watch`, harness-скриптов или
`.groundwork/ci-watch.json`.

#### Scenario: Отсутствие отдельного approval и границы clean

**WHEN** проект использует конфиг `docs-consistency`

**THEN** отдельный статус `draft`/`approved` или approval record MUST NOT
требоваться

**WHEN** проверка возвращает `status: clean`

**THEN** результат MUST означать только отсутствие объявленных `retired`
символов и неиспользованных исключений в полностью обработанной объявленной
области

**AND** результат MUST NOT утверждать семантическую правильность текста,
наличие всех возможных синонимов, морфологических форм или отсутствие
запрещённых символов вне объявленных области, реестра и правил.
