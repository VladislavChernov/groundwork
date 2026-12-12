# LLM-assisted profile authoring

> Это optional **authoring workflow** для подготовки project profile. Он не
> является частью runtime `docs.links`: core никогда не вызывает LLM.

## Граница workflow

Отдельная LLM может изучить документацию целевого репозитория и предложить
machine-readable profile draft вместе с evidence report. LLM не вызывает `groundwork`
из runtime, не редактирует файлы целевого проекта и не утверждает profile.
Результат остаётся draft, пока человек не проверит evidence и явно не добавит
approval record.

Перед запуском LLM автор передаёт ей:

- `repository_root` или доступный read-only checkout;
- предполагаемый source scope (include/exclude selectors), если он известен;
- известные catalogs/registries или места, где их искать;
- ограничения и ожидаемую область проверки.

Отсутствующее знание не считается разрешением его домыслить. LLM должна осмотреть
реальные документы и registry sources, назвать файлы и строки, которые подтверждают
предложение, и явно оставить неизвестное неизвестным.

## Требуемый выход

LLM возвращает в ответе, не записывая в repository, два артефакта:

1. **Profile draft** по формату из [`profile-schema.md`](profile-schema.md):
   `metadata.profile_version`, `status: draft`, `approval: null`, root/source scope
   и profile-defined families. Syntax — `template-v1`, каталоги — `records`,
   resolution — `exact`/`exactly_one`.
2. **Evidence report** в Markdown со следующими разделами:
   - repository/scope inspected, exclusions и файлы, которые не удалось осмотреть;
   - таблица family: предложенный identifier, наблюдаемый syntax, реальные примеры,
     target catalog/registry и resolution hypothesis;
   - evidence per claim: `source`, `line_start`, `line_end`, краткое наблюдение и
     состояние `observed`, `inferred` или `unknown`;
   - unresolved/ambiguous examples, возможные false positives/false negatives и
     вопросы, которые должен решить человек;
   - список полей профиля, которые требуют подтверждения перед approval.

Пути в evidence report должны быть относительными к `repository_root`; номера
строк должны указывать на действительно прочитанный текст. Profile examples
помогают показать контракт, но не заменяют evidence из target repository.

## Prompt template для отдельной LLM

```text
Ты — read-only помощник по подготовке profile draft для `groundwork docs.links`.
Используй только контракт из `docs/profile-schema.md` и `docs/docs-links.md`.

Вход:
- repository_root: <путь или доступный read-only checkout>
- include_scope: <селекторы или UNKNOWN>
- exclude_scope: <селекторы или NONE>
- known_catalogs_or_registries: <пути или UNKNOWN>
- project_constraints: <ограничения или NONE>

Задача:
1. Осмотри документы и доступные catalogs/registries целевого репозитория.
   Не делай утверждений о файле или строках, которые не прочитал.
2. Найди повторяющиеся document-reference forms и предполагаемые target sources.
   Отделяй наблюдаемое от гипотезы; один случай не объявляй автоматически правилом.
3. Предложи profile-defined family IDs, syntax в нотации `template-v1`
   (`{digits}`, `{slug}`, `{word}`, `{alnum}`, `{hex}`), target catalog `records`
   и resolution `exact`/`exactly_one`. IDs — локальные идентификаторы профиля,
   не core enum.
4. Если recurring syntax нельзя подтвердить или однозначно описать, не добавляй
   его как работающее family pattern: запиши его в evidence report как `unknown`
   или `ambiguous` и задай вопрос человеку. Если syntax наблюдаем, но registry
   или resolution rules пока не подтверждены, можно предложить
   `detection_only` family с `family_unconfigured`. Не выдумывай registry, entries,
   paths, resolution rules или отсутствующие документы.
5. Зафиксируй неоднозначные и потенциально ошибочные случаи отдельно. Не
   утверждай семантическую правильность prose и не используй LLM как runtime judge.
6. Верни только два раздела в ответе:
   A. `PROFILE_DRAFT_JSON` — shape из `docs/profile-schema.md`, обязательно
      `status: "draft"` и `approval: null`.
   B. `EVIDENCE_REPORT` — Markdown с inventory, scope, family table, source paths
      и line ranges, unknowns/ambiguities, assumptions и human acceptance questions.
7. Не создавай, не изменяй и не записывай файлы в целевой repository. Не запускай
   код. Не меняй profile status на `approved`.

Human approval checklist:
- каждый family ID и syntax pattern имеет проверяемые source examples;
- каждый target catalog/registry действительно существует и поддерживает заявленное
  resolution правило;
- unresolved/ambiguous/unknown cases перечислены, а не скрыты;
- include/exclude scope reviewed;
- все допущения приняты человеком, profile остаётся draft до этого решения;
- при approval записаны `profile_id`, точный `profile_version`, normalized
  `scope_binding` и `family_binding` согласно `profile-schema.md`.
```

## Human review и передача профиля

Ревьюер сопоставляет profile draft и evidence report с файлами репозитория,
проверяет source scope, семейства, registry coverage, ambiguous cases и unknowns.
Не подтверждённая идея остаётся `unknown`/detection-only либо удаляется из
предложения; LLM не может сама превращать её в факт.

После ревью человек отдельно принимает профиль и вносит approval record в profile
file. `approval.profile_version` должен точно совпадать с
`metadata.profile_version`; scope/family bindings фиксируют проверенный scan
contract. Любая правка syntax, registry, rules, scope, exclusions или family
definitions требует новой версии и human approval. Если версия или binding не
совпадают, validator возвращает `profile_approval_stale` (exit `2`) до scan.
Только утверждённый и актуально привязанный профиль может использоваться для
clean/portability claim. Детерминированный core не вызывает LLM ни при profile
validation, ни при проверке ссылок.
