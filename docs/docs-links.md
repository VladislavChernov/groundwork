# `docs.links`

> **Статус: реализовано.** Production pipeline и CLI `groundwork docs.links`
> входят в machine-checkable слой с v0.1; проверка выполняется в CI. В v0.4.0
> добавлен опциональный harness-модуль настройки профиля агентом (Markdown
> skill и шаблон), не меняющий контракт проверки.

`docs.links` структурно проверяет ссылки, которые проект явно описал в своём
профиле. Это не библиотека готовых синтаксических семейств для отдельных
предметных областей и не семантическая проверка текста.

## Какую проблему решает

После перемещения документа, решения или записи в реестре прежняя ссылка может
выглядеть правдоподобно, но больше не разрешаться. Проверка находит такие
structural mismatches и не выдаёт пустой, неполный или неразобранный вход за
clean.

## Core, profile и reference family

`docs.links` разделяет общий механизм и project-specific knowledge:

| Понятие | Значение |
|---|---|
| **Core** | Получает root и source scope, компилирует объявленные profile patterns, применяет resolution rules и формирует унифицированный JSON. Core не содержит готовых grammar для предметных семейств, путей или имён registry. |
| **Profile** | Конфигурация конкретного репозитория: families, их identifiers, syntax и режим проверки; enabled families также задают target catalogs и resolution rules. |
| **Reference family** | Класс ссылок с устойчивым identifier внутри профиля. `reference.family` в JSON содержит именно этот identifier; закрытого core enum нет. |
| **Target catalog** | Данные профиля, по которым resolution rules определяют допустимую цель. |

Профиль определяет для каждой family:

1. стабильный identifier, уникальный внутри профиля;
2. syntax и способ извлечения значения reference;
3. для enabled-проверки — target catalog и правило разрешения;
4. режим проверки: enabled, disabled или detection-only.

Добавление нового identifier или syntax не требует изменения core.

### Нейтральные иллюстрации

Примеры ниже показывают, что может описать профиль, а не встроенные семейства:

| `family` identifier | Пример syntax | Пример источника целей |
|---|---|---|
| `requirement` | `REQ-{digits}` | Каталог требований проекта |
| `decision` | `RFC-{digits}` | Реестр решений проекта |
| `document` | `DOC-{digits}` | Каталог документов проекта |
| `term` | `TERM-{slug}` | Глоссарий проекта |

Само наличие `REQ-123` или `RFC-42` в тексте ничего не значит, пока профиль не
объявил для них syntax и resolution. Список семейств полностью profile-defined.

## Формат профиля

Профиль — один JSON-объект. Канонический контракт, approval bindings и правила
нормализации описаны в [`profile-schema.md`](profile-schema.md); пример
структуры — в
[`examples/links-profile.example.json`](examples/links-profile.example.json).

Конкретный формат v1 фиксирует три вещи.

### `template-v1` syntax

`syntax.pattern.expression` — литералы и placeholders `{token}`. Поддержаны
tokens:

| Token | Значение |
|---|---|
| `digits` | `[0-9]+` |
| `slug` | `[a-z0-9]+(?:-[a-z0-9]+)*` |
| `word` | `[A-Za-z0-9_]+` |
| `alnum` | `[A-Za-z0-9]+` |
| `hex` | `[0-9A-Fa-f]+` |

`syntax.pattern.captures.reference_value` называет token, который встречается в
expression ровно один раз; его capture становится reference value. Остальные
placeholders участвуют в сопоставлении, но не влияют на extraction. Два placeholder подряд,
незакрытый `{`, пустой `{}`, неизвестный token и literal `}` без пары —
`invalid_profile`.

Matching построчный: завершающий `\r` игнорируется, match не пересекает границу
строки, находятся все непересекающиеся matches. `reference.raw` — полный match.
`pattern.notation` информационно и не выбирает grammar.

#### Границы и ASCII case folding

Опциональный `syntax.pattern.boundary` уточняет, когда найденный match является
reference. Каждая сторона (`before` и `after`) задаётся объектом с необязательным
`kind: "none" | "word"` и необязательной строкой `chars`:

```json
"boundary": {
  "before": {"kind": "word"},
  "after": {"kind": "word", "chars": "-"}
}
```

Отсутствующий `boundary`, пустой объект `{}`, отсутствующая сторона и пустой
объект стороны означают прежнее поведение без фильтра. `kind` по умолчанию —
`none`; `word` проверяет ASCII `[A-Za-z0-9_]`. `chars` добавляет к классу
стороны дополнительные символы: с `kind: "none"` получается только явно
заданный класс `chars`, с `kind: "word"` — объединение обоих классов. Для
каждой стороны разрешено не более 32 уникальных печатных ASCII-символов
(`0x20`–`0x7E`); управляющие, не-ASCII и повторяющиеся символы недопустимы.
Неизвестные ключи, неверные типы, значения `kind` кроме `none|word` и прочие
ошибочные объявления дают `invalid_profile` (exit `2`) до сканирования.

Match отклоняется, если соседний байт на включённой стороне входит в её класс;
начало/конец строки подходят. Дефис не является `word`-символом: для формы
`REF-30-31` добавьте `-` в `chars`, если профиль считает его продолжением
идентификатора. Граница работает одинаково для `enabled`, `disabled` и
`detection_only`; отклонённый текст не становится reference, finding или
счётчиком.

Опциональный `syntax.pattern.case_folding` принимает `none` (по умолчанию) или
`ascii`. `ascii` делает ASCII-литералы expression без учёта ASCII-регистра и
разрешает заглавные ASCII-буквы внутри `{slug}`. Это настройка только detection:
`reference.raw` и захваченное значение сохраняют исходный регистр, а точное
сравнение capture с идентификатором каталога остаётся побайтовым и
регистрозависимым. Unicode case folding и normalization не выполняются. Выбирайте
`ascii` только когда исходные документы реально используют варианты ASCII-регистра;
для границ идентификатора настраивайте `boundary`, это независимые решения.

`boundary` и `case_folding` входят в scan-affecting syntax и требуют повторного
human approval при добавлении или изменении. Не добавляйте неиспользуемые
значения по умолчанию: профиль без этих полей сохраняет старое поведение и
approval binding. Строгая валидация новых объектов не меняет общее правило
загрузчика: неизвестные поля вне `boundary` могут игнорироваться, поэтому
опечатка в самом имени `boundary`/`case_folding` не распознаётся как настройка.

### `records` target catalog

```json
{
  "source": "docs/requirements/catalog.json",
  "format": "records",
  "identifier_field": "id"
}
```

`source` — root-relative путь. Файл каталога:

```json
{ "records": [ { "id": "100" }, { "id": "200" } ] }
```

`records` может быть пустым; дубликаты `id` допустимы и создают ambiguity.
Отсутствие файла — `missing_registry`, некорректный JSON или форма —
`invalid_registry`.

### Точное разрешение

```json
{
  "reference_value": "syntax.pattern.captures.reference_value",
  "target_value": "target_catalog.identifier_field",
  "match": "exact",
  "cardinality": "exactly_one"
}
```

Извлечённое значение сравнивается с `record.id` побайтово, без case folding и
Unicode normalization. Ноль совпадений — `unresolved_reference`, одно —
resolved без finding, несколько — `ambiguous_reference`.

## Режимы проверки

Syntax detection и разрешение цели — разные операции:

- **enabled** — профиль задаёт syntax, resolution rule и catalog; candidate
  проверяется по ним;
- **disabled** — syntax продолжает распознаваться, но catalog не запрашивается;
  candidate попадает в JSON как `unscanned_reference` с причиной
  `family_disabled`;
- **detection_only** — профиль объявляет syntax, но ещё не задаёт resolver;
  candidate получает `unscanned_reference` с причиной `family_unconfigured`.

Все `unscanned_reference` являются findings и не могут дать clean. Профиль без
единого enabled family — configuration error с кодом `2`, а не успешная проверка.

## Root и scope

Root выбирается по строгому приоритету: `--root` → `root.configured_path` →
настроенный discovery. Относительный configured root разрешается от каталога
профиля; относительный `--root` — от текущей директории. Discovery обходит
search base, не следует по symlink-каталогам и принимает только каталоги, где
есть все markers; ноль кандидатов — `root_missing`, несколько —
`root_ambiguous`.

`source_scope.include_selectors` задаёт документы, `exclude_selectors` —
явные исключения с причиной. Каждый include selector обязан совпасть хотя бы с
одним файлом; пустая область и несовпавшие selectors — configuration errors.

## CLI

```text
groundwork docs.links [--profile <path>] [--root <path>] [--output <path>] [--pretty]
groundwork self-check --manifest <path>
groundwork version
groundwork help
```

- Без `--profile` используется `.groundwork/profile.json` относительно текущего
  каталога; явно переданный `--profile <path>` имеет приоритет. Нечитаемый
  профиль или отсутствие default-файла дают contract error `input_unreadable` и
  exit `2`.
- `--root` задаёт request root и приоритетнее configured root.
- По умолчанию результат пишется в stdout компактным JSON с завершающим `\n`.
- `--output` пишет тот же JSON в файл; stdout остаётся пустым.
- `--pretty` включает отступ в два пробела.
- `docs.links --help` и `groundwork help` печатают usage и завершаются `0`.
- Неизвестная команда или флаг — сообщение в stderr и exit `2`.

## JSON и exit codes

В JSON каждый finding содержит `kind`, `source`, `reference`, `target`, `status`,
`reason` и `message`. Поле `reference.family` содержит configured family ID.

Схематический пример disabled family:

```json
{
  "schema_version": "1",
  "status": "findings",
  "families": ["decision"],
  "findings": [
    {
      "kind": "unscanned_reference",
      "source": {"path": "docs/guide.md", "line": 8},
      "reference": {"family": "requirement", "raw": "REQ-123"},
      "target": null,
      "status": "unscanned",
      "reason": "family_disabled",
      "message": "reference \"REQ-123\" in family \"requirement\" was not checked because the family is disabled"
    }
  ],
  "errors": [],
  "excluded_sources": [],
  "summary": {
    "scan_complete": true,
    "source_files_scanned": 1,
    "source_files_excluded": 0,
    "references_detected": 1,
    "references_resolved": 0,
    "references_unresolved": 0,
    "references_ambiguous": 0,
    "references_unscanned": 1,
    "finding_count": 1,
    "error_count": 0
  }
}
```

Exit codes:

- `0` — clean в пределах настроенных root, scope и syntax inventory профиля;
- `1` — findings, включая unresolved, ambiguous и unscanned candidates;
- `2` — ошибка конфигурации или входа, включая отсутствие enabled families.

При input/configuration error top-level JSON status — `error`, и exit code `2`
имеет приоритет: частичные findings не превращают результат в clean.

### Типы исходных документов и Markdown-фильтр

`source_scope.source_types` — optional массив записей `{selector, type}` с
типом `plain` или `markdown`. Тип задаётся только профилем, а не расширением
файла. Последняя совпавшая запись имеет приоритет; файлы без записи остаются
`plain`. Для `markdown` detection дополнительно исключает fenced code blocks и
same-line inline code spans. `plain`, отсутствие поля и пустой массив сохраняют
прежнее поведение.

Непустое объявление является scan-affecting изменением: оно входит в
`scope_binding` и требует новой версии профиля и повторного human approval.
Невалидная форма объявления даёт `invalid_profile`, а selector, не совпавший с
effective scope, — `invalid_configuration` с полем `selector`; ошибки области
имеют приоритет. Поддерживаемый subset и намеренно отложенные Markdown-конструкции
описаны в [`profile-schema.md`](profile-schema.md) и design bundle.

## Настройка профиля агентом (harness-модуль `docs-links`)

Модуль `docs-links` в каталоге `harness/` — это Markdown-скилл/инструкция для
агента и шаблон `profile.json`; отдельного Go-конфигуратора и нового CLI-флага
нет. Модуль не является runtime-зависимостью проверки: `groundwork docs.links`
работает по каноническому контракту и без установленного модуля. Сценарий
описан в [`harness/docs-links/SKILL.md`](../harness/docs-links/SKILL.md):

1. Агент сканирует `docs/` и `.md`-файлы проекта, находит повторяющиеся формы
   внутренних ссылок и файлы-реестры/каталоги; примеры подтверждает `path:line`
   и классифицирует как `observed`, `inferred` или `unknown`.
2. Показывает человеку найденные семейства, синтаксис, предполагаемые
   каталоги и неопределённости.
3. По согласию создаёт черновик `profile.json` со статусом `draft` и
   `approval: null` (не одобряет профиль сам).
4. Запускает `groundwork docs.links --profile <path>` как отдельный процесс,
   объясняет `profile_not_approved`, `unscanned_reference`, findings и путь к
   человеческому approval.
5. Добавляет шаг проверки в CI только с явного согласия человека.

В репозитории `groundwork` шаблон лежит в
`harness/docs-links/templates/profile.json`; bootstrap может установить его как
`.groundwork/profile.template.json`, не создавая `.groundwork/profile.json` без
согласия человека.

## Ошибки входа

Ожидаемые ошибки ввода/конфигурации становятся contract errors, а не panic или
необработанной Go-ошибкой:

- нечитаемый профиль — `input_unreadable`;
- нечитаемый source — `input_unreadable` с путём файла; остальные sources
  сканируются, а `summary.scan_complete` становится `false`;
- отсутствующий каталог — `missing_registry`;
- некорректный каталог — `invalid_registry`.

## Стабильность error kinds

Список `kind` — часть стабильного JSON-контракта и закрыт требованием
`stable-json-result` в `openspec/specs/docs-links/spec.md`. Новый kind нельзя
добавить только в коде: это изменение контракта, требующее `MODIFIED`-редакции,
проверки совместимости потребителей и отдельного human acceptance.

Политика эволюции, плюсы и минусы текущего решения и отложенные расширения —
в [`error-kinds.md`](error-kinds.md).

## Границы `docs.links`

Срез касается только profile-defined structural document links: root/scope,
syntax detection, catalog resolution, стабильного JSON и exit codes.

Вне scope: семантическая правильность prose, внешние URL, `file.py:line`
as-built references, consistency/freshness, статусы документов, проверки
инструментов измерения, LLM judging и harness workflow.

Переносимость подтверждается отдельно: нужны два несвязанных внешних
репозитория с различающимися family IDs и/или syntax/registry profiles.
