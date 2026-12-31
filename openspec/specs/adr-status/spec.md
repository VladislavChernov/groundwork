# Спецификация: adr-status

## Purpose

Канонический контракт проверки жизненного цикла ADR `adr.status`: явный
проектный конфиг, разбор ADR, строки и цепочки замены, реестры решений,
статусные утверждения, детерминированный JSON, коды завершения, CLI и границы
изоляции. Контракт принят 2026-12-25; финальная приёмка поставки подтверждена
2026-12-26; bundle архивирован в
[`openspec/changes/archive/2026-12-26-add-adr-status/`](../../changes/archive/2026-12-26-add-adr-status/proposal.md).

## Requirements

### Requirement: explicit-project-config

`groundwork adr.status` MUST использовать `.groundwork/adr-status.json` относительно текущего каталога или путь из `--config` с приоритетом флага, MUST NOT искать конфиг вверх по дереву или сканировать каталоги, а параметры конфига MUST быть единственным источником проектных значений.

#### Scenario: Конфиг по умолчанию и явный `--config`

**WHEN** пользователь запускает `groundwork adr.status` без `--config`

**THEN** команда MUST использовать файл `.groundwork/adr-status.json`
относительно текущего каталога

**AND** явно заданный `--config` MUST иметь приоритет над этим значением

**AND** поиск конфига вверх по дереву, сканирование каталогов и иное
обнаружение конфига MUST NOT выполняться.

#### Scenario: Отсутствующий или нечитаемый конфиг

**WHEN** выбранный файл конфига отсутствует или не читается

**THEN** результат MUST содержать ошибку `config_unreadable`, код завершения
`2`, `status: error`, пустой `findings` и `scan_complete: false`

**AND** проверка корня, объявленных файлов, ADR, реестров и статусных
утверждений MUST NOT начинаться.

#### Scenario: Конфиг — единственный источник проектных значений

**WHEN** проект выполняет проверку `adr.status`

**THEN** `root`, префиксы, словарь статусов, ADR-документы, реестры решений и
статусные утверждения MUST браться только из проектного конфига

**AND** ядро MUST NOT содержать встроенных значений по умолчанию для префиксов,
словарей, путей, реестров, шаблонов, разделов или предметных соглашений

**AND** значения конфига репозитория `groundwork` MUST считаться конфигом этого
проекта, а не значениями по умолчанию ядра.

### Requirement: config-json-and-field-contract

Конфиг MUST быть одним UTF-8 JSON-объектом без BOM, завершающего мусора и
дублирующихся членов объекта на любом уровне. Неизвестные поля на верхнем
уровне и внутри вложенных объектов MUST быть запрещены. Конфиг MUST содержать
ровно поля `schema_version`, `root`, `status_prefix`, `superseded_by_prefix`,
`status_vocabulary`, `adrs`, `registries` и `status_claims`.

#### Scenario: Версия и обязательные поля верхнего уровня

**WHEN** конфиг валиден

**THEN** `schema_version` MUST быть строкой, точно равной
`groundwork-adr-status-config-v1`

**AND** `root`, `status_prefix` и `superseded_by_prefix` MUST быть строками

**AND** `status_vocabulary` MUST быть JSON-объектом, `adrs`, `registries` и
`status_claims` MUST быть массивами объектов

**AND** `adrs` MUST быть непустым, а `registries` и `status_claims` MAY быть
пустыми.

#### Scenario: Поле `root`

**WHEN** конфиг объявляет `root`

**THEN** `root` MUST быть непустой относительной строкой с разделителем `/`

**AND** абсолютный, дисковый, UNC-путь, `\`, NUL и пустые сегменты (`//`)
MUST быть запрещены

**AND** сегменты `.` и `..` MUST быть допустимы и разрешаться от каталога
файла конфига.

#### Scenario: Префиксы `status_prefix` и `superseded_by_prefix`

**WHEN** конфиг объявляет `status_prefix` и `superseded_by_prefix`

**THEN** каждый префикс MUST быть непустой строкой без ведущих и замыкающих
ASCII пробелов и табуляций, без `\r`, `\n` и NUL

**AND** `status_prefix` MUST NOT быть равен `superseded_by_prefix`

**AND** `status_prefix` MUST NOT быть префиксом `superseded_by_prefix`, а
`superseded_by_prefix` MUST NOT быть префиксом `status_prefix`.

#### Scenario: Словарь `status_vocabulary`

**WHEN** конфиг объявляет `status_vocabulary`

**THEN** словарь MUST быть непустым объектом «метка статуса → класс»

**AND** каждый ключ MUST быть непустой строкой без ведущих и замыкающих ASCII
пробелов и табуляций, без `\r`, `\n` и NUL

**AND** каждое значение MUST быть одной из строк `draft`, `accepted`,
`superseded`

**AND** каждый из трёх классов MUST иметь хотя бы одну метку.

#### Scenario: Контракт записей `adrs`

**WHEN** конфиг объявляет `adrs`

**THEN** каждая запись MUST содержать ровно поля `id` и `path`

**AND** `id` MUST быть непустым ASCII identifier по форме
`[A-Za-z0-9][A-Za-z0-9._-]*` и MUST быть уникальным в массиве

**AND** `path` MUST быть точным root-relative путём по правилам
`exact-declared-paths` и MUST быть уникальным в массиве

**AND** сравнение `id` MUST быть регистрозависимым.

#### Scenario: Контракт записей `registries`

**WHEN** конфиг объявляет `registries`

**THEN** каждая запись MUST содержать ровно поля `path`, `section` и
`entry_prefix`

**AND** `path` MUST быть точным root-relative путём по правилам
`exact-declared-paths`

**AND** `section` MUST быть непустой строкой без `\r`, `\n` и NUL, содержащей
хотя бы один непробельный символ

**AND** `entry_prefix` MUST быть непустой строкой без ведущих и замыкающих
ASCII пробелов и табуляций, без `\r`, `\n` и NUL

**AND** записи `registries` MUST быть уникальны по совокупности
`(path, section)`.

#### Scenario: Контракт записей `status_claims`

**WHEN** конфиг объявляет `status_claims`

**THEN** каждая запись MUST содержать ровно поля `adr_id`, `path` и `template`

**AND** `adr_id` MUST точно совпадать с `id` одной из записей `adrs`

**AND** `path` MUST быть точным root-relative путём по правилам
`exact-declared-paths`

**AND** `template` MUST быть непустой строкой без `\r`, `\n` и NUL, содержащей
ровно одно точное вхождение `{status}`

**AND** записи `status_claims` MUST быть уникальны по совокупности
`(adr_id, path, template)`.

#### Scenario: Невалидная форма конфига

**WHEN** конфиг читаем, но не является корректным UTF-8 JSON-объектом, имеет
BOM, завершающий мусор, дублирующийся член, неизвестное поле, неверный тип,
неверную версию или нарушает любое правило полей, префиксов, словаря, ADR,
реестров, статусных утверждений или ссылок между ними

**THEN** preflight MUST вернуть `invalid_configuration` с exit code `2`,
`status: error`, пустым `findings`, `scan_complete: false` и нулевыми
счётчиками

**AND** проверка корня, объявленных файлов, ADR, реестров и статусных
утверждений MUST NOT начинаться.

### Requirement: exact-declared-paths

Пути `adrs[].path`, `registries[].path` и `status_claims[].path` MUST быть непустыми root-relative строками с `/` без ведущего/замыкающего `/`, пустых сегментов, `.` и `..`, `\`, NUL и абсолютных префиксов; пути MUST разрешаться от эффективного корня и сравниваться регистрозависимо без glob, нормализации и discovery.

#### Scenario: Синтаксис объявленных путей

**WHEN** конфиг объявляет `adrs[].path`, `registries[].path` или
`status_claims[].path`

**THEN** путь MUST быть непустой строкой только с разделителем `/`

**AND** ведущий или замыкающий `/`, пустые сегменты, сегменты `.` и `..`,
`\`, NUL и абсолютный/дисковый/UNC-префикс MUST быть запрещены

**AND** glob-семантика, нормализация путей и discovery MUST NOT применяться.

#### Scenario: Ссылки на объявленные пути

**WHEN** проверка использует `adrs[].path`, `registries[].path` или
`status_claims[].path`

**THEN** путь MUST разрешаться относительно эффективного корня как точный
root-relative путь с `/`

**AND** сравнение путей MUST быть регистрозависимым.

### Requirement: root-selection-and-preflight

Проверка MUST выбирать эффективный корень с приоритетом `--root` над `root` из конфига, MUST валидировать синтаксис перекрытого `root` и MUST выполнять предусловия до чтения файлов и разбора; недоступный корень MUST давать `root_invalid` с exit code `2` и пустым `findings` без частичного сканирования.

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

**THEN** preflight MUST вернуть `root_invalid` с `path: null`, `line: null`,
`adr_id: null`, exit code `2`, `status: error`, пустым `findings`,
`scan_complete: false` и нулевыми счётчиками

**AND** чтение объявленных файлов, разбор ADR и реестров, проверка статусных
утверждений и формирование findings MUST NOT начинаться.

### Requirement: adr-status-line-and-vocabulary

ADR-документ MUST быть валидным UTF-8 со строками по `\n`, удалением одного завершающего `\r` и нумерацией с `1`; строка статуса MUST быть ровно одна и после обрезки ASCII пробелов и табуляций начинаться с `status_prefix`, а её метка MUST точно входить в `status_vocabulary` и давать класс `draft`, `accepted` или `superseded`.

#### Scenario: Нормализация строк ADR-документа

**WHEN** разбирается объявленный ADR-документ

**THEN** документ MUST быть валидным UTF-8, разбиваться на строки по `\n` с
удалением одного завершающего `\r` у каждой строки; строки MUST нумероваться с
`1`

**AND** перед сравнением с `status_prefix` и `superseded_by_prefix` у строки
MUST обрезаться ведущие и замыкающие ASCII пробелы (`0x20`) и табуляции
(`0x09`)

**AND** Markdown AST, code fences и отдельная область шапки MUST NOT
разбираться.

#### Scenario: Строка статуса

**WHEN** строка после обрезки начинается с `status_prefix`

**THEN** она MUST считаться строкой статуса

**AND** в одном ADR-документе MUST быть ровно одна такая строка

**AND** остаток строки после `status_prefix` MUST обрезаться по ASCII пробелам
и табуляциям и считаться сырой меткой статуса.

#### Scenario: Нарушение строки статуса

**WHEN** ADR-документ невалиден как UTF-8, не содержит строку статуса, содержит
несколько строк статуса или имеет пустую метку статуса

**THEN** preflight MUST вернуть ошибку `adr_document_invalid` с `path` ADR и
`adr_id` ADR

**AND** `line` MUST быть `null` для невалидного UTF-8, отсутствующей строки
статуса и нескольких строк статуса, а для пустой метки — 1-based номером
строки статуса

**AND** ошибка MUST иметь exit code `2`, `status: error`, пустой `findings`,
`scan_complete: false` и нулевые счётчики кроме `error_count`.

#### Scenario: Неизвестная метка статуса

**WHEN** сырая метка статуса отсутствует в `status_vocabulary`

**THEN** preflight MUST вернуть ошибку `unknown_adr_status` с `path` ADR,
1-based `line` строки статуса и `adr_id` ADR

**AND** ошибка MUST иметь exit code `2`, `status: error`, пустой `findings`,
`scan_complete: false` и нулевые счётчики кроме `error_count`.

#### Scenario: Класс ADR и сырая метка

**WHEN** сырая метка статуса входит в `status_vocabulary`

**THEN** канонический класс ADR MUST определяться только значением
`status_vocabulary[метка]` и MUST быть одним из `draft`, `accepted`,
`superseded`

**AND** сырая метка MUST сохраняться для проверки статусных утверждений без
нормализации

**AND** сравнение метки со словарём MUST быть точным и регистрозависимым.

### Requirement: superseded-by-line-contract

Строка замены MUST начинаться после обрезки ASCII пробелов и табуляций с `superseded_by_prefix`, MUST быть не более одной в ADR и MUST NOT быть строкой статуса; её остаток MUST быть непустым списком уникальных идентификаторов формы `[A-Za-z0-9][A-Za-z0-9._-]*`, а нарушения MUST давать `adr_document_invalid`.

#### Scenario: Строка замены

**WHEN** строка после обрезки начинается с `superseded_by_prefix`

**THEN** она MUST считаться строкой замены

**AND** в одном ADR-документе MUST быть не более одной такой строки

**AND** строка MUST NOT считаться строкой статуса одновременно.

#### Scenario: Список преемников

**WHEN** ADR-документ содержит строку замены

**THEN** остаток строки после `superseded_by_prefix` MUST обрезаться по ASCII
пробелам и табуляциям и разбираться как непустой список идентификаторов ADR
через запятую

**AND** каждый элемент списка после обрезки по ASCII пробелам и табуляциям
MUST быть непустым

**AND** каждый элемент MUST соответствовать форме
`[A-Za-z0-9][A-Za-z0-9._-]*`

**AND** элементы списка MUST NOT повторяться внутри списка.

#### Scenario: Нарушение строки замены

**WHEN** ADR-документ содержит пустой список преемников, пустой элемент,
элемент неверной формы, повторяющийся элемент или более одной строки замены

**THEN** preflight MUST вернуть ошибку `adr_document_invalid` с `path` ADR,
`line` и `adr_id` ADR

**AND** для нарушения списка `line` MUST быть 1-based номером строки замены, а
для нескольких строк замены — 1-based номером второй строки замены

**AND** ошибка MUST иметь exit code `2`, `status: error`, пустой `findings`,
`scan_complete: false` и нулевые счётчики кроме `error_count`.

#### Scenario: Независимая проверка ошибок ADR

**WHEN** ADR-документ содержит ошибки статуса и строки замены одновременно

**THEN** проверки статуса и строки замены MUST выполняться независимо, а
обнаруженные ошибки — собираться

**AND** ошибки `adr_document_invalid` и `unknown_adr_status` MUST собираться
по всем объявленным ADR-документам до завершения стадии разбора ADR

**AND** при наличии хотя бы одной ошибки стадии разбора ADR реестры
структурно MUST NOT разбираться, findings MUST NOT формироваться, а exit code
MUST быть `2`.

### Requirement: supersession-graph-and-findings

Проверки этого требования применяются к успешно разобранным ADR после успешного
завершения разбора всех ADR и всех реестров.

Проверка MUST классифицировать замены по закрытым правилам findings, MUST строить рёбра только от `superseded` к объявленным преемникам, MUST сообщать ровно один `superseded_chain_cycle` на ADR в цикле длины не менее двух и MUST NOT изменять ADR или требовать удаления заменённого ADR.

#### Scenario: `superseded` без строки замены

**WHEN** ADR имеет класс `superseded`, но не имеет строки замены

**THEN** результат MUST содержать finding `superseded_adr_missing_successor` с
`path` ADR, `line: null`, `adr_id` этого ADR, `related_adr_id: null`,
`target: null` и детерминированным `message`.

#### Scenario: Классификация преемника

**WHEN** строка замены содержит идентификатор преемника

**THEN** для каждого преемника MUST применяться порядок проверки:

1. идентификатор совпадает с `adr_id` исходного ADR — finding
   `self_adr_successor` с `related_adr_id`, равным этому идентификатору;
2. идентификатор не входит в объявленные `adrs[].id` — finding
   `dangling_adr_successor` с `related_adr_id`, равным этому идентификатору;
3. объявленный преемник имеет класс `draft` — finding
   `incomplete_superseded_chain` с `related_adr_id`, равным идентификатору
   преемника;
4. иначе ссылка допустима.

**AND** один элемент списка MUST давать не более одного из этих трёх findings

**AND** `path` каждого такого finding MUST быть путём ADR-документа, `line` —
1-based номером строки замены, `adr_id` — идентификатором исходного ADR,
`target` — `null`.

#### Scenario: Лишняя строка замены у не-`superseded` ADR

**WHEN** ADR класса `draft` или `accepted` содержит строку замены

**THEN** каждый перечисленный преемник MUST давать finding
`unexpected_adr_successor` с `path` ADR, `line` строки замены, `adr_id`
исходного ADR, `related_adr_id` — идентификатором преемника, `target: null` и
детерминированным `message`

**AND** проверки преемника из сценария «Классификация преемника» MUST
применяться независимо и MAY дать дополнительный finding для того же
преемника.

#### Scenario: Граф замены и циклы

**WHEN** строится граф замены

**THEN** рёбра MUST строиться только от ADR класса `superseded` к объявленным
преемникам из его строки замены

**AND** ссылка ADR на себя MUST исключаться из рёбер и MUST NOT считаться
циклом; она MUST сообщаться как `self_adr_successor`

**AND** рёбра от ADR классов `draft` и `accepted` MUST NOT входить в граф

**AND** каждый ADR, лежащий на ориентированном цикле длины не менее двух,
MUST давать ровно один finding `superseded_chain_cycle` с `path` ADR, `line`
его строки замены, `adr_id` этого ADR, `related_adr_id: null`,
`target: null` и детерминированным `message`

**AND** число циклов и рёбер, в которых участвует ADR, MUST NOT увеличивать
число его findings `superseded_chain_cycle`.

#### Scenario: Непрерывность цепочки и границы

**WHEN** все преемники объявлены, не совпадают с исходным ADR, не имеют класс
`draft`, граф замены ацикличен, а любой путь замены завершается ADR класса
`accepted` или не имеет дальнейших замен

**THEN** проверка MUST NOT добавлять findings сверх закрытого списка

**AND** разрыв у терминального ADR MUST сообщаться его
`superseded_adr_missing_successor`, а черновой преемник —
`incomplete_superseded_chain`

**AND** проверка MUST NOT требовать удаления или скрытия заменённого ADR и
MUST NOT изменять его содержимое.

### Requirement: registry-structure-parsing

Реестр MUST быть валидным UTF-8 со строками по `\n` и одним завершающим `\r` и содержать ровно один ATX-заголовок с текстом `section`; записи после него до следующего ATX-заголовка MUST начинаться после обрезки пробелов и табуляций с `entry_prefix`, иметь корректный токен и ровно одну допустимую inline-ссылку, иначе MUST возвращаться `registry_invalid`.

#### Scenario: Заголовок раздела реестра

**WHEN** разбирается объявление `registries`

**THEN** файл реестра MUST быть валидным UTF-8 и разбиваться на строки по `\n`
с удалением одного завершающего `\r` у каждой строки; строки MUST нумероваться
с `1`

**AND** ATX-заголовком MUST считаться строка, начинающаяся с первого байта с
1–6 байтов `#`, за которыми непосредственно следует хотя бы один ASCII пробел
или табуляция; текст заголовка — остаток после `#` и первого пробельного
разделителя с обрезкой ведущих/замыкающих ASCII пробелов и табуляций

**AND** закрывающие `#` MUST NOT сниматься, а заголовки внутри code fences MUST
NOT выделяться

**AND** в файле MUST быть ровно один ATX-заголовок, текст которого точно равен
`section`.

#### Scenario: Границы записей раздела

**WHEN** единственный подходящий заголовок раздела найден

**THEN** записями MUST считаться строки после этого заголовка до следующего
ATX-заголовка любого уровня (или до конца файла), которые после обрезки
ведущих и замыкающих ASCII пробелов и табуляций начинаются с `entry_prefix`

**AND** строки раздела, не начинающиеся с `entry_prefix`, MUST игнорироваться.

#### Scenario: Токен идентификатора записи

**WHEN** проверяется строка записи, начинающаяся с `entry_prefix`

**THEN** сразу после `entry_prefix` MUST извлекаться максимальный непустой
префикс из символов `[A-Za-z0-9._-]`, начинающийся с `[A-Za-z0-9]`

**AND** если сразу после `entry_prefix` нет такого токена, запись MUST быть
невалидной.

#### Scenario: Inline-ссылка записи

**WHEN** проверяется строка записи

**THEN** в обрезанной строке записи MUST быть ровно одна inline-ссылка
Markdown: ровно одно вхождение `](`, перед которым есть открывающая `[`, и
после которого есть закрывающая `)`

**AND** цель MUST браться между первым `](` и последним `)` строки

**AND** цель MUST быть непустой, без ASCII-пробелов и управляющих символов
(включая NUL), без `[`, `]`, `(`, `)`

**AND** нарушение любого условия MUST делать запись невалидной.

#### Scenario: Структурные ошибки реестра

**WHEN** файл реестра невалиден как UTF-8, не содержит или содержит несколько
подходящих ATX-заголовков, либо запись не содержит корректный токен
идентификатора или допустимую inline-ссылку

**THEN** результат MUST содержать ошибку `registry_invalid` с `path` реестра и
`adr_id: null`

**AND** `line` MUST быть `null` для невалидного UTF-8, отсутствующего и
неоднозначного заголовка, а для невалидной записи — 1-based номером её строки

**AND** остальные записи и объявления реестров всё равно MUST проверяться на
структурную валидность, чтобы собрать все ошибки `registry_invalid`

**AND** при любой такой ошибке результат MUST иметь exit code `2`,
`status: error`, пустой `findings`, `scan_complete: false` и нулевые счётчики
кроме `error_count`.

### Requirement: registry-consistency-checking

Каждый объявленный ADR MUST ровно один раз встречаться в каждом реестре; проверка MUST сообщать `missing_registry_entry`, `duplicate_registry_entry`, `unexpected_registry_entry`, MUST нормализовать цель записи относительно каталога реестра без выхода за корень и MUST требовать её точного регистрозависимого совпадения с `adrs[].path`, иначе возвращать `registry_entry_target_mismatch`.

#### Scenario: Пропущенная, повторная и необъявленная запись

**WHEN** выполняются семантические проверки каждого объявления `registries`

**THEN** каждый объявленный ADR (`adrs[].id`) MUST ровно один раз встречаться
в каждом объявленном реестре

**AND** если записей с идентификатором объявленного ADR нет, результат MUST
содержать finding `missing_registry_entry` с `path` реестра, `line: null`,
`adr_id` пропущенного ADR, `related_adr_id: null`, `target: null` и
детерминированным `message`

**AND** каждое повторное вхождение объявленного ADR после первого (в порядке
строк файла) MUST давать finding `duplicate_registry_entry` с `path` реестра,
1-based `line` повторной записи, `adr_id` этого ADR, `related_adr_id: null`,
`target: null` и детерминированным `message`

**AND** запись с токеном, не входящим в объявленные `adrs[].id`, MUST давать
finding `unexpected_registry_entry` с `path` реестра, 1-based `line` записи,
`adr_id` токена, `related_adr_id: null`, `target: null` и детерминированным
`message`

**AND** цель записи с необъявленным идентификатором MUST NOT нормализоваться и
проверяться.

#### Scenario: Нормализация цели относительно каталога реестра

**WHEN** запись содержит идентификатор объявленного ADR

**THEN** цель её ссылки MUST нормализоваться относительно каталога файла
реестра по правилам локальной цели `docs.freshness`

**AND** цель MUST быть непустой, без байтов `<= 0x20` и `0x7F`
(ASCII-пробелы и управляющие символы, включая NUL), без `\`, `:`, `#`, `?`,
без ведущего `/`, без абсолютного/дискового/UNC-префикса и внешней URL-схемы

**AND** начальный стек сегментов MUST состоять из сегментов каталога файла
реестра (путь реестра без последнего сегмента); цель разбивается по `/`;
пустые сегменты и `.` игнорируются; `..` удаляет предыдущий сегмент, а при
пустом стеке даёт недопустимую цель; остальные сегменты добавляются в стек

**AND** после нормализации стек MUST быть непустым, а нормализованный путь MUST
быть root-relative с `/`, без ведущего `./` или `/`.

#### Scenario: Несовпадение цели и границы проверки

**WHEN** цель ссылки записи объявленного ADR недопустима по форме, выходит за
эффективный корень или нормализуется в путь, не равный объявленному
`adrs[].path` этого ADR

**THEN** результат MUST содержать finding `registry_entry_target_mismatch` с
`path` реестра, 1-based `line` записи, `adr_id` объявленного ADR,
`related_adr_id: null`, `message` и `target`, равным нормализованному
root-relative пути при допустимой цели либо `null` при недопустимой цели

**AND** целевая запись MUST NOT проверяться на существование, её содержимое
MUST NOT читаться и исполняться.

#### Scenario: Регистр, порядок и повторные записи

**WHEN** проверяются пути и идентификаторы записей

**THEN** сравнение путей и идентификаторов MUST быть регистрозависимым

**AND** порядок записей в реестре MUST NOT требоваться

**AND** цель каждой записи объявленного ADR, включая повторные вхождения,
MUST проверяться независимо; повторная запись MAY дать одновременно
`duplicate_registry_entry` и `registry_entry_target_mismatch`.

### Requirement: status-claim-checking

Статусное утверждение MUST рендериться заменой единственного `{status}` в `template` на сырую метку статуса указанного ADR и сравниваться побайтово и точно хотя бы с одной нормализованной строкой целевого файла; при отсутствии совпадения MUST выдаваться `stale_adr_status_claim`, а проверка остальных утверждений MUST продолжаться без разбора Markdown.

#### Scenario: Рендеринг и точное сравнение утверждения

**WHEN** проверяется запись `status_claims`

**THEN** отрендеренная строка MUST получаться заменой единственного `{status}`
в `template` на сырую метку статуса указанного ADR без экранирования, обрезки
или нормализации

**AND** целевой файл MUST разбиваться на строки по `\n`, у каждой строки
удаляться один завершающий `\r`, а ведущие и замыкающие ASCII пробелы и
табуляции обрезаться

**AND** утверждение MUST считаться выполненным, если хотя бы одна
нормализованная строка файла точно равна отрендеренной строке.

#### Scenario: Устаревшее или отсутствующее утверждение

**WHEN** ни одна нормализованная строка целевого файла не равна отрендеренной
строке

**THEN** результат MUST содержать finding `stale_adr_status_claim` с `path`
записи утверждения, `line: null`, `adr_id` записи утверждения,
`related_adr_id: null`, `target: null` и детерминированным `message`

**AND** проверка остальных статусных утверждений MUST продолжаться.

#### Scenario: Байтовое сравнение и отсутствие разбора Markdown

**WHEN** проверяется статусное утверждение

**THEN** сравнение MUST быть байтовым и точным; целевой файл не обязан быть
валидным UTF-8

**AND** невалидный UTF-8 MUST NOT давать отдельную ошибку: если подходящей
строки нет, результат содержит `stale_adr_status_claim`

**AND** проверка MUST сканировать весь объявленный файл без выделения
отдельной области и без разбора Markdown, code fences и trivia

**AND** проект отвечает за специфичность `template`; необъявленные статусные
утверждения и семантика прозы MUST NOT проверяться.

### Requirement: preflight-error-mapping

Ошибки предусловий MUST принадлежать закрытому списку `config_unreadable`, `invalid_configuration`, `root_invalid`, `input_unreadable`, `adr_document_invalid`, `unknown_adr_status`, `registry_invalid`, MUST иметь ровно поля `kind`, `path`, `line`, `adr_id`, `message` и следовать приоритету стадий; при непустом `errors` MUST быть `status: error`, пустой `findings`, `scan_complete: false`, нулевые счётчики кроме `error_count` и exit code `2`.

#### Scenario: Закрытый список ошибок

**WHEN** проверка не может выполнить полный проход из-за предусловий

**THEN** `errors` MUST содержать только ошибки с `kind` из закрытого списка:
`config_unreadable`, `invalid_configuration`, `root_invalid`,
`input_unreadable`, `adr_document_invalid`, `unknown_adr_status`,
`registry_invalid`

**AND** каждый элемент `errors` MUST содержать ровно поля `kind`, `path`,
`line`, `adr_id` и `message`.

#### Scenario: Поля ошибок

**WHEN** формируется ошибка предусловий

**THEN** `path`, `line` и `adr_id` MUST быть `null` для `config_unreadable`,
`invalid_configuration` и `root_invalid`

**AND** для `input_unreadable` `path` MUST быть root-relative путём
объявленного файла, а `line` и `adr_id` — `null`

**AND** для `adr_document_invalid` `path` MUST быть путём ADR, `adr_id` — id
ADR, а `line` MUST быть `null` для невалидного UTF-8, отсутствующей или
неоднозначной строки статуса, 1-based строкой статуса для пустой метки,
1-based строкой замены для нарушения списка замены и 1-based второй строкой
замены для нескольких строк замены

**AND** для `unknown_adr_status` `path` MUST быть путём ADR, `line` —
1-based строкой статуса, `adr_id` — id ADR

**AND** для `registry_invalid` `path` MUST быть путём реестра, `adr_id` —
`null`, а `line` MUST быть `null` для невалидного UTF-8 или
отсутствующего/неоднозначного заголовка и 1-based строкой записи для
невалидной записи

**AND** `message` MUST быть непустой детерминированной диагностикой без
абсолютных машинных путей и секретов.

#### Scenario: Приоритет стадий preflight

**WHEN** конфиг нечитаем или невалиден

**THEN** проверка MUST остановиться на конфиге и MUST NOT добавлять ошибки
корня, входа, ADR или реестров

**WHEN** конфиг валиден, но эффективный корень невалиден

**THEN** проверка MUST остановиться на `root_invalid` и MUST NOT добавлять
ошибки чтения файлов, ADR или реестров

**WHEN** конфиг и корень валидны, но один или несколько объявленных файлов
отсутствуют, не являются обычными файлами, являются символическими ссылками
(включая компонент пути) или не читаются

**THEN** `errors` MUST перечислить все такие уникальные root-relative пути как
`input_unreadable`, exit code `2`, и MUST NOT разбирать ADR, реестры или
статусные утверждения

**WHEN** все объявленные файлы прочитаны, но один или несколько ADR-документов
невалидны

**THEN** `errors` MUST перечислить все ошибки `adr_document_invalid` и
`unknown_adr_status` по всем ADR-документам, exit code `2`, и MUST NOT
разбирать реестры или формировать findings

**WHEN** все ADR-документы валидны, но один или несколько реестров структурно
невалидны

**THEN** `errors` MUST перечислить все ошибки `registry_invalid` по всем
объявлениям и записям, exit code `2`, и MUST NOT формировать findings.

#### Scenario: Результат при любой ошибке предусловий

**WHEN** `errors` непуст

**THEN** верхнеуровневый `status` MUST быть `error`, `findings` MUST быть
пустым, `scan_complete` MUST быть `false`

**AND** все счётчики `summary`, кроме `error_count`, MUST быть нулевыми, а
`error_count` MUST равняться длине `errors`

**AND** exit code MUST быть `2`.

### Requirement: stable-json-result

JSON-результат MUST содержать ровно поля `schema_version`, `status`, `findings`, `errors`, `summary` с версией `groundwork-adr-status-result-v1`, допустимым `status`, массивами `[]` не `null` и детерминированной сортировкой; статус, `scan_complete` и счётчики MUST быть согласованы с `findings`/`errors`, а findings и summary MUST иметь закрытые поля контракта.

#### Scenario: Форма результата

**WHEN** результат выдаётся в JSON-режиме для любого исхода проверки

**THEN** он MUST содержать ровно верхнеуровневые поля `schema_version`,
`status`, `findings`, `errors` и `summary`

**AND** `schema_version` MUST быть строкой
`groundwork-adr-status-result-v1`

**AND** `status` MUST быть одним из `clean`, `findings`, `error`

**AND** массивы `findings` и `errors` MUST всегда присутствовать и в JSON
кодироваться как `[]`, а не `null`.

#### Scenario: Форма findings

**WHEN** формируется список `findings`

**THEN** каждый элемент MUST содержать ровно поля `kind`, `path`, `line`,
`adr_id`, `related_adr_id`, `target` и `message`

**AND** `kind` MUST быть одним из `stale_adr_status_claim`,
`superseded_adr_missing_successor`, `unexpected_adr_successor`,
`self_adr_successor`, `dangling_adr_successor`,
`incomplete_superseded_chain`, `superseded_chain_cycle`,
`missing_registry_entry`, `duplicate_registry_entry`,
`unexpected_registry_entry`, `registry_entry_target_mismatch`

**AND** `path` MUST быть root-relative путём с `/`, а `message` — непустой
детерминированной диагностикой без абсолютных машинных путей и секретов

**AND** для `superseded_adr_missing_successor` `line` MUST быть `null`,
`related_adr_id` — `null`, `target` — `null`

**AND** для `unexpected_adr_successor`, `self_adr_successor`,
`dangling_adr_successor` и `incomplete_superseded_chain` `line` MUST быть
1-based строкой замены, `adr_id` — id исходного ADR, `related_adr_id` —
перечисленным или черновым идентификатором преемника, `target` — `null`

**AND** для `superseded_chain_cycle` `line` MUST быть 1-based строкой замены,
`adr_id` — id ADR на цикле, `related_adr_id` — `null`, `target` — `null`

**AND** для `stale_adr_status_claim` `line` MUST быть `null`, `adr_id` — id из
утверждения, `related_adr_id` — `null`, `target` — `null`

**AND** для `missing_registry_entry` `line` MUST быть `null`, `adr_id` — id
пропущенного ADR, `related_adr_id` — `null`, `target` — `null`

**AND** для `duplicate_registry_entry` `line` MUST быть 1-based строкой
повторной записи, `adr_id` — id объявленного ADR, `related_adr_id` — `null`,
`target` — `null`

**AND** для `unexpected_registry_entry` `line` MUST быть 1-based строкой
записи, `adr_id` — токеном идентификатора, `related_adr_id` — `null`,
`target` — `null`

**AND** для `registry_entry_target_mismatch` `line` MUST быть 1-based строкой
записи, `adr_id` — id объявленного ADR, `related_adr_id` — `null`, `target` —
нормализованным root-relative путём цели либо `null` при недопустимой цели.

#### Scenario: Форма summary

**WHEN** формируется `summary`

**THEN** он MUST содержать ровно поля `scan_complete`, `adrs_checked`,
`superseded_adrs_checked`, `supersession_links_checked`,
`registries_checked`, `registry_entries_checked`, `status_claims_checked`,
`finding_count` и `error_count`

**AND** `finding_count` MUST совпадать с длиной `findings`, а `error_count` —
с длиной `errors`.

#### Scenario: Согласованность статуса и счётчиков

**WHEN** ошибок нет и проверка завершена

**THEN** `scan_complete` MUST быть `true`

**AND** `adrs_checked` MUST равняться числу записей `adrs`,
`superseded_adrs_checked` — числу объявленных ADR класса `superseded`,
`supersession_links_checked` — общему числу идентификаторов-преемников во всех
успешно разобранных строках замены, `registries_checked` — числу записей
`registries`, `registry_entries_checked` — общему числу успешно разобранных
строк записей во всех объявленных разделах реестров (включая повторные и
необъявленные записи), `status_claims_checked` — числу записей `status_claims`

**AND** `finding_count` MUST равняться длине `findings`, `error_count` — `0`

**AND** `status` MUST быть `findings` при `finding_count > 0` и `clean` при
`finding_count = 0`.

#### Scenario: Детерминированная сортировка и повторяемость

**WHEN** одинаковые входы проверяются повторно

**THEN** JSON MUST быть эквивалентным между запусками

**AND** `findings` MUST быть отсортирован по `path`, затем `line` (`null`
раньше чисел), затем `kind`, затем `adr_id` (`null` раньше строк), затем
`related_adr_id` (`null` раньше строк), затем `target` (`null` раньше строк),
затем `message`

**AND** `errors` MUST быть отсортирован по `kind`, затем `path` (`null` раньше
строк), затем `line` (`null` раньше чисел), затем `adr_id` (`null` раньше
строк), затем `message`

**AND** временные метки, случайные идентификаторы, значения окружения и
абсолютные машинные пути MUST NOT входить в результат.

### Requirement: exit-codes

Процесс MUST завершаться с кодом `0` при `clean`, `1` при findings без ошибок и `2` при любой ошибке предусловий или неполной проверке; ошибка MUST иметь приоритет над findings.

#### Scenario: Clean

**WHEN** проверка завершена, ошибок и findings нет, а `status: clean`

**THEN** процесс MUST завершиться с кодом `0`.

#### Scenario: Findings

**WHEN** проверка завершена, ошибок нет, но есть хотя бы один finding из
закрытого списка `stable-json-result`

**THEN** процесс MUST завершиться с кодом `1`.

#### Scenario: Ошибка

**WHEN** конфиг, корень, объявленный файл, структура ADR или реестра не
позволяют выполнить полную проверку

**THEN** процесс MUST завершиться с кодом `2` независимо от наличия частичных
данных

**AND** ошибка MUST иметь приоритет над findings.

### Requirement: adr-status-cli-contract

`groundwork` MUST предоставлять подкоманду `adr.status` в существующем едином
checks CLI. Новый бинарник, слой или отдельный релизный артефакт MUST NOT
вводиться.

#### Scenario: Вызов и вывод результата

**WHEN** пользователь выполняет
`groundwork adr.status [--config <path>] [--root <path>] [--output <path>]
[--pretty]`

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

**WHEN** пользователь выполняет `groundwork adr.status --help`

**THEN** справка MUST печататься, а код завершения MUST быть `0`

**WHEN** указан неизвестный флаг, отсутствует значение флага или передан
лишний позиционный аргумент

**THEN** диагностика MUST печататься в `stderr`, код завершения MUST быть `2`,
а проверка MUST NOT начинаться.

#### Scenario: Ошибка записи `--output`

**WHEN** результат не удаётся записать в файл `--output`

**THEN** успешный результат MUST NOT заявляться, диагностика MUST печататься в
`stderr`, а код завершения MUST быть `2`.

#### Scenario: `--output` не перезаписывает конфиг, вход или цель реестра

**WHEN** `--output` указывает на тот же файл (включая алиасы путей,
символические и жёсткие ссылки), что конфиг, любой объявленный вход `adrs`,
`registries`, `status_claims` или любая нормализованная локальная цель ссылки
реестра для объявленного ADR

**THEN** до записи любого результата, включая результат ошибки предусловий,
команда MUST завершиться с кодом `2` и диагностикой в `stderr`, `stdout` MUST
оставаться пустым, а конфиг, вход или цель MUST NOT перезаписываться

**AND** проверка защиты MUST выполняться по мере того, как защищаемые пути
становятся известны: конфиг — до чтения конфига, объявленные входы — после
валидации конфига, нормализованные цели реестра — после их получения при
разборе реестров.

### Requirement: isolation-and-read-only

Проверка MUST читать только конфиг, корень и объявленные `adrs`/`registries`/`status_claims`, MUST NOT читать цели ссылок реестра, изменять входы, создавать скрытые файлы состояния, обращаться к сети, LLM, git или внешним командам и зависеть от harness; единственная допустимая запись — `--output`, не совпадающий с конфигом, входами и нормализованными целями.

#### Scenario: Только заявленные входы и отсутствие изменений

**WHEN** выполняется проверка `adr.status`

**THEN** команда MUST обращаться только к файлу конфига, эффективному корню и
объявленным файлам `adrs`/`registries`/`status_claims` для чтения

**AND** для запрета перезаписи `--output` допускается сравнение пути и
идентичности файла для конфига, объявленных входов и нормализованных целей
ссылок реестра

**AND** содержимое целей ссылок реестра MUST NOT читаться и исполняться

**AND** команда MUST NOT изменять конфиг и объявленные файлы и MUST NOT
создавать скрытые файлы состояния

**AND** единственная допустимая запись — явно указанный `--output`, не
совпадающий с конфигом, объявленными входами или нормализованными целями
ссылок реестра.

#### Scenario: Без сети, LLM, git, внешних команд и harness

**WHEN** проверка `adr.status` выполняется

**THEN** команда MUST NOT вызывать LLM, обращаться к сети, запускать внешние
команды, использовать git-историю, mtime или текущее время как источник
значений и исполнять содержимое объявленных файлов

**AND** команда MUST NOT зависеть от `harness/manifest.json`, `BOOTSTRAP.md`,
OpenCode, `groundwork-ci-watch`, harness-скриптов или
`.groundwork/ci-watch.json`.

#### Scenario: Отсутствие отдельного approval и границы clean

**WHEN** проект использует конфиг `adr status`

**THEN** отдельный статус `draft`/`approved` или approval record MUST NOT
требоваться

**WHEN** проверка возвращает `status: clean`

**THEN** результат MUST означать только соответствие объявленных ADR-документов
объявленному словарю статусов и правилам цепочек замены, согласованность
объявленных реестров решений с объявленными ADR и совпадение объявленных
статусных утверждений с сырыми метками статусов

**AND** результат MUST NOT утверждать семантическую правильность текста,
корректность необъявленных ADR, статусных утверждений, evidence-артефактов,
внешних URL или отсутствие проблем вне объявленных ADR, реестров и статусных
утверждений.
