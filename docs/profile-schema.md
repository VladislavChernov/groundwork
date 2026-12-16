# Profile schema for `docs.links`

> Это канонический контракт профиля. Concrete serialization v1
> (`template-v1`, `records`, `exact`) зафиксирован в
> [`docs-links.md`](docs-links.md). Загрузчик принимает
> `schema_version: "groundwork-profile-v1"` и прежнее значение
> `"groundwork-profile-logical-v1"`, поэтому существующие профили и их approval
> bindings остаются валидными без пересчёта.

## Назначение

Каждый запуск `docs.links` получает отдельный machine-readable profile file.
Профиль определяет syntax inventory конкретного репозитория и то, как candidates
сопоставляются с его target catalogs/registries. Core не поставляет закрытый
набор family IDs или предметных parsers.

`docs/` содержит этот контракт и иллюстративный JSON-файл
[`examples/links-profile.example.json`](examples/links-profile.example.json).
Пример — документационная фикстура, а не готовая конфигурация для запуска.

## Структура профиля

Логический объект профиля содержит следующие поля:

| Поле | Обязательность | Смысл |
|---|---|---|
| `schema_version` | Обязательно | Версия контракта профиля: `groundwork-profile-v1`; принимается и прежняя `groundwork-profile-logical-v1`. |
| `metadata` | Обязательно | `id`, `name`, `profile_version` и краткое назначение профиля. |
| `status` | Обязательно | `draft` или `approved`. |
| `approval` | Зависит от status | `null` для `draft`; human approval record с version/scope/family bindings для `approved`. |
| `root` | Обязательно | Явный root path и/или настроенные discovery markers/search base, согласованные с root precedence `docs.links`. |
| `source_scope` | Обязательно | Include selectors и явные exclusions исходных документов. |
| `families` | Обязательно | Список profile-defined reference families. |

Пути профиля root-relative, кроме configured root и discovery search base,
которые разрешаются от каталога профиля. Core не подставляет репозиторные пути
автоматически.

### `metadata`, `status` и `approval`

- `metadata.id` — stable identifier профиля, уникальный в пределах проекта;
- `metadata.profile_version` — версия профиля, не версия `schema_version`;
- `status: draft` — профиль находится на подготовке или ревью;
- `status: approved` — профиль проверен человеком для указанной области
  применения;
- `approval` для approved profile MUST содержать `approver` (human reviewer),
  `approved_at` (date), `profile_id`, `profile_version`, `scope_binding` и
  `family_binding`. `approval.profile_id` MUST совпадать с `metadata.id`, а
  `approval.profile_version` — точно с `metadata.profile_version`. Для draft
  profile `approval` MUST быть `null`.

LLM authoring workflow всегда выдаёт `status: draft` и `approval: null`.
LLM не может самостоятельно выставлять approved status или создавать human
approval record.

Детерминированный validator MUST проверить профиль до сканирования документов.
Он может проверить структуру draft, но draft profile MUST NOT запускать scan,
давать `clean` или считаться финально принятым. Попытка использовать draft для
сканирования завершается preflight error `profile_not_approved` с exit code `2`
и без findings. Approved profile без human approval record также завершается
`profile_not_approved`; структурно некорректный approval record — `invalid_profile`.

## Approval bindings и invalidation

Human approval привязывается к точной версии профиля, нормализованному source
scope и scan-affecting family definitions. Approval record содержит:

- `scope_binding` — каноническую структуру с profile `root` selection,
  нормализованными `source_scope.include_selectors` и
  `source_scope.exclude_selectors`;
- `family_binding` — список scan-affecting полей каждой family: `id`, `mode`,
  `syntax` (pattern и extraction semantics), `target_catalog` и `resolution`.

Это **структурный fingerprint**, не cryptographic hash. Его смысл и equality
правила являются частью контракта; конкретная serialization, hash function или
hash library здесь не выбираются. Для сравнения paths/selectors нормализуются в
root-relative форме с `/`, сохраняют регистр, удаляют избыточный ведущий `./` и
повторные `/`. Настроенный root/search base очищается лексически и MAY содержать
`..`, поскольку разрешается относительно расположения конфигурации; machine-
specific absolute paths в binding не включаются. Source selectors, наоборот, MUST
оставаться внутри root: абсолютные пути и выход через `..` запрещены. Include
selectors сортируются и дедуплицируются; exclude entries сортируются по
selector; family bindings сортируются по `id`.

`metadata.profile_version` MUST изменяться при каждом scan-affecting profile
edit. Помимо этого, validator MUST сравнивать `approval.profile_version` точно с
`metadata.profile_version`, `approval.scope_binding` — с текущей нормализованной
source scope, а `approval.family_binding` — с текущими scan-affecting family
fields. Изменения families, syntax, registries/catalogs, resolution rules, root
selection, scope или exclusions без повторного human approval делают approval
stale, даже если версия по ошибке не была увеличена. Изменения только в
evidence/examples не меняют scan binding, если не затрагивают эти поля.

`syntax.pattern.boundary` и `syntax.pattern.case_folding` являются частью
scan-affecting syntax. Их добавление или изменение требует новой версии профиля
и повторного human approval. Runtime не материализует отсутствующие значения
по умолчанию в authored JSON: существующие bindings не меняются, пока профиль
явно не включает настройку.

При mismatch validator MUST вернуть preflight error `profile_approval_stale` с
exit code `2`; scan MUST NOT начинаться, `findings` MUST быть пустым, и результат
MUST NOT быть clean. Человек должен пересмотреть изменённый профиль и создать
новую approval запись с текущей версией и bindings.

### `source_scope` и exclusions

`source_scope.include_selectors` задаёт множество source documents. Каждый
selector обязан совпасть хотя бы с одним допустимым source file. Exclusions
применяются после объединения включений, имеют приоритет и перечисляются явно:

```json
{
  "include_selectors": ["docs/**/*.md"],
  "exclude_selectors": [
    {
      "selector": "docs/archive/**",
      "reason": "Historical snapshots are outside the live documentation scope."
    }
  ]
}
```

`selector` использует общую root-relative семантику `docs.links`; `reason`
объясняет намеренное исключение. Отсутствие совпадений, пустая область и ошибки
selectors описаны в `openspec/specs/docs-links/spec.md`.

Профиль может дополнительно объявить типы документов:

```json
{
  "include_selectors": ["docs/**/*.md"],
  "source_types": [
    {"selector": "docs/**/*.md", "type": "markdown"},
    {"selector": "docs/generated/**", "type": "plain"}
  ]
}
```

Допустимы типы `plain` и `markdown`; при пересечении селекторов действует
последняя запись. `plain` сохраняет прежний построчный detection, а `markdown`
исключает candidates внутри fenced code blocks и same-line inline code spans.
Файл без совпавшей записи имеет тип `plain`. Непустой `source_types` влияет на
сканирование, входит в `scope_binding` и требует новой версии профиля и
повторного human approval. Отсутствующее или пустое поле не материализуется в
profile JSON и сохраняет старое поведение.

В v1 не разбираются indented code blocks, HTML comments, front matter,
многострочные spans, link destinations и reference definitions. Подробный
контракт subset и приоритет ошибок находится в
`openspec/changes/archive/2026-12-15-add-docs-links-markdown-source-parsing/design.md`.

## Reference families

`families` — открытый список деклараций, а не enum. Для каждой family:

- `id` MUST быть уникальным стабильным identifier внутри профиля. Он становится
  значением `reference.family` и сохраняется в выводе без переименования.
- `mode` задаёт `enabled`, `disabled` либо `detection_only`.
- `syntax` описывает pattern в нотации `template-v1` и то, какое reference
  value извлекается. Expression должен быть достаточно точным для
  детерминированного обнаружения.
- `target_catalog` описывает источник допустимых целей: его location, форму
  записей и identifier, по которому к ним обращаются.
- `resolution` описывает mapping от извлечённого reference value к target и
  ожидаемую cardinality/ambiguous behavior.
- `examples` содержит примеры из целевого репозитория: `source`, `line`, `raw`,
  `expected_status` и, если подтверждён, `target_id`.
- `evidence` указывает источник утверждения о syntax или registry: `source`,
  `line_start`, `line_end`, `claim` и `state` (`observed`, `inferred` или
  `unknown`). Неизвестный факт остаётся `unknown`.

Правила mode:

- **`enabled`** — требует пригодные `syntax`, `target_catalog` и `resolution`;
  недостающий обязательный материал является profile/input error.
- **`disabled`** — syntax declaration остаётся активной, registry не
  используется, обнаруженный candidate становится unscanned с причиной
  `family_disabled`.
- **`detection_only`** — profile явно задаёт syntax, но ещё не задаёт resolver
  или catalog; candidate становится unscanned с причиной `family_unconfigured`.

`detection_only` применяется только когда syntax наблюдаем и описан, но target
resolution пока не подтверждён. Если сам syntax неизвестен или неоднозначен,
его нельзя подменять догадкой в `pattern`; он остаётся `unknown`/`ambiguous` в
evidence report до решения человека.

### Concrete serialization v1

- `syntax.pattern.expression` — литералы и placeholders `{token}`;
  поддержаны `digits`, `slug`, `word`, `alnum`, `hex`.
  `syntax.pattern.captures.reference_value` называет token, встречающийся в
  expression ровно один раз.
- `syntax.pattern.boundary` — optional объект со сторонами `before` и `after`;
  сторона — объект с optional `kind: "none" | "word"` (default `none`) и
  optional `chars`. `word` означает ASCII `[A-Za-z0-9_]`; `chars` добавляет к
  классу стороны печатные ASCII-символы `0x20`–`0x7E`. На сторону допускается не
  более 32 уникальных символов; повторы, управляющие и не-ASCII символы,
  неизвестные ключи, неверные типы и неизвестные kind — `invalid_profile`.
  `kind: "none"` вместе с `chars` задаёт только перечисленные символы;
  `kind: "word"` объединяет базовый класс и `chars`. Отсутствие boundary, `{}`,
  отсутствующая сторона и пустой объект стороны сохраняют прежнее поведение.
- `syntax.pattern.case_folding` — optional `"none" | "ascii"` (default `none`).
  `ascii` складывает регистр только ASCII-литералов expression и разрешает
  заглавные ASCII-буквы в `{slug}`; Unicode case folding не выполняется.
  Matched raw text и capture сохраняют исходное написание, resolution остаётся
  exact и не меняет регистр.
- `target_catalog` содержит `source` (root-relative), `format: "records"` и
  `identifier_field: "id"`. Файл каталога: `{"records": [{"id": "..."}]}`.
- `resolution` содержит `reference_value:
  "syntax.pattern.captures.reference_value"`, `target_value:
  "target_catalog.identifier_field"`, `match: "exact"` и `cardinality:
  "exactly_one"`. Сравнение побайтовое.

`pattern.notation` — информационное поле и не выбирает grammar. Любое другое
значение полей `target_catalog` или `resolution` — `invalid_profile`. Полные
правила и коды ошибок — в [`docs-links.md`](docs-links.md).

## Иллюстративный JSON

Полный нейтральный пример двух profile-defined families находится в
[`examples/links-profile.example.json`](examples/links-profile.example.json).
В нём показаны status, source scope, exclusions, syntax, target catalogs,
resolution rules, examples и evidence. Оба family IDs и обе синтаксические формы
являются данными профиля, а не core defaults. Пути к каталогам иллюстративны,
поэтому файл не является runnable-конфигурацией. Поля `examples` и `evidence` —
authoring metadata: runtime их не читает, и они не входят в `family_binding`.

## Связь с LLM authoring

Профиль может быть предложен отдельной LLM, следующей
[`llm-profile-authoring.md`](llm-profile-authoring.md). Результат этого процесса
— только draft profile и evidence report. Runtime core не вызывает LLM; human
reviewer проверяет evidence, scope, pattern, registry/resolution rules и
неизвестные случаи, а затем сам принимает решение об approval.
