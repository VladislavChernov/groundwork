# Проверка optional LLM authoring output

**Дата:** 2026-12-12
**Задача:** `add-docs-links` task 11.
**Статус:** проверено; authoring workflow выдаёт только draft и evidence, core
его не вызывает.

> **Архив (2026-12-14).** Команды и пути ниже записаны для момента выполнения
> проверки. После архивации bundle актуальный префикс —
> `openspec/changes/archive/2026-12-14-add-docs-links/`.

## Что проверялось

Симуляция optional authoring workflow из [`docs/llm-profile-authoring.md`](../../../../../docs/llm-profile-authoring.md)
на отдельном синтетическом дереве [`target/`](target/). Дерево нейтрально: это
не реальный проект и не заявление о переносимости.

Артефакты симуляции:

- [`profile.draft.json`](profile.draft.json) — draft-профиль;
- [`evidence-report.md`](evidence-report.md) — evidence report с inventory,
  source paths, line ranges и состояниями `observed` / `inferred` / `unknown`.

Целевое дерево содержит две подтверждённые `records`-каталога, один
неразрешимый reference, один ambiguous reference, одну detection-only family и
один исключённый архивный документ.

## Проверка 1: draft-профиль структурно валиден, но не запускает scan

Собранный из `main` (`2bf448d`, CI run `48952524153`) Windows-бинарник:

```text
groundwork docs.links --profile openspec/changes/add-docs-links/authoring-simulation/profile.draft.json
```

Результат — exit `2`, `status: error`, ровно одна ошибка:

```json
{
  "kind": "profile_not_approved",
  "message": "profile status is draft; human approval is required before scanning"
}
```

`findings` пуст, `scan_complete: false`, `source_files_scanned: 0`. Значит,
профиль проходит структурную проверку, но draft-граница останавливает его до
чтения документов и не даёт clean. Поведение самого scan для таких families
покрыто отдельными fixture-случаями `docs.links`, а не этой проверкой.

## Проверка 2: authoring не изменяет целевое дерево

SHA-256 всех файлов `target/` снят до генерации артефактов и повторно после:

| Файл | SHA-256 |
|---|---|
| `README.md` | `62994a09b9132fdbb10b8b5613d751dc45ff521b91044c09e417b617a4bbb934` |
| `docs/guide.md` | `39f3dda5e75e4de2579531dbcfdd206bdb4fac7845933b1cdd35db80d4b159d8` |
| `docs/tasks/catalog.json` | `1d49aff80e59989f7d6e1155173c6cbe047d5873077ae0aec6dbfa475b2b5804` |
| `docs/specs/catalog.json` | `5f5d3e8c7b4b7b75d502142c0082b347a16b4e775d63e06aa9c588b8956fc7ff` |
| `docs/archive/legacy.md` | `2fc185a9d7fc722f4099fd70efbed28de137803be356044df7bdf99af593bad1` |

Списки до и после совпадают (`UNCHANGED`). Артефакты сохранены рядом с
симуляцией, вне `target/`; в само целевое дерево ничего не записано.

## Проверка 3: ссылки evidence существуют, диапазоны строк корректны

Скрипт проверил каждый `target_catalog.source`, `examples[].source` и
`evidence[].source` относительно `repository_root`, а также что `line` и
`line_end` не выходят за длину файла. Результат: `profile references: OK`.

Проверены только два каталога — `docs/tasks/catalog.json` и
`docs/specs/catalog.json`; оба существуют. Для `policy` каталог не указан:
family остаётся `detection_only`, а отсутствие registry записано как `unknown`.

## Проверка 4: unknown и ambiguous не скрыты

- `TASK-99` (`docs/guide.md:7`) — `unresolved`, каталожной записи нет.
- `SPEC-7` (`docs/guide.md:8`) — `ambiguous`, в каталоге две записи с `id: 7`.
- `POLICY-2026` (`docs/guide.md:10`) — единственное наблюдение; registry не
  найден, family `detection_only`, evidence state `unknown`.
- `TASK-404` (`docs/archive/legacy.md:3`) — вне live scope по явному exclusion.

Все случаи перечислены в evidence report как вопросы человеку; профиль их не
скрывает и не превращает в факты.

## Проверка 5: core не вызывает LLM

- `go.mod` не содержит `require` и внешних зависимостей.
- В Go-исходниках нет импортов `net`, `net/http`, `os/exec` и нет вызовов LLM
  SDK; единственное совпадение по `LLM` — комментарий в
  `internal/contract/profile.go`.
- Authoring выполнен отдельно от runtime: `groundwork docs.links` принимает
  только готовый profile file и не генерирует и не переписывает его.

## Итог

| Требование task 11 | Результат |
|---|---|
| Draft profile + evidence report | Есть, [`profile.draft.json`](profile.draft.json), [`evidence-report.md`](evidence-report.md). |
| Source paths и line ranges | Есть; пути существуют, диапазоны в пределах файлов. |
| Family syntax и registry evidence | Есть; два подтверждённых каталога, один detection-only без каталога. |
| Resolution hypotheses | Есть для `task` и `spec`; `policy` без гипотезы. |
| `observed` / `inferred` / `unknown` | Все три состояния присутствуют. |
| Unknown/ambiguous остаются явными | Да, вынесены в вопросы человеку. |
| Registry не изобретается | Да, `policy` без каталога, отсутствие записано как `unknown`. |
| Файлы не записываются | Да, хэши `target/` не изменились. |
| Runtime core не вызывает LLM | Да, нет сетевых/LLM-зависимостей и вызовов. |

Ограничение: это проверка формы и дисциплины authoring output на синтетическом
дереве, а не portability claim и не семантическая оценка текста.
