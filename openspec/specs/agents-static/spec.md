# Спецификация: agents-static

## Purpose

Канонический контракт статической проверки `agents.static`: явный проектный
конфиг, выбор корня и preflight входных файлов, обнаружение и сравнение
управляемого блока правил, проверка объявленных references, стабильный JSON,
коды завершения, CLI и границы изоляции.

## Requirements

### Requirement: explicit-project-config

`groundwork agents.static` MUST использовать `.groundwork/agents-static.json` относительно текущего каталога или `--config` с приоритетом флага, MUST NOT искать конфиг вверх или сканировать каталоги, а `root`, `canonical_source`, `markers`, `targets` и `references` MUST браться только из конфига без встроенных значений по умолчанию.

#### Scenario: Конфиг по умолчанию и явный `--config`

**WHEN** пользователь запускает `groundwork agents.static` без `--config`

**THEN** команда MUST использовать файл `.groundwork/agents-static.json`
относительно текущего каталога

**AND** явно заданный `--config` MUST иметь приоритет над этим значением

**AND** поиск конфига вверх по дереву, сканирование каталогов и иное
обнаружение конфига MUST NOT выполняться.

#### Scenario: Отсутствующий или нечитаемый конфиг

**WHEN** выбранный файл конфига отсутствует или не читается

**THEN** результат MUST содержать ошибку `config_unreadable`, код завершения
`2`, `status: error`, пустой `findings` и `scan_complete: false`

**AND** проверка корня, входных файлов и references MUST NOT начинаться.

#### Scenario: Конфиг — единственный источник проектных значений

**WHEN** проект выполняет проверку `agents.static`

**THEN** `root`, `canonical_source`, `markers`, `targets` и `references` MUST
браться только из проектного конфига

**AND** ядро MUST NOT содержать встроенных значений по умолчанию для этих
полей, имён файлов правил, маркеров или предметных путей

**AND** значения конфига репозитория `groundwork` MUST считаться конфигом
этого проекта, а не значениями по умолчанию ядра.

### Requirement: agents-static-config-contract

Конфиг MUST быть одним UTF-8 JSON-объектом без завершающего мусора и
дублирующихся членов объекта. Он MUST содержать `schema_version`, `root`,
`canonical_source`, `markers` и `targets` и MAY содержать `references`;
неизвестные поля на верхнем уровне и внутри `markers` MUST быть запрещены.

#### Scenario: Версия и обязательные поля

**WHEN** конфиг валиден

**THEN** `schema_version` MUST быть строкой, точно равной
`groundwork-agents-static-config-v1`

**AND** `markers` MUST быть объектом ровно с полями `start` и `end`

**AND** неверный тип, отсутствие обязательного поля, неизвестное поле,
невалидный JSON или неверная версия MUST давать
`invalid_configuration`.

#### Scenario: Поле `root`

**WHEN** конфиг объявляет `root`

**THEN** `root` MUST быть непустой относительной строкой с разделителем `/`

**AND** абсолютный, дисковый, UNC-путь, `\`, NUL и пустые сегменты (`//`)
MUST быть запрещены

**AND** сегменты `.` и `..` MUST быть допустимы и разрешаться от каталога
файла конфига.

#### Scenario: Root-relative пути входов

**WHEN** конфиг объявляет `canonical_source`, `targets` или `references`

**THEN** каждый путь MUST быть непустой строкой только с `/`, без ведущего
или замыкающего `/`, пустых сегментов, `.`, `..`, `\`, NUL и
абсолютного/дискового/UNC-префикса

**AND** `targets` MUST быть непустым массивом уникальных путей

**AND** `references`, если присутствует, MUST быть массивом уникальных путей;
пустой массив допустим, а отсутствие поля эквивалентно пустому массиву.

#### Scenario: Поля маркеров

**WHEN** конфиг объявляет `markers.start` и `markers.end`

**THEN** оба значения MUST быть непустыми различающимися строками без `\r` и
`\n`

**AND** они MUST NOT начинаться или заканчиваться ASCII-пробелом или табом.

#### Scenario: Невалидный конфиг

**WHEN** конфиг читаем, но нарушает любой пункт этого требования

**THEN** preflight MUST вернуть `invalid_configuration` с exit code `2`,
`status: error`, пустым `findings`, `scan_complete: false` и нулевыми
счётчиками

**AND** проверка корня, входных файлов и references MUST NOT начинаться.

### Requirement: root-selection-and-preflight

Проверка MUST выбирать эффективный корень с приоритетом `--root` над `root` из конфига, MUST валидировать синтаксис `root` и читать `canonical_source` и `targets` только как обычные читаемые файлы внутри корня до разбора; недоступный корень или вход MUST давать `root_invalid`/`input_unreadable` с exit code `2`, а `references` на preflight MUST NOT читаться.

#### Scenario: Приоритет корня

**WHEN** задан `--root`

**THEN** он MUST использоваться как эффективный корень и иметь приоритет над
`root` из конфига

**AND** относительный `--root` MUST разрешаться от текущего каталога, а
абсолютный `--root` MUST допускаться как аргумент CLI

**AND** синтаксис поля `root` в конфиге MUST всё равно валидироваться, но
существование перекрытого конфигурационного корня MUST NOT проверяться.

**WHEN** `--root` не задан

**THEN** эффективный корень MUST вычисляться из обязательного поля `root`
конфига относительно каталога файла конфига.

#### Scenario: Невалидный эффективный корень

**WHEN** эффективный корень отсутствует, не является каталогом или недоступен

**THEN** результат MUST содержать `root_invalid` с `path: null`, exit code
`2`, `status: error`, пустой `findings`, `scan_complete: false` и нулевые
счётчики

**AND** чтение `canonical_source` и `targets` MUST NOT начинаться.

#### Scenario: Preflight канонического источника и targets

**WHEN** эффективный корень корректен

**THEN** `canonical_source` и каждый target MUST быть существующими обычными
читаемыми файлами внутри выбранного корня

**AND** их содержимое MUST быть прочитано до начала разбора блоков и проверки
references

**WHEN** один или несколько таких файлов отсутствуют, не являются обычными
файлами или не читаются

**THEN** результат MUST содержать `input_unreadable` для каждого недоступного
root-relative пути с exit code `2`, `status: error`, пустым `findings`,
`scan_complete: false` и нулевыми счётчиками

**AND** разбор блоков и проверка references MUST NOT начинаться.

#### Scenario: References не входят в preflight

**WHEN** выполняется preflight входных файлов

**THEN** пути из `references` MUST NOT читаться и MUST NOT требоваться на этом
этапе

**AND** их отсутствие MUST обрабатываться как finding на этапе завершённого
сканирования, а не как `input_unreadable`.

### Requirement: managed-block-detection

Разбор target MUST трактовать `CRLF`/`CR` как `LF` с нумерацией строк с `1`, MUST распознавать маркеры после обрезки ASCII пробелов и табуляций в любом месте файла без разбора Markdown и MUST давать ровно одно finding на target: `malformed_block`, `missing_block`, `duplicate_block` либо передавать единственный блок на сравнение.

#### Scenario: Нормализация строк и распознавание маркеров

**WHEN** target разбирается на управляемые блоки

**THEN** переводы строк `CRLF` и одиночный `CR` MUST трактоваться как `LF`, а
строки MUST нумероваться с `1` по логическим строкам

**AND** строка MUST считаться строкой маркера, только если после удаления
ведущих и замыкающих ASCII-пробелов (`0x20`) и табов (`0x09`) она побайтово и
с учётом регистра равна `markers.start` или `markers.end`

**AND** Markdown fences, inline code и экранирование MUST NOT разбираться;
строка маркера в любом месте файла остаётся структурной.

#### Scenario: Структурно некорректный блок

**WHEN** вне блока встречается `markers.end`, внутри блока встречается
вложенный `markers.start` либо файл заканчивается внутри блока

**THEN** target MUST получить одно finding `malformed_block` с `line`,
равным строке ошибочного маркера (для незакрытого блока — строке непарного
`markers.start`)

**AND** содержимое блока MUST NOT сравниваться с каноническим источником

**AND** структурная ошибка MUST иметь приоритет над дублированием.

#### Scenario: Отсутствующий блок

**WHEN** в target нет ни одной строки `markers.start` или `markers.end` и
структурных ошибок нет

**THEN** target MUST получить одно finding `missing_block` с `line: null`.

#### Scenario: Дублирующийся блок

**WHEN** маркеры образуют более одной полной упорядоченной пары без
структурных ошибок

**THEN** target MUST получить одно finding `duplicate_block` с `line`,
равным строке `markers.start` второго блока

**AND** содержимое блоков MUST NOT сравниваться с каноническим источником.

#### Scenario: Единственный блок

**WHEN** в target найдена ровно одна полная упорядоченная пара маркеров и
структурных ошибок нет

**THEN** блок MUST быть передан на сравнение с каноническим источником, а
`blocks_checked` MUST увеличиться на единицу независимо от результата
сравнения

**AND** один target MUST давать не более одного finding о блоке.

### Requirement: canonical-block-comparison

Сравнение MUST использовать строки строго между маркерами, трактовать `CRLF`/`CR` как `LF`, удалять только ведущие и замыкающие пустые строки нулевой длины у блока и всего канонического файла, соединять строки через `\n` и сравнивать побайтово; значимое различие MUST давать `block_drift` со строкой `markers.start`, а различия переводов строк и пустых строк по краям MUST NOT давать finding.

#### Scenario: Нормализация содержимого

**WHEN** содержимое единственного блока сравнивается с `canonical_source`

**THEN** содержимым блока MUST считаться строки строго между маркерами без
самих строк маркеров

**AND** переводы строк `CRLF` и одиночный `CR` в блоке и в каноническом файле
MUST трактоваться как `LF`

**AND** у содержимого блока и у всего канонического файла MUST удаляться
только ведущие и замыкающие пустые строки, где пустая строка — строка нулевой
длины

**AND** оставшиеся строки MUST соединяться через `\n` и сравниваться
побайтово.

#### Scenario: Значимые различия

**WHEN** блок отличается от канонического источника внутренней пустой
строкой, пробелом или табом в строке, ведущим/замыкающим пробелом, регистром
или иным символом

**THEN** target MUST получить finding `block_drift` с `line`, равным строке
`markers.start`.

#### Scenario: Незначимые различия

**WHEN** блок и канонический источник отличаются только переводами строк
`LF`/`CRLF`/`CR` или ведущими/замыкающими пустыми строками

**THEN** finding `block_drift` MUST NOT выдаваться.

#### Scenario: Пробельная строка на краю значима

**WHEN** на ведущей или замыкающей позиции блока или канонического источника
находится строка из пробелов или табов, а не строка нулевой длины

**THEN** такая строка MUST считаться значимым содержимым и влиять на
сравнение.

### Requirement: declared-references-existence

Каждый путь `references` MUST проверяться относительно корня без чтения и исполнения файла; отсутствие или не-обычный файл MUST давать `missing_reference` с `path` и `line: null` без остановки проверки, а при завершённом сканировании `references_checked` MUST равняться числу элементов `references`.

#### Scenario: Существующая ссылка

**WHEN** путь из `references` существует под выбранным корнем и является
обычным файлом

**THEN** finding для него MUST NOT выдаваться

**AND** файл MUST NOT читаться и MUST NOT исполняться.

#### Scenario: Отсутствующая ссылка

**WHEN** путь из `references` отсутствует или не является обычным файлом под
выбранным корнем

**THEN** результат MUST содержать finding `missing_reference` с `path`,
равным объявленному root-relative пути, и `line: null`

**AND** проверка остальных targets и references MUST продолжиться

**AND** при успешно завершённом сканировании `references_checked` MUST быть
равным числу элементов `references`.

### Requirement: agents-static-symlink-boundary

Проверка `agents.static` MUST NOT читать `canonical_source` или targets через символические ссылки или по пути, содержащему символическую ссылку. Обращение к этим входам MUST оставаться внутри effective root даже при изменении пути между проверками компонентов и открытием. `references` MUST считаться существующими только если путь внутри effective root разрешается в обычный файл без symlink-компонентов; содержимое reference MUST NOT читаться.

#### Scenario: Symlink конечного входного файла

**WHEN** `canonical_source` или target является символической ссылкой

**THEN** соответствующий путь MUST получить `input_unreadable`, а содержимое ссылки MUST NOT использоваться в проверке

#### Scenario: Symlink в компоненте пути входа

**WHEN** путь к `canonical_source` или target проходит через символическую ссылку на каталог

**THEN** соответствующий путь MUST получить `input_unreadable`, а файл за symlink MUST NOT читаться

#### Scenario: Reference является symlink или проходит через symlink

**WHEN** путь из `references` является символической ссылкой, содержит symlink-компонент или указывает за effective root

**THEN** проверка MUST выдать `missing_reference` с объявленным root-relative `path`

**AND** MUST NOT читать содержимое целевого файла

### Requirement: preflight-error-mapping

Ошибки предусловий MUST принадлежать закрытому списку `config_unreadable`, `invalid_configuration`, `root_invalid`, `input_unreadable`, MUST иметь ровно поля `kind`, `path`, `message` и следовать приоритету стадий; `errors` MUST перечислять все недоступные входы, а отсутствующая ссылка MUST NOT быть ошибкой предусловий и MUST давать `status: findings`, exit code `1` и `missing_reference`.

#### Scenario: Закрытый список ошибок

**WHEN** проверка не может выполнить полное сканирование из-за предусловий

**THEN** ошибки MUST иметь `kind` из закрытого списка: `config_unreadable`,
`invalid_configuration`, `root_invalid`, `input_unreadable`

**AND** каждый элемент `errors` MUST содержать ровно поля `kind`, `path` и
`message`.

#### Scenario: Пути и сообщения ошибок

**WHEN** формируется ошибка предусловий

**THEN** для `config_unreadable`, `invalid_configuration` и `root_invalid`
поле `path` MUST быть `null`

**AND** для `input_unreadable` поле `path` MUST быть нормализованным
root-relative путём недоступного файла с `/`

**AND** `message` MUST быть непустой детерминированной диагностикой без
абсолютных машинных путей и секретов.

#### Scenario: Приоритет стадий preflight

**WHEN** конфиг невалиден или нечитаем

**THEN** проверка MUST остановиться на конфиге и MUST NOT добавлять ошибки
корня или входных файлов

**WHEN** конфиг валиден, но эффективный корень невалиден

**THEN** проверка MUST остановиться на `root_invalid` и MUST NOT добавлять
ошибки входных файлов

**WHEN** конфиг и корень валидны, но недоступны один или несколько
`canonical_source`/`targets`

**THEN** `errors` MUST перечислить все обнаруженные недоступные входы как
`input_unreadable`.

#### Scenario: Отсутствующая ссылка не является ошибкой предусловий

**WHEN** `references` содержит отсутствующий путь, а конфиг, корень и
preflight-входы корректны

**THEN** результат MUST иметь `status: findings`, exit code `1`, пустой
`errors` и finding `missing_reference`.

### Requirement: stable-json-result

JSON-результат MUST содержать ровно поля `schema_version`, `status`, `findings`, `errors`, `summary` с версией `groundwork-agents-static-result-v1`, допустимым `status`, полями findings `kind`, `path`, `line`, `message` и детерминированной сортировкой; статус, `scan_complete` и счётчики MUST быть согласованы, при ошибке `findings` пуст и счётчики нулевые, а при отсутствии ошибок и findings `status` MUST быть `clean` только при `scan_complete: true`.

#### Scenario: Форма результата

**WHEN** результат выдаётся в JSON-режиме для любого исхода проверки

**THEN** он MUST содержать ровно верхнеуровневые поля `schema_version`,
`status`, `findings`, `errors` и `summary`

**AND** `schema_version` MUST быть строкой
`groundwork-agents-static-result-v1`

**AND** `status` MUST быть одним из `clean`, `findings`, `error`.

#### Scenario: Форма findings

**WHEN** формируется список `findings`

**THEN** каждый элемент MUST содержать ровно поля `kind`, `path`, `line` и
`message`

**AND** `kind` MUST быть одним из `missing_block`, `duplicate_block`,
`malformed_block`, `block_drift`, `missing_reference`

**AND** `path` MUST быть root-relative путём с `/`, `line` — целым числом
`1..N` или `null`, а `message` — непустой детерминированной диагностикой без
абсолютных машинных путей и секретов.

#### Scenario: Форма сводки

**WHEN** формируется `summary`

**THEN** он MUST содержать ровно поля `scan_complete`, `targets_checked`,
`blocks_checked`, `references_checked`, `finding_count` и `error_count`

**AND** `finding_count` MUST совпадать с длиной `findings`, а `error_count` —
с длиной `errors`.

#### Scenario: Согласованность статуса и счётчиков

**WHEN** есть хотя бы одна ошибка

**THEN** `status` MUST быть `error`, `findings` MUST быть пустым,
`scan_complete` MUST быть `false`, счётчики `targets_checked`,
`blocks_checked`, `references_checked` и `finding_count` MUST быть нулевыми,
а `error_count` MUST совпадать с длиной `errors`

**WHEN** ошибок нет и есть хотя бы один finding

**THEN** `status` MUST быть `findings`, `scan_complete` MUST быть `true`,
`targets_checked` MUST равняться числу targets, `blocks_checked` — числу
targets с ровно одним структурно корректным блоком (включая блок с
`block_drift`), а `references_checked` — числу references

**WHEN** ошибок и findings нет

**THEN** `status` MUST быть `clean` только при `scan_complete: true`.

#### Scenario: Детерминированный порядок и повторяемость

**WHEN** одинаковые входы проверяются повторно

**THEN** JSON MUST быть эквивалентным между запусками

**AND** `findings` MUST быть отсортирован по `path`, затем `line` (`null`
раньше чисел), затем `kind`, затем `message`

**AND** `errors` MUST быть отсортирован по `kind`, затем `path` (`null`
раньше строк), затем `message`

**AND** временные метки, случайные идентификаторы, абсолютные машинные пути и
значения окружения MUST NOT входить в результат.

### Requirement: exit-codes

Процесс MUST завершаться с кодом `0` при `clean`, `1` при findings без ошибок и `2` при ошибках конфига, корня или входных файлов независимо от частичных данных; ошибка MUST иметь приоритет над findings.

#### Scenario: Clean

**WHEN** проверка завершена, ошибок и findings нет

**THEN** Процесс MUST завершиться с кодом `0`.

#### Scenario: Findings

**WHEN** проверка завершена, ошибок нет, но есть хотя бы один finding

**THEN** процесс MUST завершиться с кодом `1`.

#### Scenario: Ошибка

**WHEN** конфиг, корень или входные файлы не позволяют выполнить полную
проверку

**THEN** процесс MUST завершиться с кодом `2` независимо от наличия
частичных данных

**AND** ошибка MUST иметь приоритет над findings.

### Requirement: agents-static-cli-contract

`groundwork` MUST предоставлять подкоманду `agents.static` в существующем
едином checks CLI. Новый бинарник или отдельный релизный артефакт MUST NOT
вводиться.

#### Scenario: Вызов и вывод результата

**WHEN** пользователь выполняет `groundwork agents.static [--config <path>]
[--root <path>] [--output <path>] [--pretty]`

**THEN** результат MUST соответствовать `stable-json-result`, а код
завершения — `exit-codes`

**WHEN** `--output` не задан

**THEN** компактный JSON с завершающим `\n` MUST записываться в `stdout`

**WHEN** задан `--output`

**THEN** тот же JSON MUST записываться в файл, а `stdout` MUST оставаться
пустым

**WHEN** задан `--pretty`

**THEN** JSON MUST форматироваться с отступом в два пробела.

#### Scenario: Справка и ошибки использования

**WHEN** пользователь выполняет `groundwork agents.static --help`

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

**WHEN** `--output` указывает на тот же файл, что конфиг, `canonical_source`,
любой target или проверяемый reference

**THEN** команда MUST завершиться с кодом `2` и диагностикой в `stderr`,
`stdout` MUST оставаться пустым, а входной файл MUST NOT перезаписываться.

### Requirement: isolation-and-read-only

Проверка MUST читать только конфиг, `canonical_source` и `targets`, проверять только существование `references` без чтения их содержимого, MUST NOT изменять входы, создавать скрытые файлы состояния, запускать код, обращаться к сети или LLM и зависеть от harness; единственная допустимая запись — `--output`, не совпадающий с входом.

#### Scenario: Только чтение объявленных входов

**WHEN** выполняется проверка `agents.static`

**THEN** команда MUST обращаться только к файлу конфига, объявленным
`canonical_source` и `targets`, а также к путям `references` для проверки их
существования

**AND** содержимое файлов из `references` MUST NOT читаться

**AND** команда MUST NOT изменять конфиг, канонический источник, targets или
references и MUST NOT создавать скрытые файлы состояния

**AND** единственная допустимая запись — явно указанный `--output`, не
совпадающий с входным файлом.

#### Scenario: Без выполнения кода, сети и LLM

**WHEN** проверка `agents.static` выполняется

**THEN** команда MUST NOT запускать генераторы, скрипты или команды из
`references`, обращаться к сети или вызывать LLM

**AND** команда MUST NOT зависеть от `harness/manifest.json`,
`BOOTSTRAP.md`, OpenCode, `groundwork-ci-watch` или harness-скриптов

**AND** harness, в свою очередь, MUST NOT быть runtime-зависимостью проверки.

#### Scenario: Отсутствие отдельного approval

**WHEN** проект использует конфиг `agents-static`

**THEN** отдельный статус `draft`/`approved` или approval record MUST NOT
требоваться

**AND** конфиг MUST оставаться обычным repository-owned файлом, проверяемым
ревью изменений.

#### Scenario: Границы clean-результата

**WHEN** проверка возвращает `status: clean`

**THEN** результат MUST означать только отсутствие объявленных findings в
полностью обработанных входах

**AND** результат MUST NOT утверждать семантическую правильность правил,
работу генераторов или отсутствие дрейфа вне управляемых маркеров.
