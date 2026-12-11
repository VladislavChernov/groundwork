# Logical profile schema for `docs.links`

> Это канонический **логический контракт** профиля. Реализации пока нет; точная
> сериализация, pattern notation, CLI и runtime stack остаются отложенными.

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
| `schema_version` | Обязательно | Версия логического контракта профиля. |
| `metadata` | Обязательно | `id`, `name`, `profile_version` и краткое назначение профиля. |
| `status` | Обязательно | `draft` или `approved`. |
| `approval` | Зависит от status | `null` для `draft`; human approval record с version/scope/family bindings для `approved`. |
| `root` | Обязательно | Явный root path и/или настроенные discovery markers/search base, согласованные с root precedence `docs.links`. |
| `source_scope` | Обязательно | Include selectors и явные exclusions исходных документов. |
| `families` | Обязательно | Список profile-defined reference families. |

Пути профиля root-relative, если поле не задаёт discovery input. Формат и
сериализация путей уточняются в отдельном решении о runtime stack; core не
подставляет репозиторные пути автоматически.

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
selectors описаны в `openspec/changes/add-docs-links/specs/docs-links/spec.md`.

## Reference families

`families` — открытый список деклараций, а не enum. Для каждой family:

- `id` MUST быть уникальным стабильным identifier внутри профиля. Он становится
  значением `reference.family` и сохраняется в выводе без переименования.
- `mode` задаёт `enabled`, `disabled` либо `detection_only`.
- `syntax` описывает pattern и то, какое reference value извлекается. Она должна
  быть достаточно точной для детерминированного обнаружения после выбора и
  утверждения pattern notation.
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

Точные ключи сериализации `syntax`, pattern notation и язык выражения resolution
rules **не выбраны**. Пример JSON показывает только форму логической модели;
`pattern.notation: "illustrative-only"` нельзя трактовать как grammar, которую
core уже умеет исполнять.

## Иллюстративный JSON

Полный нейтральный пример двух profile-defined families находится в
[`examples/links-profile.example.json`](examples/links-profile.example.json).
В нём показаны status, source scope, exclusions, syntax/pattern descriptions,
target catalogs, resolution rules, examples и evidence. Оба family IDs и обе
синтаксические формы являются данными профиля, а не core defaults.

## Связь с LLM authoring

Профиль может быть предложен отдельной LLM, следующей
[`llm-profile-authoring.md`](llm-profile-authoring.md). Результат этого процесса
— только draft profile и evidence report. Runtime core не вызывает LLM; human
reviewer проверяет evidence, scope, pattern, registry/resolution rules и
неизвестные случаи, а затем сам принимает решение об approval.
