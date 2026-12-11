# Design: docs.links

## 1. Граница решения

`docs.links` — предлагаемый первый срез groundwork: проверка явно настроенных
структурных ссылок в документах. Это не копия проверки Dz4 и не проверка
семантического содержания. OHW-свидетельства обосновывают осторожный подход,
но не устанавливают универсальные пути, имена реестров или формат конфигурации.

Документ описывает требуемое поведение. Формат конфигурационного файла, CLI/API,
язык, библиотеки, упаковка и механизм сканирования не выбраны; этот выбор
отложен до ревью документации и отдельного решения пользователя.

Profile file — отдельный machine-readable input; его логический контракт описан
в `docs/profile-schema.md`. Опциональная LLM-authoring инструкция находится в
`docs/llm-profile-authoring.md`, но runtime core не вызывает LLM и не генерирует
или переписывает профили молча.

## 2. Входы и выбор области

### Profile file, валидация и approval

Каждый scan получает отдельный profile file. До чтения source documents
детерминированный validator проверяет его структуру, семейства, syntax
declarations, modes, catalogs/registries, resolution rules и selectors.
Невалидный профиль даёт preflight error `invalid_profile` с exit code `2`; source
scan не начинается.

`status: draft` разрешает profile/schema review, но не scan: validator возвращает
preflight error `profile_not_approved`, exit code `2`, `scan_complete: false` и
пустой `findings`. Draft profile не может дать clean или финальную приёмку.
`status: approved` требует human approval record; LLM не может его выставить.
Только approved profile допускается к scan и к clean/portability claim.

Approval record привязан к текущему `metadata.profile_version`, normalized root /
source scope и scan-affecting family bindings. Если версия, scope binding или
family binding не совпадают с текущим профилем, validator возвращает
`profile_approval_stale`, exit code `2`, не начинает scan и не выдаёт findings или
clean. Любое изменение family, syntax, mode, registry, resolution rules, root,
scope или exclusions требует новой human approval.

Подготовка профиля отдельной LLM — optional authoring workflow вне core. Она
возвращает только draft profile и evidence report; запись/изменение файлов
репозитория требует отдельного human approval.

### Корень и приоритет выбора

Корень выбирается в строгом порядке:

1. Явный root, переданный вместе с текущим запросом проверки.
2. Если такого значения нет — явный root из конфигурации проекта.
3. Если оба значения отсутствуют — обнаружение по настроенным маркерам и явно
   заданной search base.

Источник с более высоким приоритетом полностью затеняет нижестоящие. Поэтому
явный root запроса выигрывает у другого root в конфигурации; явный root из
конфигурации выигрывает у discovery-маркеров. Если выбранный root недоступен,
не является каталогом, это ошибка: fallback на root меньшего приоритета
запрещён. Маркеры используются только для discovery, не для переопределения или
валидации явного root. Относительный root из
конфигурации разрешается от расположения конфигурации; относительный root
запроса — от контекста, в котором он был передан. Marker search base должна
быть задана явно; неявного обхода CWD/родительских каталогов нет.

Discovery возвращает ошибку, если не найдено ни одного root или найдено больше
одного. Несколько кандидатов не разрешаются выбором первого. Маркеры, search
base и правила их сочетания (все заданные маркеры должны совпасть) задаются
пользователем; в core нет предположений о
`Dz4/`, `docs/`, `prototype/` или фиксированной глубине родительских каталогов.

### Источники, селекторы и исключения

Конфигурация задаёт множество допустимых исходных документов, список include
selectors и, при необходимости, список exclude selectors. Источник данных и
допустимые форматы выбираются конфигурацией, без скрытых project-specific
каталогов или filenames.

Селектор — точный root-relative path или glob с разделителем `/`; сопоставление
регистрозависимое и выполняется по нормализованным путям документов. `*`
соответствует нулю или более символам внутри path-компонента, `?` — ровно одному
символу в компоненте, `**` — нулю или более path-компонентам; остальные символы
литеральны.
Абсолютные selectors, обратный слеш как разделитель и selectors, выходящие за
root через `..`, — ошибка конфигурации. Include selectors объединяются как
множество (OR), дубликаты путей
схлопываются. **Каждый** заданный include selector должен совпасть хотя бы с
одним допустимым исходным документом; если отдельный selector не совпал, это
`include_selector_no_match` и ошибка до начала сканирования, даже когда другие
include selectors дали файлы.

Exclude selectors применяются после объединения включений, тоже как множество;
исключение всегда имеет приоритет, а путь, выбранный несколькими селекторами,
обрабатывается один раз. Каждый заданный exclude selector должен исключить хотя
бы один выбранный include-документ; иначе это `exclude_selector_no_match` и
ошибка конфигурации. Если include selectors не заданы или корректно выбранные
include files все удалены исключениями, результат — `empty_scope`, а не clean.
Когда selector сам не совпал, возвращается его selector-specific error, без
дублирующего `empty_scope`.

Исключённые source files не сканируются, но перечисляются в JSON с относительным
путём и отсортированным списком совпавших exclude selectors. Исключения не
скрывают сведения о целевых каталогах: source scope и target catalog задаются
отдельно. Включённый файл, который невозможно прочитать или обработать,
считается input error, а не исключением и не может быть скрыт в clean.

### Profile-defined family model

Профиль проекта объявляет одну или несколько reference families в отдельном
machine-readable profile file по `docs/profile-schema.md`. Для каждой family он
задаёт stable identifier, syntax/pattern, способ извлечения reference и
validation mode. Для enabled family он также задаёт target catalog/registry и
resolution rules; disabled или detection-only family могут не иметь resolver.
Идентификаторы уникальны внутри профиля и используются без переименования в
`reference.family`. Core не содержит закрытого списка family IDs и не содержит
встроенных parsers для конкретных строк.

Формат хранения профиля и механизм описания patterns не выбраны. Контракт
задаёт только смысл полей: синтаксис должен позволять определить candidate,
resolution rules — сопоставить извлечённое значение с одним, нулём или
несколькими targets, а target catalog/registry — объявить допустимые цели.

Validation mode концептуально принимает три состояния:

- **enabled** — syntax detection и resolution выполняются; required catalog или
  resolver отсутствует/некорректен — preflight error `2`;
- **disabled** — syntax detection продолжает работать, но registry не
  запрашивается; найденный candidate даёт `unscanned_reference` с причиной
  `family_disabled`;
- **detection-only / unconfigured** — профиль явно задаёт syntax, но ещё не
  объявляет resolution rules/registry; candidate даёт
  `unscanned_reference` с причиной `family_unconfigured`.

Если family syntax вообще не объявлен в профиле, core его не угадывает и не
обнаруживает. Профиль без единой enabled family — preflight error
`no_family_enabled`, без сканирования; пустой список проверок не является clean.
Reasons `family_disabled` и `family_unconfigured` — общие core reasons. Профиль
может определить дополнительные стабильные reasons для своих правил; их syntax
и семантика не становятся core defaults.

## 3. Resolution и пример профиля

Для каждого candidate core использует identifier и resolution rules именно той
family, чей профильный syntax его распознал. Одно совпадение в каталоге даёт
resolved результат; отсутствие target — `unresolved_reference`, несколько
targets — `ambiguous_reference`. При disabled или detection-only family
resolution не выполняется и candidate не может стать clean. В любом finding
`reference.family` MUST быть точным identifier из профиля.

Нейтральные иллюстрации семей — `requirement` с candidate form `REQ-123`,
`decision` с `RFC-42`, `document` с `DOC-7` или family, которая распознаёт
anchors. Это примеры описания профиля, а не встроенные или уже реализованные
синтаксисы.

### Dz4 как example profile и provenance

Наблюдаемые паттерны Dz4 можно представить профилем, который объявляет family
IDs вроде `section`, `decision` и `invariant`, задаёт их syntax, catalogs и
resolution rules. Это **концептуальная проекция** test behavior, не существующий
`groundwork` profile и не описание core defaults:

- `section`: явная форма `<file> §N`, target — настроенный корпус документов;
- `decision`: `ADR-NNN`, observed registry source `docs/05_adr_log.md`;
- `invariant`: `Lx-yy`, observed registry source `docs/invariants.md`.

Наблюдаемые места: `D:\Otus\ohw\Dz4\prototype\tests\test_doc_links.py:38-49,153-184`
и `:187-199`; эти registry paths видны в тестовых сценариях `:159-184`.
Selectors Dz4 привязаны к собственным путям в
`D:\Otus\ohw\Dz4\prototype\infra\gate_selectors.yaml:20-33`. Эти evidence
описывают один проектный профиль и не ограничивают identifiers, patterns или
registry paths других проектов.

## 4. Findings, input errors и clean

- **Finding**: распознанная ссылка имеет отсутствующую цель/запись, несколько
  возможных целей или не была проверена. Это результат `findings`, exit code
  `1`.
- **Input/configuration error**: корень не выбран однозначно, source scope
  пуст, включённый файл нечитаем, конфигурация некорректна или отсутствует
  необходимый registry/catalog. Это результат `error`, exit code `2`.
- **Clean**: вход и конфигурация валидны, непустой объявленный source scope
  полностью обработан, все включённые family catalogs доступны, и ни один
  распознанный reference не unresolved, ambiguous или unscanned. Это exit code
  `0` только для объявленного scope и набора включённых семейств.

При одновременном обнаружении input/configuration error и findings exit code
`2` имеет приоритет: неполный прогон не выдаётся за окончательный результат.
Ни missing root, ни пустая область, ни missing registry не могут превратиться в
успешный пустой список.

## 5. JSON-контракт и повторяемость

В машинном режиме каждый результат, включая ошибку, использует версионируемую
JSON-схему. `families` перечисляет семейства, чьи проверки включены; это не
перечень всех синтаксисов, которые распознавались. Минимальный контракт:

```json
{
  "schema_version": "1",
  "status": "findings",
  "families": ["requirement"],
  "findings": [
    {
      "kind": "unresolved_reference",
      "source": {"path": "relative/path.md", "line": 1},
      "reference": {"family": "requirement", "raw": "REQ-42"},
      "target": null,
      "status": "unresolved",
      "reason": null,
      "message": "..."
    }
  ],
  "errors": [],
  "excluded_sources": [{"path": "relative/history.md", "selectors": ["**/history.md"]}],
  "summary": {
    "scan_complete": true,
    "source_files_scanned": 1,
    "source_files_excluded": 1,
    "references_detected": 1,
    "references_resolved": 0,
    "references_unresolved": 1,
    "references_ambiguous": 0,
    "references_unscanned": 0,
    "finding_count": 1,
    "error_count": 0
  }
}
```

Это форма контракта, а не выбор конкретного сериализатора или языка. В каждом
finding обязательны `kind`, `source`, `reference`, `target`, `status`, `reason` и
`message`; отсутствующая цель задаётся явным `null`. Для
`unresolved_reference` и `ambiguous_reference` `reason` равен `null`; для
`unscanned_reference` он обязателен и содержит стабильный reason identifier.
Core reasons включают `family_disabled` и `family_unconfigured`; профиль может
объявить дополнительные reasons. Ошибки входа перечисляются
в `errors`, а не маскируются под findings. `families` перечисляет включённые
семейства; возможные finding kinds — `unresolved_reference`,
`ambiguous_reference` и `unscanned_reference`, а их statuses — `unresolved`,
`ambiguous` и `unscanned` соответственно. `source` имеет форму
`{path, line}`, `reference` — `{family, raw}`, а известная единственная цель —
`{path, id}`; `target` равен `null`, если единственную цель установить нельзя.
`reference.family` — exact string identifier из profile definition. Поле не
ограничено enum; `requirement` в примере — нейтральное имя одной тестовой family.
`families` перечисляет включённые identifiers. `summary` содержит все
перечисленные счётчики даже при нулевых значениях, включая `scan_complete`;
ошибки используют фиксированную схему ниже.

Объект в `errors` имеет форму:

```json
{
  "kind": "root_ambiguous",
  "path": null,
  "selector": null,
  "family": null,
  "candidates": ["candidate-a", "candidate-b"],
  "message": "Найдено несколько подходящих корней."
}
```

Все поля обязательны; неприменимые строковые поля — `null`, `candidates` всегда
массив. Допустимые значения `kind`: `root_missing`, `root_invalid`,
`root_ambiguous`, `include_selector_no_match`, `exclude_selector_no_match`,
`empty_scope`, `no_family_enabled`, `missing_registry`, `invalid_registry`,
`invalid_profile`, `profile_not_approved`, `profile_approval_stale`, `input_unreadable` и
`invalid_configuration`.

Пути в результате относительны к root и используют `/`; machine-specific
absolute paths и временные метки не входят в контракт. Поля и счётчики имеют
фиксированную семантику. `families` сортируется по identifier, `excluded_sources`
— по path (их selector lists — по selector), `findings` — по source path, line,
family, raw reference и kind. `errors` сортируется по kind, path, selector,
family, candidates и message; в каждом ключе `null` идёт перед строковым
значением, а строки сравниваются лексикографически по нормализованной форме.
Сообщение детерминировано и не зависит от локали или окружения. При одинаковых
нормализованных входах и конфигурации два запуска должны выдавать эквивалентный
JSON без зависимости от порядка обхода файлов.

`scan_complete` равен `true`, только если каждый source file итогового scope
полностью обработан и input errors отсутствуют; иначе он равен `false`.
`summary` учитывает все распознанные candidates: каждый должен быть отражён как
resolved, unresolved, ambiguous или unscanned; соответствующие счётчики должны
в сумме равняться `references_detected`. Намеренно исключённые source
files перечисляются отдельно и не считаются молча пропущенными; статус clean не
утверждает ничего о файлах за пределами объявленного scope.

Clean требует, чтобы все candidates syntax declarations активного профиля в
объявленном scope были проверены и разрешены; выключение проверки семейства не
выключает его detector. Clean не означает отсутствия произвольных или
семантических ссылок, syntax которых не объявлен в профиле.

### Ошибки входа и частичные результаты

Схема и допустимые `kind` объектов `errors` определены выше. Preflight-проверка
profile, root, конфигурации, selectors и target catalogs собирает все
обнаруженные ошибки до начала сканирования.

Ошибки валидации profile/status, выбора root, конфигурации, selectors и target
catalogs проверяются до сканирования. При таких preflight errors сканирование не
начинается, `findings`
остаётся пустым, `summary.scan_complete` равен `false`, результат имеет
`status: error` и exit code `2`. При ошибке чтения/обработки отдельного source
file во время сканирования файл целиком исключается из частичных счётчиков,
ошибка записывается, остальные source files продолжают обрабатываться; findings
от полностью обработанных файлов сохраняются. Такой результат также имеет
`status: error`, `scan_complete: false` и exit code `2` — наличие частичных
findings не меняет исход и не позволяет обозначить прогон clean. Счётчики
относятся только к полностью обработанным source files.

## 6. Семантические пределы и non-goals

Проверка устанавливает только структурную разрешимость. Существующая цель может
быть не той секцией, которую имел в виду автор; проверка не понимает смысл
утверждения и не заменяет человеческую проверку документа.

В этот change не входят external URL checks, `file.py:line` as-built refs,
consistency/freshness, ADR lifecycle/status, instrument checks, LLM judging,
OHW-specific rules и harness workflow. Эти задачи не расширяют `docs.links`
неявно.

## 7. Проверка гипотезы

Синтетическая фикстура — обязательная первая приёмка контракта: она должна
объявить минимум две нейтральные families с разными configured patterns,
catalogs и resolution rules (например, `requirement` / `REQ-123` и `decision` /
`RFC-42`); проверить валидные, unresolved и ambiguous targets, одну disabled
family и одну detection-only/unconfigured family; а также root/discovery,
selectors, JSON-схему, детерминированный порядок, exit codes и повторяемость.
Примеры в фикстуре являются профилем теста, не встроенными core syntaxes.

Переносимость остаётся гипотезой до проверки минимум на двух несвязанных внешних
репозиториях с различающимися family IDs и/или syntax/registry configurations,
чистыми контролями и заранее внесёнными дефектами. Для этой проверки записываются
false positives, false negatives, повторяемость, стоимость настройки и
человеческая приёмка. Отсутствие такой evidence не позволяет заявлять portable.
