# `docs.links`

> **Статус: планирование. Реализации пока нет; технологический стек отложен.**

`docs.links` — предлагаемый первый срез `groundwork`: структурно проверять ссылки,
которые проект явно описал в своём профиле. Это не библиотека готовых
синтаксических семейств для отдельных предметных областей.

## Место в groundwork и происхождение

`groundwork` вырос из workflow harness, применявшегося при выполнении домашних
заданий OHW, и из практик, которые проявились в ходе курса. `docs.links` — один
из будущих machine-checkable checks, извлечённых из этого опыта. Он не является
частью harness и не зависит от OHW; harness может вызывать его как adapter, а CI
может использовать его самостоятельно.

## Какую проблему решает

После перемещения документа, решения или записи в реестре прежняя ссылка может
выглядеть правдоподобно, но больше не разрешаться. Проверка должна находить
такие structural mismatches и не выдавать пустой, неполный или неразобранный
вход за clean.

## Core, profile и reference family

`docs.links` разделяет общий механизм и project-specific knowledge:

| Понятие | Значение |
|---|---|
| **Core** | Получает root и source scope, обрабатывает объявленные profile patterns, вызывает заданные resolution rules и формирует унифицированный JSON. Core не содержит готовых grammar для предметных семейств, путей или имён registry. |
| **Profile** | Конфигурация конкретного репозитория. В ней перечислены families, их identifiers, syntax/patterns и режим проверки; enabled families также задают target catalogs/registries и resolution rules. |
| **Reference family** | Класс ссылок с устойчивым identifier внутри профиля. `reference.family` в JSON содержит именно этот identifier; закрытого core enum нет. |
| **Target catalog / registry** | Данные профиля, по которым resolution rules определяют допустимую цель или identifier. |

Профиль определяет для каждой family:

1. стабильный identifier, уникальный внутри профиля;
2. syntax/pattern и способ извлечения значения reference;
3. для enabled проверки — target catalog/registry и правила разрешения;
4. режим проверки: enabled, disabled или явный detection-only/unconfigured.

Формат хранения профиля и язык описания patterns не выбраны. Список семей
полностью profile-defined: добавление нового identifier или syntax не должно
требовать изменения core.

### Нейтральные иллюстрации профиля

Эти примеры показывают форму будущих profile entries, а не уже реализованные
parsers или built-in families:

| `family` identifier | Пример syntax/pattern | Пример источника целей |
|---|---|---|
| `requirement` | `REQ-123` | Каталог требований конкретного проекта |
| `decision` | `RFC-42` | Реестр решений конкретного проекта |
| `document` | `DOC-7` | Каталог документов конкретного проекта |
| `anchor` | Ссылка на anchor в выбранном документе | Настроенный набор документов и anchors |

Реальный профиль обязан задать grammar и resolution rules явно. Само наличие
`REQ-123`, `RFC-42`, `DOC-7` или anchor в тексте не означает, что core уже знает,
как их распознавать или проверять.

## Конфигурационные профили

Профиль — отдельный machine-readable input `docs.links`, а не набор настроек,
зашитый в core. Его канонический логический контракт описан в
[`profile-schema.md`](profile-schema.md); конкретный serialization/CLI contract
останется частью будущего stack decision. Нейтральный пример профиля находится в
[`examples/links-profile.example.json`](examples/links-profile.example.json) и
помечен как documentation fixture, не runnable configuration.

Перед сканированием deterministic validator сначала проверяет структуру,
семантическую согласованность family declarations, scope, catalogs/resolution
rules и profile status. `draft` можно schema-check, но такой профиль не запускает
scan и не может дать clean или финальную приёмку. Для scan требуется `approved`
profile с human approval record, привязанной к точному `metadata.profile_version`
и нормализованному source scope. Approval хранит структурные scope/family
bindings, а не зависимый от реализации hash. Любая scan-affecting правка families,
syntax, registries, rules, scope или exclusions делает binding stale и приводит к
preflight error `profile_approval_stale` (exit `2`, без scan/findings/clean).
Семейства и их syntax IDs задаются профилем; core не имеет built-in предметных
families.

### LLM-assisted profile authoring

Отдельная LLM может быть использована по желанию автора, чтобы прочитать target
repository docs и подготовить **draft profile + evidence report**. Инструкция,
вход/выход и checklist находятся в [`llm-profile-authoring.md`](llm-profile-authoring.md).
В report фиксируются source paths/lines, observed/inferred/unknown claims и
неразрешённые или ambiguous candidates; LLM обязана явно оставить неизвестное
неизвестным и не выдумывать registry.

LLM authoring не является runtime поведением: core никогда не вызывает LLM,
переименовывает семейства или применяет сгенерированный профиль молча. LLM всегда
возвращает `draft` с пустым approval; человек проверяет evidence и вручную
утверждает профиль до его использования для clean/portability claim. LLM не
записывает файлы в проект без отдельного человеческого разрешения.

## Режимы проверки

Syntax detection и разрешение target — разные операции:

- **enabled** — профиль задаёт syntax, resolution rules и необходимые
  catalogs/registries; candidate проверяется по ним;
- **disabled** — объявленный syntax продолжает распознаваться, но registry не
  запрашивается. Candidate попадает в JSON как `unscanned_reference` с причиной
  `family_disabled`;
- **detection-only / unconfigured** — профиль явно объявляет syntax, но ещё не
  задаёт resolver/catalog. Candidate получает `unscanned_reference` с причиной
  `family_unconfigured`.

Все `unscanned_reference` являются findings и не могут дать clean. Если профиль
не объявляет syntax, core не угадывает его по тексту: clean относится только к
явно заданному profile inventory. Профиль без единого enabled family —
configuration error с кодом `2`, а не успешная проверка.

## Dz4 как пример происхождения, не как core

Текущий тест Dz4 наблюдаемо распознаёт явные `<file> §N`, `ADR-NNN` и `Lx-yy`,
а затем сверяет ссылки с Dz4-документами и реестрами. Это можно представить
**концептуальным example profile**:

| Иллюстративный profile ID | Наблюдаемый Dz4 syntax | Наблюдаемый Dz4 target source |
|---|---|---|
| `section` | `<file> §N` | Настроенный каталог Markdown-документов |
| `decision` | `ADR-NNN` | `docs/05_adr_log.md` |
| `invariant` | `Lx-yy` | `docs/invariants.md` |

Имена `section`, `decision` и `invariant` здесь выбраны только для
концептуального отображения наблюдений; тестовый код Dz4 не содержит
`groundwork` profile с этими identifiers.

В Dz4 это поведение реализовано с проектными путями и правилами в тестовом коде;
оно не является существующим `groundwork` profile и не доказывает переносимость.
Например, gate selector Dz4 связывает изменения собственных document paths со
своими тестами. Все ссылки ниже — provenance, а не core defaults:

- `D:\Otus\ohw\Dz4\prototype\tests\test_doc_links.py:38-49,153-184` —
  наблюдаемые patterns и registry checks;
- `D:\Otus\ohw\Dz4\prototype\infra\gate_selectors.yaml:20-33` —
  project-specific связь документов Dz4 с проверками;
- `D:\Otus\ohw\Dz4\analitic\eval\dataset_and_docs_review.md:340-358` —
  результаты и семантические ограничения структурной проверки.

Другой репозиторий может вместо них объявить `requirement`, `decision`,
`document`, `anchor` или собственные families без изменения core.

## JSON и exit codes

В JSON каждый finding содержит `kind`, `source`, `reference`, `target`, `status`,
`reason` и `message`. Поле `reference.family` содержит configured family ID,
например `requirement`; оно не ограничено перечисленными в этом документе
иллюстрациями. Для unscanned candidate reason указывает, почему его не проверили.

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
      "message": "Family validation is disabled in this profile."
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

При input/configuration error top-level JSON status — `error`, exit code `2`
имеет приоритет; частичные findings не превращают результат в clean.

## Scope и границы v0.1

Первый срез касается только profile-defined structural document links,
конфигурируемых root/scope, registry resolution, стабильного JSON, синтетической
фикстуры и exit codes. В нём нет built-in семейных grammar, hardcoded OHW/Dz4
paths или фиксированного списка reference identifiers.

Вне scope: семантическая правильность prose, внешние URL, `file.py:line`
as-built references, consistency/freshness, ADR lifecycle/status, instrument
checks, LLM judging, доменные правила OHW/Dz4 и harness workflow.

Синтетическая фикстура должна использовать несколько нейтральных configured
families. Для portability claim позже нужны два несвязанных внешних репозитория
с различающимися family IDs и/или syntax/registry profiles. До такой проверки
переносимость не заявляется. Реализации пока нет, а stack choice отложен до
отдельного решения после документационного ревью.
