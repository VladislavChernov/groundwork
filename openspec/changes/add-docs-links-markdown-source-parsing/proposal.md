# Proposal: Markdown-aware source parsing для `docs.links`

Change slug: `add-docs-links-markdown-source-parsing`. Capability: `docs-links`.

## Почему

`docs.links` обрабатывает каждый source как непрозрачный plain text: detector
(`internal/checks/docslinks/syntax.go`, функция `detect`) ищет profile-defined
matches построчно и не различает prose и структурные регионы документа.
Контракт в `docs/docs-links.md` прямо фиксирует «Matching построчный», поэтому
примеры кода, sample output и цитаты в Markdown-документах обрабатываются так
же, как обычный текст.

Практические следствия:

- заведомо выдуманные идентификаторы в fenced code blocks и inline code
  (`REQ-999`, `RFC-0`, «Let's Hope We Never Get Here») дают ложные
  `unresolved_reference` или `unscanned_reference`;
- чтобы убрать шум, автор профиля вынужден исключать целые файлы из
  `source_scope` и терять проверку prose в этих файлах;
- portability evidence
  (`openspec/changes/archive/2026-12-14-add-docs-links/portability/report.md`)
  зафиксировал false positives/false negatives литерального построчного
  matching и явно указал, что «markdown-ссылки как отдельный слой»
  инструментом не подтверждены. Bundle `add-docs-links-token-boundary`
  закрыл частичные токены (`PEP 30XZ` → `PEP 30`), но не структурные регионы.

У профиля должен быть declarative opt-in способ объявить, что конкретный набор
документов разбирается как Markdown и что matches в fenced code blocks и inline
code spans не становятся candidates. Объявление обязано быть approval-bound, а
отсутствие объявления — побайтово сохранять прежнее поведение.

## Решение (кратко)

1. В `source_scope` добавляется optional поле `source_types` — массив записей
   `{selector, type}`, где `type` принимает `plain` (default) или `markdown`.
2. Для источника типа `markdown` match, пересекающий регион fenced code block
   или inline code span, не становится candidate; regex-matching остаётся
   построчным.
3. Разбор — детерминированный line/range subset внутри
   `internal/checks/docslinks`, без сторонних Markdown-парсеров, без AST и без
   новых зависимостей в `go.mod`.
4. Непустой `source_types` входит в `scope_binding` одобрения: добавление или
   изменение — scan-affecting scope edit, требующий повторного human approval.
5. Профиль без поля сохраняет прежний detection, прежние approval bindings и
   побайтово прежний JSON-результат.

## Гипотеза

**H1:** opt-in классификация источника `markdown` и фильтрация matches в
fenced/inline-code регионах устраняют candidates в примерах кода, не меняя
`reference.raw`, `source.line`, порядок находок, boundary/case-folding
semantics, resolution и счётчики references вне пропущенных регионов — и не
меняя ни одного результата для профилей, не объявивших `source_types`.

**H2 (негативная проверка):** введение `source_types` не ломает существующий
contract surface: `schema_version` профиля остаётся `groundwork-profile-v1`,
top-level поля профиля не меняются, набор error kinds не расширяется, exit codes
и форма JSON не меняются.

## Проверка гипотезы

1. **Регрессия старого режима.** Существующие fixture cases (`clean`,
   `findings`, `token-boundary`, `cases/*`) обязаны дать побайтово те же
   `expected.json` и те же approval bindings: поле отсутствует, defaults не
   материализуются, парсер для `plain`-источников не вызывается.
2. **Положительный случай.** Новый fixture: Markdown-документ с prose-ссылкой
   (resolved), фейками внутри fence и inline code (не детектируются),
   ссылкой в файле без объявленного типа (детектируется как раньше) и
   disabled/detection-only семейством в коде (не даёт `unscanned_reference`).
3. **Ошибки до сканирования.** Некорректный `type`, некорректная форма записи,
   несовпавший selector → exit `2` до чтения исходных файлов, `findings` пусты;
   добавление `source_types` без повторного approval → `profile_approval_stale`.
4. **CI-only Go verification.** `gofmt`, `go build ./...`, `go vet ./...`,
   `go test ./... -count=1`, job `self-check` и cross-compile выполняются
   только в GitHub Actions (`verify`); локальный Go toolchain в рабочей среде
   не используется и не заменяет CI evidence.

## Scope

- strict decode/validation `source_scope.source_types` (shape, `type`,
  форма selector);
- классификация источников после scope selection и вычисление пропущенных
  byte ranges для `markdown`-источников;
- subset-разбор fences и inline code spans + post-filter matches в detection;
- нормализация `source_types` в `scope_binding` и stale-проверка одобрения;
- unit tests, manifest fixture, preflight/stale cases, regression на
  существующих expected.json;
- обновление `docs/docs-links.md`, `docs/profile-schema.md`,
  `docs/llm-profile-authoring.md`, `internal/testdata/docslinks/README.md`;
- delta в `specs/docs-links/spec.md` и рабочие решения в `options.md`;
- `reconnaissance.md` с фактами текущего pipeline и ответами на риски аудита.

## Не входит

- сторонние Markdown-зависимости и AST-парсеры (goldmark, commonmark и т.п.);
- полный CommonMark/GFM: indented code blocks, HTML comments, YAML front
  matter, многострочные code spans, link destinations и reference definitions;
- интерпретация Markdown link syntax (inline/reference/autolink/images):
  detection остаётся profile-defined text matching, slice фильтрует code
  regions, а не парсит ссылки;
- парсинг не-Markdown форматов (`.rst`, `.asciidoc`, `.txt`);
- новые finding kinds, counters, result schema, CLI flags или exit codes;
- автоматическое определение типа по расширению/пути/имени файла (core
  defaults запрещены `openspec/project.md`);
- per-family флаги парсинга: тип — свойство источника, а не семейства;
- новый binding-механизм или отдельный approval-блок: `source_types` входит
  в существующий `scope_binding`;
- изменение поведения resolution, harness/self-check и portability claim в
  README.

README portability claim остаётся без изменений.
