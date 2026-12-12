# Design: docs.links CLI и concrete profile format v1

## Решение

Конкретный формат профиля остаётся JSON и использует те же поля, что уже
описаны в `docs/profile-schema.md`. Change фиксирует только те части, которые
раньше были отложены:

1. нотацию `syntax.pattern.expression`;
2. формат `target_catalog`;
3. семантику `resolution`;
4. CLI-контракт и мапинг ошибок ввода/вывода.

Логическая модель family IDs, mode, approval bindings и scope не меняется.

## Profile format v1

Профиль — один JSON-объект. Обязательные поля остаются прежними:
`schema_version`, `metadata`, `status`, `root`, `source_scope`, `families`.
`approval` обязателен для `approved` и должен быть `null` для `draft`.

Новые профили SHOULD использовать `schema_version:
"groundwork-profile-v1"`. Загрузчик принимает и прежнее значение
`groundwork-profile-logical-v1`, чтобы существующие fixture-профили и их
approval bindings оставались валидными без пересчёта fingerprint'ов.

`pattern.notation` остаётся информационным полем и не выбирает grammar.
Grammar v1 задан этим change независимо от значения `notation`. Поэтому
существующие fixture-профили с `notation: "illustrative-only"` исполняются по
правилам `template-v1`; новые профили SHOULD указывать
`notation: "template-v1"`.

## Template-v1 reference syntax

`syntax.pattern.expression` — строка из литералов и placeholders вида
`{token}`.

Поддерживаемые tokens v1:

| Token | Регулярное выражение | Смысл |
|---|---|---|
| `digits` | `[0-9]+` | десятичные цифры |
| `slug` | `[a-z0-9]+(?:-[a-z0-9]+)*` | lowercase slug через дефис |
| `word` | `[A-Za-z0-9_]+` | слово из латиницы, цифр и `_` |
| `alnum` | `[A-Za-z0-9]+` | латиница и цифры |
| `hex` | `[0-9A-Fa-f]+` | hexadecimal |

Правила:

- В expression MUST быть хотя бы один placeholder.
- `captures.reference_value` MUST называть token, который встречается в
  expression ровно один раз. Именно его capture становится reference value.
- Другие placeholders допустимы, если у них другой token; они участвуют в
  сопоставлении, но не влияют на extraction.
- Два placeholder подряд без литерала между ними запрещены: граница значения
  была бы неоднозначной.
- Незакрытый `{`, пустой `{}`, неизвестный token и literal `}` без пары —
  `invalid_profile`.
- Literal-часть экранируется как regex; спецсимволы regex не имеют
  специального смысла.
- Matching выполняется построчно. Завершающий `\r` удаляется; match не может
  пересекать границу строки. Находятся все непересекающиеся matches.
- `reference.raw` — полный match. Reference value — capture token'а,
  указанного в `captures.reference_value`.
- Match не требует неявных word-boundary. Границы контекста задаются
  литералами expression; автор профиля отвечает за достаточный контекст.

Пример:

```json
{
  "syntax": {
    "pattern": {
      "notation": "template-v1",
      "expression": "REQ-{digits}",
      "captures": {"reference_value": "digits"}
    }
  }
}
```

Для `REQ-123` detector выдаёт `raw: "REQ-123"`, extractor — value `"123"`.

## Records target catalog v1

`target_catalog` для enabled family:

```json
{
  "source": "docs/requirements/catalog.json",
  "format": "records",
  "identifier_field": "id"
}
```

Правила:

- `source` MUST быть root-relative путём без `..`, `\` и абсолютного префикса.
  Нормализация выполняется тем же правилом, что и для source paths.
- `format` MUST быть `"records"`.
- `identifier_field` MUST быть `"id"`.
- Файл каталога — JSON-объект с массивом `records`; каждый элемент — объект с
  непустым строковым `id`. Дополнительные поля игнорируются.
- `records` может быть пустым; тогда все references останутся unresolved.
- Дубликаты `id` допустимы и создают ambiguity.
- Каталог читается один раз при компиляции family. Ошибка чтения —
  `missing_registry`; ошибка JSON/формы — `invalid_registry`.
- Target path в finding'ах — `<normalized source>#records[<index>]`, index
  нулевой. Target ID — значение `id`.

## Exact reference resolution v1

`resolution` для enabled family:

```json
{
  "reference_value": "syntax.pattern.captures.reference_value",
  "target_value": "target_catalog.identifier_field",
  "match": "exact",
  "cardinality": "exactly_one"
}
```

Правила:

- Поддерживается ровно одна комбинация значений полей, указанная выше.
  Любое другое значение — `invalid_profile`.
- `reference_value` сравнивается с `record.id` побайтово, без case folding и
  нормализации Unicode.
- Ноль совпадений → `unresolved_reference` / `unresolved`.
- Одно совпадение → reference считается resolved; finding не создаётся.
- Несколько совпадений → `ambiguous_reference` / `ambiguous`.
- Дубликаты target с одинаковыми path/id не дедуплицируются на уровне
  резолвера: каждый record остаётся отдельным target. Engine сам схлопывает
  полностью одинаковые targets, поэтому дубликат одной записи не создаёт
  ambiguity.

## Production pipeline

Новый пакет `internal/checks/docslinks` выполняет полный прогон:

1. читает profile file;
2. вызывает `profile.Preflight`;
3. выбирает root по precedence request → config → discovery;
4. перечисляет regular files под root;
5. применяет `scope.Select`;
6. компилирует families в `links.Family` (syntax, catalog, resolver);
7. читает выбранные sources;
8. запускает `links.Engine.Scan`;
9. собирает и финализирует `contract.Result`.

Публичный API:

```go
type Options struct {
    ProfilePath string
    RootPath    string
    WorkingDir  string
}

func Run(options Options) (contract.Result, error)
```

`RootPath` — необязательный request root; относительный путь разрешается от
`WorkingDir`. Если `WorkingDir` пуст, используется текущая директория.
`ProfilePath` обязателен.

`Run` возвращает Go-ошибку только при нарушении внутреннего инварианта
(например, preflight вернул nil profile без errors). Все ожидаемые ошибки
ввода/конфигурации становятся `contract.Result` с `status: error`.

## Root discovery

Если request root и configured root отсутствуют, а в профиле задан
`root.discovery`, pipeline выполняет discovery:

- search base разрешается относительно директории профиля;
- обходятся директории под search base, включая сам search base;
- кандидат подходит, если каждый marker существует в этой директории;
- candidates передаются в `profile.SelectRoot` как root-relative пути с `/`;
- ноль кандидатов → `root_missing`, больше одного → `root_ambiguous`;
- ошибка обхода → `root_invalid`.

Discovery не следует по symlink-директориям.

## Source reading и частичные findings

- Ошибка чтения отдельного source не прерывает весь прогон: файл исключается
  из engine input, в результат добавляется `input_unreadable` с path, а
  остальные файлы сканируются.
- `summary.scan_complete` становится `false`, если был хотя бы один
  input/configuration error или engine error.
- Ошибки enumeration root, scope selection и компиляции families прерывают
  прогон до scan; findings в таком результате пусты.
- Ошибки чтения профиля дают `input_unreadable`; ошибки его структуры —
  `invalid_profile` / approval errors.
- Ошибки каталогов: отсутствие файла — `missing_registry`, форма/JSON —
  `invalid_registry`.

## CLI contract

```
groundwork docs.links --profile <path> [--root <path>] [--output <path>] [--pretty]
groundwork version
groundwork help
```

Правила:

- `--profile` обязателен. Отсутствие значения — usage error: сообщение в
  stderr, exit `2`, JSON не печатается.
- `--root` задаёт request root и имеет приоритет над configured root.
  Относительный путь разрешается от текущей директории.
- По умолчанию результат пишется в stdout компактным JSON с завершающим `\n`.
- `--output` пишет тот же JSON в файл; stdout остаётся пустым.
- `--pretty` включает отступ в два пробела.
- Exit code определяется `output.ExitCodeForResult`: `0` clean, `1` findings,
  `2` error.
- `groundwork version` печатает версию и завершается `0`.
- `groundwork help` и `groundwork docs.links --help` печатают usage и
  завершаются `0`.
- Неизвестная команда/флаг — сообщение в stderr и exit `2`.
- Ожидаемые data errors всегда дают JSON-результат; Go-ошибка pipeline
  печатается в stderr и даёт exit `2`.

## Совместимость и границы

- Существующие fixture-профили не переписываются: их approval bindings
  остаются валидными, а `notation` трактуется как информационное поле.
- Test-only adapter удаляется; fixture-тесты вызывают production `Run`.
- Harness-слой не затрагивается.
- Portability claim не делается: проверка на двух внешних репозиториях
  остаётся отдельным условием.
